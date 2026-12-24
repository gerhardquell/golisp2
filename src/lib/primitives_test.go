//**********************************************************************
//  lib/primitives_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260616
//**********************************************************************
// Charakterisierungstests für eingebaute Primitive (primitives.go,
// stringfuncs.go, fileio.go). Nutzt evalEq/evalErr aus eval_test.go.
// Arithmetik-Grundlagen + Booleans + eq/equal? sind in eval_test.go
// abgedeckt, hier Fokus auf: mod/abs, Typ-Prädikate, Listen-Edges,
// String-Funktionen, fileio, gensym/error.
//**********************************************************************

package lib

import (
  "errors"
  "os"
  "path/filepath"
  "strings"
  "testing"
)

// --- Arithmetik-Erweiterungen (mod/abs, nicht in eval_test) ---

func TestPrimitiveModAbs(t *testing.T) {
  evalEq(t, `(mod 10 3)`, "1")
  evalEq(t, `(mod 10 2)`, "0")
  evalEq(t, `(remainder 10 3)`, "1")
  evalEq(t, `(abs -5)`, "5")
  evalEq(t, `(abs 5)`, "5")
  evalEq(t, `(abs 0)`, "0")
  evalErr(t, `(mod 10 0)`)              // Division durch Null
  evalErr(t, `(mod 10)`)                // zu wenig Args
}

// CL: mod rundet ab (Vorzeichen des Divisors), rem/remainder Richtung
// Null (Vorzeichen des Dividenden). Bei positiven Zahlen gleich.
func TestModRemNegativ(t *testing.T) {
  evalEq(t, `(list (mod -3 2) (mod 3 -2) (mod -3 -2) (mod 3 2))`, "(1 -1 -1 1)")
  evalEq(t, `(list (rem -3 2) (rem 3 -2) (rem -3 -2) (rem 3 2))`, "(-1 1 -1 1)")
  evalEq(t, `(list (remainder -3 2) (remainder 3 -2))`, "(-1 1)")
  evalEq(t, `(list (mod -6 3) (mod 5.5 2) (mod -5.5 2))`, "(0 1.5 0.5)")
  evalErr(t, `(rem 1 0)`)
}

// CL: /= ist t, wenn alle Argumente paarweise verschieden sind.
func TestNumNotEqual(t *testing.T) {
  evalEq(t, `(list (/= 1 2) (/= 1 1) (/= 1.0 1))`, "(t () ())")
  evalEq(t, `(list (/= 1 2 3) (/= 1 2 1))`, "(t ())")
  evalErr(t, `(/= 1)`)
  evalErr(t, `(/= 1 "a")`)
}

// CL: = < > <= >= vergleichen alle benachbarten Paare, nicht nur die ersten zwei.
func TestNumCompareChain(t *testing.T) {
  evalEq(t, `(list (= 1 1 1) (= 1 1 2))`, "(t ())")
  evalEq(t, `(list (< 1 2 3) (< 1 2 0) (< 1 2 2))`, "(t () ())")
  evalEq(t, `(list (> 3 2 1) (> 3 2 5))`, "(t ())")
  evalEq(t, `(list (<= 1 1 2) (<= 1 2 1))`, "(t ())")
  evalEq(t, `(list (>= 2 2 1) (>= 2 1 2))`, "(t ())")
  evalErr(t, `(< 1)`)
  evalErr(t, `(< 1 2 "a")`)
}

// --- Typ-Prädikate ---

func TestPrimitiveTypePredicates(t *testing.T) {
  cases := []struct{ src, want string }{
    {`(string? "x")`, "t"},
    {`(string? 5)`, "()"},
    {`(number? 5)`, "t"},
    {`(number? 5.5)`, "t"},
    {`(number? "x")`, "()"},
    {`(list? (list 1 2))`, "t"},
    {`(list? 5)`, "()"},
    {`(symbol? 'foo)`, "t"},
    {`(symbol? 5)`, "()"},
    {`(atom? 'foo)`, "t"},
    {`(atom? 5)`, "t"},
    {`(atom? (list 1))`, "()"},
    {`(null? '())`, "t"},
    {`(null? 5)`, "()"},
    // eq? = Alias für eq (beide fnEqPtr). Symbole sind interniert, also
    // ist dasselbe Symbol dieselbe Cell — wie in CL.
    {`(eq? 'foo 'foo)`, "t"},
  }
  for _, c := range cases {
    evalEq(t, c.src, c.want)
  }
}

// --- Listen-Primitive mit Edge-Cases ---

func TestPrimitiveListOps(t *testing.T) {
  evalEq(t, `(car '(1 2 3))`, "1")
  evalEq(t, `(cdr '(1 2 3))`, "(2 3)")
  evalEq(t, `(cdr '(1))`, "()")          // Cdr von Ein-Element-Liste = Nil
  evalEq(t, `(cons 1 '(2 3))`, "(1 2 3)")
  evalEq(t, `(cons 1 2)`, "(1 . 2)")     // Dotted pair
  evalEq(t, `(list 1 2 3)`, "(1 2 3)")
  evalEq(t, `(list)`, "()")
  evalEq(t, `(atom '(1 2))`, "()")
  evalEq(t, `(null '())`, "t")
  evalEq(t, `(apply + (list 1 2 3))`, "6")
  evalEq(t, `(funcall + 1 2 3)`, "6")
}

// TestFuncallSymbol: (funcall 'f …) löst das Symbol wie CL global auf —
// eine lexikalische Bindung gleichen Namens zählt nicht.
func TestFuncallSymbol(t *testing.T) {
  evalEq(t, `(funcall 'car '(1 2))`, "1")
  evalEq(t, `(funcall '+ 1 2 3)`, "6")
  evalEq(t, `(progn (defun fs-quadrat (x) (* x x)) (funcall 'fs-quadrat 3))`, "9")
  evalEq(t, `(let ((car cdr)) (funcall 'car '(1 2)))`, "1")
  evalErr(t, `(funcall 'fs-gibts-nicht 1)`)
}

// CL-Funktionsbezeichner: ein gequotetes Symbol steht überall für seine
// globale Funktion, nicht nur in funcall (fiel in der sigo-Messung auf).
func TestSymbolAlsFunktion(t *testing.T) {
  evalStdlibEq(t, `(mapcar 'string->number '("1" "2"))`, "(1 2)")
  evalStdlibEq(t, `(apply '+ '(1 2 3))`, "6")
  evalStdlibEq(t, `(apply '+ 1 '(2 3))`, "6")
  evalStdlibEq(t, `(reduce '+ '(1 2 3))`, "6")
  evalStdlibEq(t, `(sort '(3 1 2) '<)`, "(1 2 3)")
  evalStdlibEq(t, `(filter 'number? '(1 a 2))`, "(1 2)")
  evalStdlibEq(t, `(progn (defun sf-doppel (x) (* 2 x)) (mapcar 'sf-doppel '(1 2)))`, "(2 4)")
  // global aufgelöst, nicht lexikalisch — wie funcall
  evalStdlibEq(t, `(let ((car cdr)) (mapcar 'car '((1 2))))`, "(1)")
  // Variable mit Symbol als Wert, direkt aufgerufen (so rufen Lisp-HOFs fn auf)
  evalStdlibEq(t, `(let ((f '+)) (f 1 2))`, "3")
  // unbekanntes Symbol bleibt ein Fehler; Makros sind keine Funktionen
  evalStdlibErr(t, `(mapcar 'sf-gibts-nicht '(1))`)
  evalStdlibErr(t, `(apply 'when '(t 1))`)
}

// TestPrimitiveAppendCL: append folgt Common-Lisp-Semantik (Listen-
// konkatenation, variadisch). Bisher war append single-element ("snoc"),
// was swank.lisp/flatten (CL-Stil) silent gebrochen hat.
func TestPrimitiveAppendCL(t *testing.T) {
  // 2 Listen konkatenieren (flach, nicht geschachtelt)
  evalEq(t, `(append '(1 2) '(3 4))`, "(1 2 3 4)")
  evalEq(t, `(append '(1) '(2))`, "(1 2)")
  // variadisch: >2 Listen
  evalEq(t, `(append '(1) '(2) '(3))`, "(1 2 3)")
  evalEq(t, `(append '(1 2) '(3) '(4 5 6))`, "(1 2 3 4 5 6)")
  // leere Liste als Argument
  evalEq(t, `(append '() '(1 2))`, "(1 2)")
  evalEq(t, `(append '(1 2) '())`, "(1 2)")
  // 0 / 1 Argument
  evalEq(t, `(append)`, "()")
  evalEq(t, `(append '(1 2 3))`, "(1 2 3)")
  // ursprüngliche Single-Element-Nutzung weiterhin möglich: Element
  // als letzte Liste gibt Cdr vor -> (append lst (list x)) hängt x an.
  evalEq(t, `(append '(1 2) (list 3))`, "(1 2 3)")
  // keyword-Listen wie in swank.lisp: events ist Liste-von-Events,
  // Return-Event als einzelne Liste angehängt -> flache Event-Liste.
  evalEq(t, `(append (list (list :write-string "x" :repl-result))
                     (list (list :return (list :ok (list)) 17)))`,
    `((:write-string "x" :repl-result) (:return (:ok ()) 17))`)
}

// TestPrimitiveListEdges dokumentiert IST-Verhalten an Listengrenzen.
func TestPrimitiveListEdges(t *testing.T) {
  // car/cdr auf leerer Liste → nil (CL-Semantik, TODO.md Punkt 1, 20260813)
  evalEq(t, `(car '())`, "()")
  evalEq(t, `(cdr '())`, "()")
  // atom? auf leerer Liste → t! Leere Liste (NIL-Typ) gilt als Atom.
  // Überraschend, aber IST – because NIL ≠ LIST in der Cell-Typisierung.
  evalEq(t, `(atom? '())`, "t")
  // car auf Nicht-Liste → Fehler
  evalErr(t, `(car 5)`)
  evalErr(t, `(cdr 5)`)
}

// --- String-Funktionen ---

func TestPrimitiveStrings(t *testing.T) {
  evalEq(t, `(string-length "hello")`, "5")
  evalEq(t, `(string-length "")`, "0")
  evalEq(t, `(string-append "foo" "bar" "baz")`, `"foobarbaz"`)
  evalEq(t, `(substring "hello" 1 4)`, `"ell"`)
  evalEq(t, `(substring "hello" 0 5)`, `"hello"`)
  evalEq(t, `(string-upcase "abc")`, `"ABC"`)
  evalEq(t, `(string-downcase "ABC")`, `"abc"`)
  evalEq(t, `(number->string 42)`, `"42"`)
  evalEq(t, `(number->string 3.14)`, `"3.14"`)
  evalErr(t, `(string-length 5)`)        // Typfehler: Zahl statt String
  evalErr(t, `(substring "hi" 0 10)`)    // Index außerhalb
  evalErr(t, `(substring "hi" 0)`)       // zu wenig Args
}

func TestPrimitiveStringConvert(t *testing.T) {
  evalEq(t, `(string->number "42")`, "42")
  evalEq(t, `(string->number "3.14")`, "3.14")
  // string->list: String → Liste von Zeichen (seit 0.43.0, vorher Strings)
  evalEq(t, `(string->list "ab")`, `(#\a #\b)`)
  // list->string: umgekehrt; Strings als Elemente sind ein Fehler
  evalEq(t, `(list->string (list #\a #\b))`, `"ab"`)
  evalErr(t, `(list->string (list "a" "b"))`)
  evalEq(t, `(list->string ())`, `""`)
  // Kein stilles "" bei Nicht-Liste oder Dotted-Tail
  evalErr(t, `(list->string 5)`)
  evalErr(t, `(list->string "ab")`)
  evalErr(t, `(list->string (cons "a" "b"))`)
}

func TestPrimitiveStringSearch(t *testing.T) {
  evalEq(t, `(string-contains "hello" "ell")`, "t")   // Atom t
  evalEq(t, `(string-contains "hello" "xyz")`, "()")
  evalEq(t, `(string-replace "foo bar foo" "foo" "X")`, `"X bar X"`)
  evalEq(t, `(string-trim "  hi  ")`, `"hi"`)
}

// mapcar: Primitiv seit 20260730 (war Spezialform). First-class:
// funcall/apply/als Wert übergeben muss funktionieren.
func TestPrimitiveMapcar(t *testing.T) {
  // Basis
  evalEq(t, `(mapcar (lambda (x) (* x x)) (list 1 2 3))`, "(1 4 9)")
  evalEq(t, `(mapcar #'car '((1 2) (3 4)))`, "(1 3)")
  evalEq(t, `(mapcar #'car '())`, "()")
  // First-class: als Wert
  evalEq(t, `(funcall mapcar (lambda (x) (* x 2)) '(1 2 3))`, "(2 4 6)")
  evalEq(t, `(apply mapcar (list #'car '((1 2) (3 4))))`, "(1 3)")
  evalEq(t, `(let ((m mapcar)) (m #'car '((1 2) (3 4))))`, "(1 3)")
  // Mehrere Listen wie CL: Ende bei der kürzesten
  evalEq(t, `(mapcar '+ '(1 2 3) '(10 20))`, "(11 22)")
  evalEq(t, `(mapcar #'list '(1 2) '(a b) '(x y z))`, "((1 a x) (2 b y))")
  evalEq(t, `(mapcar '+ '(1 2) '())`, "()")
  evalEq(t, `(apply mapcar (list '+ '(1 2) '(3 4)))`, "(4 6)")
  evalErr(t, `(mapcar '+ '(1 2) (vector 1 2))`)
  evalErr(t, `(let ((r (list 1 2))) (rplacd (cdr r) r) (mapcar '+ '(1) r))`)
  // Fehlerfall: zu wenige Argumente
  if _, err := evalStr(`(mapcar #'car)`); err == nil {
    t.Error("mapcar mit 1 Argument: Fehler erwartet")
  }
}

// --- gensym / error / memstats ---

func TestPrimitiveGensym(t *testing.T) {
  // gensym erzeugt jedes Mal ein neues, unvergleichliches Symbol
  g1, _ := evalStr(`(gensym)`)
  g2, _ := evalStr(`(gensym)`)
  if g1 == nil || g2 == nil {
    t.Fatal("gensym: nil zurück")
  }
  if g1.String() == g2.String() {
    t.Errorf("gensym nicht eindeutig: %s == %s", g1, g2)
  }
  // gensym-Symbole sind ungleich
  evalEq(t, `(eq (gensym) (gensym))`, "()")
}

// TestPrimitiveGensymArgs: CLHS — (gensym &optional x), x = String (Prefix)
// oder Integer (Suffix). Bug 20260723: Arg wurde mit "keine Argumente
// erwartet" abgelehnt, my-reduce-Makro brach.
func TestPrimitiveGensymArgs(t *testing.T) {
  // String-Prefix
  g, err := evalStr(`(gensym "ACC")`)
  if err != nil {
    t.Fatalf(`(gensym "ACC") Fehler: %v`, err)
  }
  if !strings.HasPrefix(g.String(), "ACC") {
    t.Errorf("Prefix ACC erwartet, got %s", g)
  }
  // Int-Suffix
  g2, err := evalStr(`(gensym 42)`)
  if err != nil {
    t.Fatalf(`(gensym 42) Fehler: %v`, err)
  }
  if !strings.HasSuffix(g2.String(), "42") {
    t.Errorf("Suffix 42 erwartet, got %s", g2)
  }
  // weiterhin eindeutig trotz gleichem Prefix
  evalEq(t, `(eq (gensym "A") (gensym "A"))`, "()")
  // Fehler bei falschem Typ
  if _, err := evalStr(`(gensym '(1 2))`); err == nil {
    t.Error("(gensym '(1 2)) sollte Fehler geben")
  }
}

func TestPrimitiveError(t *testing.T) {
  _, err := evalStr(`(error "boom")`)
  if err == nil {
    t.Fatal(`(error "boom") sollte Fehler geben`)
  }
  // error mit Symbol (nicht nur String)
  _, err2 := evalStr(`(error 'my-err)`)
  if err2 == nil {
    t.Error(`(error 'my-err) sollte Fehler geben`)
  }
}

// (error control args…) formatiert wie (format nil …) (CL); ohne
// Zusatzargumente bleibt der Text unverändert, auch mit ~ darin.
func TestPrimitiveErrorFormat(t *testing.T) {
  cases := []struct{ src, want string }{
    {`(error "x ~a" 5)`, "x 5"},
    {`(error "~a + ~s" 1 "b")`, `1 + "b"`},
    {`(error "100~ ohne Argumente")`, "100~ ohne Argumente"},
    {`(error "~a")`, "~a"},
  }
  for _, c := range cases {
    _, err := evalStr(c.src)
    var le *LispError
    if !errors.As(err, &le) || le.Msg.Type != STRING || le.Msg.Val != c.want {
      t.Errorf("%s: err=%v, will LispError %q", c.src, err, c.want)
    }
  }
  if _, err := evalStr(`(error 'sym 5)`); err == nil || !strings.Contains(err.Error(), "error: ") {
    t.Errorf(`(error 'sym 5): err=%v, will error:-Meldung`, err)
  }
  if _, err := evalStr(`(error "~a ~a" 1)`); err == nil {
    t.Error(`(error "~a ~a" 1) sollte Format-Fehler geben`)
  }
  evalStdlibEq(t, `(handler-case (error "n=~a" 3) (error (c) (lisp-error-msg c)))`, `"n=3"`)
}

func TestPrimitiveMemstats(t *testing.T) {
  got, err := evalStr(`(memstats)`)
  if err != nil {
    t.Fatalf("memstats Fehler: %v", err)
  }
  if got == nil || got.Type != LIST {
    t.Fatalf("memstats = %q, will Liste", got)
  }
  // Assoziationsliste: ((heapalloc . N) ...)
  if got.String() == "()" {
    t.Error("memstats liefert leere Liste")
  }
}

// --- fileio mit TempDir ---

func TestPrimitiveFileIO(t *testing.T) {
  dir := t.TempDir()
  path := filepath.Join(dir, "test.txt")
  // IST: file-write/file-append liefern den Pfad als String zurück (nicht t).
  writtenPath := `"` + path + `"`

  // schreiben
  evalEq(t, `(file-write "`+path+`" "hallo welt")`, writtenPath)
  // existiert?
  evalEq(t, `(file-exists? "`+path+`")`, "t")
  evalEq(t, `(file-exists? "`+path+`/nofile")`, "()")
  // lesen
  evalEq(t, `(file-read "`+path+`")`, `"hallo welt"`)
  // append (liefert ebenfalls Pfad)
  evalEq(t, `(file-append "`+path+`" "!")`, writtenPath)
  evalEq(t, `(file-read "`+path+`")`, `"hallo welt!"`)
  // delete (liefert t)
  evalEq(t, `(file-delete "`+path+`")`, "t")
  evalEq(t, `(file-exists? "`+path+`")`, "()")
  // Lesen nicht existierender Datei → Fehler
  evalErr(t, `(file-read "`+path+`")`)
}

// TestPrimitiveFileIOWritePerm sichert, dass file-write das Verzeichnis
// anlegt/handhabt wie vom Code vorgesehen (IST-Dokumentation).
func TestPrimitiveFileIOWriteFailure(t *testing.T) {
  // Schreiben in nicht existierendes Verzeichnis → Fehler
  evalErr(t, `(file-write "/nonexistent_dir_xyz/file.txt" "x")`)
  // Vermeide Datei-Leck: nothing to clean (write failed)
  _ = os.Remove("/nonexistent_dir_xyz/file.txt")
}

// TestPrimitivePrintReturnValue sichert, dass print/println das letzte
// Argument zurückgeben, damit der REPL nicht `()` hinter die Ausgabe druckt.
func TestPrimitivePrintReturnValue(t *testing.T) {
  evalEq(t, `(print "hello")`, `"hello"`)
  evalEq(t, `(println 1 2 3)`, "3")
  evalEq(t, `(print)`, "()")
}

func TestEnvSymbols(t *testing.T) {
	env := BaseEnv()
	result, err := Eval(mustRead(t, "(env-symbols)"), env)
	if err != nil {
		t.Fatalf("(env-symbols): %v", err)
	}
	names := map[string]bool{}
	for _, c := range CellToSlice(result) {
		if c.Type != STRING {
			t.Fatalf("env-symbols: String erwartet, got %v", c.Type)
		}
		names[c.Val] = true
	}
	if len(names) < 10 {
		t.Fatalf("env-symbols: zu wenige Symbole (%d), BaseEnv() liefert deutlich mehr", len(names))
	}
	for _, want := range []string{"car", "cons", "print", "+"} {
		if !names[want] {
			t.Errorf("env-symbols: erwartetes Symbol %q fehlt", want)
		}
	}
}

// read: leere Eingabe (nur Leerraum/Kommentar) ist end-of-file, nicht ().
func TestReadEOF(t *testing.T) {
  evalEq(t, `(read "()")`, "()")
  evalEq(t, `(read "nil")`, "()")
  for _, src := range []string{`(read "")`, `(read "   ")`, `(read "; nur kommentar")`} {
    _, err := evalStr(src)
    if err == nil || !strings.Contains(err.Error(), "end-of-file") {
      t.Errorf("eval(%q) = %v, want end-of-file", src, err)
    }
  }
}

// string-trim mit Zeichenmenge (CL): Menge als String, Liste oder Vektor
// von Zeichen; Zeichen nach Runen, Innen bleibt, Sonderzeichen wörtlich.
func TestStringTrimZeichenmenge(t *testing.T) {
  evalEq(t, `(string-trim "  hi  ")`, `"hi"`)
  evalEq(t, `(string-trim "xy" "xxaybyy")`, `"ayb"`)
  evalEq(t, `(string-trim '(#\x #\y) "xxaybyy")`, `"ayb"`)
  evalEq(t, `(string-trim #(#\x #\y) "xxaybyy")`, `"ayb"`)
  evalEq(t, `(string-trim "" "  ab ")`, `"  ab "`)
  evalEq(t, `(string-trim '() "  ab ")`, `"  ab "`)
  evalEq(t, `(string-trim "ab" "abba")`, `""`)
  evalEq(t, `(string-trim "-" "--a-b--")`, `"a-b"`)
  evalEq(t, `(string-trim "ä" "ääbcä")`, `"bc"`)
  evalEq(t, `(string-trim '(#\ä) "äxä")`, `"x"`)
  evalEq(t, `(string-trim "]-^" "]-^a-b^]")`, `"a-b"`)
  evalEq(t, `(string-trim "[]" "]x[")`, `"x"`)
  evalEq(t, `(string-trim "^" "a^b")`, `"a^b"`)
  evalEq(t, `(string-trim "^" "^^")`, `""`)
  evalErrText(t, `(string-trim '(1 2) "ab")`, "string-trim:")
  evalErrText(t, `(string-trim '(#\a "b") "ab")`, "string-trim:")
  evalErrText(t, `(string-trim #(#\a 1) "ab")`, "string-trim:")
  evalErrText(t, `(string-trim '(#\a . #\b) "ab")`, "string-trim:")
  evalErrText(t, `(string-trim 5 "ab")`, "string-trim:")
  evalErrText(t, `(string-trim "ab" 5)`, "string-trim:")
  evalErrText(t, `(string-trim "ab" '(#\a))`, "string-trim:")
  evalErrText(t, `(let ((r (list #\a #\b))) (rplacd (cdr r) r) (string-trim r "ab"))`, "string-trim:")
  evalErr(t, `(string-trim "a" "b" "c")`)
}
