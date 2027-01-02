//**********************************************************************
//  lib/function_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : Claude Opus 5.6
//  Copyright: 2027 Gerhard Quell - SKEQuell
//  Erstellt : 20270102
//**********************************************************************
// function / #': nur Name oder (lambda …), alles andere ist ein Fehler.
//**********************************************************************

package lib

import "testing"

func TestFunctionErlaubteFormen(t *testing.T) {
  for src, want := range map[string]string{
    `(funcall #'car '(1 2))`:                                      "1",
    `(funcall (function (lambda (x) (* x x))) 5)`:                 "25",
    `(let ((n 10)) (funcall #'(lambda (x) (+ x n)) 1))`:           "11",
    `(flet ((f (x) (* 2 x))) (mapcar #'f '(1 2)))`:                "(2 4)",
    `(labels ((f (n) (if (= n 0) 0 (f (- n 1))))) (funcall #'f 3))`: "0",
    `(let ((x 5)) (function x))`:                                  "5",
    `(defmacro ruf (f x) (list 'funcall (list 'function f) x)) (ruf car '(1 2))`: "1",
  } {
    evalStdlibEq(t, src, want)
  }
  fehlerEnthaelt(t, `#'gibtsnicht`, "unbekanntes Symbol 'gibtsnicht'")
}

func TestFunctionAbgelehnteFormen(t *testing.T) {
  for src, got := range map[string]string{
    `(function (+ 1 2))`:       "(+ 1 2)",
    `(function 5)`:             "5",
    `(function "car")`:         `"car"`,
    `(function #\a)`:           `#\a`,
    `(function :car)`:          ":car",
    `(function ())`:            "()",
    `(function 'car)`:          "'car",
    `#'((lambda (x) x) 1)`:     "((lambda (x) x) 1)",
    `#'#(1 2)`:                 "#(1 2)",
  } {
    fehlerEnthaelt(t, src, "function: Name oder (lambda …) erwartet, got "+got)
  }
  for _, src := range []string{`(function)`, `(function car cdr)`, `(function car . cdr)`} {
    fehlerEnthaelt(t, src, "function: Syntax:")
  }
}

func TestFunctionFehlerFangbar(t *testing.T) {
  evalStdlibEq(t, `(trap (function 5) (lambda (e) 'gefangen))`, "gefangen")
  evalStdlibEq(t, `(handler-case (function car cdr) (error (e) 'gefangen))`, "gefangen")
}
