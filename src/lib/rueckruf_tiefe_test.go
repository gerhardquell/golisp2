//**********************************************************************
//  lib/rueckruf_tiefe_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5-6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261224
//**********************************************************************
// Endlosrekursion muss auf jedem Weg an maxEvalDepth enden, nie am
// Go-Stack: dessen Überlauf fängt kein recover. Darum läuft jeder Weg im
// Unterprozess (volle Grenze), und eine zweite Messung prüft den Stack je
// Tiefeneinheit im selben Prozess, ohne ihn auszureizen.
//**********************************************************************

package lib

import (
  "context"
  "os"
  "os/exec"
  "runtime/debug"
  "strings"
  "testing"
  "time"
  "unsafe"
)

const tiefenText = "eval: maximum recursion depth exceeded"

// tiefenWege: jeder Rumpf ruft (f x) auf einem anderen Weg erneut auf.
// vorher: Hilfsdefinitionen. Der Rumpf läuft hinter (messpunkt).
var tiefenWege = []struct{ name, vorher, rumpf string }{
  {"aufruf", "", "(+ 1 (f x))"},
  {"mapcar", "", "(mapcar f (list x))"},
  {"mapcar_symbol", "", "(mapcar 'f (list x))"},
  {"funcall", "", "(list (funcall f x))"},
  {"funcall_direkt", "", "(funcall mapcar f (list x))"}, // Tail mit FUNC-Ziel; seit 0.49.2 Lambda-Ziel in Tail = TCO
  {"funcall_kette", "", "(list (funcall funcall funcall funcall f x))"},
  {"apply", "", "(list (apply f (list x)))"},
  {"apply_kette", "", "(list (apply apply apply (list f (list (list x)))))"},
  {"sort", "", "(sort (list 2 1) (lambda (a b) (f x)))"},
  {"sort_lang", "(define lang (iota 300))", "(sort lang (lambda (a b) (f x)))"},
  {"sort_key", "", "(sort (list 2 1) < :key f)"},
  {"map", "", "(map 'list f (list x))"},
  {"some", "", "(some f (list x))"},
  {"every", "", "(every f (list x))"},
  {"find-if", "", "(find-if f (list x))"},
  {"find_test", "", "(find 1 (list x) :test (lambda (a b) (f b)))"},
  {"find_key", "", "(find 1 (list x) :key f)"},
  {"position-if", "", "(position-if f (list x))"},
  {"count-if", "", "(count-if f (list x))"},
  {"member_test", "", "(member 1 (list x) :test (lambda (a b) (f b)))"},
  {"remove_key", "", "(remove 1 (list x) :key f)"},
  {"remove-if", "", "(remove-if f (list x))"},
  {"reduce", "", "(reduce (lambda (a b) (f x)) (list 1 2))"},
  {"filter", "", "(filter f (list x))"},
  {"maphash", "(define h (make-hash-table)) (setf (gethash 1 h) 2)", "(maphash (lambda (k v) (f x)) h)"},
  {"mv-call", "", "(multiple-value-call f (values x))"},
  {"mv-bind", "", "(multiple-value-bind (a) (f x) a)"},
  {"eval", "", "(eval '(f 1))"},
  {"optional", "(defun g (&optional (y (f 1))) y)", "(g)"},
  {"key", "(defun g (&key (y (f 1))) y)", "(g)"},
  {"makro", "(defmacro m () (f 1))", "(m)"},
  {"makro_muster", "(defmacro m ((((((((a &optional (b (f 1)))))))))) b)", "(m (((((((1))))))))"},
  {"destructuring", "", "(destructuring-bind (a &optional (b (f x))) (list 1) b)"},
  {"macroexpand", "(defmacro m () (f 1))", "(macroexpand '(m))"},
  {"macroexpand_kopf", "", "(macroexpand '((f 1)))"},
  {"macroexpand-all", "(defmacro m () (f 1))", "(macroexpand-all '(1 (2 (3 (m)))))"},
  {"symbol-macrolet", "", "(symbol-macrolet ((s (f x))) s)"},
  {"quasiquote", "", "`(1 (2 (3 (4 (5 (6 (7 (8 ,(f x)))))))))"},
  {"quasiquote_lang", "", "`(1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 ,(f x))"},
  {"quasiquote_splice", "", "`(1 ,@(f x))"},
  {"format_fun", "", `(format nil "~/f/" x)`},
  {"format_bloecke", "", `(format nil "~{~(~@[~?~]~)~}" (list "~/f/" (list x)))`},
  {"format_bedingung", "", `(format nil "~[~/f/~]" 0 x)`},
  {"error_format", "", `(error "a ~/f/" x)`},
  {"catch", "", "(catch 'k (f x))"},
  {"block", "", "(block b (f x))"},
  {"unwind-protect", "", "(unwind-protect (f x) 1)"},
  {"unwind_aufraeumen", "", "(unwind-protect 1 (f x))"},
  {"trap_handler", "", `(trap (error "e") (lambda (e) (f x)))`},
  {"progv", "", "(progv '(*pv*) '(1) (f x))"},
  {"flet", "", "(flet ((g () (f x))) (list (g)))"}, // Rumpf ist seit 0.49.1 Tail
  {"labels", "", "(labels ((g () (f x))) (list (g)))"},
  {"let", "", "(let ((a (f x))) a)"},
  {"let_stern", "", "(let* ((a (f x))) a)"},
  {"cond_test", "", "(cond ((f x) 1))"},
  {"case_key", "", "(case (f x) (1 2))"},
  {"and_test", "", "(and (f x) 1)"},
  {"or_test", "", "(or (f x) 1)"},
  {"do", "", "(do ((i 0 (+ i 1))) ((> i 0) 1) (f x))"},
  {"do_stern", "", "(do* ((i (f x) (+ i 1))) ((> i 0) 1))"},
  {"dolist", "", "(dolist (i (list 1)) (f x))"},
  {"while", "", "(while t (f x))"},
  {"tagbody", "", "(tagbody (f x))"},
  {"prog2", "", "(prog2 1 (f x))"},
  {"lock", "", "(lock (lock-make) (f x))"},
  {"exec", "", "(exec (f x))"},
  {"setq", "", "(setq v (f x))"},
  {"handler-case", "", "(handler-case (throw 'nix (f x)) (warning (c) 1))"},
  {"load", "", `(load "testdata/rekursiv.lisp")`},
  // ohne (messpunkt) je Ebene: nur der Lauf im Unterprozess sagt etwas aus
  {"apply_ring", "(define r (list apply 0)) (rplaca (cdr r) r)", "(apply apply r)"},
  {"format_ring", `(define r (list "~?" 0)) (rplaca (cdr r) r)`, `(format nil "~?" "~?" r)`},
  {"qq_ring", "(define r (list 1 2)) (rplaca r r)", "(eval (list 'quasiquote r))"},
  {"macroexpand-all_ring", "(defmacro m (y) `(m ,(+ y 1)))", "(macroexpand-all '(m 1))"},
  {"gemischt", "", `(format nil "~{~/fmt-sort/~}" (list x))`},
}

// vorspann: gemeinsame Definitionen aller Wege.
const vorspann = `
(defvar *pv* 0) (define v 0)
(defun fmt-sort (x) (mapcar (lambda (y) (sort (list 2 1) (lambda (a b) (f x)))) (list x)))
`

// tiefenEnv: frisches Env mit f auf dem gegebenen Weg; stand bekommt an
// jedem (messpunkt) die ungefähre Stack-Adresse.
func tiefenEnv(t *testing.T, vorher, rumpf string, stand func(uintptr)) *Env {
  t.Helper()
  env := BaseEnv()
  if err := LoadStdlib(env); err != nil {
    t.Fatal(err)
  }
  defPrim(env, "messpunkt", 0, 0, func([]*Cell) (*Cell, error) {
    var lokal byte
    stand(uintptr(unsafe.Pointer(&lokal)))
    return MakeNil(), nil
  })
  if _, err := LoadString(vorspann+vorher+"(defun f (x) (messpunkt) "+rumpf+")", env); err != nil {
    t.Fatal(err)
  }
  return env
}

const tiefenKindVar = "GOLISP2_TIEFE_WEG"

// TestTiefenKind: nur im Unterprozess von TestEndlosrekursionFangbar.
func TestTiefenKind(t *testing.T) {
  name := os.Getenv(tiefenKindVar)
  if name == "" {
    t.Skip("nur als Unterprozess")
  }
  quelle := map[string]string{
    "trap":    "(trap (f 1) (lambda (e) e))",
    "parfunc": "(parfunc zweige (f 1))",
    "spawn":   "(list (chan-recv (spawn (lambda () (f 1)))))",
  }
  for _, w := range tiefenWege {
    if w.name != name {
      continue
    }
    env := tiefenEnv(t, w.vorher, w.rumpf, func(uintptr) {})
    for wo, q := range quelle {
      got, err := LoadString(q, env)
      if err != nil {
        t.Fatalf("%s: %v", wo, err)
      }
      if !strings.Contains(got.String(), tiefenText) {
        t.Fatalf("%s: got %.200s", wo, got)
      }
    }
  }
}

// TestEndlosrekursionFangbar: jeder Weg bis zur vollen Grenze, je unter
// trap, in parfunc und in spawn. Unterprozess, weil ein Go-Stacküberlauf
// sonst die ganze Suite mitrisse.
func TestEndlosrekursionFangbar(t *testing.T) {
  if testing.Short() {
    t.Skip("Unterprozesse mit bis zu 512 MB Stack")
  }
  for _, w := range tiefenWege {
    t.Run(w.name, func(t *testing.T) {
      ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
      defer cancel()
      cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestTiefenKind$")
      cmd.Env = append(os.Environ(), tiefenKindVar+"="+w.name)
      out, err := cmd.CombinedOutput()
      if err != nil {
        t.Fatalf("%v\n%.600s", err, out)
      }
    })
  }
}

// maxStackJeTiefe: Go verdoppelt den Stack und bricht über 1 GB ab — nutzbar
// sind 512 MiB, geteilt durch maxEvalDepth.
const maxStackJeTiefe = (512 << 20) / 100000

// TestStackJeTiefe: auf jedem Weg müssen maxEvalDepth Tiefeneinheiten in den
// Go-Stack passen. Gemessen als Differenz zweier Grenzen; der Stack ist
// vorgedehnt und die GC aus, sonst verschöbe Go ihn zwischen den Messungen.
func TestStackJeTiefe(t *testing.T) {
  defer debug.SetGCPercent(debug.SetGCPercent(-1))
  for _, w := range tiefenWege {
    var unten uintptr
    env := tiefenEnv(t, w.vorher, w.rumpf, func(p uintptr) { unten = min(unten, p) })
    form, err := Read("(f 1)")
    if err != nil {
      t.Fatal(err)
    }
    messe := func(grenze int) uintptr {
      unten = ^uintptr(0)
      withDepth(t, grenze, func() {
        if _, err := Eval(form, env); err == nil || !strings.Contains(err.Error(), tiefenText) {
          t.Errorf("%s: got %.200v", w.name, err)
        }
      })
      return unten
    }
    fertig := make(chan float64)
    go func() {
      dehneStack(100000)
      fertig <- float64(messe(2000)-messe(6000)) / 4000
    }()
    je := <-fertig
    t.Logf("%-20s %6.0f Byte je Tiefe", w.name, je)
    if je > maxStackJeTiefe {
      t.Errorf("%s: %.0f Byte je Tiefe, erlaubt %d", w.name, je, maxStackJeTiefe)
    }
  }
}

//go:noinline
func dehneStack(n int) byte {
  var puffer [512]byte
  if n == 0 {
    return puffer[0]
  }
  puffer[n%512] = 1
  return dehneStack(n-1) + puffer[(n+1)%512]
}
