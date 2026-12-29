//**********************************************************************
//  lib/format_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260625
//**********************************************************************
// Tests für die FORMAT-Primitive. Nutzt evalEq/evalErr aus eval_test.go.
//**********************************************************************

package lib

import (
  "io"
  "os"
  "strings"
  "testing"
)

func TestFormatBasic(t *testing.T) {
  cases := []struct{ src, want string }{
    {`(format nil "hallo")`, `"hallo"`},
    {`(format nil "~a ~a" 42 "x")`, `"42 x"`},
    {`(format nil "~s" "x")`, `"\"x\""`},       // readable = quoted
    {`(format nil "~a" "x")`, `"x"`},           // aesthetic = unquoted
    {`(format nil "~a" (list 1 2))`, `"(1 2)"`},
    {`(format nil "~a" nil)`, `"()"`},
    {`(format nil "~d" 255)`, `"255"`},
    {`(format nil "~b" 10)`, `"1010"`},
    {`(format nil "~x" 255)`, `"FF"`},           // CL: Großbuchstaben
    {`(format nil "~(~x~)" 255)`, `"ff"`},
    {`(format nil "~d" 3.7)`, `"3.7"`},          // CL: Nicht-Ganzzahl wie ~A
    {`(format nil "~5d|" 3.7)`, `"  3.7|"`},
    {`(format nil "~d" "abc")`, `"abc"`},
    {`(format nil "~o" 8)`, `"10"`},
    {`(format nil "~r" 4)`, `"four"`},
    {`(format nil "~:r" 3)`, `"third"`},        // ordinal
    {`(format nil "~@r" 14)`, `"XIV"`},          // römisch
    {`(format nil "~@r" 1999)`, `"MCMXCIX"`},
    {`(format nil "~p" 1)`, `""`},
    {`(format nil "~p" 2)`, `"s"`},
    {`(format nil "~@p" 1)`, `"y"`},
    {`(format nil "~@p" 2)`, `"ies"`},
    {`(format nil "~d cat~:p" 2)`, `"2 cats"`},  // ~:P nimmt das vorige Argument
    {`(format nil "~d cat~:p" 1)`, `"1 cat"`},
    {`(format nil "~d fl~:@p" 2)`, `"2 flies"`},
    {`(format nil "~$" 3.14159)`, `"3.14"`},
    {`(format nil "~f" 3.14)`, `"3.14"`},
    {`(format nil "~,0f" 1.5)`, `"2."`},         // CL: ~F hat immer einen Punkt
    {`(format nil "~,0f" 0.4)`, `"0."`},
    {`(format nil "~5,0f" 1.5)`, `"   2."`},
    {`(format nil "~,0@f" 1.5)`, `"+2."`},
    {`(format nil "~f" 1.0)`, `"1.0"`},
    {`(format nil "~f" 1792441863.5)`, `"1792441863.5"`}, // ~F nie exponentiell
    {`(format nil "~f" 0.00001)`, `"0.00001"`},
    {`(format nil "~f" 1e20)`, `"100000000000000000000.0"`},
    {`(format nil "~,0:f" 1.5)`, `"2"`},          // golisp-Erweiterung für printf %.0f
    {`(format nil "~e" 1.5)`, `"1.5e+0"`},       // ohne d: nicht runden
    {`(format nil "~e" 1.0)`, `"1.0e+0"`},
    {`(format nil "~e" -0.00125)`, `"-1.25e-3"`},
    {`(format nil "~,2e" 1234.5)`, `"1.23e+3"`},
    {`(format nil "~,2,2e" 1234.5)`, `"1.23e+03"`},
    // ~G nach CLHS 22.3.3.3: ~F plus 4 Leerzeichen, wenn dd in [0,d], sonst ~E
    {`(format nil "~g" 1.5)`, `"1.5    "`},
    {`(format nil "~g" 123.456)`, `"123.456    "`},
    {`(format nil "~g" -1.5)`, `"-1.5    "`},
    {`(format nil "~@g" 1.5)`, `"+1.5    "`},
    {`(format nil "~g" 0.1)`, `"0.1    "`},
    {`(format nil "~g" 0.05)`, `"5.0e-2"`},
    {`(format nil "~g" 1e20)`, `"1.0e+20"`},
    {`(format nil "~,2g" 123.456)`, `"1.23e+2"`},
    {`(format nil "~10,2g" 1.5)`, `"   1.5    "`},
    {`(format nil "~,,2g" 1.5)`, `"1.5    "`},
    {`(format nil "~,2f" 3.14159)`, `"3.14"`},
    {`(format nil "~5d" 42)`, `"   42"`},        // padding int
    {`(format nil "~5a" 42)`, `"42   "`},        // ~A = left-justified (pad rechts)
    {`(format nil "~5@a" 42)`, `"   42"`},       // ~@A = rechtsbündig (pad links)
    {`(format nil "~5:a" 42)`, `"42   "`},       // ~:A ändert die Bündigkeit nicht
    {`(format nil "~,,2,'.a" 5)`, `"5.."`},      // padchar + minpad
    {`(format nil "~[zero~;one~;two~]" 1)`, `"one"`},
    {`(format nil "~[zero~;one~;two~]" 0)`, `"zero"`},
    {`(format nil "~[zero~;one~;two~]" 5)`, `""`},
    {`(format nil "~:{~a~}" (list (list 1 2)))`, `"1"`}, // CL: Rumpf je Teilliste einmal (0.50.0)
    {`(format nil "~{~a~^,~}" (list 1 2 3))`, `"1,2,3"`},
    {`(format nil "~{~a~}" (list 1 2 3))`, `"123"`},
    {`(format nil "~(~a~)" "ABC")`, `"abc"`},
    {`(format nil "~@(~a~)" "abc")`, `"Abc"`},
    {`(format nil "~:(~a~)" "abc def")`, `"Abc Def"`},
    {`(format nil "~:@(~a~)" "abc")`, `"ABC"`},
    {`(format nil "~a~%" "x")`, `"x\n"`},
    {`(format nil "~a~&~a" 1 2)`, `"1\n2"`},
    {`(format nil "~~")`, `"~"`},
    {`(format nil "~3%")`, `"\n\n\n"`},
    {`(format nil "~?" "~a-~a" (list 7 8))`, `"7-8"`},
    {`(format nil "~a-~a" 1 2)`, `"1-2"`},
    {`(format nil "Wert: ~3,'0d" 5)`, `"Wert: 005"`},
    {`(format nil "~@d" 5)`, `"+5"`},
    {`(format nil "~:d" 1234567)`, `"1,234,567"`},
    {`(format nil "~c" #\A)`, `"A"`}, // ~c nur mit Zeichen (0.43.0)
    // ~:[ Default-Klausel via ~:;
    {`(format nil "~[zero~;one~:;many~]" 0)`, `"zero"`},
    {`(format nil "~[zero~;one~:;many~]" 1)`, `"one"`},
    {`(format nil "~[zero~;one~:;many~]" 5)`, `"many"`},
    {`(format nil "~[zero~;one~:;many~]" 99)`, `"many"`},
    // ~F k-Skaling (×10^k)
    {`(format nil "~,2,1f" 3.14)`, `"31.40"`},
    {`(format nil "~,2,-1f" 3.14)`, `"0.31"`},
    {`(format nil "~,2f" 3.14)`, `"3.14"`},
  }
  for _, c := range cases {
    evalEq(t, c.src, c.want)
  }
}

// TestFormatUserFunc: ~/fun/ ruft benannte Funktion (Root-Env von format) auf.
func TestFormatUserFunc(t *testing.T) {
  evalEq(t, `(begin
              (defun up (s) (string-upcase s))
              (format nil "~/up/" "hi"))`, `"HI"`)
  evalEq(t, `(begin
              (defun double (n) (* n 2))
              (format nil "~/double/" 21))`, `"42"`)
}

func TestFormatErrors(t *testing.T) {
  evalErr(t, `(format nil "~a")`)     // zu wenige args
  evalErr(t, `(format 5 "x")`)        // bad dest
  evalErr(t, `(format nil 5)`)        // control kein string
  evalErr(t, `(format nil "~z" 1)`)   // unbekannte Direktive
  evalErr(t, `(format)`)              // zu wenige argumente
}

// TestFormatT prüft dest=t: schreibt auf stdout, Rückgabe nil.
func TestFormatT(t *testing.T) {
  // stdout abfangen
  old := os.Stdout
  r, w, _ := os.Pipe()
  os.Stdout = w
  defer func() { os.Stdout = old }()

  got, err := evalStr(`(format t "~a: ~d~%" "Antwort" 42)`)
  w.Close()
  out, _ := io.ReadAll(r)
  os.Stdout = old

  if err != nil {
    t.Fatalf("eval Fehler: %v", err)
  }
  if got.Type != NIL {
    t.Errorf("dest=t soll nil zurückgeben, got %s", got)
  }
  if string(out) != "Antwort: 42\n" {
    t.Errorf("stdout = %q, will %q", string(out), "Antwort: 42\n")
  }
}

// TestFormatAppendString: dest=String → angehängt.
func TestFormatAppendString(t *testing.T) {
  evalEq(t, `(format "x=" "~a" 5)`, `"x=5"`)
}

// TestFormatVParamVorWert: CL 22.3 — v-Parameter verbrauchen ihr Argument vor dem Wert.
func TestFormatVParamVorWert(t *testing.T) {
  evalEq(t, `(format nil "~va|" 5 3)`, `"3    |"`)
  evalEq(t, `(format nil "~v@a|" 5 3)`, `"    3|"`)
  evalEq(t, `(format nil "~vs|" 5 "x")`, `"\"x\"  |"`)
  evalEq(t, `(format nil "~5,,,va|" "*" 3)`, `"3****|"`)
}

// TestFormatRFloat: ~R ohne Basis braucht eine Ganzzahl (CL), ~nR druckt Nicht-Ganzzahlen wie ~A.
func TestFormatRFloat(t *testing.T) {
  evalEq(t, `(format nil "~r" 2)`, `"two"`)
  evalErr(t, `(format nil "~r" 2.5)`)
  evalErr(t, `(format nil "~@r" 2.0)`)
  evalEq(t, `(format nil "~2r" 2.5)`, `"2.5"`)
}

// TestFormatBedingungWieCL: ~[ läuft auf demselben Zustand wie der Rest —
// Argumentindex, Fehler, ~^ und Ausgabespalte gehen nicht verloren (0.48.0).
func TestFormatBedingungWieCL(t *testing.T) {
  cases := []struct{ src, want string }{
    {`(format nil "~[~a~]|~a" 0 5 6)`, `"5|6"`},
    {`(format nil "~:[nein~;ja ~a~]|~a" t 1 2)`, `"ja 1|2"`},
    {`(format nil "~@[x=~a~]|~a" 5 6)`, `"x=5|6"`},
    {`(format nil "~@[x=~a~]|~a" nil 6)`, `"|6"`},
    {`(format nil "~{~a~[~:;~^, ~]~}" '(1 1 2 1))`, `"1, 2"`},
    {`(format nil "~{~a~[~:;~^, ~]!~}" '(1 1 2 1))`, `"1, !2"`},
    {`(format nil "~{~(~a~^, ~)!~}" '(A B))`, `"a, !b"`},
    {`(format nil "~#[keins~;eins ~a~;zwei ~a ~a~]" 1 2)`, `"zwei 1 2"`},
    {`(format nil "~1[a~;b~]|~a" 3)`, `"b|3"`},
    {`(format nil "~v[a~;b~]|~a" 1 3)`, `"b|3"`},
    {`(format nil "~v[a~;b~]|~a" nil 1 3)`, `"b|3"`},
    {`(format nil "~[~[i~;j~]~;b~]|~a" 0 1 3)`, `"j|3"`},
    {`(format nil "~[~{~a~^,~}~;b~]|~a" 0 '(1 2) 3)`, `"1,2|3"`},
    {`(format nil "~{~[~a~;b~]~^,~}|~a" '(0 x 1) 9)`, `"x,b|9"`},
    {`(format nil "~(~[ABC~;~a~]~)|~a" 1 'XY 3)`, `"xy|3"`},
    {`(format nil "~[~a~*~]|~a" 0 1 2 3)`, `"1|3"`},
    {`(format nil "a~%~[~&b~]" 0)`, `"a\nb"`},
    {`(format nil "a~%~&b")`, `"a\nb"`},
    {`(format nil "a~2&b")`, `"a\n\nb"`},
  }
  for _, c := range cases {
    evalEq(t, c.src, c.want)
  }
}

func TestFormatBedingungFehler(t *testing.T) {
  evalErrText(t, `(format nil "~[~a~]" 0)`, "keine Argumente mehr")
  evalErrText(t, `(format nil "~[~q~]" 0 1)`, "unbekannte Direktive")
  evalErrText(t, `(format nil "~:[a~;~a~]" t)`, "keine Argumente mehr")
  evalErrText(t, `(format nil "~@[~a~q~]" 1)`, "unbekannte Direktive")
  for _, arg := range []string{`'x`, `"a"`, `nil`, `1.5`} {
    evalErrText(t, `(format nil "~[a~;b~]" `+arg+`)`, "~[ braucht eine Ganzzahl")
  }
  evalErrText(t, `(format nil "~[a~;b" 0)`, "schließendes ~] fehlt")
  evalErrText(t, `(format nil "~{~a" '(1))`, "schließendes ~} fehlt")
  evalErrText(t, `(format nil "~(abc")`, "schließendes ~) fehlt")
}

// TestFormatFrischeZeile: ~& kennt den Zeilenanfang auch in ~( und ~? (0.50.0).
// Sollwerte mit clisp und sbcl geprüft.
func TestFormatFrischeZeile(t *testing.T) {
  cases := []struct{ src, want string }{
    {`(format nil "~&a")`, `"a"`},
    {`(format nil "~2&a")`, `"\na"`},
    {`(format nil "a~0&b")`, `"ab"`},
    {`(format nil "a~%~0&b")`, `"a\nb"`},
    {`(format nil "~(~&A~)")`, `"a"`},
    {`(format nil "x~%~(~&A~)")`, `"x\na"`},
    {`(format nil "x~(~&A~)")`, `"x\na"`},
    {`(format nil "x~%~?" "~&b" '())`, `"x\nb"`},
    {`(format nil "x~?" "~&b" '())`, `"x\nb"`},
    {`(format "abc" "~&x")`, `"abc\nx"`},
    {`(format "abc
" "~&x")`, `"abc\nx"`},
  }
  for _, c := range cases {
    evalEq(t, c.src, c.want)
  }
}

// TestFormatTFrischeZeile: bei Ziel t ist die Spalte des Terminals unbekannt —
// ~& am Anfang schreibt deshalb einen Umbruch, ~n& n Umbrüche, ~0& keinen.
func TestFormatTFrischeZeile(t *testing.T) {
  for src, want := range map[string]string{
    `(format t "~&a")`:  "\na",
    `(format t "~2&a")`: "\n\na",
    `(format t "~0&a")`: "a",
    `(format t "a~&b")`: "a\nb",
  } {
    old := os.Stdout
    r, w, _ := os.Pipe()
    os.Stdout = w
    _, err := evalStr(src)
    w.Close()
    out, _ := io.ReadAll(r)
    os.Stdout = old
    if err != nil {
      t.Fatalf("%s: %v", src, err)
    }
    if string(out) != want {
      t.Errorf("%s: stdout = %q, will %q", src, out, want)
    }
  }
}

// TestFormatTabSpalte: ~T zählt ab dem letzten Zeilenumbruch, auch in ~( und
// ~?; bei String als Ziel zählt dessen Ende mit (wie sbcl).
func TestFormatTabSpalte(t *testing.T) {
  cases := []struct{ src, want string }{
    {`(format nil "a~%b~10Tx")`, `"a\nb         x"`},
    {`(format nil "~(x~10Ty~)")`, `"x         y"`},
    {`(format nil "ab~?" "~5Tc" nil)`, `"ab   c"`},
    {`(format "abc" "~6Tx")`, `"abc   x"`},
    {`(format nil "~{~a~5T|~%~}" '(1 22))`, `"1    |\n22   |\n"`},
  }
  for _, c := range cases {
    evalEq(t, c.src, c.want)
  }
}

// TestFormatTeillisten: ~:{ führt den Rumpf je Teilliste genau einmal aus;
// ~^ beendet nur diesen Schritt, ~:^ nach der letzten Teilliste alles (CL).
func TestFormatTeillisten(t *testing.T) {
  cases := []struct{ src, want string }{
    {`(format nil "~:{~a ~}" '((1 2) (3 4)))`, `"1 3 "`},
    {`(format nil "~:{~a~}|~a" '((1 2) (3)) 9)`, `"13|9"`},
    {`(format nil "~:{~a~^-~a ~}" '((1 2) (3) (4 5)))`, `"1-2 34-5 "`},
    {`(format nil "~:{<~a~^,~a>~}!" '((1) (2 3)))`, `"<1<2,3>!"`},
    {`(format nil "~:@{<~a~^,~a>~}!" '(1) '(2 3))`, `"<1<2,3>!"`},
    {`(format nil "~:{~a~:^; ~}!" '((1) (2) (3)))`, `"1; 2; 3!"`},
    {`(format nil "~:{~a~1,1:^;~}!" '((1) (2)))`, `"1!"`},
    {`(format nil "~:{~(~a~:^; ~)~}!" '((A) (B)))`, `"a; b!"`},
  }
  for _, c := range cases {
    evalEq(t, c.src, c.want)
  }
}

// TestFormatIterationHoechstzahl: ~n{ läuft höchstens n-mal, auch ~v{ und ~n:{.
func TestFormatIterationHoechstzahl(t *testing.T) {
  cases := []struct{ src, want string }{
    {`(format nil "~1{~a~}" '(1 2 3))`, `"1"`},
    {`(format nil "~0{~a~}|" '(1 2 3))`, `"|"`},
    {`(format nil "~v{~a~}|" 2 '(1 2 3))`, `"12|"`},
    {`(format nil "~2:{~a~}|" '((1) (2) (3)))`, `"12|"`},
    {`(format nil "~1@{~a~}|" 1 2)`, `"1|"`},
    {`(format nil "~5{~a~}" '(1 2))`, `"12"`},
  }
  for _, c := range cases {
    evalEq(t, c.src, c.want)
  }
}

// TestFormatVieleKlauseln: jede Klausel gibt ihre Tiefe zurück, ein langer
// Kontrollstring scheitert nicht an der Tiefengrenze.
func TestFormatVieleKlauseln(t *testing.T) {
  old := GetMaxEvalDepth()
  SetMaxEvalDepth(60)
  defer SetMaxEvalDepth(old)
  ctrl := strings.Repeat("~[a~]", 200)
  args := strings.Repeat(" 0", 200)
  evalEq(t, `(format nil "`+ctrl+`"`+args+`)`, `"`+strings.Repeat("a", 200)+`"`)
}
