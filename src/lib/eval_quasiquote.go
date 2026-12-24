//**********************************************************************
//  lib/eval_quasiquote.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260616 (aufgespalten aus eval.go)
//**********************************************************************
// quasiquote / unquote / unquote-splice mit Verschachtelungs-Tiefenzählung.
// `,x` wertet x aus; `,@x` splietet eine Liste in die umgebende Liste.
// `depth` trackt geschachtelte Quasiquote-Ebenen (`` ` `,x ` ``).
//**********************************************************************

package lib

import "fmt"

// quasiquote: `expr → wertet unquote/unquote-splice innerhalb aus
func evalQuasiquote(args *Cell, env *Env, ectx evalCtx) (*Cell, error) {
  if args == nil || args.Type != LIST {
    return nil, fmt.Errorf("quasiquote: 1 Argument nötig")
  }
  return evalQQ(args.Car, env, 1, ectx)
}

func evalQQ(expr *Cell, env *Env, depth int, ectx evalCtx) (*Cell, error) {
  if expr == nil { return MakeNil(), nil }
  if expr.Type != LIST { return expr, nil }
  // Verschachtelte Vorlagen zählen mit, ihre Länge nicht (evalQQList iteriert).
  ectx = ectx.child()
  if err := ectx.check(); err != nil { return nil, err }

  if expr.Car != nil && expr.Car.Type == ATOM {
    switch expr.Car.Val {
    case "quasiquote":
      inner, err := evalQQ(expr.Cdr.Car, env, depth+1, ectx)
      if err != nil { return nil, err }
      return Cons(MakeAtom("quasiquote"), Cons(inner, MakeNil())), nil
    case "unquote":
      if depth == 1 {
        v, err := evalWithCtx(expr.Cdr.Car, env, ectx.child())
        return Primary(v), err
      }
      inner, err := evalQQ(expr.Cdr.Car, env, depth-1, ectx)
      if err != nil { return nil, err }
      return Cons(MakeAtom("unquote"), Cons(inner, MakeNil())), nil
    case "unquote-splice":
      if depth == 1 {
        return nil, fmt.Errorf("unquote-splice: nur in Liste erlaubt")
      }
      inner, err := evalQQ(expr.Cdr.Car, env, depth-1, ectx)
      if err != nil { return nil, err }
      return Cons(MakeAtom("unquote-splice"), Cons(inner, MakeNil())), nil
    }
  }
  return evalQQList(expr, env, depth, ectx)
}

func evalQQList(lst *Cell, env *Env, depth int, ectx evalCtx) (*Cell, error) {
  kopf := Cell{Cdr: MakeNil()}
  ende := &kopf
  haenge := func(c *Cell) {
    ende.Cdr = Cons(c, MakeNil())
    ende = ende.Cdr
  }
  ring := neuerRing(lst)
  for p := lst; p != nil; p = p.Cdr {
    if p.Type != LIST {
      ende.Cdr = p // Listenende oder Punktpaar
      break
    }
    if p != lst && ring.zirkulaer(p) { return nil, errZirkulaer("quasiquote") }
    car := p.Car

    // unquote-splice: ,@expr → gesplicete Liste einfügen
    if depth == 1 && car != nil && car.Type == LIST &&
      car.Car != nil && car.Car.Type == ATOM && car.Car.Val == "unquote-splice" {
      spliced, err := evalWithCtx(car.Cdr.Car, env, ectx.child())
      if err != nil { return nil, err }
      s := Primary(spliced)
      sring := neuerRing(s)
      for q := s; q != nil && q.Type == LIST; q = q.Cdr {
        if q != s && sring.zirkulaer(q) { return nil, errZirkulaer("quasiquote") }
        haenge(q.Car)
      }
      continue
    }

    c, err := evalQQ(car, env, depth, ectx)
    if err != nil { return nil, err }
    haenge(c)
  }
  return kopf.Cdr, nil
}
