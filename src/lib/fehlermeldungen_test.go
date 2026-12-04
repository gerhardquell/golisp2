//**********************************************************************
//  lib/fehlermeldungen_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : Claude Opus 5.5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261204
//**********************************************************************
// let ohne Initialwert, dolist über Nicht-Listen, überzählige ')'.
//**********************************************************************

package lib

import (
  "strings"
  "testing"
)

func fehlerEnthaelt(t *testing.T, src, want string) {
  t.Helper()
  _, err := evalStdlib(t, src)
  if err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "panic") {
    t.Errorf("eval(%q) Fehler = %v, want enthält %q", src, err, want)
  }
}

func TestLetNacktesSymbolBindetNil(t *testing.T) {
  evalStdlibEq(t, `(let (x) x)`, "()")
  evalStdlibEq(t, `(let ((x)) x)`, "()")
  evalStdlibEq(t, `(let (x (y 2)) (list x y))`, "(() 2)")
  evalStdlibEq(t, `(let* (x (y x)) (list x y))`, "(() ())")
  evalStdlibEq(t, `(let* ((x)) x)`, "()")
  evalStdlibEq(t, `(defvar *fm-let* 5) (defun fm-let-f () *fm-let*) (let (*fm-let*) (fm-let-f))`, "()")
  evalStdlibEq(t, `(defvar *fm-let2* 5) (defun fm-let2-f () *fm-let2*) (let* (*fm-let2*) (fm-let2-f))`, "()")
}

func TestLetUngueltigeBindung(t *testing.T) {
  fehlerEnthaelt(t, `(let (5) 1)`, "let: Bindung muss")
  fehlerEnthaelt(t, `(let ((x 1 2)) x)`, "let: Bindung muss")
  fehlerEnthaelt(t, `(let* ("s") 1)`, "let*: Bindung muss")
  fehlerEnthaelt(t, `(let* ((x 1 2)) x)`, "let*: Bindung muss")
}

func TestDolistNichtListe(t *testing.T) {
  fehlerEnthaelt(t, `(dolist (z "a b") z)`, `dolist: Liste erwartet, got "a b"`)
  evalStdlibEq(t, `(let ((n 0)) (dolist (z ()) (setq n 1)) n)`, "0")
  evalStdlibEq(t, `(let ((n 0)) (dolist (z '(1 2 3) n) (setq n (+ n z))))`, "6")
}

func TestReaderUeberzaehligeKlammer(t *testing.T) {
  for src, want := range map[string]string{
    "(print 1))":    "reader: überzählige ')' in Zeile 1",
    "(print 1)\n)":  "reader: überzählige ')' in Zeile 2",
    "(a ')":         "reader: Ausdruck erwartet, ')' gefunden in Zeile 1",
    "(a . )":        "reader: Ausdruck erwartet, ')' gefunden in Zeile 1",
  } {
    _, err := ReadAll(src)
    if err == nil || err.Error() != want {
      t.Errorf("ReadAll(%q) Fehler = %v, want %q", src, err, want)
    }
  }
}

// Alle Reader-Fehler nennen die Zeile; bei offenen Konstrukten die Startzeile.
func TestReaderFehlerMitZeile(t *testing.T) {
  for src, want := range map[string]string{
    "\n(a\n (b c)\n":     "reader: fehlendes ) zu '(' aus Zeile 2",
    "(":                  "reader: fehlendes ) zu '(' aus Zeile 1",
    "\n\n#(1 2":          "reader: fehlendes ) zu '(' aus Zeile 3",
    "\n\"abc\n\ndef":     "reader: ungeschlossener String aus Zeile 2",
    "\n\"abc\\":          "reader: EOF nach \\ in Zeile 2",
    "1\n#q":              "reader: unbekanntes Dispatch-Zeichen #q in Zeile 2",
    "\n#":                "reader: EOF nach # in Zeile 2",
    "\n(a . b c)":        "reader: ) nach dotted pair erwartet, got 'c' in Zeile 2",
    "\n#(a . b)":         "reader: Punktnotation in #(…) nicht erlaubt in Zeile 2",
    "\n\n99999999999999999999": "reader: Ganzzahl 99999999999999999999 außerhalb des int64-Bereichs in Zeile 3",
  } {
    _, err := ReadAll(src)
    if err == nil || err.Error() != want {
      t.Errorf("ReadAll(%q) Fehler = %v, want %q", src, err, want)
    }
  }
}
