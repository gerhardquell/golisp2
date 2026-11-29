//**********************************************************************
//  lib/swank/env.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260618
//**********************************************************************
// Per-connection SWANK primitives: send-event, print, println,
// value-string.
//**********************************************************************

package swank

import (
  "fmt"
  "strings"

  "golisp2/src/lib"
)

// RegisterSwankEnv registers connection-bound SWANK primitives.
// send writes an event Cell to Emacs.
func RegisterSwankEnv(env *lib.Env, send func(*lib.Cell) error) {
  // Redirect all lib output (format t, ga-print, print, println) to Emacs —
  // stderr (warn, WARN-Meldungen, trace) ebenso, sonst landet es im Journal.
  toEmacs := func(s string) error {
    event := lib.Cons(
      lib.MakeAtom(":write-string"),
      lib.Cons(lib.MakeStr(s), lib.MakeNil()),
    )
    return send(event)
  }
  lib.SetOutputWriter(toEmacs)
  lib.SetErrorWriter(toEmacs)

  lib.DefPrim(env, "swank-send-event", 1, 1, func(args []*lib.Cell) (*lib.Cell, error) {
    if err := send(args[0]); err != nil {
      return nil, fmt.Errorf("swank-send-event: %w", err)
    }
    return lib.MakeNil(), nil
  })

  lib.DefPrim(env, "swank-print", 0, -1, func(args []*lib.Cell) (*lib.Cell, error) {
    return swankPrint(args, send, false)
  })

  lib.DefPrim(env, "swank-println", 0, -1, func(args []*lib.Cell) (*lib.Cell, error) {
    return swankPrint(args, send, true)
  })

  lib.DefPrim(env, "swank--value-string", 1, 1, func(args []*lib.Cell) (*lib.Cell, error) {
    return lib.MakeStr(args[0].String()), nil
  })

  // swank--read-all: String -> Liste aller gelesenen Formen. Für
  // listener-eval mit mehreren Formen pro Eingabeblock.
  lib.DefPrim(env, "swank--read-all", 1, 1, func(args []*lib.Cell) (*lib.Cell, error) {
    if args[0].Type != lib.STRING {
      return nil, fmt.Errorf("swank--read-all: String erwartet")
    }
    return lib.ReadAll(args[0].Val)
  })

  // swank--symbols: Liste aller Symbolnamen im Env (inkl. äußere Scopes).
  // Für swank:simple-completions (Tab-Completion).
  lib.DefPrim(env, "swank--symbols", 0, 0, func(args []*lib.Cell) (*lib.Cell, error) {
    names := env.Symbols()
    cells := make([]*lib.Cell, len(names))
    for i, n := range names {
      cells[i] = lib.MakeStr(n)
    }
    return lib.SliceToCell(cells), nil
  })

  // swank--arglist: (name) -> "(name p1 p2 ...)" oder NIL.
  // Nutzt Lambda-Struktur (Type:LAMBDA) bzw. Macro (Type:MACRO),
  // deren Car die Parameterliste. Built-in FUNC hat keine Arglist -> NIL.
  lib.DefPrim(env, "swank--arglist", 1, 1, func(args []*lib.Cell) (*lib.Cell, error) {
    if len(args) < 1 {
      return lib.MakeNil(), nil
    }
    name := args[0].Val
    cell, err := env.Get(name)
    if err != nil {
      return lib.MakeNil(), nil
    }
    var params *lib.Cell
    switch {
    case cell.Type == lib.LAMBDA:
      params = cell.Car
    case cell.Type == lib.MACRO:
      params = cell.Car
    default: // FUNC, ATOM, NUMBER, STRING, NIL, LIST
      return lib.MakeNil(), nil
    }
    var b strings.Builder
    b.WriteString("(")
    b.WriteString(name)
    for p := params; p != nil && p.Type == lib.LIST; p = p.Cdr {
      if p.Car != nil {
        b.WriteString(" ")
        b.WriteString(p.Car.String())
      }
    }
    b.WriteString(")")
    return lib.MakeStr(b.String()), nil
  })

  // swank--find-definition: (name) -> ("file" . line) | NIL.
  // Map-Lookup in lib.LookupDefinition (defun/defmacro/define registriert).
  // NIL wenn Datei leer (REPL-defined) oder nicht registriert.
  lib.DefPrim(env, "swank--find-definition", 1, 1, func(args []*lib.Cell) (*lib.Cell, error) {
    if len(args) < 1 {
      return lib.MakeNil(), nil
    }
    loc, ok := lib.LookupDefinition(args[0].Val)
    if !ok || loc.File == "" {
      return lib.MakeNil(), nil
    }
    return lib.Cons(lib.MakeStr(loc.File), lib.MakeInt(int64(loc.Line))), nil
  })

  // swank--definition-kind: (name) -> "lambda" | "macro" | "builtin" | "unbound".
  // Lambda = Type:LAMBDA; Macro = Type:MACRO; sonst builtin/unbound.
  lib.DefPrim(env, "swank--definition-kind", 1, 1, func(args []*lib.Cell) (*lib.Cell, error) {
    if len(args) < 1 {
      return lib.MakeStr("unbound"), nil
    }
    cell, err := env.Get(args[0].Val)
    if err != nil || cell == nil {
      return lib.MakeStr("unbound"), nil
    }
    switch {
    case cell.Type == lib.LAMBDA:
      return lib.MakeStr("lambda"), nil
    case cell.Type == lib.MACRO:
      return lib.MakeStr("macro"), nil
    case cell.Type == lib.FUNC:
      return lib.MakeStr("builtin"), nil
    default:
      return lib.MakeStr("unbound"), nil
    }
  })

  // swank--definition-cell: (name) -> Lambda/Macro-Cell | NIL.
  // Für swank--reconstruct-definition (REPL-Snippet).
  lib.DefPrim(env, "swank--definition-cell", 1, 1, func(args []*lib.Cell) (*lib.Cell, error) {
    if len(args) < 1 {
      return lib.MakeNil(), nil
    }
    cell, err := env.Get(args[0].Val)
    if err != nil {
      return lib.MakeNil(), nil
    }
    if cell.Type == lib.LAMBDA || cell.Type == lib.MACRO {
      return cell, nil
    }
    return lib.MakeNil(), nil
  })
}

func swankPrint(args []*lib.Cell, send func(*lib.Cell) error, newline bool) (*lib.Cell, error) {
  var b strings.Builder
  for i, a := range args {
    if i > 0 {
      b.WriteString(" ")
    }
    b.WriteString(a.String())
  }
  if newline {
    b.WriteString("\n")
  }
  event := lib.Cons(
    lib.MakeAtom(":write-string"),
    lib.Cons(
      lib.MakeStr(b.String()),
      lib.MakeNil(),
    ),
  )
  if err := send(event); err != nil {
    return nil, fmt.Errorf("swank-print: %w", err)
  }
  if len(args) == 0 {
    return lib.MakeNil(), nil
  }
  return args[len(args)-1], nil
}
