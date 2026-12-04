//**********************************************************************
//  cli/cli_test.go  - GoLisp -e Expression Tests
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260711
//**********************************************************************

package cli

import (
  "bytes"
  "errors"
  "io"
  "os"
  "strings"
  "testing"

  "golisp2/src/lib"
)

func TestRunExpressionSingleFormPrintsResult(t *testing.T) {
  var out bytes.Buffer
  var errOut bytes.Buffer
  env := lib.BaseEnv()
  lib.SetOutputWriter(func(s string) error { _, err := out.WriteString(s); return err })
  defer lib.ResetOutputWriter()

  code := runExpression("(+ 1 2)", env, &out, &errOut)

  if code != 0 {
    t.Fatalf("runExpression exit code = %d, want 0", code)
  }
  if errOut.Len() != 0 {
    t.Fatalf("unexpected stderr: %q", errOut.String())
  }
  if got := out.String(); got != "3\n" {
    t.Fatalf("stdout = %q, want %q", got, "3\n")
  }
}

func TestRunExpressionSingleSideEffectFormPrintsReturnValue(t *testing.T) {
  var out bytes.Buffer
  var errOut bytes.Buffer
  env := lib.BaseEnv()
  lib.SetOutputWriter(func(s string) error { _, err := out.WriteString(s); return err })
  defer lib.ResetOutputWriter()

  code := runExpression(`(println "a")`, env, &out, &errOut)

  if code != 0 {
    t.Fatalf("runExpression exit code = %d, want 0", code)
  }
  if errOut.Len() != 0 {
    t.Fatalf("unexpected stderr: %q", errOut.String())
  }
  // Die Form hat selbst ausgegeben → Wert nicht noch einmal drucken
  if got := out.String(); got != "\"a\"\n" {
    t.Fatalf("stdout = %q, want %q", got, "\"a\"\n")
  }
}

func TestRunExpressionOutputSuppressesValue(t *testing.T) {
  var out bytes.Buffer
  var errOut bytes.Buffer
  env := lib.BaseEnv()
  lib.SetOutputWriter(func(s string) error { _, err := out.WriteString(s); return err })
  defer lib.ResetOutputWriter()

  if code := runExpression(`(begin (println "x") 42)`, env, &out, &errOut); code != 0 {
    t.Fatalf("exit code = %d, stderr %q", code, errOut.String())
  }
  if got := out.String(); got != "\"x\"\n" {
    t.Fatalf("stdout = %q, want nur die Ausgabe", got)
  }
  // stderr-Ausgabe zählt nicht als Ausgabe: Wert erscheint
  out.Reset()
  lib.SetErrorWriter(func(s string) error { return nil })
  defer lib.ResetErrorWriter()
  if code := runExpression(`(begin (err-write "w") 7)`, env, &out, &errOut); code != 0 {
    t.Fatalf("exit code = %d, stderr %q", code, errOut.String())
  }
  if got := out.String(); got != "7\n" {
    t.Fatalf("stdout = %q, want %q", got, "7\n")
  }
}

func TestRunExpressionMultiFormSuppressesFinalResult(t *testing.T) {
  var out bytes.Buffer
  var errOut bytes.Buffer
  env := lib.BaseEnv()
  lib.SetOutputWriter(func(s string) error { _, err := out.WriteString(s); return err })
  defer lib.ResetOutputWriter()

  code := runExpression("(println \"a\") (println \"b\")", env, &out, &errOut)

  if code != 0 {
    t.Fatalf("runExpression exit code = %d, want 0", code)
  }
  if errOut.Len() != 0 {
    t.Fatalf("unexpected stderr: %q", errOut.String())
  }

  lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
  if len(lines) != 2 || lines[0] != `"a"` || lines[1] != `"b"` {
    t.Fatalf("stdout = %q, want \"\\\"a\\\"\\n\\\"b\\\"\\n\"", out.String())
  }
}

func TestRunExpressionParseError(t *testing.T) {
  var out bytes.Buffer
  var errOut bytes.Buffer
  env := lib.BaseEnv()

  code := runExpression("(+ 1 2", env, &out, &errOut)

  if code != 1 {
    t.Fatalf("runExpression exit code = %d, want 1", code)
  }
  if errOut.Len() == 0 {
    t.Fatalf("expected stderr output, got none")
  }
  if !strings.Contains(errOut.String(), "ERR read:") {
    t.Fatalf("stderr = %q, want it to contain 'ERR read:'", errOut.String())
  }
}

func TestRunExpressionEvalError(t *testing.T) {
  var out bytes.Buffer
  var errOut bytes.Buffer
  env := lib.BaseEnv()

  code := runExpression("(error 'x)", env, &out, &errOut)

  if code != 1 {
    t.Fatalf("runExpression exit code = %d, want 1", code)
  }
  if errOut.Len() == 0 {
    t.Fatalf("expected stderr output, got none")
  }
  if !strings.Contains(errOut.String(), "ERR:") {
    t.Fatalf("stderr = %q, want it to contain 'ERR:'", errOut.String())
  }
}

func TestRunExtensionIsCalled(t *testing.T) {
  var out, errOut bytes.Buffer
  ext := func(env *lib.Env) error {
    return env.Set("ext-wert", lib.MakeInt(42))
  }
  code := run([]string{"-e", "ext-wert"}, &out, &errOut, ext)
  if code != 0 {
    t.Fatalf("code = %d, stderr = %q", code, errOut.String())
  }
  if got := out.String(); got != "42\n" {
    t.Fatalf("stdout = %q, want %q", got, "42\n")
  }
}

func TestRunExtensionErrorExits1(t *testing.T) {
  var out, errOut bytes.Buffer
  ext := func(env *lib.Env) error { return errors.New("kaputt") }
  code := run([]string{"-e", "1"}, &out, &errOut, ext)
  if code != 1 {
    t.Fatalf("code = %d, want 1", code)
  }
  if !strings.Contains(errOut.String(), "kaputt") {
    t.Fatalf("stderr = %q, want 'kaputt'", errOut.String())
  }
}

func TestRunBadFlagExits2(t *testing.T) {
  var out, errOut bytes.Buffer
  if code := run([]string{"--gibtsnicht"}, &out, &errOut); code != 2 {
    t.Fatalf("code = %d, want 2", code)
  }
}

func TestRunEvalErrorExits1(t *testing.T) {
  var out, errOut bytes.Buffer
  if code := run([]string{"-e", "(error \"x\")"}, &out, &errOut); code != 1 {
    t.Fatalf("code = %d, want 1", code)
  }
}

func TestRunHelpExits0(t *testing.T) {
  var out, errOut bytes.Buffer
  if code := run([]string{"-h"}, &out, &errOut); code != 0 {
    t.Fatalf("code = %d, want 0, stderr = %q", code, errOut.String())
  }
}

func TestRunVersionFlag(t *testing.T) {
  for _, flagName := range []string{"-version", "--version"} {
    var out, errOut bytes.Buffer
    code := run([]string{flagName}, &out, &errOut)
    if code != 0 {
      t.Fatalf("%s: exit code = %d, want 0", flagName, code)
    }
    want := lib.VersionText("golisp2") + "\n"
    if out.String() != want {
      t.Fatalf("%s: stdout = %q, want %q", flagName, out.String(), want)
    }
  }
}

// Der Selbsttest (-t) zählt Fehler einzelner Zeilen mit: ein scheiterndes
// assert= in einer geladenen Testdatei blieb sonst unbemerkt (Exit 0).
func TestSelftestZaehltFehler(t *testing.T) {
  env := lib.BaseEnv()
  if got := test(env, "(+ 1 2)"); got != 0 {
    t.Errorf("fehlerfreie Form zählt %d, want 0", got)
  }
  if got := test(env, "(car 5)"); got != 1 {
    t.Errorf("scheiternde Form zählt %d, want 1", got)
  }
}

// runStdinMit füttert runStdin über Pipes und liefert stderr.
func runStdinMit(t *testing.T, eingabe string) string {
  t.Helper()
  inR, inW, err := os.Pipe()
  if err != nil { t.Fatal(err) }
  errR, errW, err := os.Pipe()
  if err != nil { t.Fatal(err) }
  altIn, altErr := os.Stdin, os.Stderr
  os.Stdin, os.Stderr = inR, errW
  defer func() { os.Stdin, os.Stderr = altIn, altErr }()
  inW.WriteString(eingabe)
  inW.Close()
  runStdin(lib.BaseEnv())
  errW.Close()
  b, _ := io.ReadAll(errR)
  return string(b)
}

// Zeilennummern zählen über die ganze stdin-Eingabe, nicht pro Block.
func TestRunStdinZeilenUeberGanzeEingabe(t *testing.T) {
  if got := runStdinMit(t, "(print 1)\n)"); !strings.Contains(got, "in Zeile 2") {
    t.Errorf("Reader-Fehler: stderr = %q, want Zeile 2", got)
  }
  if got := runStdinMit(t, "\n\n(print 1)\n)"); !strings.Contains(got, "in Zeile 4") {
    t.Errorf("führende Leerzeilen: stderr = %q, want Zeile 4", got)
  }
  if got := runStdinMit(t, "(print 1)\n\n(print 2)\n\n(car 5)\n"); !strings.Contains(got, "in Zeile 5:") {
    t.Errorf("Laufzeitfehler: stderr = %q, want Zeile 5", got)
  }
}

// #\( #\) #\" sind Zeichen, keine Klammern oder Stringgrenzen.
func TestCountParensZeichen(t *testing.T) {
  for _, s := range []string{`(list #\( #\))`, `(list #\" "a")`, `(list #\\ #\()`, `(eql #\a #\a)`, `(list "#\(")`} {
    if n := countParens(s); n != 0 {
      t.Errorf("countParens(%q) = %d, want 0", s, n)
    }
  }
}

// Charakterisierung: IST von countParens, Kommentar = Abweichung vom Reader.
func TestCountParensIst(t *testing.T) {
  for _, f := range []struct {
    s string
    n int
  }{
    {"(a ; (\n)", 1},              // Reader: 0 — ( im Kommentar gezählt
    {"(a ; )\n b)", -1},           // Reader: 0 — ) im Kommentar gezählt
    {"; \"\n(a\n", 0},             // Reader: 1 — " im Kommentar öffnet String
    {"(a ; x\n (b))", 0},          // Reader: 0
    {"#!/bin/x (\n(a)", 1},        // Reader: 0 — Shebang ist Kommentar
    {"\"abc", 0},                  // Reader: offen (ungeschlossener String)
    {"(list a#\\()", 0},           // Reader: 1 — a#\ ist ein Atom, ( öffnet
    {`"\""`, 0},                   // Reader: 0
    {`(list #\( #\) #\" #\;)`, 0}, // Reader: 0
  } {
    if n := countParens(f.s); n != f.n {
      t.Errorf("countParens(%q) = %d, IST %d", f.s, n, f.n)
    }
  }
}
