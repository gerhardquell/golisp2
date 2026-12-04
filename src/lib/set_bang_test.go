//**********************************************************************
//  lib/set_bang_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5-5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261204
//**********************************************************************

package lib

import "testing"

// set! verhält sich wie setq (paarweise, letzter Wert), bleibt aber
// strikt: ungebundene Symbole sind ein Fehler.
func TestSetBangPaare(t *testing.T) {
  evalStdlibEq(t, `(begin (define sb-x 0) (define sb-y 0) (set! sb-x 1 sb-y 2))`, "2")
  evalStdlibEq(t, `(begin (define sb-x 0) (define sb-y 0) (set! sb-x 1 sb-y 2) (list sb-x sb-y))`, "(1 2)")
  evalStdlibEq(t, `(begin (define sb-x 0) (set! sb-x 5))`, "5")
  // sequentiell wie setq: das zweite Paar sieht den ersten Wert
  evalStdlibEq(t, `(begin (define sb-x 0) (define sb-y 0) (set! sb-x 3 sb-y (+ sb-x 1)) sb-y)`, "4")
}

func TestSetBangUngeradeAnzahl(t *testing.T) {
  evalStdlibErr(t, `(begin (define sb-u 0) (set! sb-u))`)
  evalStdlibErr(t, `(begin (define sb-u 0) (define sb-v 0) (set! sb-u 1 sb-v))`)
}

func TestSetBangUngebundenBleibtFehler(t *testing.T) {
  evalStdlibErr(t, `(set! sb-gibt-es-nicht 1)`)
}

func TestSetBangLexikalischUndDynamisch(t *testing.T) {
  evalStdlibEq(t, `(let ((a 1)) (set! a 2) a)`, "2")
  evalStdlibEq(t, `(begin (define sb-g 1) (let ((sb-g 5)) (set! sb-g 6)) sb-g)`, "1")
  v := `(defvar *sb-dyn* 1) (defun sb-lies () *sb-dyn*) `
  evalStdlibEq(t, v+`(let ((*sb-dyn* 2)) (set! *sb-dyn* 7) (sb-lies))`, "7")
  evalStdlibEq(t, v+`(let ((*sb-dyn* 2)) (set! *sb-dyn* 7)) *sb-dyn*`, "1")
}
