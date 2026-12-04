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

// Zeichenfunktionen Teil 2 (0.44.0): restliche CL-Vergleiche, Prädikate,
// Umwandlungen, Typen, String-Designatoren, coerce nach character.
func TestZeichenVergleicheRest(t *testing.T) {
  evalStdlibEq(t, `(list (char/= #\a #\b #\c) (char/= #\a #\b #\a) (char/= #\a))`, "(t () t)")
  evalStdlibEq(t, `(list (char> #\c #\b #\a) (char> #\c #\c) (char<= #\a #\a #\b) (char<= #\b #\a) (char>= #\b #\b #\a) (char>= #\a #\b))`, "(t () t () t ())")
  evalStdlibEq(t, `(list (char-equal #\a #\A #\a) (char-equal #\ä #\Ä) (char-equal #\a #\b))`, "(t t ())")
  evalStdlibEq(t, `(list (char-not-equal #\a #\B #\c) (char-not-equal #\a #\B #\A))`, "(t ())")
  evalStdlibEq(t, `(list (char-lessp #\a #\B #\c) (char-greaterp #\C #\b #\A) (char-not-greaterp #\a #\A #\b) (char-not-lessp #\b #\A #\a))`, "(t t t t)")
  evalStdlibEq(t, `(char-lessp #\_ #\a)`, "()") // wie clisp: Vergleich der Großbuchstaben
  evalStdlibErr(t, `(char/= #\a "b")`)
  evalStdlibErr(t, `(char-equal #\a 97)`)
}

func TestZeichenPraedikate(t *testing.T) {
  evalStdlibEq(t, `(list (upper-case-p #\A) (upper-case-p #\a) (upper-case-p #\Ä) (upper-case-p #\1))`, "(t () t ())")
  evalStdlibEq(t, `(list (lower-case-p #\a) (lower-case-p #\A) (lower-case-p #\ä) (lower-case-p #\ß))`, "(t () t ())")
  evalStdlibEq(t, `(list (both-case-p #\a) (both-case-p #\Z) (both-case-p #\1) (both-case-p #\ß))`, "(t t () ())")
  evalStdlibEq(t, `(list (alphanumericp #\a) (alphanumericp #\7) (alphanumericp #\ä) (alphanumericp #\_) (alphanumericp #\Space))`, "(t t t () ())")
  evalStdlibEq(t, `(list (graphic-char-p #\a) (graphic-char-p #\Space) (graphic-char-p #\Newline) (graphic-char-p #\Tab) (graphic-char-p #\ä) (graphic-char-p (code-char 127)) (graphic-char-p (code-char 173)))`, "(t t () () t () t)")
  evalStdlibEq(t, `(list (standard-char-p #\a) (standard-char-p #\~) (standard-char-p #\Space) (standard-char-p #\Newline) (standard-char-p #\Tab) (standard-char-p #\ä))`, "(t t t t () ())")
  evalStdlibErr(t, `(upper-case-p "A")`)
  evalStdlibErr(t, `(standard-char-p 97)`)
}

func TestZeichenUmwandlung(t *testing.T) {
  evalStdlibEq(t, `(list (character #\a) (character "b") (character 'c) (character "ä"))`, `(#\a #\b #\c #\ä)`)
  evalErrText(t, `(character "ab")`, "character", `"ab"`)
  evalErrText(t, `(character "")`, "character")
  evalStdlibErr(t, `(character 65)`)
  evalStdlibErr(t, `(character 'abc)`)
  evalStdlibEq(t, `(list (digit-char 7) (digit-char 10) (digit-char 10 16) (digit-char 35 36) (digit-char 2 2) (digit-char 0 2))`, `(#\7 () #\A #\Z () #\0)`)
  evalStdlibErr(t, `(digit-char -1)`)
  evalStdlibErr(t, `(digit-char 1 37)`)
  evalStdlibErr(t, `(digit-char #\a)`)
  evalStdlibEq(t, `(list (char-int #\a) (char-int #\ä))`, "(97 228)")
  evalStdlibEq(t, `(list (char-name #\Space) (char-name #\Newline) (char-name #\Tab) (char-name #\Return) (char-name #\a))`, `("Space" "Newline" "Tab" "Return" ())`)
  evalStdlibEq(t, `(list (name-char "space") (name-char "NEWLINE") (name-char "Tab") (name-char 'return) (name-char "foo") (name-char "a"))`, `(#\Space #\Newline #\Tab #\Return () ())`)
  evalStdlibEq(t, `(eql (name-char (char-name #\Tab)) #\Tab)`, "t")
  evalStdlibErr(t, `(char-name "a")`)
  evalStdlibErr(t, `(name-char 42)`)
}

func TestZeichenTypenRest(t *testing.T) {
  evalStdlibEq(t, `(list (typep #\a 'standard-char) (typep #\ä 'standard-char) (typep #\Tab 'standard-char) (typep "a" 'standard-char))`, "(t () () ())")
  evalStdlibEq(t, `(list (typep #\a 'base-char) (typep #\ä 'base-char) (typep "a" 'base-char))`, "(t t ())")
  evalStdlibEq(t, `(type-of #\a)`, "character")
  evalStdlibEq(t, `(list (subtypep 'standard-char 'character) (subtypep 'character 'standard-char) (subtypep 'standard-char 'base-char) (subtypep 'character 'base-char))`, "(t () t t)")
}

func TestZeichenStringDesignator(t *testing.T) {
  evalStdlibEq(t, `(list (string-upcase #\a) (string-downcase #\A) (string-upcase 'abc) (string-downcase "ABC"))`, `("A" "a" "ABC" "abc")`)
  evalStdlibEq(t, `(list (string= #\a "a") (string= "a" #\a) (string= 'abc "abc") (string< #\a "b") (string/= #\a #\b) (string>= #\b "a"))`, "(t t t 0 0 0)")
  evalStdlibErr(t, `(string-upcase 42)`)
  evalStdlibErr(t, `(string= 1 "1")`)
}

func TestZeichenCoerce(t *testing.T) {
  evalStdlibEq(t, `(list (coerce "x" 'character) (coerce 'x 'character) (coerce #\y 'character))`, `(#\x #\x #\y)`)
  evalStdlibErr(t, `(coerce "xy" 'character)`)
  evalStdlibErr(t, `(coerce 65 'character)`)
}
