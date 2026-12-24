//**********************************************************************
//  lib/remove_duplicates_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5-6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261224
//**********************************************************************
// remove-duplicates als Go-Primitive (0.46.1): nahezu linear, Ergebnis
// Zelle für Zelle wie die frühere Lisp-Fassung über member.
//**********************************************************************

package lib

import (
  "context"
  "fmt"
  "math"
  "math/rand"
  "strings"
  "testing"
  "time"
)

// rdAlt: Fassung aus stdlib.lisp bis 0.46.0, Vergleichsmaßstab.
const rdAlt = `(defun rd-alt (lst)
  (define (rd-acc l acc)
    (cond ((null l)             (reverse acc))
          ((member (car l) acc) (rd-acc (cdr l) acc))
          (t                    (rd-acc (cdr l) (cons (car l) acc)))))
  (rd-acc lst ()))`

func rdEnv(t *testing.T) *Env {
  t.Helper()
  env := BaseEnv()
  if err := LoadStdlib(env); err != nil {
    t.Fatal(err)
  }
  if _, err := sbRun(env, rdAlt); err != nil {
    t.Fatal(err)
  }
  return env
}

// rdVergleiche: beide Fassungen liefern dieselben Zellen oder denselben
// Fehler (bis auf den Funktionsnamen: die alte Fassung meldet member/equal?).
func rdVergleiche(t *testing.T, env *Env, liste *Cell) (fehler bool) {
  t.Helper()
  env.Set("rd-liste", liste)
  alt, errAlt := sbRun(env, "(rd-alt rd-liste)")
  neu, errNeu := sbRun(env, "(remove-duplicates rd-liste)")
  if (errAlt == nil) != (errNeu == nil) {
    t.Fatalf("alt %v, neu %v bei %s", errAlt, errNeu, liste)
  }
  if errAlt != nil {
    return true
  }
  a, n := CellToSlice(alt), CellToSlice(neu)
  if len(a) != len(n) {
    t.Fatalf("Länge alt %d, neu %d bei %s:\nalt %s\nneu %s", len(a), len(n), liste, alt, neu)
  }
  for i := range a {
    if a[i] != n[i] {
      t.Fatalf("Element %d: alt %s, neu %s bei %s", i, a[i], n[i], liste)
    }
  }
  return false
}

// rdGenerator: gemischte Werte aus kleinem Vorrat, damit Duplikate häufig sind.
type rdGenerator struct {
  r      *rand.Rand
  fertig []*Cell // Zellen mit Identität: Vektoren, Hash-Tabellen, Funktionen, NaN
}

func (g *rdGenerator) wert(tiefe int) *Cell {
  arten := 12
  if tiefe >= 3 {
    arten = 9
  }
  switch g.r.Intn(arten) {
  case 0:
    return MakeInt(int64(g.r.Intn(4)))
  case 1:
    return MakeNum(float64(g.r.Intn(4)))
  case 2:
    return MakeNum([]float64{0, math.Copysign(0, -1), math.NaN(), math.Inf(1), 0.5}[g.r.Intn(5)])
  case 3:
    return MakeStr([]string{"", "a", "b", "nil", "1"}[g.r.Intn(5)])
  case 4:
    return MakeAtom([]string{"a", "b", "t", "1x"}[g.r.Intn(4)])
  case 5:
    return &Cell{Type: CHARACTER, Int: int64('a' + g.r.Intn(3))}
  case 6:
    return MakeNil()
  case 7:
    return g.fertig[g.r.Intn(len(g.fertig))]
  case 8:
    // länger als der gehashte Teil, Unterschied am Anfang, in der Mitte, am Ende
    b := []byte(strings.Repeat("x", 9000+g.r.Intn(2)))
    b[[]int{0, 4500, len(b) - 1}[g.r.Intn(3)]] = "xy"[g.r.Intn(2)]
    return MakeStr(string(b))
  }
  c := MakeNil()
  if g.r.Intn(4) == 0 {
    c = g.wert(tiefe + 1) // Punktliste (oder zufällig eine echte)
  }
  for i := g.r.Intn(4); i >= 0; i-- {
    c = Cons(g.wert(tiefe+1), c)
  }
  return c
}

func TestRemoveDuplicatesZufall(t *testing.T) {
  env := rdEnv(t)
  fertig, err := sbRun(env, `(list (vector 1) (vector 1) (make-hash-table) (make-hash-table)
    (lambda (x) x) (lambda (x) x) (lambda (y) y) (lambda (x) (+ x 1)) car cdr when unless)`)
  if err != nil {
    t.Fatal(err)
  }
  g := &rdGenerator{r: rand.New(rand.NewSource(20261224)), fertig: append(CellToSlice(fertig), MakeNum(math.NaN()))}
  for lauf := 0; lauf < 5000; lauf++ {
    liste := MakeNil()
    for i := g.r.Intn(60); i > 0; i-- {
      liste = Cons(g.wert(0), liste)
    }
    rdVergleiche(t, env, liste)
  }
}

// Lange gemeinsame Anfänge (jenseits des Schlüssels) und Ringe als Elemente:
// auch dann entscheidet cellEqual, samt seiner Fehler.
func TestRemoveDuplicatesSonderfaelle(t *testing.T) {
  env := rdEnv(t)
  for _, f := range []struct {
    src    string
    fehler bool
  }{
    {`(mapcar (lambda (i) (append (make-list 400) (list (mod i 7)))) (iota 40))`, false},
    {`(let ((r (list 1 2))) (nconc r r) (list r 1 r '(1 2)))`, false},
    {`(let ((r (list 1 2))) (nconc r r) (list '(1 2) r r))`, false},
    {`(let ((r (list 1 2))) (nconc r r) (list '(3) r r '(3)))`, false},
    {`(let ((r (list 1))) (rplacd r r) (list '(1 2) r))`, true},
    {`(let ((r (list 1)) (s (list 1))) (rplacd r r) (rplacd s s) (list (list r 1) (list s 2)))`, true},
    {`(let ((r (list 1))) (rplaca r r) (list r 1 r))`, false},
    {`(let ((r (iota 400)) (s (iota 400))) (nconc r r) (nconc s s) (list r s))`, true},
  } {
    liste, err := sbRun(env, f.src)
    if err != nil {
      t.Fatal(err)
    }
    if got := rdVergleiche(t, env, liste); got != f.fehler {
      t.Errorf("%s: Fehler %v, want %v", f.src, got, f.fehler)
    }
  }
}

func TestRemoveDuplicatesFehler(t *testing.T) {
  pruefeFrist(t, map[string]string{
    `(remove-duplicates '(1 2 . 3))`:  "",
    `(remove-duplicates 5)`:           "",
    `(remove-duplicates "aa")`:        "",
    `(remove-duplicates (vector 1 1))`: "",
    `(remove-duplicates r)`:           "remove-duplicates: zirkuläre Liste",
    `(remove-duplicates ein)`:         "remove-duplicates: zirkuläre Liste",
  })
}

// 200000 verschiedene Werte: quadratisch wären das Minuten.
func TestRemoveDuplicatesSchnell(t *testing.T) {
  env := rdEnv(t)
  for name, element := range map[string]func(i int) *Cell{
    "Ganzzahlen": func(i int) *Cell { return MakeInt(int64(i)) },
    "Strings":    func(i int) *Cell { return MakeStr(fmt.Sprint("s", i)) },
    "Listen":     func(i int) *Cell { return Cons(MakeAtom("k"), Cons(MakeInt(int64(i)), MakeNil())) },
    "NaN":        func(i int) *Cell { return MakeNum(math.NaN()) },
  } {
    liste := MakeNil()
    for i := 0; i < 200000; i++ {
      liste = Cons(element(i), liste)
    }
    env.Set("rd-liste", liste)
    fertig := make(chan string, 1)
    start := time.Now()
    go func() {
      n, err := sbRun(env, "(length (remove-duplicates rd-liste))")
      fertig <- fmt.Sprint(n, err)
    }()
    select {
    case got := <-fertig:
      if got != "200000 <nil>" {
        t.Errorf("%s: %s", name, got)
      }
      t.Logf("%s: %v", name, time.Since(start))
    case <-time.After(5 * time.Second):
      t.Fatalf("%s: läuft nach 5 s noch", name)
    }
  }
}

// rdLang: String der Länge 2^n durch Verdoppeln.
const rdLang = `(defun lang (n) (let ((s "x")) (dotimes (i n) (set! s (string-append s s))) s))
  (defun baum (n) (let ((b 1)) (dotimes (i n) (set! b (cons b b))) b)) `

// Lange Strings gehen nicht in voller Länge in den Schlüssel ein; gleicher
// Anfang bei gleicher Länge (Pfade) füllt trotzdem keinen gemeinsamen Korb.
func TestRemoveDuplicatesLangeStrings(t *testing.T) {
  for src, want := range map[string]string{
    `(length (remove-duplicates (make-list 100000 :initial-element (lang 22))))`: "1",
    `(let ((s (lang 13))) (length (remove-duplicates
       (mapcar (lambda (i) (string-append s (number->string (+ i 100000)))) (iota 10000)))))`: "10000",
    // Unterschied in der Mitte
    `(let ((s (lang 10))) (length (remove-duplicates
       (mapcar (lambda (i) (string-append s (number->string (+ i 100000)) s)) (iota 20000)))))`: "20000",
  } {
    env := rdEnv(t)
    fertig := make(chan string, 1)
    start := time.Now()
    go func() {
      n, err := sbRun(env, rdLang+src)
      fertig <- fmt.Sprint(n, err)
    }()
    select {
    case got := <-fertig:
      if got != want+" <nil>" {
        t.Errorf("%s: %s", src, got)
      }
      t.Logf("%v: %s", time.Since(start), src)
    case <-time.After(3 * time.Second):
      t.Errorf("%s: läuft nach 3 s noch", src)
    }
  }
}

// Abbruch-Kontext greift zeitnah in jeder Schleife. Direkt an der Primitive
// gemessen: sandbox-eval kehrt zur Frist zurück, auch wenn sie weiterrechnet.
func TestRemoveDuplicatesAbbruch(t *testing.T) {
  for name, src := range map[string]string{
    "Schlüssel": `(make-list 200000 :initial-element (make-list 256 :initial-element (lang 22)))`,
    "gleicher Anfang": `(let ((k (make-list 400 :initial-element 1)))
       (mapcar (lambda (i) (append k (list i))) (iota 20000)))`,
    // letztes Element: jeder Vergleich mit dem Korb dauert für sich lange
    "ein Element gegen den Korb": `(let ((b (baum 18)))
       (append (mapcar (lambda (i) (cons b i)) (iota 3000)) (list (cons (baum 18) 'x))))`,
  } {
    liste, err := sbRun(rdEnv(t), rdLang+src)
    if err != nil {
      t.Fatal(err)
    }
    ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
    start := time.Now()
    _, err = fnRemoveDuplicates([]*Cell{liste}, evalCtx{run: &runState{ctx: ctx}})
    dauer := time.Since(start)
    cancel()
    if err == nil || !strings.Contains(err.Error(), "eval: cancelled") {
      t.Errorf("%s: Fehler %v", name, err)
    }
    if dauer > 800*time.Millisecond {
      t.Errorf("%s: Abbruch erst nach %v", name, dauer)
    }
    t.Logf("%s: Abbruch nach %v", name, dauer)
  }
}
