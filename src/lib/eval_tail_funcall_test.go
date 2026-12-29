//**********************************************************************
//  lib/eval_tail_funcall_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5-5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261229
//**********************************************************************
// funcall und apply in Tail-Position mit einer Lambda als Ziel laufen im
// Trampolin (0.49.2). Ein FUNC-Ziel und funcall/apply außerhalb der
// Tail-Position nehmen den bisherigen Weg über callFunc.
//**********************************************************************

package lib

import (
  "testing"
)

// TestFuncallApplyTail: 300000 Ebenen bei Tiefengrenze 50.
func TestFuncallApplyTail(t *testing.T) {
  withDepth(t, 50, func() {
    for src, want := range map[string]string{
      "(defun f (n) (if (= n 0) 'ok (funcall f (- n 1)))) (f 300000)":                 "ok",
      "(defun f (n) (if (= n 0) 'ok (funcall 'f (- n 1)))) (f 300000)":                "ok",
      "(defun f (n) (if (= n 0) 'ok (apply f (list (- n 1))))) (f 300000)":            "ok",
      "(defun f (n) (if (= n 0) 'ok (apply 'f (- n 1) '()))) (f 300000)":              "ok",
      "(defun f (n) (if (= n 0) 'ok (funcall (lambda (m) (f m)) (- n 1)))) (f 300000)": "ok",
      // lokale Funktion über function bzw. als Wert
      "(defun f (n) (flet ((g (m) (f m))) (if (= n 0) 'ok (funcall #'g (- n 1))))) (f 300000)": "ok",
      "(defun f (n) (labels ((g (m) (if (= m 0) 'ok (apply #'g (list (- m 1)))))) (g n))) (f 300000)": "ok",
      // verschachtelt
      "(defun f (n) (if (= n 0) 'ok (funcall 'funcall f (- n 1)))) (f 300000)":        "ok",
      "(defun f (n) (if (= n 0) 'ok (funcall funcall funcall f (- n 1)))) (f 300000)": "ok",
      "(defun f (n) (if (= n 0) 'ok (apply 'funcall f (list (- n 1))))) (f 300000)":   "ok",
      "(defun f (n) (if (= n 0) 'ok (funcall 'apply f (list (- n 1))))) (f 300000)":   "ok",
      "(defun f (n) (if (= n 0) 'ok (apply apply (list f (list (- n 1)))))) (f 300000)": "ok",
      // Continuation-Passing: 300000 Closures, jede ruft die nächste
      "(defun cps (n k) (if (= n 0) (funcall k 0) (cps (- n 1) (lambda (v) (funcall k (+ v 1)))))) (cps 300000 (lambda (v) v))": "300000",
      // gegenseitige Rekursion über funcall und apply
      "(defun g? (n) (if (= n 0) 't (funcall 'u? (- n 1)))) (defun u? (n) (if (= n 0) '() (apply g? (list (- n 1))))) (list (g? 300000) (g? 299999))": "(t ())",
      // &rest teilt den gepoolten Argument-Slice nicht
      "(defun f (n &rest r) (if (= n 0) r (funcall f (- n 1) (car r) (car (cdr r))))) (f 300000 'a 'b)": "(a b)",
      "(defun f (n &rest r) (if (= n 0) (length r) (apply f (- n 1) r))) (f 300000 1 2 3)":             "3",
      "(defun f (n &optional (d 1) &key (s 0)) (if (= n 0) s (apply f (- n d) d (list :s (+ s 1))))) (f 300000)": "300000",
      "(defun f (n &optional (d 1)) (if (< n 1) n (funcall f (- n d)))) (f 300000 7)": "0",
      // FUNC-Ziel bleibt beim bisherigen Weg
      "(funcall '+ 1 2)":                      "3",
      "(apply + 1 '(2 3))":                    "6",
      "(funcall funcall 'apply '+ '(1 2))":    "3",
      // mehrfache Werte gehen durch
      "(multiple-value-list (funcall (lambda () (values 1 2))))":    "(1 2)",
      "(multiple-value-list (apply (lambda (a) (values a 2)) '(1)))": "(1 2)",
      // return-from aus der gerufenen Lambda, auch nach vielen Ebenen
      "(block b (funcall (lambda () (return-from b 7))) 1)":         "7",
      "(defun f (n) (if (= n 0) (return-from b 'raus) (funcall f (- n 1)))) (block b (f 300000))": "raus",
      "(catch 'k (apply (lambda () (throw 'k 8)) '()))":             "8",
      // dynamische Bindungen des Aufrufers gelten in der Lambda
      "(defvar *zz-tfd* 1) (defun zz-tfl () *zz-tfd*) (let ((*zz-tfd* 2)) (funcall 'zz-tfl))":     "2",
      "(defvar *zz-tfa* 1) (defun zz-tfa () *zz-tfa*) (let ((*zz-tfa* 3)) (apply zz-tfa '()))": "3",
      // ein Alias ist dieselbe Funktion und läuft ebenso im Trampolin
      "(define zz-fc funcall) (defun f (n) (if (= n 0) 'ok (zz-fc f (- n 1)))) (f 300000)": "ok",
    } {
      if got, err := evalStdlib(t, src); err != nil || got.String() != want {
        t.Errorf("%s: got %v %v, want %s", src, got, err, want)
      }
    }
  })
}

// TestFuncallApplyUmdefiniert: ein umdefiniertes funcall ist kein
// funcall mehr — weder direkt noch in Tail-Position.
func TestFuncallApplyUmdefiniert(t *testing.T) {
  _ = SetRedefinePolicy("allow")
  defer SetRedefinePolicy("warn")
  for src, want := range map[string]string{
    "(defun funcall (f &rest a) 'meins) (funcall car '(1))":                 "meins",
    "(defun funcall (f &rest a) 'meins) (defun zz-u () (funcall car '(1))) (zz-u)": "meins",
    "(define apply list) (defun zz-u () (apply 1 '(2))) (zz-u)":             "(1 (2))",
  } {
    if got, err := evalStdlib(t, src); err != nil || got.String() != want {
      t.Errorf("%s: got %v %v, want %s", src, got, err, want)
    }
  }
}

// TestFuncallApplyFehler: Meldungen wortgleich zu 0.49.1, in und außerhalb
// der Tail-Position.
func TestFuncallApplyFehler(t *testing.T) {
  for form, want := range map[string]string{
    "(funcall)":                                    "funcall: zu wenige Argumente",
    "(apply car)":                                  "apply: zu wenige Argumente",
    "(funcall 'zz-gibtsnicht 1)":                   "funcall: 'zz-gibtsnicht' ist keine Funktion",
    "(funcall 5 1)":                                "apply: '5' ist keine Funktion",
    "(apply 5 '(1))":                               "apply: '5' ist keine Funktion",
    "(apply car '(1 . 2))":                         "apply: Liste erwartet, got (1 . 2)",
    "(apply car 5)":                                "apply: Liste erwartet, got 5",
    "(funcall (lambda (x) x))":                     "lambda: zu wenige Argumente (brauche 'x')",
    "(funcall (lambda (x) x) 1 2)":                 "lambda: zu viele Argumente (1 überzählig)",
    "(apply (lambda (x) x) '(1 2))":                "lambda: zu viele Argumente (1 überzählig)",
    "(funcall (lambda (&key a) a) :b 1)":           "lambda: unbekanntes Schlüsselwort :b",
    "(funcall (lambda (&key a) a) :a)":             "lambda: Schlüsselwort-Argumente unvollständig (:a ohne Wert)",
    "(funcall 'funcall 'zz-gibtsnicht)":            "funcall: 'zz-gibtsnicht' ist keine Funktion",
    "(apply 'apply '(car 5))":                      "apply: Liste erwartet, got 5",
  } {
    for _, src := range []string{form, "(list " + form + ")", "(defun zz-t () " + form + ") (zz-t)"} {
      if _, err := evalStdlib(t, src); err == nil || err.Error() != want {
        t.Errorf("%s: Fehler %v, want %s", src, err, want)
      }
    }
  }
}

// TestFuncallApplySandbox: Sperre greift über das Env der Registrierung.
func TestFuncallApplySandbox(t *testing.T) {
  env := sbEnv(t, "(make-sandbox)")
  for _, form := range []string{
    `(funcall 'system "ls")`,
    `(apply 'system '("ls"))`,
    `(funcall funcall 'system "ls")`,
    `(apply 'funcall 'system '("ls"))`,
    `(progn (defun f () (funcall 'system "ls")) (f))`,
  } {
    sbWantErr(t, env, "(sandbox-eval sb '"+form+")", sbGesperrt("system"))
  }
}

// TestFuncallApplyFehlerort: die funcall-Form steht seit 0.49.2 in der
// Aufrufkette, wie ein direkter Tail-Aufruf.
func TestFuncallApplyFehlerort(t *testing.T) {
  for src, want := range map[string]string{
    "(defun zz-a (x) (car x))\n(defun zz-h ()\n  (funcall 'zz-a 5))\n(zz-h)": "  in Zeile 1: (car x)\n  aufgerufen von Zeile 3: (funcall 'zz-a 5)\n  aufgerufen von Zeile 4: (zz-h)\n",
    "(defun zz-a (x) (car x))\n(defun zz-h ()\n  (apply zz-a '(5)))\n(zz-h)":  "  in Zeile 1: (car x)\n  aufgerufen von Zeile 3: (apply zz-a '(5))\n  aufgerufen von Zeile 4: (zz-h)\n",
    // als Argument: eigener Frame, darin ist funcall Tail — vor 0.49.2
    // fehlte die Zeile 3
    "(defun zz-a (x) (car x))\n(defun zz-h ()\n  (list (funcall 'zz-a 5)))\n(zz-h)": "  in Zeile 1: (car x)\n  aufgerufen von Zeile 3: (funcall 'zz-a 5)\n  aufgerufen von Zeile 4: (zz-h)\n",
  } {
    if _, err := evalStdlib(t, src); err == nil || ErrorTrace(err) != want {
      t.Errorf("%q: Ort %q, want %q", src, ErrorTrace(err), want)
    }
  }
}

// TestFuncallApplyEndlosAbbrechbar: endlose Tail-Rekursion über
// funcall/apply verbraucht keine Tiefe, das Zeitlimit beendet sie.
func TestFuncallApplyEndlosAbbrechbar(t *testing.T) {
  for _, rumpf := range []string{
    "(funcall f)",
    "(apply f '())",
    "(funcall 'funcall 'f)",
    "(apply 'apply f '(()))",
  } {
    sbFrist(t, sbEnv(t, "(make-sandbox :zeitlimit 0.2)"),
      "(sandbox-eval sb '(progn (defun f () "+rumpf+") (f)))",
      "sandbox: Zeitlimit 0.2 s überschritten")
  }
}
