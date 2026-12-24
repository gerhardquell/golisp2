//**********************************************************************
//  lib/bigfile_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5-6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261224
//**********************************************************************
// Bigfile-Funktionen (Spec 2026-12-24 §8).
//**********************************************************************

package lib

import (
  "bytes"
  "cmp"
  "context"
  "errors"
  "fmt"
  "math/big"
  "math/rand"
  "os"
  "os/exec"
  "path/filepath"
  "slices"
  "strconv"
  "strings"
  "syscall"
  "testing"
  "time"
)

// bfUmgebung: deutsches Umfeld, wie es golisp2 beim Anwender erbt.
func bfUmgebung(t *testing.T) (*Env, string) {
  t.Helper()
  t.Setenv("LC_ALL", "de_DE.UTF-8")
  t.Setenv("LANG", "de_DE.UTF-8")
  env := BaseEnv()
  if err := LoadStdlib(env); err != nil {
    t.Fatal(err)
  }
  return env, t.TempDir()
}

func bfRg(t *testing.T) {
  t.Helper()
  if _, err := exec.LookPath("rg"); err != nil {
    t.Skip("rg fehlt")
  }
}

func bfSchreibe(t *testing.T, pfad, inhalt string) string {
  t.Helper()
  if err := os.WriteFile(pfad, []byte(inhalt), 0644); err != nil {
    t.Fatal(err)
  }
  return pfad
}

func bfLies(t *testing.T, pfad string) string {
  t.Helper()
  b, err := os.ReadFile(pfad)
  if err != nil {
    t.Fatal(err)
  }
  return string(b)
}

// bfRuf ruft die Primitive ohne Umweg über Lisp-Quelltext auf.
func bfRuf(env *Env, ctx context.Context, name string, args ...*Cell) (*Cell, error) {
  c, err := env.Get(name)
  if err != nil {
    return nil, err
  }
  return c.Env.(*primStellen).ctx(args, evalCtx{run: &runState{ctx: ctx}})
}

// bfForm: %E, %A, %D = Eingabe, Ausgabe, Verzeichnis als Lisp-Quelltext.
func bfForm(form, dir string) string {
  return strings.NewReplacer("%E", strconv.Quote(dir+"/ein"), "%A", strconv.Quote(dir+"/aus"),
    "%D", dir).Replace(form)
}

func bfKeineReste(t *testing.T, dir string) {
  t.Helper()
  if reste, _ := filepath.Glob(dir + "/.bigfile-*"); len(reste) > 0 {
    t.Errorf("Zwischendateien übrig: %v", reste)
  }
}

func TestBigfileUmformen(t *testing.T) {
  env, dir := bfUmgebung(t)
  lang := strings.Repeat("x", 3<<20)
  faelle := []struct{ ein, form, wert, aus string }{
    {"b\na\nä\nB\n", "(sort-bigfile %E %A)", "", "B\na\nb\nä\n"},
    {"", "(sort-bigfile %E %A)", "", ""},
    {"", "(sort-bigfile %E %A :art :zahl)", "", ""},
    {"b\na", "(sort-bigfile %E %A)", "", "a\nb\n"},
    {"b\r\na\r\n", "(sort-bigfile %E %A)", "", "a\r\nb\r\n"},
    {"3.14\n20\n-1.5\n100\n2.5\n", "(sort-bigfile %E %A :art :zahl)", "", "-1.5\n2.5\n3.14\n20\n100\n"},
    {"10\r\n 9\r\n\t-.5\r\n5.\r\n", "(sort-bigfile %E %A :art :zahl)", "", "\t-.5\r\n5.\r\n 9\r\n10\r\n"},
    {"a;1;x\nb;2;y\nc;1;z\nd;2;w\n", "(sort-bigfile %E %A :art :zahl :feld 2 :absteigend t)", "", "b;2;y\nd;2;w\na;1;x\nc;1;z\n"},
    {"a;1;x\nb;1;a\nc;0;z\n", "(sort-bigfile %E %A :feld 2)", "", "c;0;z\na;1;x\nb;1;a\n"},
    {"a\t2\nb\t1\n", `(sort-bigfile %E %A :feld 2 :trenner "\t" :absteigend ())`, "", "b\t1\na\t2\n"},
    {"01.02.2025\n28.02.2024\n01.01.2025\n29.02.2024\n", "(sort-bigfile %E %A :art :datum)", "",
      "28.02.2024\n29.02.2024\n01.01.2025\n01.02.2025\n"},
    {"a;02.01.2025\r\nb;01.12.2024\r\nc;01.01.2025\r\n", "(sort-bigfile %E %A :art :datum :feld 2 :absteigend t)", "",
      "a;02.01.2025\r\nc;01.01.2025\r\nb;01.12.2024\r\n"},

    {"a\nb\n", `(insert-bigfile %E %A 0 "x")`, "", "x\na\nb\n"},
    {"a\nb\n", `(insert-bigfile %E %A 1 "x\ny\n")`, "", "a\nx\ny\nb\n"},
    {"a\nb\n", `(insert-bigfile %E %A 2 "x")`, "", "a\nb\nx\n"},
    {"a\nb", `(insert-bigfile %E %A 1 "x")`, "", "a\nx\nb"},
    {"a\nb", `(insert-bigfile %E %A 2 "x")`, "", "a\nb\nx\n"},
    {"a\r\nb\r\n", `(insert-bigfile %E %A 1 "")`, "", "a\r\n\nb\r\n"},
    {"", `(insert-bigfile %E %A 0 "x")`, "", "x\n"},
    {lang + "\nb\n", `(insert-bigfile %E %A 1 "x")`, "", lang + "\nx\nb\n"},

    {"a\nb\nc\n", "(delete-bigfile %E %A 2)", "1", "a\nc\n"},
    {"a\nb\nc", "(delete-bigfile %E %A 3)", "1", "a\nb\n"},
    {"a\nb\nc", "(delete-bigfile %E %A '(2 1 2))", "2", "c"},
    {"a\nb", "(delete-bigfile %E %A ())", "0", "a\nb"},
    {"", "(delete-bigfile %E %A ())", "0", ""},
    {"a\r\nb\r\n", "(delete-bigfile %E %A 1)", "1", "b\r\n"},
    {"a\n" + lang + "\nb", "(delete-bigfile %E %A 2)", "1", "a\nb"},
    {"a\n" + lang, "(delete-bigfile %E %A 2)", "1", "a\n"},
    {"b\na\nb\na\r\na", "(delete-bigfile %E %A :dubletten)", "2", "b\na\na\r\n"},
    {"\n\na\n\n", "(delete-bigfile %E %A :dubletten)", "2", "\na\n"},
    {"", "(delete-bigfile %E %A :dubletten)", "0", ""},
    {lang + "a\n" + lang + "b\n" + lang + "a", "(delete-bigfile %E %A :dubletten)", "1", lang + "a\n" + lang + "b\n"},
  }
  for _, f := range faelle {
    bfSchreibe(t, dir+"/ein", f.ein)
    os.Remove(dir + "/aus")
    want := f.wert
    if want == "" {
      want = strconv.Quote(dir + "/aus")
    }
    got, err := sbRun(env, bfForm(f.form, dir))
    if err != nil {
      t.Errorf("%s: %v", f.form, err)
      continue
    }
    if got.String() != want {
      t.Errorf("%s = %s, want %s", f.form, got, want)
    }
    if aus := bfLies(t, dir+"/aus"); aus != f.aus {
      t.Errorf("%s auf %.40q: %.80q, want %.80q", f.form, f.ein, aus, f.aus)
    }
    if bfLies(t, dir+"/ein") != f.ein {
      t.Errorf("%s: Eingabe verändert", f.form)
    }
    // ein = aus
    if _, err := sbRun(env, bfForm(strings.Replace(f.form, "%A", "%E", 1), dir)); err != nil {
      t.Errorf("%s, ein = aus: %v", f.form, err)
    } else if aus := bfLies(t, dir+"/ein"); aus != f.aus {
      t.Errorf("%s, ein = aus: %.80q, want %.80q", f.form, aus, f.aus)
    }
  }
  bfKeineReste(t, dir)
}

// Jeder Fehler lässt Ziel und Eingabe, wie sie sind.
func TestBigfileFehler(t *testing.T) {
  env, dir := bfUmgebung(t)
  bfSchreibe(t, dir+"/s1", "a\nc\n")
  bfSchreibe(t, dir+"/s2", "b\na\n")
  bfSchreibe(t, dir+"/z", "9\n10\nx\n")
  os.Mkdir(dir+"/d", 0755)
  os.Symlink(dir+"/nirgends", dir+"/leer")
  bfSchreibe(t, dir+"/fest", "bleibt")
  os.Chmod(dir+"/fest", 0444)
  faelle := []struct{ ein, form, want string }{
    {"1\n1,5\n", "(sort-bigfile %E %A :art :zahl)", `Zeile 2: Zahl mit Dezimalpunkt erwartet, got "1,5"`},
    {"1\n\n", "(sort-bigfile %E %A :art :zahl)", "Zeile 2: Zahl"},
    {"1e3\n", "(sort-bigfile %E %A :art :zahl)", "Zeile 1"},
    {"+1\n", "(sort-bigfile %E %A :art :zahl)", "Zeile 1"},
    {"NaN\n", "(sort-bigfile %E %A :art :zahl)", "Zeile 1"},
    {"- 1\n", "(sort-bigfile %E %A :art :zahl)", "Zeile 1"},
    {"-\n", "(sort-bigfile %E %A :art :zahl)", "Zeile 1"},
    {".\n", "(sort-bigfile %E %A :art :zahl)", "Zeile 1"},
    {"1.2.3\n", "(sort-bigfile %E %A :art :zahl)", "Zeile 1"},
    {"a;1\nb\n", "(sort-bigfile %E %A :art :zahl :feld 2)", "Zeile 2: Feld 2 fehlt"},
    {"01.12.2025\n1.12.2025\n", "(sort-bigfile %E %A :art :datum)", "Zeile 2: Datum TT.MM.JJJJ erwartet"},
    {"31.04.2025\n", "(sort-bigfile %E %A :art :datum)", "Zeile 1"},
    {"29.02.2025\n", "(sort-bigfile %E %A :art :datum)", "Zeile 1"},
    {"01.13.2025\n", "(sort-bigfile %E %A :art :datum)", "Zeile 1"},
    {"01.12.25\n", "(sort-bigfile %E %A :art :datum)", "Zeile 1"},
    {" 01.12.2025\n", "(sort-bigfile %E %A :art :datum)", "Zeile 1"},
    {"01.12.2025 \n", "(sort-bigfile %E %A :art :datum)", "Zeile 1"},
    {"", "(sort-bigfile %E %A :art :wort)", ":art muss"},
    {"", "(sort-bigfile %E %A :feld 0)", ":feld zählt ab 1"},
    {"", "(sort-bigfile %E %A :feld 1.5)", "ganze Zahl"},
    {"", `(sort-bigfile %E %A :trenner ",")`, "nur zusammen mit :feld"},
    {"", `(sort-bigfile %E %A :feld 1 :trenner "ä")`, "ASCII-Zeichen"},
    {"", `(sort-bigfile %E %A :feld 1 :trenner ",,")`, "ASCII-Zeichen"},
    {"", "(sort-bigfile %E %A :kopf t)", "unbekanntes Schlüsselwort :kopf"},
    {"", "(sort-bigfile %E %A :feld)", "Schlüsselwort ohne Wert"},
    {"", `(sort-bigfile "%D/fehlt" %A)`, "nicht gefunden"},
    {"", `(sort-bigfile "%D/d" %A)`, "keine normale Datei"},
    {"", "(sort-bigfile 1 %A)", "Dateiname muss String sein"},
    {"", "(sort-bigfile %E 1)", "Dateiname muss String sein"},
    {"", `(sort-bigfile %E "%D/d")`, "keine normale Datei"},
    {"", `(sort-bigfile %E "/dev/null")`, "keine normale Datei"},
    {"", `(sort-bigfile %E "sys-stdout")`, "ist keine Datei"},
    {"", `(sort-bigfile %E "%D/fehlt/x")`, "no such file"},
    {"", `(sort-bigfile %E "%D/leer")`, "no such file"},

    {"", "(merge-bigfiles () %A)", "keine Eingabedatei"},
    {"", `(merge-bigfiles "%D/s1" %A)`, "Liste erwartet"},
    {"", `(merge-bigfiles '("%D/s1" "%D/s2") %A)`, "%D/s2:2: disorder: a"},
    {"", `(merge-bigfiles '("%D/s1") %A :absteigend t)`, "%D/s1:2: disorder"},
    {"", `(merge-bigfiles '("%D/z") %A :art :zahl)`, "'%D/z' Zeile 3"},
    {"", `(merge-bigfiles '("%D/s1" "%D/fehlt") %A)`, "nicht gefunden"},

    {"a\nb\n", `(insert-bigfile %E %A 3 "x")`, "Zeile 3 gibt es nicht, '%D/ein' hat 2 Zeilen"},
    {"a\nb", `(insert-bigfile %E %A 3 "x")`, "hat 2 Zeilen"},
    {"", `(insert-bigfile %E %A 1 "x")`, "hat 0 Zeilen"},
    {"a\n", `(insert-bigfile %E %A -1 "x")`, "Zeile -1 gibt es nicht"},
    {"a\n", `(insert-bigfile %E %A 1.0 "x")`, "ganze Zahl"},
    {"a\n", "(insert-bigfile %E %A 1 2)", "Text muss String sein"},

    {"a\nb\n", "(delete-bigfile %E %A 0)", "Zeile 0 gibt es nicht"},
    {"a\nb\n", "(delete-bigfile %E %A -1)", "Zeile -1 gibt es nicht"},
    {"a\nb\n", "(delete-bigfile %E %A '(1 3))", "Zeile 3 gibt es nicht, '%D/ein' hat 2 Zeilen"},
    {"a\nb\n", "(delete-bigfile %E %A '(1 2.0))", "ganze Zahl"},
    {"a\nb\n", `(delete-bigfile %E %A "1")`, ":dubletten erwartet"},
    {"a\nb\n", "(delete-bigfile %E %A :doppelte)", ":dubletten erwartet"},
  }
  for _, f := range faelle {
    bfSchreibe(t, dir+"/ein", f.ein)
    bfSchreibe(t, dir+"/aus", "alt")
    form, want := bfForm(f.form, dir), strings.ReplaceAll(f.want, "%D", dir)
    name, _, _ := strings.Cut(form[1:], " ")
    got, err := sbRun(env, "(trap "+form+" (lambda (e) (list :fehler e)))")
    if err != nil {
      t.Errorf("%s: nicht per trap fangbar: %v", form, err)
      continue
    }
    if s := got.String(); got.Type != LIST || !strings.Contains(got.Cdr.Car.Val, want) || !strings.Contains(s, name+": ") {
      t.Errorf("%s: %s, want …%s…", form, s, want)
    }
    if aus := bfLies(t, dir+"/aus"); aus != "alt" {
      t.Errorf("%s: Ziel verändert: %q", form, aus)
    }
    bfKeineReste(t, dir)
  }
  if os.Getuid() != 0 {
    if _, err := sbRun(env, bfForm(`(delete-bigfile %E "%D/fest" ())`, dir)); err == nil {
      t.Error("schreibgeschütztes Ziel ersetzt")
    }
  }
}

func TestMergeBigfiles(t *testing.T) {
  env, dir := bfUmgebung(t)
  // Mehr als 16 Dateien: sort mischt dann in Stufen über Zwischendateien.
  var namen []string
  var want []string
  for i := range 40 {
    pfad := bfSchreibe(t, fmt.Sprintf("%s/m%02d", dir, i), fmt.Sprintf("9;%d\n10;%d", i, i))
    namen = append(namen, strconv.Quote(pfad))
    want = append(want, fmt.Sprintf("9;%d", i))
  }
  for i := range 40 {
    want = append(want, fmt.Sprintf("10;%d", i))
  }
  form := "(merge-bigfiles '(" + strings.Join(namen, " ") + ") " + namen[3] + " :art :zahl :feld 1)"
  sbWant(t, env, form, namen[3])
  if got := bfLies(t, dir+"/m03"); got != strings.Join(want, "\n")+"\n" {
    t.Errorf("gemischt: %q", got)
  }
  bfKeineReste(t, dir)
}

func TestFindBigfile(t *testing.T) {
  bfRg(t)
  env, dir := bfUmgebung(t)
  bfSchreibe(t, dir+"/rgrc", "--max-count=1\n--ignore-case\n")
  t.Setenv("RIPGREP_CONFIG_PATH", dir+"/rgrc")
  faelle := []struct{ ein, regex, treffer, aus string }{
    {"a:1\nb\na:2", "a", `((1 "a:1") (3 "a:2"))`, "a:1\na:2\n"},
    {"A\n", "a", "()", ""},
    {"", "a", "()", ""},
    {"-x\n--\n", "-x", `((1 "-x"))`, "-x\n"},
    {"-x\n--\n", "--", `((2 "--"))`, "--\n"},
    {"7:b\n", "b", `((1 "7:b"))`, "7:b\n"},
    {"\n\n", "^$", `((1 "") (2 ""))`, "\n\n"},
  }
  for _, f := range faelle {
    bfSchreibe(t, dir+"/ein", f.ein)
    q := strconv.Quote(f.regex)
    sbWant(t, env, bfForm("(find-bigfile "+q+" %E)", dir), f.treffer)
    sbWant(t, env, bfForm("(find-bigfile "+q+" %E :aus %A)", dir), strconv.Itoa(strings.Count(f.aus, "\n")))
    if got := bfLies(t, dir+"/aus"); got != f.aus {
      t.Errorf("%q in %q: Datei %q, want %q", f.regex, f.ein, got, f.aus)
    }
  }

  // Rohe Bytes: NUL, ungültiges UTF-8, CR, BOM und UTF-16 bleiben unverändert.
  for _, zeile := range []string{"q\x00z", "\xffz", "z\r", "\xef\xbb\xbfz", "\xff\xfez\x00"} {
    bfSchreibe(t, dir+"/ein", "a\n"+zeile+"\nb\n")
    if strings.HasPrefix(zeile, "\xef") || strings.HasPrefix(zeile, "\xff\xfe") {
      bfSchreibe(t, dir+"/ein", zeile+"\nb\n")
    }
    got, err := sbRun(env, bfForm(`(find-bigfile "z" %E)`, dir))
    if err != nil || got.Type != LIST || got.Car.Cdr.Car.Val != zeile {
      t.Errorf("%q: %v, %v", zeile, got, err)
    }
  }

  // Beispiel der Spec: Finden und Entfernen, ein = aus
  bfSchreibe(t, dir+"/ein", "# x\na\n#y\nb\n")
  sbWant(t, env, bfForm(`(delete-bigfile %E %E (mapcar #'car (find-bigfile "^#" %E)))`, dir), "2")
  sbWant(t, env, bfForm(`(find-bigfile "a" %E :aus %E)`, dir), "1")
  if got := bfLies(t, dir+"/ein"); got != "a\n" {
    t.Errorf("ein = aus: %q", got)
  }

  bfSchreibe(t, dir+"/aus", "alt")
  sbWantErr(t, env, bfForm(`(find-bigfile "(" %E)`, dir), "find-bigfile: rg: regex parse error")
  sbWantErr(t, env, bfForm(`(find-bigfile "(" %E :aus %A)`, dir), "unclosed group")
  sbWantErr(t, env, bfForm(`(find-bigfile "a" "%D")`, dir), "keine normale Datei")
  sbWantErr(t, env, bfForm(`(find-bigfile 'a %E)`, dir), "Regex muss String sein")
  if got := bfLies(t, dir+"/aus"); got != "alt" {
    t.Errorf("Ziel nach Fehler: %q", got)
  }
  bfKeineReste(t, dir)
}

func TestBigfileDateinamen(t *testing.T) {
  env, dir := bfUmgebung(t)
  _, rgFehlt := exec.LookPath("rg")
  t.Chdir(dir)
  for _, name := range []string{"-r", "mit leer.txt", "größe;$(x).txt", "zwei\nzeilen", "a:b"} {
    n := MakeStr(name)
    bfSchreibe(t, name, "2\n1\n2\n")
    rufe := []struct {
      name string
      args []*Cell
      want string
    }{
      {"sort-bigfile", []*Cell{n, n, MakeAtom(":art"), MakeAtom(":zahl")}, "1\n2\n2\n"},
      {"merge-bigfiles", []*Cell{List(n), n}, "1\n2\n2\n"},
      {"delete-bigfile", []*Cell{n, n, MakeAtom(":dubletten")}, "1\n2\n"},
      {"insert-bigfile", []*Cell{n, n, MakeInt(1), MakeStr("x")}, "1\nx\n2\n"},
    }
    if rgFehlt == nil {
      rufe = append(rufe, struct {
        name string
        args []*Cell
        want string
      }{"find-bigfile", []*Cell{MakeStr("x"), n, MakeAtom(":aus"), n}, "x\n"})
    }
    for _, r := range rufe {
      if _, err := bfRuf(env, context.Background(), r.name, r.args...); err != nil {
        t.Errorf("%s %q: %v", r.name, name, err)
      } else if got := bfLies(t, name); got != r.want {
        t.Errorf("%s %q: %q, want %q", r.name, name, got, r.want)
      }
    }
  }
  // Relative Namen folgen set-working-directory
  os.Mkdir("projekt", 0755)
  bfSchreibe(t, "projekt/p", "b\na\n")
  defer fnSetWorkingDirectory([]*Cell{MakeStr("")})
  sbWant(t, env, `(begin (set-working-directory "projekt") (sort-bigfile "p" "q"))`, `"q"`)
  if got := bfLies(t, "projekt/q"); got != "a\nb\n" {
    t.Errorf("projekt/q: %q", got)
  }
}

func TestBigfileRechteSymlink(t *testing.T) {
  env, dir := bfUmgebung(t)
  alt := syscall.Umask(027)
  defer syscall.Umask(alt)
  bfSchreibe(t, dir+"/ein", "b\na\n")
  bfSchreibe(t, dir+"/echt", "alt")
  os.Chmod(dir+"/echt", 0666)
  os.Symlink("echt", dir+"/link")
  for _, ziel := range []string{"link", "neu"} {
    if _, err := sbRun(env, bfForm(`(sort-bigfile %E "%D/`+ziel+`")`, dir)); err != nil {
      t.Fatal(err)
    }
    if got := bfLies(t, dir+"/"+ziel); got != "a\nb\n" {
      t.Errorf("%s: %q", ziel, got)
    }
  }
  if l, err := os.Readlink(dir + "/link"); err != nil || l != "echt" {
    t.Errorf("Symlink ersetzt: %q, %v", l, err)
  }
  for name, want := range map[string]os.FileMode{"echt": 0666, "neu": 0640} {
    if st, _ := os.Stat(dir + "/" + name); st.Mode().Perm() != want {
      t.Errorf("Rechte %s: %v, want %v", name, st.Mode().Perm(), want)
    }
  }
}

func TestBigfileProgrammFehlt(t *testing.T) {
  env, dir := bfUmgebung(t)
  bfSchreibe(t, dir+"/ein", "a\n")
  bfSchreibe(t, dir+"/aus", "alt")
  t.Setenv("PATH", "")
  sbWantErr(t, env, bfForm("(sort-bigfile %E %A)", dir), "sort-bigfile: Programm sort fehlt")
  sbWantErr(t, env, bfForm("(merge-bigfiles (list %E) %A)", dir), "merge-bigfiles: Programm sort fehlt")
  sbWantErr(t, env, bfForm(`(find-bigfile "a" %E)`, dir), "find-bigfile: Programm rg fehlt")
  sbWantErr(t, env, bfForm(`(find-bigfile "a" %E :aus %A)`, dir), "find-bigfile: Programm rg fehlt")
  if got := bfLies(t, dir+"/aus"); got != "alt" {
    t.Errorf("Ziel: %q", got)
  }
  bfKeineReste(t, dir)
}

// Ein hängendes Programm: Abbruch beendet es, wartet und räumt auf.
func TestBigfileAbbruchProzess(t *testing.T) {
  env, dir := bfUmgebung(t)
  bfSchreibe(t, dir+"/ein", "a\n")
  bin := dir + "/bin"
  os.Mkdir(bin, 0755)
  for _, name := range []string{"sort", "rg"} {
    // legt wie sort eine Zwischendatei an und hängt dann
    bfSchreibe(t, bin+"/"+name, "#!/bin/sh\necho \"$@\" > "+dir+"/args\necho $$ > "+dir+"/pid\nfor d in "+dir+"/.bigfile-*; do echo x > $d/sortXY; done\nexec sleep 60\n")
    os.Chmod(bin+"/"+name, 0755)
  }
  t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
  warte := func(was string, fertig func() bool) {
    t.Helper()
    for ende := time.Now().Add(10 * time.Second); !fertig(); time.Sleep(5 * time.Millisecond) {
      if time.Now().After(ende) {
        t.Fatalf("%s: nach 10 s nicht erreicht", was)
      }
    }
  }
  for _, form := range []string{
    "(sort-bigfile %E %A)", "(merge-bigfiles (list %E) %A)", `(find-bigfile "a" %E :aus %A)`, `(find-bigfile "a" %E)`,
  } {
    bfSchreibe(t, dir+"/aus", "alt")
    os.Remove(dir + "/pid")
    ctx, abbruch := context.WithCancel(context.Background())
    fertig := make(chan error, 1)
    zelle := mustRead(t, bfForm(form, dir))
    go func() {
      _, err := evalWithCtx(zelle, env, evalCtx{run: &runState{ctx: ctx}})
      fertig <- err
    }()
    var pid int
    warte(form+" Start", func() bool {
      b, _ := os.ReadFile(dir + "/pid")
      pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
      return pid > 0
    })
    // nicht nach /tmp
    if a := bfLies(t, dir+"/args"); strings.HasPrefix(form, "(sort") && !strings.Contains(a, "-T "+dir+"/.bigfile-") {
      t.Errorf("sort ohne -T neben dem Ziel: %s", a)
    }
    abbruch()
    select {
    case err := <-fertig:
      if err == nil || !strings.Contains(err.Error(), "eval: cancelled") {
        t.Errorf("%s: %v", form, err)
      }
    case <-time.After(10 * time.Second):
      t.Fatalf("%s: hängt nach Abbruch", form)
    }
    if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
      t.Errorf("%s: Prozess %d läuft noch (%v)", form, pid, err)
    }
    if got := bfLies(t, dir+"/aus"); got != "alt" {
      t.Errorf("%s: Ziel %q", form, got)
    }
    bfKeineReste(t, dir)
  }
  // über parfunc :timeout und die Sandbox-Frist
  if _, err := sbRun(env, "(define sb (make-sandbox :zeitlimit 0.3 :erlaube '(sort-bigfile)))"); err != nil {
    t.Fatal(err)
  }
  for _, form := range []string{
    "(parfunc r :timeout 0.3 (sort-bigfile %E %A))",
    "(trap (sandbox-eval sb '(sort-bigfile %E %A)) (lambda (e) e))",
  } {
    os.Remove(dir + "/pid")
    if _, err := sbRun(env, bfForm(form, dir)); err != nil {
      t.Fatal(err)
    }
    warte(form, func() bool {
      reste, _ := filepath.Glob(dir + "/.bigfile-*")
      b, _ := os.ReadFile(dir + "/pid")
      pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
      return len(reste) == 0 && pid > 0 && errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
    })
  }
}

// Go-Schleifen sehen den Abbruch auch mitten in der Datei.
func TestBigfileAbbruchSchleifen(t *testing.T) {
  env, dir := bfUmgebung(t)
  // Dünn besetzte Datei: 64 GB lesen dauerte viel länger als der Test.
  f, err := os.Create(dir + "/ein")
  if err != nil {
    t.Fatal(err)
  }
  f.WriteString("1\n")
  err = f.Truncate(64 << 30)
  f.Close()
  if err != nil {
    t.Skip("keine dünn besetzten Dateien")
  }
  ein, aus := MakeStr(dir+"/ein"), MakeStr(bfSchreibe(t, dir+"/aus", "alt"))
  rufe := map[string][]*Cell{
    "insert-bigfile": {ein, aus, MakeInt(5), MakeStr("x")},
    "delete-bigfile": {ein, aus, MakeInt(5)},
  }
  for name, args := range rufe {
    ctx, abbruch := context.WithTimeout(context.Background(), 100*time.Millisecond)
    start := time.Now()
    _, err := bfRuf(env, ctx, name, args...)
    abbruch()
    if err == nil || !strings.Contains(err.Error(), "eval: cancelled") {
      t.Errorf("%s: %v", name, err)
    }
    if d := time.Since(start); d > 5*time.Second {
      t.Errorf("%s: %v bis zum Abbruch", name, d)
    }
    if got := bfLies(t, dir+"/aus"); got != "alt" {
      t.Errorf("%s: Ziel %q", name, got)
    }
    bfKeineReste(t, dir)
  }
  // Prüfung, Dubletten und Rest-Kopie: schon abgebrochener Kontext
  bfSchreibe(t, dir+"/ein", "1\n")
  ctx, abbruch := context.WithCancel(context.Background())
  abbruch()
  for _, args := range [][]*Cell{
    {MakeAtom("sort-bigfile"), ein, aus, MakeAtom(":art"), MakeAtom(":zahl")},
    {MakeAtom("delete-bigfile"), ein, aus, MakeAtom(":dubletten")},
    {MakeAtom("delete-bigfile"), ein, aus, MakeNil()},
    {MakeAtom("insert-bigfile"), ein, aus, MakeInt(0), MakeStr("x")},
  } {
    if _, err := bfRuf(env, ctx, args[0].Val, args[1:]...); err == nil || bfLies(t, dir+"/aus") != "alt" {
      t.Errorf("%s nach Abbruch: %v", args[0], err)
    }
  }
  bfKeineReste(t, dir)
}

// ---- Zufallsvergleich mit einfachen Go-Fassungen ----

func bfZeilen(s string) []string {
  if s == "" {
    return nil
  }
  return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

func TestBigfileZufall(t *testing.T) {
  env, dir := bfUmgebung(t)
  seed := time.Now().UnixNano()
  r := rand.New(rand.NewSource(seed))
  ein, aus := MakeStr(dir+"/ein"), MakeStr(dir+"/aus")
  ruf := func(name string, args ...*Cell) (*Cell, string) {
    t.Helper()
    res, err := bfRuf(env, context.Background(), name, args...)
    if err != nil {
      t.Fatalf("Seed %d: %s: %v", seed, name, err)
    }
    return res, bfLies(t, dir+"/aus")
  }
  gleich := func(was, inhalt, got, want string) {
    t.Helper()
    if got != want {
      t.Fatalf("Seed %d: %s auf %.300q:\n got %.300q\nwant %.300q", seed, was, inhalt, got, want)
    }
  }
  for runde := range 150 {
    // Zeilen aus kleinem Vorrat, jede zehnte Datei mit Zeilen über Blockgrenzen
    var zeilen []string
    for range r.Intn(30) {
      z := make([]byte, r.Intn(4))
      for i := range z {
        z[i] = "ab;\r\x00\xff"[r.Intn(6)]
      }
      if runde%10 == 0 && r.Intn(4) == 0 {
        z = append(z, bytes.Repeat([]byte("L"), 1<<20-5+r.Intn(10))...)
      }
      zeilen = append(zeilen, string(z))
    }
    inhalt := strings.Join(zeilen, "\n")
    if r.Intn(2) == 0 && len(zeilen) > 0 {
      inhalt += "\n"
    }
    zeilen = bfZeilen(inhalt)
    mitEnde := inhalt == "" || strings.HasSuffix(inhalt, "\n")
    bfSchreibe(t, dir+"/ein", inhalt)

    // insert
    n := r.Intn(len(zeilen) + 1)
    neu := slices.Insert(slices.Clone(zeilen), n, "neu")
    want := strings.Join(neu, "\n")
    if mitEnde || n == len(zeilen) {
      want += "\n"
    }
    _, got := ruf("insert-bigfile", ein, aus, MakeInt(int64(n)), MakeStr("neu"))
    gleich(fmt.Sprint("insert ", n), inhalt, got, want)

    // delete
    var nummern []*Cell
    weg := map[int]bool{}
    for range r.Intn(8) {
      if len(zeilen) > 0 {
        k := 1 + r.Intn(len(zeilen))
        weg[k] = true
        nummern = append(nummern, MakeInt(int64(k)))
      }
    }
    want = ""
    for i, z := range zeilen {
      if weg[i+1] {
        continue
      }
      want += z
      if mitEnde || i < len(zeilen)-1 {
        want += "\n"
      }
    }
    res, got := ruf("delete-bigfile", ein, aus, SliceToCell(nummern))
    gleich(fmt.Sprint("delete ", SliceToCell(nummern)), inhalt, got, want)
    if res.Int != int64(len(weg)) {
      t.Fatalf("Seed %d: delete zählt %s, want %d", seed, res, len(weg))
    }

    // Dubletten
    want = ""
    gesehen := map[string]bool{}
    for _, z := range zeilen {
      if !gesehen[z] {
        want += z + "\n"
      }
      gesehen[z] = true
    }
    res, got = ruf("delete-bigfile", ein, aus, MakeAtom(":dubletten"))
    gleich("dubletten", inhalt, got, want)
    if res.Int != int64(len(zeilen)-len(gesehen)) {
      t.Fatalf("Seed %d: Dubletten %s, want %d", seed, res, len(zeilen)-len(gesehen))
    }

    // sort: Text auf dem Inhalt oben, Zahl und Datum auf eigenen Feldern
    art := []string{":text", ":zahl", ":datum"}[runde%3]
    trenner := string(";,\t| -."[r.Intn(7)])
    if art == ":datum" && trenner == "." || art == ":zahl" && strings.Contains("-. \t", trenner) {
      trenner = ";"
    }
    feld := r.Intn(4)
    if art != ":text" {
      zeilen = nil
      for i := range r.Intn(40) {
        w := bfZufallszahl(r)
        if art == ":datum" {
          w = time.Date(1999+r.Intn(3), 1, 1+r.Intn(400), 0, 0, 0, 0, time.UTC).Format("02.01.2006")
        }
        if feld > 0 {
          w = strings.Repeat("9"+trenner, feld-1) + w + trenner + strconv.Itoa(i)
        }
        zeilen = append(zeilen, w)
      }
      inhalt = strings.Join(zeilen, "\n")
      bfSchreibe(t, dir+"/ein", inhalt)
    }
    args := []*Cell{ein, aus, MakeAtom(":art"), MakeAtom(art)}
    if feld > 0 {
      args = append(args, MakeAtom(":feld"), MakeInt(int64(feld)), MakeAtom(":trenner"), MakeStr(trenner))
    }
    richtung := 1
    if r.Intn(2) == 0 {
      richtung = -1
      args = append(args, MakeAtom(":absteigend"), MakeAtom("t"))
    }
    schluessel := func(z string) string {
      if feld == 0 {
        return z
      }
      if teile := strings.Split(z, trenner); len(teile) >= feld {
        return teile[feld-1]
      }
      return ""
    }
    sortiert := slices.Clone(zeilen)
    slices.SortStableFunc(sortiert, func(a, b string) int {
      a, b = schluessel(a), schluessel(b)
      switch art {
      case ":zahl":
        return richtung * bfRat(t, a).Cmp(bfRat(t, b))
      case ":datum":
        return richtung * cmp.Compare(a[6:]+a[3:5]+a[:2], b[6:]+b[3:5]+b[:2])
      }
      return richtung * strings.Compare(a, b)
    })
    want = ""
    for _, z := range sortiert {
      want += z + "\n"
    }
    _, got = ruf("sort-bigfile", args...)
    gleich(fmt.Sprint("sort ", args[2:]), inhalt, got, want)

    // Gemischt aus zwei sortierten Hälften: gleiche Zeilen wie sortiert
    h := len(zeilen) / 2
    teile := make([]*Cell, 2)
    for i, teil := range [][]string{zeilen[:h], zeilen[h:]} {
      pfad := fmt.Sprintf("%s/h%d", dir, i)
      bfSchreibe(t, pfad, strings.Join(append(slices.Clone(teil), ""), "\n"))
      teile[i] = MakeStr(pfad)
      if _, err := bfRuf(env, context.Background(), "sort-bigfile", append([]*Cell{teile[i], teile[i]}, args[2:]...)...); err != nil {
        t.Fatalf("Seed %d: %v", seed, err)
      }
    }
    _, got = ruf("merge-bigfiles", append([]*Cell{List(teile...), aus}, args[2:]...)...)
    gleich("merge", inhalt, got, want)
  }
}

func bfZufallszahl(r *rand.Rand) string {
  s := []string{"", "", " ", "\t"}[r.Intn(4)] + []string{"", "-"}[r.Intn(2)]
  s += []string{"", "00"}[r.Intn(2)] + strconv.Itoa(r.Intn(12))
  if r.Intn(8) == 0 {
    s += "00000000000000000000" + strconv.Itoa(r.Intn(3)) // weit über float64
  }
  s += []string{"", ".", ".0", ".5", ".25", ".250"}[r.Intn(6)]
  return s + []string{"", " "}[r.Intn(2)]
}

func bfRat(t *testing.T, s string) *big.Rat {
  z, ok := new(big.Rat).SetString(strings.TrimSpace(s))
  if !ok {
    t.Fatalf("Testfehler: %q", s)
  }
  return z
}
