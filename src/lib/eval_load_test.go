//**********************************************************************
//  lib/eval_load_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260624
//**********************************************************************

package lib

import (
  "os"
  "path/filepath"
  "strings"
  "testing"
)

func TestLoadStampsSrcFile(t *testing.T) {
  dir := t.TempDir()
  path := filepath.Join(dir, "src.lisp")
  if err := os.WriteFile(path, []byte("(defun h () 1)\n"), 0644); err != nil {
    t.Fatalf("write: %v", err)
  }
  env := BaseEnv()
  if _, err := LoadString(`(load "`+path+`")`, env); err != nil {
    t.Fatalf("load: %v", err)
  }
  loc, ok := LookupDefinition("h")
  if !ok {
    t.Fatalf("Definition h nicht registriert")
  }
  if loc.File != path {
    t.Fatalf("SrcFile = %q erwartet, got %q", path, loc.File)
  }
  if loc.Line != 1 {
    t.Fatalf("SrcLine = 1 erwartet, got %d", loc.Line)
  }
}

// Relative Load-Pfade muessen zu absoluten SrcFile-Pfaden aufgeloest werden,
// damit SLIME M-. die Datei findet unabhaengig vom Emacs default-directory.
func TestLoadRelativePathAbsoluteSrcFile(t *testing.T) {
  ClearDefinitions()
  dir := t.TempDir()
  absFile := filepath.Join(dir, "rel.lisp")
  if err := os.WriteFile(absFile, []byte("(defun rel-fn () 1)\n"), 0644); err != nil {
    t.Fatalf("write: %v", err)
  }
  // CWD auf das Temp-Verzeichnis setzen, damit der relative Pfad greift.
  wd, err := os.Getwd()
  if err != nil {
    t.Fatalf("getwd: %v", err)
  }
  if err := os.Chdir(dir); err != nil {
    t.Fatalf("chdir: %v", err)
  }
  defer os.Chdir(wd)
  env := BaseEnv()
  if _, err := LoadString(`(load "rel.lisp")`, env); err != nil {
    t.Fatalf("load: %v", err)
  }
  loc, ok := LookupDefinition("rel-fn")
  if !ok {
    t.Fatalf("rel-fn nicht registriert")
  }
  if !filepath.IsAbs(loc.File) {
    t.Fatalf("SrcFile absolut erwartet, got %q", loc.File)
  }
  if loc.File != absFile {
    t.Fatalf("SrcFile = %q erwartet, got %q", absFile, loc.File)
  }
}

func TestDefunRegistersLocation(t *testing.T) {
  ClearDefinitions()
  env := BaseEnv()
  src := "(defun sq (x) (* x x))"
  form, err := Read(src)
  if err != nil {
    t.Fatalf("read: %v", err)
  }
  form.SetSrcFile("/test.lisp")
  form.SrcLine = 3
  if _, err := Eval(form, env); err != nil {
    t.Fatalf("eval: %v", err)
  }
  loc, ok := LookupDefinition("sq")
  if !ok {
    t.Fatalf("sq nicht registriert")
  }
  if loc.File != "/test.lisp" || loc.Line != 3 {
    t.Fatalf("got %+v", loc)
  }
}

// Leere Quelle (leer, nur Leerraum, nur Kommentar) → (), nie rohes Go-nil
// (sonst panic in handler-case/pair?, golisp2-fehler.md L1).
func TestLoadLeereQuelleIstNil(t *testing.T) {
  dir := t.TempDir()
  for _, inhalt := range []string{"", "  \n\t", "; nur Kommentar\n"} {
    path := filepath.Join(dir, "leer.lisp")
    if err := os.WriteFile(path, []byte(inhalt), 0644); err != nil {
      t.Fatalf("write: %v", err)
    }
    env := BaseEnv()
    if err := LoadStdlib(env); err != nil {
      t.Fatalf("stdlib: %v", err)
    }
    res, err := LoadString(`(handler-case (list (load "`+path+`")) (error (e) "err"))`, env)
    if err != nil || res == nil || res.String() != "(())" {
      t.Fatalf("load %q: got %v, %v; erwartet (())", inhalt, res, err)
    }
    if res, err = LoadString(inhalt, env); err != nil || res != MakeNil() {
      t.Fatalf("LoadString %q: got %v, %v; erwartet NIL", inhalt, res, err)
    }
  }
}

// Führende Leerzeilen zählen für den Fehlerort — in Dateien (load) wie in
// eingebetteten Quellen (LoadString: Stdlib, swank.lisp).
func TestLoadFuehrendeLeerzeilenZaehlen(t *testing.T) {
  path := filepath.Join(t.TempDir(), "z.lisp")
  if err := os.WriteFile(path, []byte("\n\n\n(print 1)\n(car 5)\n"), 0644); err != nil {
    t.Fatalf("write: %v", err)
  }
  _, err := LoadString(`(load "`+path+`")`, BaseEnv())
  if got := ErrorTrace(err); !strings.Contains(got, path+":5:") {
    t.Errorf("load: Fehlerort = %q, want %s:5", got, path)
  }

  _, err = LoadString("\n\n\n(print 1)\n(car 5)\n", BaseEnv())
  if got := ErrorTrace(err); !strings.Contains(got, "Zeile 5:") {
    t.Errorf("LoadString: Fehlerort = %q, want Zeile 5", got)
  }
}

// read zählt führende Leerzeilen mit; leere Eingabe bleibt end-of-file.
func TestReadFuehrendeLeerzeilenZaehlen(t *testing.T) {
  env := BaseEnv()
  _, err := LoadString(`(read "\n\n)")`, env)
  if err == nil || !strings.Contains(err.Error(), "Zeile 3") {
    t.Errorf(`(read "\n\n)"): err = %v, want Zeile 3`, err)
  }
  c, err := Read("\n\n(car 5)")
  if err != nil || c.SrcLine != 3 {
    t.Errorf("Read: SrcLine = %v (err %v), want 3", c, err)
  }
  for _, s := range []string{`""`, `"  \n "`} {
    _, err := LoadString(`(read `+s+`)`, env)
    if err == nil || !strings.Contains(err.Error(), "read: end-of-file") {
      t.Errorf("(read %s): err = %v, want end-of-file", s, err)
    }
  }
}
