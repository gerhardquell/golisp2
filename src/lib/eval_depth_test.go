//**********************************************************************
//  lib/eval_depth_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260805
//**********************************************************************
// Charakterisierungsnetz fuer evalCtx: Rekursionstiefe und Cancellation.
// Haelt das IST fest, BEVOR evalCtx umgebaut wird (PerfTODO §6) —
// evalCtx.child() ist mit 84,9 % der dominante Allokationsposten.
//
// Bewusst nur ueber die oeffentliche API (Eval + Lisp-Code), damit die
// Tests eine Signaturaenderung an evalWithCtx/child unveraendert
// ueberstehen. Ein Netz, das beim Refactoring selbst umgeschrieben werden
// muss, sichert das Refactoring nicht ab.
//
// Die Grenzwerte sind bei maxEvalDepth=50 kalibriert: (sum n) verbraucht
// rund 2 Tiefeneinheiten pro Ebene, laeuft bis n=20 und scheitert ab n=24.
//**********************************************************************

package lib

import (
  "strings"
  "testing"
  "time"
)

// sumDef: nicht-tail-rekursiv. Jede Ebene legt einen Go-Frame an, weil das
// Ergebnis noch in (+ ... 1) verrechnet wird.
const sumDef = `(defun sum (n) (if (= n 0) 0 (+ (sum (- n 1)) 1)))`

// tailDef: tail-rekursiv. Darf die Tiefe NICHT verbrauchen (Trampolin).
const tailDef = `(defun tl (n) (if (= n 0) 'ok (tl (- n 1))))`

// withDepth setzt das Limit fuer die Dauer von fn und stellt es zurueck.
func withDepth(t *testing.T, limit int, fn func()) {
  t.Helper()
  old := GetMaxEvalDepth()
  SetMaxEvalDepth(limit)
  defer SetMaxEvalDepth(old)
  fn()
}

// TestDepthTailCallsAreFree: 10 000 Tail-Calls bei einem Limit von 50.
// Geht nur, wenn Tail-Positionen die Tiefe nicht erhoehen — das ist die
// Kopplung zwischen TCO-Trampolin und evalCtx.
func TestDepthTailCallsAreFree(t *testing.T) {
  withDepth(t, 50, func() {
    got, err := evalStdlib(t, tailDef+" (tl 10000)")
    if err != nil {
      t.Fatalf("Tail-Rekursion verbraucht Tiefe: %v", err)
    }
    if got.String() != "ok" {
      t.Fatalf("got %s, want ok", got.String())
    }
  })
}

// TestDepthLimitFiresOnNonTail: nicht-tail-rekursiv muss anschlagen.
func TestDepthLimitFiresOnNonTail(t *testing.T) {
  withDepth(t, 50, func() {
    _, err := evalStdlib(t, sumDef+" (sum 100)")
    if err == nil {
      t.Fatal("erwartete Tiefenbegrenzung, bekam nil")
    }
    if !strings.Contains(err.Error(), "maximum recursion depth exceeded") {
      t.Fatalf("unerwarteter Fehler: %v", err)
    }
  })
}

// TestDepthResetsBetweenTopLevelForms: das Budget ist pro Eval-Aufruf, nicht
// global. Zwei aufeinanderfolgende Formen duerfen sich nicht addieren, und
// ein Fehler darf das Budget nicht dauerhaft verbrauchen.
func TestDepthResetsBetweenTopLevelForms(t *testing.T) {
  withDepth(t, 50, func() {
    // dreimal knapp unter dem Limit, hintereinander im selben Env
    got, err := evalStdlib(t, sumDef+" (sum 20) (sum 20) (sum 20)")
    if err != nil {
      t.Fatalf("Tiefe addiert sich ueber Top-Level-Formen: %v", err)
    }
    if got.String() != "20" {
      t.Fatalf("got %s, want 20", got.String())
    }
  })
}

// TestDepthBudgetIsPerNesting: der Trennfall. Bei Limit 50 laeuft (sum 12)
// allein, aber nicht mehr, wenn 12 Ebenen Verschachtelung davor liegen.
// Ohne diesen Test koennte ein Refactoring die Tiefe versehentlich pro
// Aufruf zuruecksetzen, ohne dass etwas auffaellt.
func TestDepthBudgetIsPerNesting(t *testing.T) {
  withDepth(t, 50, func() {
    if _, err := evalStdlib(t, sumDef+" (sum 12)"); err != nil {
      t.Fatalf("(sum 12) sollte allein laufen: %v", err)
    }
    nested := sumDef + `
      (defun dd (n) (if (= n 0) (sum 12) (+ (dd (- n 1)) 0)))
      (dd 12)`
    if _, err := evalStdlib(t, nested); err == nil {
      t.Fatal("12 Ebenen + (sum 12) sollten das Limit reissen")
    }
  })
}

// TestRueckrufZaehltTiefeWeiter: Rückrufe und eval erben die Tiefe des
// Aufrufers (bis 0.46.1 begannen sie bei 0, Endlosrekursion darüber riss den
// Prozess ab). Gegenprobe zu TestDepthBudgetIsPerNesting mit identischer
// Verschachtelung; die volle Grenze prüft rueckruf_tiefe_test.go.
func TestRueckrufZaehltTiefeWeiter(t *testing.T) {
  SetErrorWriter(func(string) error { return nil }) // trace schreibt je Ebene
  defer ResetErrorWriter()
  withDepth(t, 50, func() {
    for _, innen := range []string{
      "(eval (quote (sum 12)))",
      "(funcall (lambda () (sum 12)))",
      "(car (parfunc zweige (sum 12)))",
      "(progn (trace 'sum) (sum 10))",
      // Fehler in der Fitness zählen als 0, sonst wäre es 12
      `(let ((ga (ga-create 'bit8 1 2 (lambda (g) (sum 12)))))
         (ga-init ga) (ga-calc ga) (if (= 0 (car (ga-result ga))) (error "eval: maximum recursion depth exceeded")))`,
    } {
      def := sumDef + `
        (defun de (n) (if (= n 0) ` + innen + ` (+ (de (- n 1)) 0)))`
      if _, err := evalStdlib(t, def+" (de 0)"); err != nil {
        t.Errorf("%s sollte allein laufen: %v", innen, err)
      }
      got, err := evalStdlib(t, def+" (de 12)")
      if strings.Contains(innen, "parfunc") { // Zweigfehler steht im Ergebnis
        if err == nil {
          t.Errorf("%s: Tiefe beginnt neu, got %s", innen, got)
        }
        continue
      }
      if err == nil || !strings.Contains(err.Error(), "maximum recursion depth exceeded") {
        t.Errorf("%s: Tiefe beginnt neu, got %v %v", innen, got, err)
      }
    }
  })
}

// TestCancellationReachesTailLoop: parfunc ist der einzige Pfad, der einen
// context.Context in evalCtx setzt. Eine endlose TAIL-Schleife hat keine
// steigende Tiefe, muss also ueber den periodischen check() im Trampolin
// abbrechen. Bricht die ctx-Weitergabe an child(), haengt das hier ewig.
func TestCancellationReachesTailLoop(t *testing.T) {
  // Env und Form in der Test-Goroutine aufbauen: evalStdlib ruft intern
  // t.Fatalf, und das ist aus einer Nicht-Test-Goroutine unzulaessig
  // (runtime.Goexit im falschen Stack).
  env := BaseEnv()
  if err := LoadStdlib(env); err != nil {
    t.Fatalf("stdlib: %v", err)
  }
  expr, err := Read(`(parfunc r :timeout 1 (while t 1))`)
  if err != nil {
    t.Fatalf("read: %v", err)
  }

  errc := make(chan error, 1)
  go func() { _, e := Eval(expr, env); errc <- e }()

  select {
  case e := <-errc:
    if e != nil {
      t.Fatalf("parfunc: %v", e)
    }
  case <-time.After(10 * time.Second):
    t.Fatal("Cancellation erreicht die Tail-Schleife nicht — haengt")
  }
}

// TestAndOrTail: die letzte Form von and/or verbraucht keine Tiefe, die
// übrige Semantik bleibt.
func TestAndOrTail(t *testing.T) {
  withDepth(t, 50, func() {
    for src, want := range map[string]string{
      "(defun ta (n) (and t (if (= n 0) 'ok (ta (- n 1))))) (ta 5000)":  "ok",
      "(defun to (n) (or nil (if (= n 0) 'ok (to (- n 1))))) (to 5000)": "ok",
      "(defun g? (n) (or (= n 0) (u? (- n 1)))) (defun u? (n) (and (> n 0) (g? (- n 1)))) (g? 5000)": "t",
      "(list (and) (or) (and nil) (or nil) (and 1) (or 1))":              "(t () () () 1 1)",
      "(let ((n 0)) (list (and nil (setq n 1)) (or 7 (setq n 2)) n))":    "(() 7 0)",
      "(let ((n 0)) (and t (setq n (+ n 1))) (or nil (setq n (+ n 1))) n)": "2",
      "(multiple-value-list (and t (values 1 2)))":                      "(1 2)",
      "(multiple-value-list (or nil (values 1 2)))":                     "(1 2)",
      "(multiple-value-list (and t (values nil 2)))":                    "(() 2)",
      "(multiple-value-list (and (values nil 2) 3))":                    "(())",
      "(multiple-value-list (or (values 1 2) 3))":                       "(1)",
      "(list (and 1 . 2) (or nil . 2) (and . 2) (or . 2))":              "(1 () t ())",
    } {
      if got, err := evalStdlib(t, src); err != nil || got.String() != want {
        t.Errorf("%s: got %v %v, want %s", src, got, err, want)
      }
    }
  })
  for src, want := range map[string]string{
    "(and t zz-frei)":                                  "Zeile 1: (and t zz-frei)",
    "(or nil\n (car 5))":                               "Zeile 2: (car 5)",
    "(defun zz-a () (car 5))\n(defun zz-b () (and t\n (zz-a)))\n(zz-b)": "Zeile 1: (car 5)\n  aufgerufen von Zeile 3: (zz-a)\n  aufgerufen von Zeile 4: (zz-b)",
  } {
    if _, err := evalStdlib(t, src); err == nil || !strings.Contains(ErrorTrace(err), want) {
      t.Errorf("%s: Ort %q, want %q", src, ErrorTrace(err), want)
    }
  }
}
