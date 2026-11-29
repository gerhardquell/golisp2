//**********************************************************************
//  lib/stellenzahl_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5.5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261129
//**********************************************************************
// Stellenzahl der Go-Primitiven (Spec 2026-11-29 E5): ohne Liste über
// alle FUNC-Bindungen von BaseEnv. Die Hülle prüft vor der Funktion,
// darum ist max+1 auch für exit/system/file-write nebenwirkungsfrei.
//**********************************************************************

package lib

import (
  "strings"
  "testing"
)

func nilArgs(n int) []*Cell {
  a := make([]*Cell, n)
  for i := range a {
    a[i] = MakeNil()
  }
  return a
}

// pruefeStellenzahlen: gemeinsam für lib und swank (Env von außen).
func pruefeStellenzahlen(t *testing.T, env *Env) {
  t.Helper()
  geprueft := 0
  for _, name := range env.Symbols() {
    c, err := env.Get(name)
    if err != nil || c.Type != FUNC {
      continue
    }
    min, max, ok := Stellenzahl(c)
    if !ok {
      t.Errorf("%s: FUNC ohne Stellenzahl (defPrim statt anonFn)", name)
      continue
    }
    rufe := []func([]*Cell) (*Cell, error){c.Fn}
    if s := c.Env.(*primStellen); s.ctx != nil {
      rufe = append(rufe, func(a []*Cell) (*Cell, error) { return s.ctx(a, evalCtx{}) })
    }
    for _, ruf := range rufe {
      if max >= 0 {
        _, err := ruf(nilArgs(max + 1))
        if want := name + ": zu viele Argumente (1 überzählig)"; err == nil || err.Error() != want {
          t.Errorf("%s mit %d Argumenten: got %v, want %q", name, max+1, err, want)
        }
      }
      if min > 0 {
        _, err := ruf(nilArgs(min - 1))
        if want := name + ": zu wenige Argumente"; err == nil || err.Error() != want {
          t.Errorf("%s mit %d Argumenten: got %v, want %q", name, min-1, err, want)
        }
      }
    }
    geprueft++
  }
  if geprueft == 0 {
    t.Fatal("keine FUNC-Bindung gefunden")
  }
}

func TestPrimitivenStellenzahl(t *testing.T) {
  pruefeStellenzahlen(t, BaseEnv())
}

// Spec Abschnitt 0: früher still verworfen, jetzt laut.
func TestStellenzahlBeispiele(t *testing.T) {
  for _, c := range []struct{ src, want string }{
    {`(cons 1 2 3)`, "cons: zu viele Argumente (1 überzählig)"},
    {`(car '(1 2) 5)`, "car: zu viele Argumente (1 überzählig)"},
    {`(abs 1 2)`, "abs: zu viele Argumente (1 überzählig)"},
    {`(substring "hallo" 1 3 9)`, "substring: zu viele Argumente (1 überzählig)"},
    {`(funcall 'cons 1 2 3)`, "cons: zu viele Argumente (1 überzählig)"},
    {`(not 1 2)`, "not: zu viele Argumente (1 überzählig)"},
    {`(not)`, "not: zu wenige Argumente"},
    {`(cons 1)`, "cons: zu wenige Argumente"},
  } {
    _, err := evalStr(c.src)
    if err == nil || !strings.Contains(err.Error(), c.want) {
      t.Errorf("%s: got %v, want %q", c.src, err, c.want)
    }
  }
  // Unverändert erlaubt
  evalEq(t, `(cons 1 2)`, "(1 . 2)")
  evalEq(t, `(not 1)`, "()")
  evalEq(t, `(+)`, "0")
}
