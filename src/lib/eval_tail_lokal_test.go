//**********************************************************************
//  lib/eval_tail_lokal_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5-5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261229
//**********************************************************************
// Rumpf von flet, labels, macrolet, symbol-macrolet und
// multiple-value-bind ist Tail-Position (0.49.1).
//**********************************************************************

package lib

import (
  "testing"
)

// TestLokaleFormenTail: 300000 Ebenen bei Tiefengrenze 50.
func TestLokaleFormenTail(t *testing.T) {
  withDepth(t, 50, func() {
    for src, want := range map[string]string{
      "(defun f (n) (if (= n 0) 'ok (flet ((g (x) (- x 1))) (f (g n))))) (f 300000)":   "ok",
      "(defun f (n) (if (= n 0) 'ok (flet ((g (x) (f (- x 1)))) (g n)))) (f 300000)":   "ok",
      "(defun f (n) (if (= n 0) 'ok (labels ((g (x) (- x 1))) (f (g n))))) (f 300000)": "ok",
      "(defun f (n) (if (= n 0) 'ok (labels ((g (x) (f (- x 1)))) (g n)))) (f 300000)": "ok",
      "(defun f (n) (if (= n 0) 'ok (macrolet ((m (x) `(- ,x 1))) (f (m n))))) (f 300000)": "ok",
      "(defun f (n) (if (= n 0) 'ok (symbol-macrolet ((s (- n 1))) (f s)))) (f 300000)": "ok",
      "(defun f (n) (if (= n 0) 'ok (multiple-value-bind (a b) (values n 1) (f (- a b))))) (f 300000)": "ok",
      // gegenseitige Rekursion in labels, mit verschachteltem flet
      "(defun f (n) (labels ((g? (k) (if (= k 0) 't (flet ((d (x) (- x 1))) (u? (d k))))) (u? (k) (if (= k 0) '() (g? (- k 1))))) (g? n))) (list (f 300000) (f 299999))": "(t ())",
      // Rumpf mit mehreren Formen: nur die letzte ist Tail
      "(defvar *zz-tl* 0) (defun f (n) (if (= n 0) *zz-tl* (flet ((g () 1)) (setq *zz-tl* (+ *zz-tl* (g))) (f (- n 1))))) (f 300000)": "300000",
      // leerer Rumpf
      "(list (flet ((g () 1))) (labels ((g () 1))) (macrolet ((m () 1))) (symbol-macrolet ((s 1))) (multiple-value-bind (a) 1))": "(() () () () ())",
      // mehrfache Werte der letzten Form gehen durch
      "(multiple-value-list (flet ((g () 1)) (values (g) 2)))":            "(1 2)",
      "(multiple-value-list (labels ((g () 1)) (g) (values 1 2)))":        "(1 2)",
      "(multiple-value-list (macrolet ((m () '(values 1 2))) (m)))":       "(1 2)",
      "(multiple-value-list (symbol-macrolet ((s 1)) (values s 2)))":      "(1 2)",
      "(multiple-value-list (multiple-value-bind (a b) (values 1 2) (values b a)))": "(2 1)",
      // return-from, throw, go und dynamische Bindungen aus dem Rumpf
      "(block b (flet ((g () (return-from b 7))) (g) 1))":                 "7",
      "(catch 'k (labels ((g () (throw 'k 8))) (g)))":                     "8",
      "(let ((n 0)) (tagbody a (multiple-value-bind (x) (setq n (+ n 1)) (if (< x 3) (go a)))) n)": "3",
      "(defvar *zz-td* 1) (defun zz-tdl () *zz-td*) (let ((*zz-td* 2)) (flet ((g () (zz-tdl))) (g)))": "2",
    } {
      if got, err := evalStdlib(t, src); err != nil || got.String() != want {
        t.Errorf("%s: got %v %v, want %s", src, got, err, want)
      }
    }
  })
}

// TestLokaleFormenFehlerort: Zeile und Aufrufkette wie vor 0.49.1.
func TestLokaleFormenFehlerort(t *testing.T) {
  for src, want := range map[string]string{
    "(flet ((g (x) x))\n  zz-frei)":                          "  in Zeile 1: (flet ((g (x) x)) zz-frei)\n",
    "(labels ((g (x) x))\n  zz-frei)":                        "  in Zeile 1: (labels ((g (x) x)) zz-frei)\n",
    "(macrolet ((m () 1))\n  zz-frei)":                       "  in Zeile 1: (macrolet ((m () 1)) zz-frei)\n",
    "(symbol-macrolet ((s 1))\n  zz-frei)":                   "  in Zeile 1: (symbol-macrolet ((s 1)) zz-frei)\n",
    "(multiple-value-bind (a b) (values 1 2)\n  zz-frei)":    "  in Zeile 1: (multiple-value-bind (a b) (values 1 2) zz-frei)\n",
    "(defun zz-h ()\n (flet ((g () 1))\n  zz-frei))\n(zz-h)":  "  in Zeile 2: (flet ((g () 1)) zz-frei)\n  aufgerufen von Zeile 4: (zz-h)\n",
    "(defun zz-h ()\n (macrolet ((m () 1))\n  zz-frei))\n(zz-h)": "  in Zeile 2: (macrolet ((m () 1)) zz-frei)\n  aufgerufen von Zeile 4: (zz-h)\n",
    "(defun zz-h ()\n (labels ((g () 1))\n  (g)\n  (car 5)))\n(zz-h)": "  in Zeile 4: (car 5)\n  aufgerufen von Zeile 5: (zz-h)\n",
    "(defun zz-h ()\n (multiple-value-bind (a) 1\n  (car a)))\n(zz-h)": "  in Zeile 3: (car a)\n  aufgerufen von Zeile 4: (zz-h)\n",
    "(defun zz-h ()\n (symbol-macrolet ((s (car 5)))\n  s))\n(zz-h)": "  in Zeile 2: (car 5)\n  aufgerufen von Zeile 4: (zz-h)\n",
    "(flet ((g () 1))\n (g)\n zz-frei)":                     "  in Zeile 1: (flet ((g () 1)) (g) zz-frei)\n",
    "(defun zz-h ()\n (labels ((g () 1))\n  (g)\n  zz-frei))\n(zz-h)": "  in Zeile 2: (labels ((g () 1)) (g) zz-frei)\n  aufgerufen von Zeile 5: (zz-h)\n",
    // vor 0.49.1 nur „in (begin zz-frei a)“ ohne Zeile (Zelle von wrapBegin)
    "(multiple-value-bind (a) 1\n zz-frei\n a)":             "  in Zeile 1: (multiple-value-bind (a) 1 zz-frei a)\n",
    // Tail-Aufrufe in Folge: wie bei let/if nur der erste und der letzte
    // des Frames (errloc.go); vor 0.49.1 stand (g) Zeile 4 dazwischen
    "(defun zz-a () (car 5))\n(defun zz-h ()\n (flet ((g () (zz-a)))\n  (g)))\n(zz-h)": "  in Zeile 1: (car 5)\n  aufgerufen von Zeile 3: (zz-a)\n  aufgerufen von Zeile 5: (zz-h)\n",
    "(defun zz-a () (car 5))\n(defun zz-h ()\n (flet ((g () (zz-a)))\n  (list (g))))\n(zz-h)": "  in Zeile 1: (car 5)\n  aufgerufen von Zeile 3: (zz-a)\n  aufgerufen von Zeile 4: (g)\n  aufgerufen von Zeile 5: (zz-h)\n",
  } {
    if _, err := evalStdlib(t, src); err == nil || ErrorTrace(err) != want {
      t.Errorf("%q: Ort %q, want %q", src, ErrorTrace(err), want)
    }
  }
}

// TestLokaleFormenEndlosAbbrechbar: endlose Tail-Rekursion über die fünf
// Formen verbraucht keine Tiefe mehr, das Zeitlimit beendet sie.
func TestLokaleFormenEndlosAbbrechbar(t *testing.T) {
  for _, rumpf := range []string{
    "(flet ((g () (f))) (g))",
    "(labels ((g () (f))) (g))",
    "(macrolet ((m () '(f))) (m))",
    "(symbol-macrolet ((s 1)) (f))",
    "(multiple-value-bind (a) 1 (f))",
  } {
    sbFrist(t, sbEnv(t, "(make-sandbox :zeitlimit 0.2)"),
      "(sandbox-eval sb '(progn (defun f () "+rumpf+") (f)))",
      "sandbox: Zeitlimit 0.2 s überschritten")
  }
}
