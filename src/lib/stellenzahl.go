//**********************************************************************
//  lib/stellenzahl.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5.5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261129
//**********************************************************************
// Stellenzahl der Go-Primitiven (Spec 2026-11-29): jede Registrierung
// deklariert min/max, eine Hülle prüft len(args), bevor die Funktion
// läuft. EINZIGE Stelle für diese Prüfung — anonFn/anonCtxFn nur für
// Funktionen, die zur Laufzeit entstehen.
//**********************************************************************

package lib

import "fmt"

// primStellen liegt im Env-Feld der FUNC-Cell (Cell wächst nicht,
// TestCellSize). ctx ist die Fassung mit Rückruf (defCtxPrim), sonst nil.
type primStellen struct {
  min, max int // max -1 = variadisch
  ctx      ctxFn
  ziel     zielFn // nur funcall/apply (defZielPrim), sonst nil
}

// zielFn: Funktion und Argumente eines funcall/apply, Stellenzahl geprüft.
// Das Trampolin ruft damit Lambdas in Tail-Position ohne Stack (TCO).
type zielFn func(args []*Cell) (*Cell, []*Cell, error)

func stellenFehler(name string, min, max, n int) error {
  if n < min {
    return fmt.Errorf("%s: zu wenige Argumente", name)
  }
  return fmt.Errorf("%s: zu viele Argumente (%d überzählig)", name, n-max)
}

// defPrim registriert eine Primitive mit Stellenzahl; max = -1 variadisch.
func defPrim(env *Env, name string, min, max int, f func([]*Cell) (*Cell, error)) {
  _ = env.Set(name, &Cell{Type: FUNC, Env: &primStellen{min: min, max: max}, Fn: func(args []*Cell) (*Cell, error) {
    if n := len(args); n < min || max >= 0 && n > max {
      return nil, stellenFehler(name, min, max, n)
    }
    return f(args)
  }})
}

// defCtxPrim: defPrim für Primitiven mit Rückruf (ctxFn, siehe callFunc).
func defCtxPrim(env *Env, name string, min, max int, f ctxFn) {
  g := func(args []*Cell, ectx evalCtx) (*Cell, error) {
    if n := len(args); n < min || max >= 0 && n > max {
      return nil, stellenFehler(name, min, max, n)
    }
    return f(args, ectx)
  }
  _ = env.Set(name, &Cell{Type: FUNC, Env: &primStellen{min: min, max: max, ctx: g}, Fn: func(args []*Cell) (*Cell, error) {
    return g(args, evalCtx{})
  }})
}

// defZielPrim: defCtxPrim für funcall/apply; f löst Ziel und Argumente auf
// (im Env der Registrierung), der Aufruf folgt hier oder im Trampolin.
func defZielPrim(env *Env, name string, min, max int, f zielFn) {
  ziel := func(args []*Cell) (*Cell, []*Cell, error) {
    if n := len(args); n < min || max >= 0 && n > max {
      return nil, nil, stellenFehler(name, min, max, n)
    }
    return f(args)
  }
  g := func(args []*Cell, ectx evalCtx) (*Cell, error) {
    fn, a, err := ziel(args)
    if err != nil {
      return nil, err
    }
    return applyWithCtx(fn, a, ectx)
  }
  _ = env.Set(name, &Cell{Type: FUNC, Env: &primStellen{min: min, max: max, ctx: g, ziel: ziel}, Fn: func(args []*Cell) (*Cell, error) {
    return g(args, evalCtx{})
  }})
}

// DefPrim: defPrim für Pakete außerhalb von lib (swank).
func DefPrim(env *Env, name string, min, max int, f func([]*Cell) (*Cell, error)) {
  defPrim(env, name, min, max, f)
}

// Stellenzahl liefert die deklarierte Stellenzahl einer registrierten
// Primitive; ok = false für alles andere (Lambda, anonFn, Trace-Hülle).
func Stellenzahl(c *Cell) (min, max int, ok bool) {
  if c == nil || c.Type != FUNC {
    return 0, 0, false
  }
  s, ok := c.Env.(*primStellen)
  if !ok {
    return 0, 0, false
  }
  return s.min, s.max, true
}

// anonFn: FUNC-Cell ohne Stellenzahl — nur für Funktionen, die zur
// Laufzeit entstehen, nie für eine Registrierung (dafür defPrim).
func anonFn(f func([]*Cell) (*Cell, error)) *Cell {
  return &Cell{Type: FUNC, Fn: f}
}
