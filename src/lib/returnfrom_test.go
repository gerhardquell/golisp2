//**********************************************************************
//  lib/returnfrom_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5-6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261224
//**********************************************************************
// return-from: Sprung zum dynamisch aktiven block (Charakterisierung) und
// fangbarer Fehler, wenn keiner erreichbar ist.
//**********************************************************************

package lib

import (
  "fmt"
  "os"
  "path/filepath"
  "strings"
  "testing"
)

// TestReturnFromTrifftBlock hält fest, was schon vor 0.44.2 funktionierte.
func TestReturnFromTrifftBlock(t *testing.T) {
  const raus = `(defun raus (x) (return-from b x)) `
  faelle := []struct{ src, want string }{
    {raus + `(block b (raus 1) 2)`, "1"},
    {raus + `(block b (raus (values 1 2)) 3)`, "1"},
    // Rückrufe aus Primitiven und Stdlib
    {`(block b (mapcar (lambda (x) (if (= x 2) (return-from b x) x)) '(1 2 3)))`, "2"},
    {`(block b (sort '(3 1 2) (lambda (x y) (return-from b 'raus))))`, "raus"},
    {`(block b (reduce (lambda (x y) (return-from b 'raus)) '(1 2 3)))`, "raus"},
    {`(block b (some (lambda (x) (return-from b 'raus)) '(1 2)))`, "raus"},
    {`(block b (map 'list (lambda (x) (return-from b 'raus)) '(1 2)))`, "raus"},
    {`(block b (find-if (lambda (x) (return-from b 'raus)) '(1 2)))`, "raus"},
    {`(block b (member 1 '(1 2) :test (lambda (x y) (return-from b 'raus))))`, "raus"},
    {`(let ((h (make-hash-table))) (setf (gethash 1 h) 2)
        (block b (maphash (lambda (k v) (return-from b v)) h)))`, "2"},
    {raus + `(block b (funcall 'raus 1) 2)`, "1"},
    {raus + `(block b (apply #'raus '(1)) 2)`, "1"},
    {raus + `(block b (mapcar 'raus '(1 2)))`, "1"},
    // eval, Makro-Expander, Argumentstelle, Default-Parameter
    {`(block b (eval '(return-from b 1)) 2)`, "1"},
    {`(block b (eval (read "(return-from b 1)")) 2)`, "1"},
    {`(defmacro m () (return-from b 1)) (block b (m) 2)`, "1"},
    {`(defmacro m (x) (list 'return-from 'b x)) (block b (m 1) 2)`, "1"},
    {`(block b (+ 1 (return-from b 99)) 0)`, "99"},
    {`(block b ((lambda (&optional (x (return-from b 1))) x)) 2)`, "1"},
    {`(block b (return-from b (return-from b 1)) 2)`, "1"},
    // Schleifen
    {`(dolist (x '(1 2 3)) (when (= x 2) (return x)))`, "2"},
    {`(dotimes (i 5) (when (= i 3) (return i)))`, "3"},
    {`(let ((i 0)) (loop (setq i (+ i 1)) (when (= i 4) (return i))))`, "4"},
    {`(loop for x in '(1 2 3) do (when (= x 2) (return x)))`, "2"},
    {`(block nil (do ((i 0 (+ i 1))) (()) (when (= i 3) (return i))))`, "3"},
    {`(dolist (x '(1 2)) (mapcar (lambda (y) (return y)) '(7 8)))`, "7"},
    // Verschachtelung: der innerste gleichnamige gewinnt, danach der äußere
    {`(block b (list (block b (return-from b 1)) 2))`, "(1 2)"},
    {`(block b (block b (return-from b 1)) (return-from b 2) 3)`, "2"},
    {`(block a (block b (return-from a 1)) 2)`, "1"},
    {`(block a (block b (block a (return-from b 1)) 2) 3)`, "3"},
    {`(block nil (block b (return 1) 2) 3)`, "1"},
    // durch Fehler- und Aufräumformen
    {`(let ((x 0)) (list (block b (unwind-protect (return-from b 1) (setq x 3))) x))`, "(1 3)"},
    {`(block b (unwind-protect 1 (return-from b 2)) 3)`, "2"},
    {`(block b (trap (return-from b 1) (lambda (e) 'gefangen)) 2)`, "1"},
    {`(block b (trap (car 5) (lambda (e) (return-from b 'handler))) 2)`, "handler"},
    {`(block b (ignore-errors (return-from b 1)) 2)`, "1"},
    {`(block b (handler-case (return-from b 1) (error (e) 'gefangen)) 2)`, "1"},
    {`(block b (catch 'x (return-from b 1)) 2)`, "1"},
    {`(block b (tagbody (return-from b 1)) 2)`, "1"},
    {`(block b (lock (lock-make) (return-from b 1)) 2)`, "1"},
    // neben dynamischen Bindungen
    {`(defvar *rf-a* 1) (block b (let ((*rf-a* 2)) (block c (let ((*rf-a* 3)) (return-from b *rf-a*)))) 0)`, "3"},
    {`(defvar *rf-a* 1) (let ((*rf-a* 2)) (block b (setq *rf-a* 5) (return-from b 0)) *rf-a*)`, "5"},
    {`(block b (progv '(b) '(1) (return-from b 7)) 0)`, "7"},
    // innerhalb der Sandbox
    {`(sandbox-eval (make-sandbox) '(block b (return-from b 1) 2))`, "1"},
    {`(sandbox-eval (make-sandbox) "(dolist (x '(1 2 3)) (when (= x 2) (return x)))")`, "2"},
    {`(block b (sandbox-eval (make-sandbox) '(block b (return-from b 1))) 2)`, "2"},
    // im Worker selbst angelegter Block
    {`(parfunc r (block b (return-from b 1)))`, "(1)"},
    {`(block b (parfunc r (block b (return-from b 1))))`, "(1)"},
    {`(chan-recv (spawn (lambda () (block b (return-from b 1)))))`, "(:ok 1)"},
  }
  for _, f := range faelle {
    evalStdlibEq(t, f.src, f.want)
  }
}

// TestReturnFromOhneBlock: kein erreichbarer block → normaler Fehler.
func TestReturnFromOhneBlock(t *testing.T) {
  const ohneB = "return-from: kein umgebender block b – defun legt keinen an"
  evalErrText(t, `(defun b () (return-from b 1)) (b)`, ohneB)
  evalErrText(t, `(return)`, "return: kein umgebender block nil")
  evalErrText(t, `(return-from nil 1)`, "return-from: kein umgebender block nil")
  if _, err := evalStdlib(t, `(return)`); strings.Contains(err.Error(), "defun") {
    t.Errorf("(return) nennt defun: %v", err)
  }

  faelle := []string{
    `(return-from b 1)`,
    `(block a (return-from b 1))`,
    `(dolist (x '(1)) (return-from b 1))`,
    `(mapcar (lambda (x) (return-from b x)) '(1))`,
    // Block schon verlassen
    `(begin (block b 1) (return-from b 2))`,
    `(funcall (block b (lambda () (return-from b 1))))`,
    `(funcall (block b (return-from b (lambda () (return-from b 1)))))`,
    // ein Block draußen zählt in der Sandbox nicht
    `(sandbox-eval (make-sandbox) '(return-from b 1))`,
    `(block b (sandbox-eval (make-sandbox) "(return-from b (list 1 2))"))`,
  }
  for _, f := range faelle {
    evalErrText(t, f, ohneB)
    evalStdlibEq(t, `(trap `+f+` (lambda (e) e))`, `"`+ohneB+`"`)
    evalStdlibEq(t, `(ignore-errors `+f+`)`, "()")
    evalStdlibEq(t, `(handler-case `+f+` (error (e) 'gefangen))`, "gefangen")
  }

  // Goroutinen erreichen den Block ihres Starters nicht
  worker := `(trap (return-from b 1) (lambda (e) e))`
  evalStdlibEq(t, `(block b (parfunc r `+worker+`))`, `("`+ohneB+`")`)
  evalStdlibEq(t, `(block b (chan-recv (spawn (lambda () `+worker+`))))`, `(:ok "`+ohneB+`")`)
  evalStdlibEq(t, `(block b (pool-map 1 (lambda (x) (return-from b x)) '(1)))`, `((:error "`+ohneB+`"))`)
}

// TestReturnFromFehlerort: Ort und Aufrufkette wie bei anderen Fehlern.
func TestReturnFromFehlerort(t *testing.T) {
  _, err := evalStdlib(t, "(defun g () (list (return-from g 1)))\n(list (g))")
  if err == nil { t.Fatal("Fehler erwartet") }
  spur := ErrorTrace(err)
  for _, teil := range []string{"in Zeile 1: (return-from g 1)", "aufgerufen von Zeile 2: (g)"} {
    if !strings.Contains(spur, teil) { t.Errorf("Spur %q enthält nicht %q", spur, teil) }
  }
}

// TestReturnFromDurchLoad: load umhüllt den Fehler, ein block um load wird
// darum nicht erreicht — das war so und ist jetzt ein normaler Fehler.
func TestReturnFromDurchLoad(t *testing.T) {
  datei := filepath.Join(t.TempDir(), "sprung.lisp")
  if err := os.WriteFile(datei, []byte("(return-from b 1)\n"), 0o600); err != nil { t.Fatal(err) }
  evalErrText(t, fmt.Sprintf(`(block b (load %q) 2)`, datei), "return-from: ")
  evalStdlibEq(t, fmt.Sprintf(`(block b (trap (load %q) (lambda (e) 'gefangen)))`, datei), "gefangen")
}

// TestReturnFromKetteWaechstNicht: gleichnamige Blöcke teilen die Marke, Worker
// erben keine — sonst wüchse die Kette mit der Rekursion.
func TestReturnFromKetteWaechstNicht(t *testing.T) {
  sym, box := MakeAtom("*rf-k*"), MakeAtom("w")
  var d *dynBinding
  d = d.mitBlock(MakeAtom("a")).mitBlock(MakeAtom("b"))
  if d.mitBlock(MakeAtom("a")) != d { t.Error("schon aktiver Name hängt eine zweite Marke an") }
  d = bindDyn(d, sym, box).mitBlock(MakeAtom("c"))
  if o := d.ohneBlocks(); o.hatBlock("a") || o.hatBlock("c") || o.find(sym) == nil {
    t.Error("ohneBlocks: Marken müssen weg, Bindung bleiben")
  }
  if e := bindDyn(d, sym, box); !e.hatBlock("c") || !e.hatBlock("a") {
    t.Error("bindDyn verliert Marken beim Ersetzen einer älteren Bindung")
  }
}
