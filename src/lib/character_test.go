//**********************************************************************
//  lib/character_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : Claude Opus 5.5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261204
//**********************************************************************
// Zeichen-Typ CHARACTER (Spec 2026-12-04): Reader, Drucker, Vergleich,
// Hash-Schlüssel, Primitive, FORMAT ~c, JSON, string->list/list->string.
//**********************************************************************

package lib

import (
  "strings"
  "testing"
)

// evalErrText prüft, dass src einen Fehler liefert, der alle teile enthält.
func evalErrText(t *testing.T, src string, teile ...string) {
  t.Helper()
  _, err := evalStdlib(t, src)
  if err == nil {
    t.Fatalf("eval(%q) sollte Fehler geben", src)
  }
  for _, teil := range teile {
    if !strings.Contains(err.Error(), teil) {
      t.Errorf("eval(%q) Fehler %q enthält nicht %q", src, err.Error(), teil)
    }
  }
}

func TestZeichenReader(t *testing.T) {
  faelle := []struct{ src, want string }{
    {`#\a`, `#\a`},
    {`#\ä`, `#\ä`},
    {`#\A`, `#\A`},
    {`#\(`, `#\(`},
    {`#\)`, `#\)`},
    {`#\;`, `#\;`},
    {`#\"`, `#\"`},
    {`#\\`, `#\\`},
    {`#\Space`, `#\Space`},
    {`#\space`, `#\Space`},
    {`#\NEWLINE`, `#\Newline`},
    {`#\Tab`, `#\Tab`},
    {`#\return`, `#\Return`},
    {`'(#\a #\b)`, `'(#\a #\b)`},
  }
  for _, f := range faelle {
    c, err := Read(f.src)
    if err != nil {
      t.Errorf("Read(%q): %v", f.src, err)
      continue
    }
    if c.String() != f.want {
      t.Errorf("Read(%q) = %s, want %s", f.src, c, f.want)
    }
  }
}

func TestZeichenReaderFehler(t *testing.T) {
  faelle := []struct{ src, teil string }{
    {`#\ab`, "#\\ab"},
    {`#\Foo`, "#\\Foo"},
    {`#\`, "#\\"},
    {"\n\n#\\xy", "Zeile 3"},
    {`(list #\a#\b)`, "#\\a#\\b"},
  }
  for _, f := range faelle {
    _, err := ReadAll(f.src)
    if err == nil {
      t.Errorf("ReadAll(%q): Fehler erwartet", f.src)
      continue
    }
    if !strings.Contains(err.Error(), f.teil) || !strings.Contains(err.Error(), "Zeile") {
      t.Errorf("ReadAll(%q) Fehler %q: erwartet %q und Zeile", f.src, err, f.teil)
    }
  }
}

func TestZeichenRoundTrip(t *testing.T) {
  for _, r := range []rune{'a', 'Z', 'ä', ' ', '\n', '\t', '\r', '(', ')', '"', '\\', ';', '\'', '#', '€', 0, 1, '\f'} {
    c := MakeChar(r)
    back, err := Read(c.String())
    if err != nil {
      t.Errorf("Read(%q): %v", c.String(), err)
      continue
    }
    if back.Type != CHARACTER || rune(back.Int) != r {
      t.Errorf("Round-Trip %U: %q → %s", r, c.String(), back)
    }
  }
  evalStdlibEq(t, `(eql (read (format nil "~s" #\Space)) #\Space)`, "t")
}

func TestZeichenDrucker(t *testing.T) {
  evalStdlibEq(t, `(format nil "~a|~s|~c" #\a #\a #\a)`, `"a|#\\a|a"`)
  evalStdlibEq(t, `(format nil "~a|~s|~c" #\Space #\Space #\Space)`, `" |#\\Space| "`)
  evalStdlibEq(t, `(format nil "~@c" #\Space)`, `"#\\Space"`)
  evalStdlibEq(t, `(format nil "~:c" #\Space)`, `"Space"`)
}

func TestZeichenVergleich(t *testing.T) {
  evalStdlibEq(t, `(eql #\a #\a)`, "t")
  evalStdlibEq(t, `(eql #\a #\b)`, "()")
  evalStdlibEq(t, `(eql #\a "a")`, "()")
  evalStdlibEq(t, `(eql #\a 'a)`, "()")
  evalStdlibEq(t, `(eql #\a 97)`, "()")
  evalStdlibEq(t, `(equal? #\a #\a)`, "t")
  evalStdlibEq(t, `(equal? #\a "a")`, "()")
  evalStdlibEq(t, `(equal? '(#\a "b") (list #\a "b"))`, "t")
  evalStdlibEq(t, `(eq #\a #\a)`, "()")
  evalStdlibEq(t, `(let ((c #\a)) (eq c c))`, "()") // wie Zahlen: eq auf Zeichen immer ()
  evalStdlibErr(t, `(= #\a #\a)`)
  evalStdlibErr(t, `(< #\a #\b)`)
  evalStdlibEq(t, `(member #\b (list #\a #\b #\c))`, `(#\b #\c)`)
  evalStdlibEq(t, `(position #\b (list #\a #\b))`, "1")
}

func TestZeichenHashSchluessel(t *testing.T) {
  evalStdlibEq(t, `(let ((h (make-hash-table))) (setf (gethash #\a h) 1) (gethash (char "a" 0) h))`, "1")
  evalStdlibEq(t, `(let ((h (make-hash-table :test 'equal))) (setf (gethash #\a h) 1) (gethash #\a h))`, "1")
  evalStdlibEq(t, `(let ((h (make-hash-table :test 'equal))) (setf (gethash #\a h) 1) (gethash "a" h))`, "()")
  evalStdlibEq(t, `(let ((h (make-hash-table))) (setf (gethash #\a h) 1) (gethash 97 h))`, "()")
}

func TestZeichenTypen(t *testing.T) {
  evalStdlibEq(t, `(type-of #\a)`, "character")
  evalStdlibEq(t, `(typep #\a 'character)`, "t")
  evalStdlibEq(t, `(typep "a" 'character)`, "()")
  evalStdlibEq(t, `(typep #\a 'string)`, "()")
  evalStdlibEq(t, `(list (characterp #\a) (characterp "a") (characterp 97))`, "(t () ())")
  evalStdlibEq(t, `(list (atom #\a) (symbol? #\a) (string? #\a))`, "(t () ())")
}

func TestZeichenPrimitive(t *testing.T) {
  evalStdlibEq(t, `(char "abc" 1)`, `#\b`)
  evalStdlibEq(t, `(char "äöü" 2)`, `#\ü`) // Rune-Index
  evalErrText(t, `(char "abc" 3)`, "char", "3", "Länge 3")
  evalErrText(t, `(char "abc" -1)`, "char", "-1")
  evalStdlibErr(t, `(char 'abc 0)`)
  evalStdlibErr(t, `(char "abc" 1.0)`)
  evalStdlibEq(t, `(list (char-code #\a) (char-code #\ä) (char-code #\Newline))`, "(97 228 10)")
  evalStdlibEq(t, `(list (code-char 97) (code-char 228) (code-char 32))`, `(#\a #\ä #\Space)`)
  evalStdlibEq(t, `(list (code-char -1) (code-char 1114112) (code-char 55296) (code-char 57343))`, "(() () () ())")
  evalStdlibEq(t, `(code-char 1114111)`, "#\\\U0010FFFF")
  evalStdlibErr(t, `(code-char 1.5)`)
  evalStdlibErr(t, `(char-code "a")`)
  evalStdlibEq(t, `(list (char= #\a #\a) (char= #\a #\b) (char= #\a #\a #\a) (char= #\a #\a #\b))`, "(t () t ())")
  evalStdlibEq(t, `(list (char< #\a #\b) (char< #\b #\a) (char< #\a #\b #\c) (char< #\a #\c #\b) (char< #\a #\a))`, "(t () t () ())")
  evalStdlibEq(t, `(char= #\a)`, "t")
  evalStdlibErr(t, `(char= #\a "a")`)
  evalStdlibErr(t, `(char< 1 2)`)
  evalStdlibEq(t, `(list (char-upcase #\a) (char-upcase #\ä) (char-upcase #\1) (char-downcase #\A))`, `(#\A #\Ä #\1 #\a)`)
  evalStdlibEq(t, `(list (alpha-char-p #\a) (alpha-char-p #\ä) (alpha-char-p #\1) (alpha-char-p #\Space))`, "(t t () ())")
  evalStdlibEq(t, `(list (digit-char-p #\7) (digit-char-p #\a) (digit-char-p #\a 16) (digit-char-p #\F 16) (digit-char-p #\8 8))`, "(7 () 10 15 ())")
  evalStdlibErr(t, `(digit-char-p #\a 37)`)
  evalStdlibEq(t, `(list (string #\a) (string "ab") (string 'foo))`, `("a" "ab" "foo")`)
  evalStdlibEq(t, `(let ((s "ab")) (eq (string s) s))`, "t")
  evalStdlibErr(t, `(string 42)`)
}

func TestZeichenFormatC(t *testing.T) {
  evalStdlibEq(t, `(format nil "~c~c" #\a #\ä)`, `"aä"`)
  evalStdlibErr(t, `(format nil "~c" "a")`)
  evalStdlibErr(t, `(format nil "~c" 65)`)
  // printf bleibt C-treu: %c nimmt Codepunkt, Zeichen oder Ein-Zeichen-String
  evalStdlibEq(t, `(sprintf "%c%c%c" 65 #\b "c")`, `"Abc"`)
}

func TestZeichenJSON(t *testing.T) {
  evalStdlibEq(t, `(json-encode (list #\a #\" #\\ #\Newline))`, `"[\"a\",\"\\\"\",\"\\\\\",\"\\n\"]"`)
}

func TestCountDepthZeichen(t *testing.T) {
  for _, s := range []string{`(list #\( #\))`, `(list #\" "a")`, `(list #\\ #\()`, `(list #\;)`} {
    if n := countDepth(s); n != 0 {
      t.Errorf("countDepth(%q) = %d, want 0", s, n)
    }
  }
}

// Charakterisierung: IST von countDepth, Kommentar = Abweichung vom Reader.
func TestCountDepthIst(t *testing.T) {
  for _, f := range []struct {
    s string
    n int
  }{
    {"(a ; (\n)", 1},              // Reader: 0 — ab ; wird der ganze Rest ignoriert
    {"(a ; )\n b)", 1},            // Reader: 0
    {"; \"\n(a\n", 0},             // Reader: 1
    {"(a ; x\n (b))", 1},          // Reader: 0 — mehrzeilige Form mit Kommentar endet nie
    {"#!/bin/x (\n(a)", 1},        // Reader: 0 — Shebang ist Kommentar
    {"\"abc", 0},                  // Reader: offen (ungeschlossener String)
    {"(list a#\\()", 0},           // Reader: 1 — a#\ ist ein Atom, ( öffnet
    {`"\""`, 0},                   // Reader: 0
    {`(list #\( #\) #\" #\;)`, 0}, // Reader: 0
  } {
    if n := countDepth(f.s); n != f.n {
      t.Errorf("countDepth(%q) = %d, IST %d", f.s, n, f.n)
    }
  }
}

func TestZeichenStringListe(t *testing.T) {
  evalStdlibEq(t, `(string->list "aä ")`, `(#\a #\ä #\Space)`)
  evalStdlibEq(t, `(list->string (list #\a #\ä))`, `"aä"`)
  evalStdlibEq(t, `(list->string ())`, `""`)
  evalStdlibErr(t, `(list->string (list "a" "b"))`)
  evalStdlibErr(t, `(list->string (list #\a 98))`)
  evalStdlibEq(t, `(eql (first (string->list "a")) (char "a" 0))`, "t")
  evalStdlibEq(t, `(coerce "ab" 'list)`, `(#\a #\b)`)
  evalStdlibEq(t, `(coerce (list #\a #\b) 'string)`, `"ab"`)
  evalStdlibEq(t, `(coerce "ab" 'vector)`, `#(#\a #\b)`)
  evalStdlibEq(t, `(coerce (coerce "ab" 'vector) 'string)`, `"ab"`)
  evalStdlibErr(t, `(coerce (list "a" "b") 'string)`)
}
