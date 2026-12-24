//**********************************************************************
//  lib/bigfile.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5-6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261224
//**********************************************************************
// Zeilenoperationen auf großen Dateien, ohne sie zu laden (Spec 2026-12-24):
//   (find-bigfile regex ein &key aus)            Hülle um rg
//   (sort-bigfile ein aus &key art feld trenner absteigend)     um sort
//   (merge-bigfiles liste aus &key …)                           um sort -m
//   (insert-bigfile ein aus n text)              Go
//   (delete-bigfile ein aus zeile|liste|:dubletten)             Go
// Jede Ausgabe entsteht neben dem Ziel und wird erst nach Erfolg umbenannt.
//**********************************************************************

package lib

import (
  "bufio"
  "bytes"
  "context"
  "errors"
  "fmt"
  "hash/maphash"
  "io"
  "math"
  "os"
  "os/exec"
  "path/filepath"
  "slices"
  "strconv"
  "strings"
  "time"
)

type bigfileFn func(ctx context.Context, args []*Cell) (*Cell, error)

func RegisterBigfile(env *Env) {
  def := func(name string, min, max int, f bigfileFn) {
    defCtxPrim(env, name, min, max, func(args []*Cell, ectx evalCtx) (*Cell, error) {
      ctx := ectx.context()
      if ctx == nil {
        ctx = context.Background()
      }
      res, err := f(ctx, args)
      if err != nil && ctx.Err() != nil {
        return nil, cancelledErr()
      }
      if err != nil {
        return nil, fmt.Errorf("%s: %w", name, err)
      }
      return res, nil
    })
  }
  def("find-bigfile", 2, 4, fnFindBigfile)
  def("sort-bigfile", 2, 10, fnSortBigfile)
  def("merge-bigfiles", 2, 10, fnMergeBigfiles)
  def("insert-bigfile", 4, 4, fnInsertBigfile)
  def("delete-bigfile", 3, 3, fnDeleteBigfile)
}

func fnFindBigfile(ctx context.Context, args []*Cell) (*Cell, error) {
  if args[0].Type != STRING {
    return nil, fmt.Errorf("Regex muss String sein, got %s", args[0])
  }
  ein, err := bigfileEin(args[1])
  if err != nil {
    return nil, err
  }
  opts, err := bigfileOptionen(args[2:], ":aus")
  if err != nil {
    return nil, err
  }
  // -E none: rohe Bytes. Sonst rechnet rg UTF-16 um, und die Zeilennummern
  // passen nicht mehr zu delete-bigfile.
  suche := func(w io.Writer, nummern string) error {
    exit, err := bigfileProzess(ctx, w, "rg", "--no-config", "-a", "-E", "none",
      "--color", "never", "--no-heading", "--no-filename", nummern, "-e", args[0].Val, "--", ein)
    if exit == 1 { // kein Treffer
      return nil
    }
    return err
  }

  if aus := opts[":aus"]; aus != nil {
    n := 0
    err := bigfileAus(ctx, aus, func(t *os.File) error {
      if err := suche(t, "--no-line-number"); err != nil {
        return err
      }
      if _, err := t.Seek(0, io.SeekStart); err != nil {
        return err
      }
      s := bigfileZeilen(ctx, t)
      for s.Scan() {
        n++
      }
      return s.Err()
    })
    return MakeInt(int64(n)), err
  }

  var text strings.Builder
  if err := suche(&text, "--line-number"); err != nil {
    return nil, err
  }
  var treffer []*Cell
  for zeile := range strings.Lines(text.String()) {
    if len(treffer)%1024 == 0 && ctx.Err() != nil {
      return nil, ctx.Err()
    }
    nr, inhalt, _ := strings.Cut(strings.TrimSuffix(zeile, "\n"), ":")
    n, err := strconv.ParseInt(nr, 10, 64)
    if err != nil {
      return nil, fmt.Errorf("Ausgabe von rg nicht lesbar: %.80q", zeile)
    }
    // Clone: sonst hielte ein einzelner Treffer die ganze Ausgabe im Speicher.
    treffer = append(treffer, List(MakeInt(n), MakeStr(strings.Clone(inhalt))))
  }
  return SliceToCell(treffer), nil
}

func fnSortBigfile(ctx context.Context, args []*Cell) (*Cell, error) {
  return sortiere(ctx, args[:1], args[1], args[2:])
}

func fnMergeBigfiles(ctx context.Context, args []*Cell) (*Cell, error) {
  dateien, err := properList("Eingaben", args[0])
  if err != nil {
    return nil, err
  }
  if len(dateien) == 0 {
    return nil, errors.New("keine Eingabedatei")
  }
  return sortiere(ctx, dateien, args[1], args[2:], "-m")
}

// sortiere: gemeinsamer Kern von sort-bigfile und merge-bigfiles (modus -m).
func sortiere(ctx context.Context, dateien []*Cell, aus *Cell, optionen []*Cell, modus ...string) (*Cell, error) {
  s, err := neueSortierung(optionen)
  if err != nil {
    return nil, err
  }
  var pfade []string
  for _, d := range dateien {
    pfad, err := bigfileEin(d)
    if err != nil {
      return nil, err
    }
    pfade = append(pfade, pfad)
  }
  err = bigfileAus(ctx, aus, func(t *os.File) error {
    for _, pfad := range pfade {
      if err := s.pruefeFelder(ctx, pfad); err != nil {
        return err
      }
      if len(modus) == 0 {
        continue
      }
      exit, err := bigfileProzess(ctx, nil, "sort", append(slices.Clone(s.args), "-c", "--", pfad)...)
      if exit == 1 {
        return fmt.Errorf("Eingabe nicht sortiert: %w", err)
      }
      if err != nil {
        return err
      }
    }
    params := append(slices.Clone(s.args), modus...)
    params = append(params, "-T", filepath.Dir(t.Name()), "--")
    _, err := bigfileProzess(ctx, t, "sort", append(params, pfade...)...)
    return err
  })
  return aus, err
}

type sortierung struct {
  art     string
  feld    int // 0 = ganze Zeile
  trenner []byte
  args    []string // für sort
}

func neueSortierung(optionen []*Cell) (*sortierung, error) {
  opts, err := bigfileOptionen(optionen, ":art", ":feld", ":trenner", ":absteigend")
  if err != nil {
    return nil, err
  }
  s := &sortierung{art: ":text", trenner: []byte(";"), args: []string{"-s"}}
  if c := opts[":art"]; c != nil {
    if c.Type != ATOM || c.Val != ":text" && c.Val != ":zahl" && c.Val != ":datum" {
      return nil, fmt.Errorf(":art muss :text, :zahl oder :datum sein, got %s", c)
    }
    s.art = c.Val
  }
  if c := opts[":feld"]; c != nil {
    if s.feld, err = intArg(":feld", c); err != nil {
      return nil, err
    }
    if s.feld < 1 {
      return nil, fmt.Errorf(":feld zählt ab 1, got %d", s.feld)
    }
  }
  if c := opts[":trenner"]; c != nil {
    if c.Type != STRING || len(c.Val) != 1 || c.Val[0] >= 0x80 || c.Val == "\n" || c.Val == "\x00" {
      return nil, fmt.Errorf(":trenner muss ein String aus einem ASCII-Zeichen sein, got %s", c)
    }
    if s.feld == 0 {
      return nil, errors.New(":trenner gilt nur zusammen mit :feld")
    }
    s.trenner = []byte(c.Val)
  }
  // -n und -r global: ein Schlüssel mit eigenem Buchstaben (-k2,2n) erbt -r nicht.
  if c := opts[":absteigend"]; c != nil && IsTruthy(c) {
    s.args = append(s.args, "-r")
  }
  if s.feld > 0 {
    s.args = append(s.args, "-t", string(s.trenner))
  }
  switch {
  case s.art == ":datum": // Jahr, Monat, Tag
    f := max(s.feld, 1)
    for _, teil := range [][2]int{{7, 10}, {4, 5}, {1, 2}} {
      s.args = append(s.args, "-k", fmt.Sprintf("%d.%d,%d.%d", f, teil[0], f, teil[1]))
    }
  case s.feld > 0:
    s.args = append(s.args, "-k", fmt.Sprintf("%d,%d", s.feld, s.feld))
  }
  if s.art == ":zahl" {
    s.args = append(s.args, "-n")
  }
  return s, nil
}

// pruefeFelder: sort ordnet ungültige Zahlen und Daten still irgendwo ein.
func (s *sortierung) pruefeFelder(ctx context.Context, pfad string) error {
  gueltig, form := istZahl, "Zahl mit Dezimalpunkt"
  switch s.art {
  case ":text":
    return nil
  case ":datum":
    gueltig, form = istDatum, "Datum TT.MM.JJJJ"
  }
  f, err := os.Open(pfad)
  if err != nil {
    return err
  }
  defer f.Close()
  z := bigfileZeilen(ctx, f)
  for n := 1; z.Scan(); n++ {
    feld, da := bytes.TrimSuffix(z.Bytes(), []byte("\r")), true
    for i := 1; i < s.feld && da; i++ {
      _, feld, da = bytes.Cut(feld, s.trenner)
    }
    if !da {
      return fmt.Errorf("'%s' Zeile %d: Feld %d fehlt", pfad, n, s.feld)
    }
    if s.feld > 0 {
      feld, _, _ = bytes.Cut(feld, s.trenner)
    }
    if !gueltig(feld) {
      return fmt.Errorf("'%s' Zeile %d: %s erwartet, got %.40q", pfad, n, form, feld)
    }
  }
  return z.Err()
}

// istZahl nimmt nur an, was sort -n unter LC_ALL=C ganz liest: Leerzeichen
// und Tabs am Rand, Minus, Ziffern, ein Punkt.
func istZahl(b []byte) bool {
  b = bytes.TrimPrefix(bytes.Trim(b, " \t"), []byte("-"))
  ganz, bruch, _ := bytes.Cut(b, []byte("."))
  return len(ganz)+len(bruch) > 0 && nurZiffern(ganz) && nurZiffern(bruch)
}

func nurZiffern(b []byte) bool {
  for _, c := range b {
    if c < '0' || c > '9' {
      return false
    }
  }
  return true
}

func istDatum(b []byte) bool {
  _, err := time.Parse("02.01.2006", string(b))
  return err == nil
}

func fnInsertBigfile(ctx context.Context, args []*Cell) (*Cell, error) {
  n, err := intArg("Zeile", args[2])
  if err != nil {
    return nil, err
  }
  if n < 0 {
    return nil, fmt.Errorf("Zeile %d gibt es nicht", n)
  }
  if args[3].Type != STRING {
    return nil, fmt.Errorf("Text muss String sein, got %s", args[3])
  }
  text := args[3].Val
  if !strings.HasSuffix(text, "\n") {
    text += "\n"
  }
  return args[1], bigfileUmbau(ctx, args[0], args[1], func(f, t *os.File) error {
    if n > 0 {
      return aendereZeilen(ctx, f, t, []int{n}, text)
    }
    if _, err := t.WriteString(text); err != nil {
      return err
    }
    return aendereZeilen(ctx, f, t, nil, "")
  })
}

func fnDeleteBigfile(ctx context.Context, args []*Cell) (*Cell, error) {
  if args[2].Type == ATOM && args[2].Val == ":dubletten" {
    n := 0
    err := bigfileUmbau(ctx, args[0], args[1], func(f, t *os.File) (err error) {
      n, err = ohneDubletten(ctx, f, t)
      return err
    })
    return MakeInt(int64(n)), err
  }
  zellen := []*Cell{args[2]}
  switch args[2].Type {
  case NUMBER:
  case LIST, NIL:
    var err error
    if zellen, err = properList("Zeilen", args[2]); err != nil {
      return nil, err
    }
  default:
    return nil, fmt.Errorf("Zeilennummer, Liste oder :dubletten erwartet, got %s", args[2])
  }
  nummern := make([]int, len(zellen))
  for i, c := range zellen {
    n, err := intArg("Zeile", c)
    if err != nil {
      return nil, err
    }
    if n < 1 {
      return nil, fmt.Errorf("Zeile %d gibt es nicht, Zeilen zählen ab 1", n)
    }
    nummern[i] = n
  }
  slices.Sort(nummern)
  nummern = slices.Compact(nummern)
  err := bigfileUmbau(ctx, args[0], args[1], func(f, t *os.File) error {
    return aendereZeilen(ctx, f, t, nummern, "")
  })
  return MakeInt(int64(len(nummern))), err
}

// aendereZeilen kopiert f nach t. Die Zeilen in nummern (aufsteigend, ohne
// Doppelte) fehlen dort; mit text bleiben sie, und text folgt auf sie.
func aendereZeilen(ctx context.Context, f, t *os.File, nummern []int, text string) error {
  w := bufio.NewWriterSize(t, 1<<20) // bufio merkt sich Fehler bis Flush
  buf := make([]byte, 1<<20)
  zeile, offen := 1, false // offen: von zeile kam schon ein Stück ohne "\n"
  for len(nummern) > 0 {
    m, err := ctxReader{ctx, f}.Read(buf)
    block := buf[:m]
    if n := bytes.Count(block, []byte("\n")); m > 0 && zeile+n < nummern[0] {
      w.Write(block)
      zeile += n
      offen = block[m-1] != '\n'
      block = nil
    }
    for len(block) > 0 {
      if len(nummern) == 0 {
        w.Write(block)
        break
      }
      ende := bytes.IndexByte(block, '\n') + 1
      offen = ende == 0
      if offen {
        ende = len(block)
      }
      treffer := zeile == nummern[0]
      if !treffer || text != "" {
        w.Write(block[:ende])
      }
      block = block[ende:]
      if offen {
        break
      }
      zeile++
      if treffer {
        w.WriteString(text)
        nummern = nummern[1:]
      }
    }
    if err == io.EOF && len(nummern) > 0 {
      if !offen {
        zeile--
      } else if zeile == nummern[0] { // letzte Zeile ohne "\n"
        if text != "" {
          w.WriteString("\n" + text)
        }
        nummern = nummern[1:]
      }
      if len(nummern) > 0 {
        return fmt.Errorf("Zeile %d gibt es nicht, '%s' hat %d Zeilen", nummern[0], f.Name(), zeile)
      }
    } else if err != nil && err != io.EOF {
      return err
    }
  }
  if err := w.Flush(); err != nil {
    return err
  }
  for { // Rest: der Kern kopiert (copy_file_range), in Stücken wegen Abbruch
    if err := ctx.Err(); err != nil {
      return err
    }
    if _, err := io.CopyN(t, f, 64<<20); err == io.EOF {
      return nil
    } else if err != nil {
      return err
    }
  }
}

// ohneDubletten merkt sich je verschiedener Zeile 128 Bit Hash statt der
// Zeile. Zwei gleiche Hashes bei verschiedenen Zeilen: etwa 1e-21 bei 1e9 Zeilen.
func ohneDubletten(ctx context.Context, f, t *os.File) (int, error) {
  a, b := maphash.MakeSeed(), maphash.MakeSeed()
  gesehen := map[[2]uint64]struct{}{}
  w := bufio.NewWriterSize(t, 1<<20)
  n := 0
  s := bigfileZeilen(ctx, f)
  for s.Scan() {
    h := [2]uint64{maphash.Bytes(a, s.Bytes()), maphash.Bytes(b, s.Bytes())}
    vorher := len(gesehen)
    gesehen[h] = struct{}{}
    if len(gesehen) == vorher {
      n++
      continue
    }
    w.Write(s.Bytes())
    w.WriteByte('\n')
  }
  if err := s.Err(); err != nil {
    return 0, err
  }
  return n, w.Flush()
}

// ---- Gemeinsames ----

func bigfileOptionen(args []*Cell, erlaubt ...string) (map[string]*Cell, error) {
  if len(args)%2 != 0 {
    return nil, errors.New("Schlüsselwort ohne Wert")
  }
  opts := map[string]*Cell{}
  for i := 0; i < len(args); i += 2 {
    if args[i].Type != ATOM || !slices.Contains(erlaubt, args[i].Val) {
      return nil, fmt.Errorf("unbekanntes Schlüsselwort %s", args[i])
    }
    opts[args[i].Val] = args[i+1]
  }
  return opts, nil
}

// bigfileEin liefert den absoluten Pfad einer Eingabedatei. Nur normale
// Dateien: rg durchsuchte sonst ganze Verzeichnisse.
func bigfileEin(c *Cell) (string, error) {
  if c.Type != STRING {
    return "", fmt.Errorf("Dateiname muss String sein, got %s", c)
  }
  pfad, err := resolvePath(c.Val)
  if err != nil {
    return "", err
  }
  st, err := os.Stat(pfad)
  if err != nil {
    return "", err
  }
  if !st.Mode().IsRegular() {
    return "", fmt.Errorf("'%s' ist keine normale Datei", pfad)
  }
  return filepath.Abs(pfad)
}

// bigfileAus lässt f in eine Zwischendatei neben dem Ziel schreiben und
// benennt sie erst nach Erfolg um; Eingabe und Ziel dürfen dieselbe Datei sein.
// Eigenes Verzeichnis, damit auch die Zwischendateien eines beendeten sort
// verschwinden.
func bigfileAus(ctx context.Context, aus *Cell, f func(t *os.File) error) error {
  if aus.Type != STRING {
    return fmt.Errorf("Dateiname muss String sein, got %s", aus)
  }
  if aus.Val == sysStdout || aus.Val == sysStderr {
    return fmt.Errorf("Ziel '%s' ist keine Datei", aus.Val)
  }
  ziel, err := filepath.Abs(resolveWritePath(aus.Val))
  if err != nil {
    return err
  }
  rechte := os.FileMode(0644) // wie file-write
  _, err = os.Lstat(ziel)
  vorhanden := err == nil
  if vorhanden {
    if ziel, err = filepath.EvalSymlinks(ziel); err != nil {
      return err
    }
    st, err := os.Stat(ziel)
    if err != nil {
      return err
    }
    if !st.Mode().IsRegular() {
      return fmt.Errorf("Ziel '%s' ist keine normale Datei", ziel)
    }
    // Umbenennen ginge auch über eine schreibgeschützte Datei hinweg.
    probe, err := os.OpenFile(ziel, os.O_WRONLY, 0)
    if err != nil {
      return err
    }
    probe.Close()
    rechte = st.Mode().Perm()
  }
  dir, err := os.MkdirTemp(filepath.Dir(ziel), ".bigfile-*")
  if err != nil {
    return err
  }
  defer os.RemoveAll(dir)
  t, err := os.OpenFile(filepath.Join(dir, "aus"), os.O_RDWR|os.O_CREATE|os.O_EXCL, rechte)
  if err != nil {
    return err
  }
  defer t.Close()
  if vorhanden { // ohne umask
    if err := t.Chmod(rechte); err != nil {
      return err
    }
  }
  if err := f(t); err != nil {
    return err
  }
  if err := t.Close(); err != nil {
    return err
  }
  if err := ctx.Err(); err != nil {
    return err
  }
  return os.Rename(t.Name(), ziel)
}

// bigfileUmbau: bigfileAus mit geöffneter Eingabe.
func bigfileUmbau(ctx context.Context, ein, aus *Cell, f func(f, t *os.File) error) error {
  pfad, err := bigfileEin(ein)
  if err != nil {
    return err
  }
  e, err := os.Open(pfad)
  if err != nil {
    return err
  }
  defer e.Close()
  return bigfileAus(ctx, aus, func(t *os.File) error { return f(e, t) })
}

// bigfileProzess startet ein Programm ohne Shell und wartet auf sein Ende;
// ein Abbruch beendet es. Bei einem Fehler steht seine Meldung im Text.
func bigfileProzess(ctx context.Context, w io.Writer, programm string, args ...string) (int, error) {
  var meldung bytes.Buffer
  cmd := exec.CommandContext(ctx, programm, args...)
  cmd.Env = append(os.Environ(), "LC_ALL=C") // der letzte Eintrag gilt (os/exec)
  cmd.Stdout, cmd.Stderr = w, &meldung
  err := cmd.Run()
  var ende *exec.ExitError
  switch {
  case errors.Is(err, exec.ErrNotFound):
    return -1, fmt.Errorf("Programm %s fehlt: %w", programm, err)
  case !errors.As(err, &ende):
    return 0, err
  case meldung.Len() == 0:
    return ende.ExitCode(), fmt.Errorf("%s: %w", programm, err)
  }
  // sort nennt bei -c auch die Zeile selbst, sie kann beliebig lang sein.
  return ende.ExitCode(), fmt.Errorf("%.1000s", bytes.TrimSpace(meldung.Bytes()))
}

// ctxReader macht Leseschleifen abbrechbar.
type ctxReader struct {
  ctx context.Context
  r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
  if err := c.ctx.Err(); err != nil {
    return 0, err
  }
  return c.r.Read(p)
}

// bigfileZeilen liefert Zeilen beliebiger Länge ohne "\n"; ein "\r" bleibt.
func bigfileZeilen(ctx context.Context, r io.Reader) *bufio.Scanner {
  s := bufio.NewScanner(ctxReader{ctx, r})
  s.Buffer(make([]byte, 1<<20), math.MaxInt)
  s.Split(func(b []byte, ende bool) (int, []byte, error) {
    if i := bytes.IndexByte(b, '\n'); i >= 0 {
      return i + 1, b[:i], nil
    }
    if ende && len(b) > 0 {
      return len(b), b, nil
    }
    return 0, nil, nil
  })
  return s
}
