//**********************************************************************
//  lib/libpath_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5-6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261224
//**********************************************************************
// Tests für die Library-Orte (Design 20261224): wer dort sucht, wer nicht,
// und in welcher Reihenfolge. Nur eigene Verzeichnisse, keine Systemorte.
//**********************************************************************

package lib

import (
  "os"
  "path/filepath"
  "reflect"
  "strings"
  "testing"
)

// libPathSetup wechselt in ein leeres Projektverzeichnis und ersetzt die
// prozessweite Ortsliste durch n leere Verzeichnisse, beides bis Testende.
func libPathSetup(t *testing.T, n int) (projekt string, orte []string) {
  t.Helper()
  projekt = t.TempDir()
  t.Chdir(projekt)
  for i := 0; i < n; i++ {
    orte = append(orte, t.TempDir())
  }
  altePfade := getLibrarySearchPaths()
  librarySearchPaths = orte
  workingDirectoryMu.Lock()
  altesWd := workingDirectory
  workingDirectory = ""
  workingDirectoryMu.Unlock()
  t.Cleanup(func() {
    librarySearchPaths = altePfade
    workingDirectoryMu.Lock()
    workingDirectory = altesWd
    workingDirectoryMu.Unlock()
  })
  return projekt, orte
}

func libEval(t *testing.T, env *Env, src string) string {
  t.Helper()
  res, err := LoadString(src, env)
  if err != nil { t.Fatalf("%s: %v", src, err) }
  return res.String()
}

func TestLibPathListe(t *testing.T) {
  t.Setenv("GOLISP_PATH", "/eigen/a::/eigen/b")
  want := []string{"/eigen/a", "/eigen/b", "/usr/local/lib/golisp2", "/usr/lib/golisp2"}
  if got := initLibrarySearchPaths(); !reflect.DeepEqual(got, want) {
    t.Fatalf("mit GOLISP_PATH: %v, want %v", got, want)
  }
  t.Setenv("GOLISP_PATH", "")
  if got := initLibrarySearchPaths(); !reflect.DeepEqual(got, want[2:]) {
    t.Fatalf("ohne GOLISP_PATH: %v, want %v", got, want[2:])
  }
}

func TestLibPathReihenfolge(t *testing.T) {
  projekt, _ := libPathSetup(t, 0)
  wd := t.TempDir()
  workingDirectory = wd
  // stehen für GOLISP_PATH, /usr/local/lib/golisp2, /usr/lib/golisp2
  orte := []string{t.TempDir(), t.TempDir(), t.TempDir()}
  for _, dir := range append([]string{wd, projekt}, orte...) {
    writeScript(t, dir, "x.lisp", "1")
  }
  // Von vorn nach hinten löschen: jede Stufe muss einmal gewinnen.
  for _, want := range []string{
    filepath.Join(wd, "x.lisp"), "x.lisp", filepath.Join(orte[0], "x.lisp"),
    filepath.Join(orte[1], "x.lisp"), filepath.Join(orte[2], "x.lisp"),
  } {
    got, err := resolveLibPathIn("x.lisp", orte)
    if err != nil || got != want { t.Fatalf("got %q (%v), want %q", got, err, want) }
    if err := os.Remove(want); err != nil { t.Fatal(err) }
  }
  if got, err := resolveLibPathIn("x.lisp", orte); err == nil {
    t.Fatalf("nirgends vorhanden, aber gefunden: %q", got)
  }
}

func TestLibPathDateifunktionenSuchenNicht(t *testing.T) {
  _, orte := libPathSetup(t, 1)
  datei := writeScript(t, orte[0], "nur-lib.txt", "daten")
  if err := os.Mkdir(filepath.Join(orte[0], "unter"), 0755); err != nil { t.Fatal(err) }
  env := BaseEnv()

  if got := libEval(t, env, `(file-exists? "nur-lib.txt")`); got != "()" {
    t.Errorf("file-exists? = %s, want ()", got)
  }
  for _, src := range []string{
    `(file-read "nur-lib.txt")`, `(directory-files "unter")`, `(file-delete "nur-lib.txt")`,
  } {
    if res, err := LoadString(src, env); err == nil {
      t.Errorf("%s = %s, want Fehler", src, res)
    }
  }
  if _, err := os.Stat(datei); err != nil { t.Fatalf("Library-Datei gelöscht: %v", err) }
}

func TestLibPathLoadUndVerwandte(t *testing.T) {
  _, orte := libPathSetup(t, 1)
  datei := writeScript(t, orte[0], "lp-lib.lisp",
    "(setq lp-zaehler (+ 1 (if (bound? 'lp-zaehler) lp-zaehler 0)))\n(defun lp-fn () 42)\n")
  env := scriptEnv(t)

  if got := libEval(t, env, `(get-file-path "lp-lib.lisp")`); got != `"`+datei+`"` {
    t.Fatalf("get-file-path = %s, want %q", got, datei)
  }
  libEval(t, env, `(define lp-zaehler 0)
    (defsystem lp-sys :components ("lp-lib.lisp"))
    (load-system 'lp-sys)
    (load-system 'lp-sys)`)
  if got := libEval(t, env, `(list lp-zaehler (lp-fn))`); got != "(1 42)" {
    t.Fatalf("load-system zweimal = %s, want (1 42)", got)
  }
  if got := libEval(t, env, `(member 'lp-fn (defined-in "lp-lib.lisp"))`); got == "()" {
    t.Fatal("defined-in kennt lp-fn nicht")
  }
  libEval(t, env, `(load "lp-lib.lisp")`)
  if got := libEval(t, env, `lp-zaehler`); got != "2" {
    t.Fatalf("load: Zähler = %s, want 2", got)
  }
}

func TestLibPathHauptprogrammSuchtNicht(t *testing.T) {
  projekt, orte := libPathSetup(t, 1)
  writeScript(t, orte[0], "prog.lisp", "(defmain () 0)")
  code, _, _, err := RunScript("prog.lisp", nil, scriptEnv(t))
  if code != 1 || err == nil || !strings.HasPrefix(err.Error(), "load: 'prog.lisp' nicht gefunden") {
    t.Fatalf("code=%d err=%v, want 1 und load-Fehler", code, err)
  }
  if strings.Contains(err.Error(), orte[0]) {
    t.Fatalf("Meldung nennt einen Ort, der nicht durchsucht wurde: %v", err)
  }

  // Aus dem Hauptprogramm heraus findet load die Bibliothek.
  writeScript(t, orte[0], "lp-teil.lisp", "(define lp-wert 7)")
  writeScript(t, projekt, "main.lisp", `(load "lp-teil.lisp") (defmain () lp-wert)`)
  code, _, _, err = RunScript("main.lisp", nil, scriptEnv(t))
  if err != nil || code != 7 { t.Fatalf("code=%d err=%v, want 7", code, err) }
}

func TestLibPathVerzeichnisBibliothek(t *testing.T) {
  projekt, orte := libPathSetup(t, 1)
  name := filepath.Join(orte[0], "lpname")
  if err := os.Mkdir(name, 0755); err != nil { t.Fatal(err) }
  writeScript(t, orte[0], "lpname.lisp", `(load "lpname/teil.lisp")`)
  writeScript(t, name, "teil.lisp",
    `(define lp-quelle (file-read (get-file-path "lpname/daten.txt")))`)
  writeScript(t, name, "daten.txt", "library")
  writeScript(t, projekt, "teil.lisp", `(define lp-quelle "projekt")`)

  if got := libEval(t, BaseEnv(), `(load "lpname.lisp") lp-quelle`); got != `"library"` {
    t.Fatalf("lp-quelle = %s, want \"library\"", got)
  }
}

func TestLibPathFehlermeldung(t *testing.T) {
  _, orte := libPathSetup(t, 2)
  env := BaseEnv()
  _, err := LoadString(`(load "fehlt.lisp")`, env)
  want := "load: 'fehlt.lisp' nicht gefunden – auch nicht in " + orte[0] + ", " + orte[1]
  if err == nil || !strings.HasSuffix(err.Error(), want) {
    t.Fatalf("err = %v, want %q", err, want)
  }

  abs := filepath.Join(t.TempDir(), "fehlt.lisp")
  _, err = LoadString(`(load "`+abs+`")`, env)
  if err == nil || !strings.HasSuffix(err.Error(), "load: '"+abs+"' nicht gefunden") {
    t.Fatalf("absolut: err = %v, darf keine Library-Orte nennen", err)
  }
}
