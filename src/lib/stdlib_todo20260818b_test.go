//**********************************************************************
//  lib/stdlib_todo20260818b_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-sonnet-5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260818
//**********************************************************************
// Tests zu TODO 20260818 Gruppe A (Lispbuch-Lückenanalyse, /u/golisp2-
// projekte/lispbuch): CL-Kompat-Ergänzungen in embed/stdlib.lisp.
package lib

import (
  "strings"
  "testing"
)

func TestBuchluecken20260818Sequenzen(t *testing.T) {
  evalStdlibEq(t, `(remove-if-not (lambda (x) (> x 2)) '(1 2 3 4))`, "(3 4)")
  evalStdlibEq(t, `(remove-if (lambda (x) (> x 2)) '(1 2 3 4))`, "(1 2)")
  evalStdlibEq(t, `(remove 2 '(1 2 3 2 4))`, "(1 3 4)")
  evalStdlibEq(t, `(remove-duplicates '(1 2 1 3 2 4))`, "(1 2 3 4)")
  evalStdlibEq(t, `(butlast '(1 2 3 4))`, "(1 2 3)")
  evalStdlibEq(t, `(butlast '(1))`, "()")
  evalStdlibEq(t, `(copy-list '(1 2 3))`, "(1 2 3)")
  evalStdlibEq(t, `(equal? (copy-list '(1 2 3)) '(1 2 3))`, "t")
  evalStdlibEq(t, `(copy-tree '(1 (2 3) (4 (5 6))))`, "(1 (2 3) (4 (5 6)))")
  evalStdlibEq(t, `(make-list 3 :initial-element 'x)`, "(x x x)")
  evalStdlibEq(t, `(make-list 0)`, "()")
}

// flatten: () trägt nichts bei (wie alexandria:flatten), 0.36.2
func TestFlattenLeereTeillisten(t *testing.T) {
  evalStdlibEq(t, `(flatten '((1 2) () (3 (4 5))))`, "(1 2 3 4 5)")
  evalStdlibEq(t, `(flatten '(1 (2 (3 4)) 5))`, "(1 2 3 4 5)")
  evalStdlibEq(t, `(flatten '(() (())))`, "()")
  evalStdlibEq(t, `(flatten '())`, "()")
}

func TestBuchluecken20260818Plist(t *testing.T) {
  evalStdlibEq(t, `(getf '(a 1 b 2) 'b)`, "2")
  evalStdlibEq(t, `(getf '(a 1 b 2) 'c)`, "()")
  evalStdlibEq(t, `(getf '(a 1 b 2) 'c 'default)`, "default")
}

func TestBuchluecken20260818Zahlen(t *testing.T) {
  evalStdlibEq(t, `(zerop 0)`, "t")
  evalStdlibEq(t, `(zerop 1)`, "()")
  evalStdlibEq(t, `(begin (define zz-n 5) (incf zz-n) zz-n)`, "6")
  evalStdlibEq(t, `(begin (define zz-n 5) (incf zz-n 3) zz-n)`, "8")
  evalStdlibEq(t, `(begin (define zz-n 5) (decf zz-n) zz-n)`, "4")
  evalStdlibEq(t, `(begin (define zz-n 5) (decf zz-n 2) zz-n)`, "3")
}

func TestBuchluecken20260818Eql(t *testing.T) {
  evalStdlibEq(t, `(eql 5 5)`, "t")
  evalStdlibEq(t, `(eql 5 5.0)`, "()")
  evalStdlibEq(t, `(eql 'a 'a)`, "t")
  // eql ist bei Conses Pointer-Identität (wie eq), nicht strukturell —
  // zwei gleich aussehende, aber verschiedene Listen sind NICHT eql.
  evalStdlibEq(t, `(eql '(1 2) (list 1 2))`, "()")
  evalStdlibEq(t, `(begin (define zz-l '(1 2)) (eql zz-l zz-l))`, "t")
}

func TestBuchluecken20260818Makros(t *testing.T) {
  evalStdlibEq(t, `(assert (= 1 1))`, "()") // CL: assert liefert nil (0.38.0)
  evalStdlibErr(t, `(assert (= 1 2))`)
  evalStdlibEq(t, `(macroexpand-1 '(when t 1))`, "(if t (begin 1) ())")
}

func TestBuchluecken20260818Strings(t *testing.T) {
  evalStdlibEq(t, `(coerce "abc" 'list)`, `(#\a #\b #\c)`) // Zeichen seit 0.43.0
  evalStdlibEq(t, `(coerce (list #\a #\b #\c) 'string)`, `"abc"`)
  evalStdlibEq(t, `(string-find "cd" "abcdef")`, "2")
  evalStdlibEq(t, `(string-find "xy" "abcdef")`, "()")
}

// coerce nach CL: Zieltyp schon erfüllt → Identität; Nicht-Sequenz → Fehler.
func TestCoerceCL(t *testing.T) {
  evalStdlibEq(t, `(coerce "ab" 'string)`, `"ab"`)
  evalStdlibEq(t, `(coerce '(1 2) 'list)`, "(1 2)")
  evalStdlibEq(t, `(coerce () 'string)`, `""`)
  evalStdlibErr(t, `(coerce 1 'string)`)
  evalStdlibErr(t, `(coerce 1 'list)`)
  for _, src := range []string{`(coerce 1 'string)`, `(coerce 1 'list)`} {
    if _, err := evalStdlib(t, src); err == nil || !strings.Contains(err.Error(), "coerce:") {
      t.Errorf("%s: Fehler soll coerce nennen, got %v", src, err)
    }
  }
}

func TestBuchluecken20260818DestructuringBind(t *testing.T) {
  evalStdlibEq(t, `(destructuring-bind (a b c) '(1 2 3) (list c b a))`, "(3 2 1)")
  // expr wird genau einmal ausgewertet
  evalStdlibEq(t, `(begin
                     (define zz-calls 0)
                     (defun zz-src () (begin (setf zz-calls (+ zz-calls 1)) '(1 2)))
                     (destructuring-bind (a b) (zz-src) (list a b zz-calls)))`, "(1 2 1)")
  // Seit 0.36 Spezialform (Spec 2026-11-18): früher abgelehnte Muster
  // binden jetzt wie in CL. &rest war vor 0.24 still falsch (c = 4).
  evalStdlibEq(t, `(destructuring-bind (a b &rest c) '(1 2 3 4) c)`, "(3 4)")
  evalStdlibEq(t, `(destructuring-bind (a &key k) '(1 :k 2) k)`, "2")
  evalStdlibEq(t, `(destructuring-bind (a &optional b) '(1) b)`, "()")
  evalStdlibEq(t, `(destructuring-bind (a (b c)) '(1 (2 3)) b)`, "2")
  evalStdlibEq(t, `(destructuring-bind (a . b) '(1 2) b)`, "(2)")
}

// push/pop über setf: push liefert die neue Liste (CL), beide auf Places, 0.36.3
func TestPushPopRueckgabeUndPlaces(t *testing.T) {
  evalStdlibEq(t, `(let ((xs '(2 3))) (push 1 xs))`, "(1 2 3)")
  evalStdlibEq(t, `(let ((xs '(2 3))) (push 1 xs) xs)`, "(1 2 3)")
  evalStdlibEq(t, `(let ((xs '(2 3))) (pop xs))`, "2")
  evalStdlibEq(t, `(let ((l (list (list 2) 9))) (push 1 (car l)))`, "(1 2)")
  evalStdlibEq(t, `(let ((l (list (list 2) 9))) (push 1 (car l)) l)`, "((1 2) 9)")
  evalStdlibEq(t, `(let ((l (list (list 1 2) 9))) (list (pop (car l)) l))`, "(1 ((2) 9))")
  evalStdlibEq(t, `(let ((h (make-hash-table))) (push 1 (gethash 'k h)) (push 2 (gethash 'k h)))`, "(2 1)")
  evalStdlibEq(t, `(defstruct pushpt xs) (let ((p (make-pushpt :xs '(2)))) (list (push 1 (pushpt-xs p)) (pushpt-xs p)))`, "((1 2) (1 2))")
}
