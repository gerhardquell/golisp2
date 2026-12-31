//**********************************************************************
//  lib/fileio_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : kimi
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260715
//**********************************************************************

package lib

import (
  "os"
  "path/filepath"
  "strings"
  "testing"
)

func TestWorkingDirectory(t *testing.T) {
  wd, err := os.Getwd()
  if err != nil { t.Fatalf("getwd: %v", err) }
  defer os.Chdir(wd)

  // projekt simuliert das Verzeichnis, aus dem heraus gearbeitet wird;
  // cwd ist ein anderes Verzeichnis (SWANK-Szenario).
  projekt := t.TempDir()
  cwd := t.TempDir()
  if err := os.WriteFile(filepath.Join(projekt, "config.txt"), []byte("ok"), 0644); err != nil {
    t.Fatalf("write config: %v", err)
  }
  if err := os.WriteFile(filepath.Join(projekt, "module.lisp"), []byte("(define module-loaded t)\n"), 0644); err != nil {
    t.Fatalf("write module: %v", err)
  }
  if err := os.Chdir(cwd); err != nil { t.Fatalf("chdir: %v", err) }

  // Globalen Zustand am Ende wiederherstellen.
  workingDirectoryMu.Lock()
  oldDir := workingDirectory
  workingDirectoryMu.Unlock()
  defer func() {
    workingDirectoryMu.Lock()
    workingDirectory = oldDir
    workingDirectoryMu.Unlock()
  }()

  env := BaseEnv()

  // Ohne gesetztes working-directory: get → Prozess-Verzeichnis
  prozessDir, _ := os.Getwd()
  got, err := LoadString(`(get-working-directory)`, env)
  if err != nil { t.Fatalf("get leer: %v", err) }
  if got.Type != STRING || got.Val != prozessDir {
    t.Fatalf("get-working-directory = %q erwartet, got %s", prozessDir, got)
  }

  // Nicht existierendes Verzeichnis → Fehler
  if _, err := LoadString(`(set-working-directory "/gibts/nicht")`, env); err == nil {
    t.Fatalf("set-working-directory mit ungültigem Pfad: Fehler erwartet")
  }

  // Setzen + Zurücklesen
  if _, err := LoadString(`(set-working-directory "`+projekt+`")`, env); err != nil {
    t.Fatalf("set: %v", err)
  }
  got, err = LoadString(`(get-working-directory)`, env)
  if err != nil { t.Fatalf("get: %v", err) }
  if got.Type != STRING || got.Val != projekt {
    t.Fatalf("get-working-directory = %q erwartet, got %q", projekt, got.Val)
  }

  // file-read über working-directory
  got, err = LoadString(`(file-read "config.txt")`, env)
  if err != nil { t.Fatalf("file-read: %v", err) }
  if got.Type != STRING || got.Val != "ok" {
    t.Fatalf("file-read = %q erwartet, got %q", "ok", got.Val)
  }

  // file-exists? über working-directory
  got, err = LoadString(`(file-exists? "config.txt")`, env)
  if err != nil { t.Fatalf("file-exists?: %v", err) }
  if got.Type != ATOM || got.Val != "t" {
    t.Fatalf("file-exists? = t erwartet, got %s", got)
  }

  // get-file-path über working-directory
  want := filepath.Join(projekt, "config.txt")
  got, err = LoadString(`(get-file-path "config.txt")`, env)
  if err != nil { t.Fatalf("get-file-path: %v", err) }
  if got.Type != STRING || got.Val != want {
    t.Fatalf("get-file-path = %q erwartet, got %q", want, got.Val)
  }

  // load über working-directory
  if _, err := LoadString(`(load "module.lisp")`, env); err != nil {
    t.Fatalf("load: %v", err)
  }
  got, err = LoadString(`module-loaded`, env)
  if err != nil { t.Fatalf("module-loaded: %v", err) }
  if got.Type != ATOM || got.Val != "t" {
    t.Fatalf("module-loaded = t erwartet, got %s", got)
  }

  // file-write schreibt ins working-directory, nicht ins Prozess-cwd
  if _, err := LoadString(`(file-write "neu.txt" "inhalt")`, env); err != nil {
    t.Fatalf("file-write: %v", err)
  }
  data, err := os.ReadFile(filepath.Join(projekt, "neu.txt"))
  if err != nil || string(data) != "inhalt" {
    t.Fatalf("file-write landete nicht im working-directory: %v", err)
  }
  if _, err := os.Stat(filepath.Join(cwd, "neu.txt")); err == nil {
    t.Fatalf("file-write schrieb ins Prozess-cwd — darf nicht sein")
  }

  // file-append hängt an (über working-directory)
  if _, err := LoadString(`(file-append "neu.txt" "-plus")`, env); err != nil {
    t.Fatalf("file-append: %v", err)
  }
  data, err = os.ReadFile(filepath.Join(projekt, "neu.txt"))
  if err != nil || string(data) != "inhalt-plus" {
    t.Fatalf("file-append = %q erwartet, got %q (%v)", "inhalt-plus", data, err)
  }

  // file-delete über working-directory
  if _, err := LoadString(`(file-delete "neu.txt")`, env); err != nil {
    t.Fatalf("file-delete: %v", err)
  }
  if _, err := os.Stat(filepath.Join(projekt, "neu.txt")); err == nil {
    t.Fatalf("file-delete: Datei existiert noch")
  }

  // working-directory gewinnt vor Prozess-cwd beim Lesen
  if err := os.WriteFile(filepath.Join(cwd, "config.txt"), []byte("cwd"), 0644); err != nil {
    t.Fatalf("write cwd config: %v", err)
  }
  got, err = LoadString(`(file-read "config.txt")`, env)
  if err != nil { t.Fatalf("file-read cwd: %v", err) }
  if got.Val != "ok" {
    t.Fatalf("working-directory sollte cwd schlagen: %q erwartet, got %q", "ok", got.Val)
  }

  // Zurücksetzen mit leerem String → cwd-Datei wird gefunden
  if _, err := LoadString(`(set-working-directory "")`, env); err != nil {
    t.Fatalf("reset: %v", err)
  }
  got, err = LoadString(`(file-read "config.txt")`, env)
  if err != nil { t.Fatalf("file-read nach reset: %v", err) }
  if got.Val != "cwd" {
    t.Fatalf("nach reset cwd-Datei erwartet: %q, got %q", "cwd", got.Val)
  }

  // Absoluter Pfad geht immer direkt
  abs := filepath.Join(projekt, "config.txt")
  got, err = LoadString(`(get-file-path "`+abs+`")`, env)
  if err != nil { t.Fatalf("get-file-path abs: %v", err) }
  if got.Type != STRING || got.Val != abs {
    t.Fatalf("get-file-path = %q erwartet, got %q", abs, got.Val)
  }
}

func TestSysStreams(t *testing.T) {
  env := BaseEnv()

  // stdin simulieren
  SetStdinReader(strings.NewReader("zeile1\nzeile2\nrest ohne newline"))
  defer ResetStdinReader()

  // gets liest zeilenweise, teilt den Reader mit slurp/file-read
  got, err := LoadString(`(gets)`, env)
  if err != nil { t.Fatalf("gets 1: %v", err) }
  if got.Type != STRING || got.Val != "zeile1" {
    t.Fatalf("gets = %q erwartet, got %q", "zeile1", got.Val)
  }
  got, err = LoadString(`(gets)`, env)
  if err != nil { t.Fatalf("gets 2: %v", err) }
  if got.Val != "zeile2" {
    t.Fatalf("gets = %q erwartet, got %q", "zeile2", got.Val)
  }

  // slurp liest den Rest bis EOF (Puffer geteilt — nichts verloren)
  got, err = LoadString(`(slurp)`, env)
  if err != nil { t.Fatalf("slurp: %v", err) }
  if got.Val != "rest ohne newline" {
    t.Fatalf("slurp = %q erwartet, got %q", "rest ohne newline", got.Val)
  }

  // file-read "sys-stdin" nach EOF der simulierten Quelle: neu befüllen
  SetStdinReader(strings.NewReader("alles\n"))
  got, err = LoadString(`(file-read "sys-stdin")`, env)
  if err != nil { t.Fatalf("file-read sys-stdin: %v", err) }
  if got.Val != "alles\n" {
    t.Fatalf("file-read sys-stdin = %q erwartet, got %q", "alles\n", got.Val)
  }

  // stdout/stderr abfangen
  var outBuf, errBuf strings.Builder
  SetOutputWriter(func(s string) error { outBuf.WriteString(s); return nil })
  SetErrorWriter(func(s string) error { errBuf.WriteString(s); return nil })
  defer ResetOutputWriter()
  defer ResetErrorWriter()

  if _, err := LoadString(`(file-write "sys-stdout" "hallo" " " "welt")`, env); err != nil {
    t.Fatalf("file-write sys-stdout: %v", err)
  }
  if outBuf.String() != "hallo welt" {
    t.Fatalf("sys-stdout = %q erwartet, got %q", "hallo welt", outBuf.String())
  }

  if _, err := LoadString(`(file-append "sys-stderr" "fehler!")`, env); err != nil {
    t.Fatalf("file-append sys-stderr: %v", err)
  }
  if errBuf.String() != "fehler!" {
    t.Fatalf("sys-stderr = %q erwartet, got %q", "fehler!", errBuf.String())
  }

  if _, err := LoadString(`(err-write "oops" 42)`, env); err != nil {
    t.Fatalf("err-write: %v", err)
  }
  if errBuf.String() != "fehler!oops42" {
    t.Fatalf("err-write akkumuliert = %q erwartet, got %q", "fehler!oops42", errBuf.String())
  }
}

// fdatei: legt name mit inhalt in dir an und liefert den Pfad.
func fdatei(t *testing.T, dir, name, inhalt string) string {
  t.Helper()
  p := filepath.Join(dir, name)
  if err := os.WriteFile(p, []byte(inhalt), 0644); err != nil { t.Fatal(err) }
  return p
}

func fWant(t *testing.T, env *Env, src, want string) {
  t.Helper()
  got, err := LoadString(src, env)
  if err != nil { t.Fatalf("%s: Fehler %v", src, err) }
  if got.String() != want { t.Errorf("%s = %s, want %s", src, got, want) }
}

func fWantErr(t *testing.T, env *Env, src, want string) {
  t.Helper()
  _, err := LoadString(src, env)
  if err == nil || !strings.Contains(err.Error(), want) {
    t.Errorf("%s: Fehler %v, want …%s…", src, err, want)
  }
}

func fInhalt(t *testing.T, p, want string) {
  t.Helper()
  b, err := os.ReadFile(p)
  if err != nil { t.Fatal(err) }
  if string(b) != want { t.Errorf("%s: Inhalt %q, want %q", p, b, want) }
}

func TestFileReadBereich(t *testing.T) {
  env := BaseEnv()
  dir := t.TempDir()
  p := fdatei(t, dir, "a.txt", "äbcd") // ä = 2 Bytes, Größe 5
  leer := fdatei(t, dir, "leer.txt", "")
  fWant(t, env, `(file-read "`+p+`" :position 0 :length 2)`, `"ä"`)
  fWant(t, env, `(file-read "`+p+`" :position 2)`, `"bcd"`)
  fWant(t, env, `(file-read "`+p+`" :length 3)`, `"äb"`)
  fWant(t, env, `(file-read "`+p+`" :length 3 :position 2)`, `"bcd"`) // genau bis zum Ende
  fWant(t, env, `(file-read "`+p+`" :position 2 :length 4)`, `()`)    // über das Ende
  fWant(t, env, `(file-read "`+p+`" :position 5)`, `""`)              // position = Größe
  fWant(t, env, `(file-read "`+p+`" :position 5 :length 0)`, `""`)
  fWant(t, env, `(file-read "`+p+`" :position 6)`, `()`)
  fWant(t, env, `(file-read "`+p+`" :position 1 :length 9223372036854775807)`, `()`) // Überlauf
  fWant(t, env, `(file-read "`+p+`" :position 9223372036854775807 :length 9223372036854775807)`, `()`)
  fWant(t, env, `(file-read "`+leer+`" :position 0)`, `""`)
  fWant(t, env, `(file-read "`+leer+`" :length 1)`, `()`)
  fWant(t, env, `(file-read "`+p+`")`, `"äbcd"`)

  fWantErr(t, env, `(file-read "`+filepath.Join(dir, "fehlt")+`" :position 0)`, "nicht gefunden")
  fWantErr(t, env, `(file-read "`+dir+`" :position 0)`, "nur reguläre Dateien")
  fWantErr(t, env, `(file-read "`+p+`" :position -1)`, "nicht negativ")
  fWantErr(t, env, `(file-read "`+p+`" :length 1.5)`, "ganze Zahl")
  fWantErr(t, env, `(file-read "`+p+`" :position "1")`, "ganze Zahl")
  fWantErr(t, env, `(file-read "`+p+`" :start 1)`, "unbekanntes Schlüsselwort")
  fWantErr(t, env, `(file-read "`+p+`" :position 1 :position 2)`, "doppelt")
  fWantErr(t, env, `(file-read "`+p+`" :position)`, "ohne Wert")
  fWantErr(t, env, `(file-read "`+p+`" 1 2)`, "unbekanntes Schlüsselwort")
  for _, sys := range []string{"sys-stdin", "sys-stdout", "sys-stderr"} {
    fWantErr(t, env, `(file-read "`+sys+`" :position 0)`, "Pseudodatei")
  }
}

func TestFileWritePosition(t *testing.T) {
  env := BaseEnv()
  dir := t.TempDir()
  p := fdatei(t, dir, "w.txt", "abcdef")
  fWant(t, env, `(file-write "`+p+`" "XY" :position 2)`, `"`+p+`"`)
  fInhalt(t, p, "abXYef")
  fWant(t, env, `(file-write "`+p+`" "1" 2 :position 4)`, `"`+p+`"`) // genau bis zum Ende
  fInhalt(t, p, "abXY12")
  fWant(t, env, `(file-write "`+p+`" "ü" :position 0)`, `"`+p+`"`) // 2 Bytes
  fInhalt(t, p, "üXY12")
  fWant(t, env, `(file-write "`+p+`" "Z" :position 6)`, `()`) // wächst nie
  fWant(t, env, `(file-write "`+p+`" "ZZ" :position 5)`, `()`)
  fWant(t, env, `(file-write "`+p+`" "Z" :position 9223372036854775807)`, `()`)
  fWant(t, env, `(file-write "`+p+`" "" :position 6)`, `"`+p+`"`)
  fInhalt(t, p, "üXY12")

  fehlt := filepath.Join(dir, "fehlt.txt")
  fWantErr(t, env, `(file-write "`+fehlt+`" "x" :position 0)`, "nicht gefunden")
  if _, err := os.Stat(fehlt); err == nil { t.Errorf("%s angelegt", fehlt) }
  fWantErr(t, env, `(file-write "`+dir+`" "x" :position 0)`, "nur reguläre Dateien")
  fWantErr(t, env, `(file-write "`+p+`" :position 0 "x")`, ":position")
  fWantErr(t, env, `(file-write "`+p+`" :position 0)`, ":position")
  fWantErr(t, env, `(file-write "`+p+`" "x" :position)`, ":position")
  fWantErr(t, env, `(file-write "`+p+`" "x" :position 1 "y")`, ":position")
  fWantErr(t, env, `(file-write "`+p+`" "x" :position -1)`, "nicht negativ")
  fWantErr(t, env, `(file-write "`+p+`" "x" :position 1.0)`, "ganze Zahl")
  fInhalt(t, p, "üXY12")
  for _, sys := range []string{"sys-stdin", "sys-stdout", "sys-stderr"} {
    fWantErr(t, env, `(file-write "`+sys+`" "x" :position 0)`, "Pseudodatei")
  }
  // ohne :position wie bisher; ein String ":position" ist Text
  fWant(t, env, `(file-write "`+p+`" ":position" " 1")`, `"`+p+`"`)
  fInhalt(t, p, ":position 1")
  // :length gibt es bei file-write nicht, auch nicht neben :position
  for _, rest := range []string{`:length 3`, `:length 3 :position 0`, `:position 0 :length 3`} {
    fWantErr(t, env, `(file-write "`+p+`" "x" `+rest+`)`, ":length gibt es nicht")
  }
  fInhalt(t, p, ":position 1")
  fWant(t, env, `(file-write "`+p+`" ":length" " 3")`, `"`+p+`"`)
  fInhalt(t, p, ":length 3")
}

func TestFileReadline(t *testing.T) {
  env := BaseEnv()
  dir := t.TempDir()
  p := fdatei(t, dir, "z.txt", "null\r\n\nzwei äö\ndrei")
  fWant(t, env, `(file-readline "`+p+`")`, `"null"`)
  fWant(t, env, `(file-readline "`+p+`" 0)`, `"null"`)
  fWant(t, env, `(file-readline "`+p+`" 1)`, `""`)
  fWant(t, env, `(file-readline "`+p+`" 2)`, `"zwei äö"`)
  fWant(t, env, `(file-readline "`+p+`" 3)`, `"drei"`) // ohne Zeilenende
  fWant(t, env, `(file-readline "`+p+`" 4)`, `()`)
  fWant(t, env, `(file-readline "`+p+`" 9223372036854775807)`, `()`)
  eins := fdatei(t, dir, "eins.txt", "a\n")
  fWant(t, env, `(file-readline "`+eins+`" 0)`, `"a"`)
  fWant(t, env, `(file-readline "`+eins+`" 1)`, `()`)
  leer := fdatei(t, dir, "leer.txt", "")
  fWant(t, env, `(file-readline "`+leer+`")`, `()`)

  fWantErr(t, env, `(file-readline "`+filepath.Join(dir, "fehlt")+`")`, "nicht gefunden")
  fWantErr(t, env, `(file-readline "`+dir+`")`, "nur reguläre Dateien")
  fWantErr(t, env, `(file-readline "`+p+`" -1)`, "nicht negativ")
  fWantErr(t, env, `(file-readline "`+p+`" 1.0)`, "ganze Zahl")
  fWantErr(t, env, `(file-readline 'x)`, "String")
  fWantErr(t, env, `(file-readline "`+p+`" 1 2)`, "file-readline")
  for _, sys := range []string{"sys-stdin", "sys-stdout", "sys-stderr"} {
    fWantErr(t, env, `(file-readline "`+sys+`")`, "Pseudodatei")
  }
}

func TestFileWriteline(t *testing.T) {
  env := BaseEnv()
  dir := t.TempDir()
  p := fdatei(t, dir, "z.txt", "null\r\neins\nzwei")
  fWant(t, env, `(file-writeline "`+p+`" "NULL-LANG")`, `"`+p+`"`) // länger, \r\n bleibt
  fInhalt(t, p, "NULL-LANG\r\neins\nzwei")
  fWant(t, env, `(file-writeline "`+p+`" "1" 1)`, `"`+p+`"`) // kürzer
  fInhalt(t, p, "NULL-LANG\r\n1\nzwei")
  fWant(t, env, `(file-writeline "`+p+`" "ä" 2)`, `"`+p+`"`) // letzte, ohne Zeilenende
  fInhalt(t, p, "NULL-LANG\r\n1\nä")
  fWant(t, env, `(file-writeline "`+p+`" "neu" 7)`, `"`+p+`"`) // anhängen mit \r\n der ersten Zeile
  fInhalt(t, p, "NULL-LANG\r\n1\nä\r\nneu\r\n")
  fWant(t, env, `(file-writeline "`+p+`" "" 1)`, `"`+p+`"`)
  fInhalt(t, p, "NULL-LANG\r\n\nä\r\nneu\r\n")

  q := fdatei(t, dir, "q.txt", "a\n")
  fWant(t, env, `(file-writeline "`+q+`" "b" 1)`, `"`+q+`"`)
  fInhalt(t, q, "a\nb\n")
  einzeln := fdatei(t, dir, "e.txt", "a")
  fWant(t, env, `(file-writeline "`+einzeln+`" "b" 5)`, `"`+einzeln+`"`)
  fInhalt(t, einzeln, "a\nb\n")
  leer := fdatei(t, dir, "leer.txt", "")
  fWant(t, env, `(file-writeline "`+leer+`" "x" 3)`, `"`+leer+`"`)
  fInhalt(t, leer, "x\n")
  fehlt := filepath.Join(dir, "fehlt.txt")
  fWant(t, env, `(file-writeline "`+fehlt+`" "x")`, `"`+fehlt+`"`)
  fInhalt(t, fehlt, "x\n")

  // Rechte und Symlink bleiben
  ziel := fdatei(t, dir, "ziel.txt", "alt\n")
  if err := os.Chmod(ziel, 0600); err != nil { t.Fatal(err) }
  link := filepath.Join(dir, "link.txt")
  if err := os.Symlink(ziel, link); err != nil { t.Fatal(err) }
  fWant(t, env, `(file-writeline "`+link+`" "neu")`, `"`+link+`"`)
  fInhalt(t, ziel, "neu\n")
  if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
    t.Errorf("Symlink ersetzt: %v %v", fi, err)
  }
  if fi, _ := os.Stat(ziel); fi.Mode().Perm() != 0600 {
    t.Errorf("Rechte %v, want 0600", fi.Mode().Perm())
  }
  fWant(t, env, `(file-write "`+link+`" "xy" :position 0)`, `"`+link+`"`)
  fInhalt(t, ziel, "xyu\n")
  if fi, _ := os.Stat(ziel); fi.Mode().Perm() != 0600 {
    t.Errorf("Rechte nach :position %v, want 0600", fi.Mode().Perm())
  }

  fWantErr(t, env, `(file-writeline "`+q+`" "a\nb")`, "Zeilenende")
  fWantErr(t, env, `(file-writeline "`+q+`" 'x)`, "String")
  fWantErr(t, env, `(file-writeline "`+q+`" 5)`, "String")
  fWantErr(t, env, `(file-writeline "`+q+`" "x" -1)`, "nicht negativ")
  fWantErr(t, env, `(file-writeline "`+q+`" "x" "1")`, "ganze Zahl")
  fWantErr(t, env, `(file-writeline "`+dir+`" "x")`, "nur reguläre Dateien")
  fInhalt(t, q, "a\nb\n")
  for _, sys := range []string{"sys-stdin", "sys-stdout", "sys-stderr"} {
    fWantErr(t, env, `(file-writeline "`+sys+`" "x")`, "Pseudodatei")
  }
}
