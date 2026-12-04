//**********************************************************************
//  lib/characters.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : Claude Opus 5.5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261204
//**********************************************************************
// Zeichen-Primitive nach CL (Spec 2026-12-04): char characterp char-code
// code-char char= char< char-upcase char-downcase alpha-char-p
// digit-char-p string. Ein Zeichen ist eine CHARACTER-Cell mit der Rune
// in Int (types.go, MakeChar).
//**********************************************************************

package lib

import (
  "fmt"
  "unicode"
  "unicode/utf8"
)

func RegisterCharacters(env *Env) {
  defPrim(env, "char", 2, 2, fnChar)
  defPrim(env, "characterp", 1, 1, fnCharacterP)
  defPrim(env, "char-code", 1, 1, fnCharCode)
  defPrim(env, "code-char", 1, 1, fnCodeChar)
  defPrim(env, "char=", 1, -1, zeichenKette("char=", func(a, b rune) bool { return a == b }))
  defPrim(env, "char<", 1, -1, zeichenKette("char<", func(a, b rune) bool { return a < b }))
  defPrim(env, "char-upcase", 1, 1, zeichenAbbildung("char-upcase", unicode.ToUpper))
  defPrim(env, "char-downcase", 1, 1, zeichenAbbildung("char-downcase", unicode.ToLower))
  defPrim(env, "alpha-char-p", 1, 1, fnAlphaCharP)
  defPrim(env, "digit-char-p", 1, 2, fnDigitCharP)
  defPrim(env, "string", 1, 1, fnString)
}

// zeichenArg prüft, dass c ein Zeichen ist, und liefert die Rune.
func zeichenArg(name string, c *Cell) (rune, error) {
  if c == nil || c.Type != CHARACTER {
    return 0, fmt.Errorf("%s: Zeichen erwartet, got %s", name, c)
  }
  return rune(c.Int), nil
}

// char: (char s i) → i-tes Zeichen (Rune-Index wie subseq).
func fnChar(args []*Cell) (*Cell, error) {
  if args[0].Type != STRING {
    return nil, fmt.Errorf("char: String erwartet, got %s", args[0])
  }
  i, err := intArg("char", args[1])
  if err != nil {
    return nil, err
  }
  runes := []rune(args[0].Val)
  if i < 0 || i >= len(runes) {
    return nil, fmt.Errorf("char: Index %d außerhalb von %s (Länge %d)", i, args[0], len(runes))
  }
  return MakeChar(runes[i]), nil
}

func fnCharacterP(args []*Cell) (*Cell, error) {
  if args[0].Type == CHARACTER {
    return cellT, nil
  }
  return MakeNil(), nil
}

func fnCharCode(args []*Cell) (*Cell, error) {
  r, err := zeichenArg("char-code", args[0])
  if err != nil {
    return nil, err
  }
  return MakeInt(int64(r)), nil
}

// code-char: ungültiger Codepunkt (negativ, über #x10FFFF, Surrogat) → ().
func fnCodeChar(args []*Cell) (*Cell, error) {
  if args[0].Type != NUMBER || args[0].NumKind != NumInt {
    return nil, fmt.Errorf("code-char: ganze Zahl erwartet, got %s", args[0])
  }
  n := args[0].Int
  if n < 0 || n > unicode.MaxRune || !utf8.ValidRune(rune(n)) {
    return MakeNil(), nil
  }
  return MakeChar(rune(n)), nil
}

// zeichenKette: char=/char< über beliebig viele Zeichen (CL), paarweise
// benachbart; jedes Argument muss ein Zeichen sein.
func zeichenKette(name string, ok func(a, b rune) bool) func([]*Cell) (*Cell, error) {
  return func(args []*Cell) (*Cell, error) {
    runes := make([]rune, len(args))
    for i, a := range args {
      r, err := zeichenArg(name, a)
      if err != nil {
        return nil, err
      }
      runes[i] = r
    }
    for i := 1; i < len(runes); i++ {
      if !ok(runes[i-1], runes[i]) {
        return MakeNil(), nil
      }
    }
    return cellT, nil
  }
}

func zeichenAbbildung(name string, f func(rune) rune) func([]*Cell) (*Cell, error) {
  return func(args []*Cell) (*Cell, error) {
    r, err := zeichenArg(name, args[0])
    if err != nil {
      return nil, err
    }
    return MakeChar(f(r)), nil
  }
}

func fnAlphaCharP(args []*Cell) (*Cell, error) {
  r, err := zeichenArg("alpha-char-p", args[0])
  if err != nil {
    return nil, err
  }
  if unicode.IsLetter(r) {
    return cellT, nil
  }
  return MakeNil(), nil
}

// digit-char-p: (digit-char-p c [radix]) → Ziffernwert in radix (2..36,
// Default 10) oder (). Nur ASCII-Ziffern und -Buchstaben, wie clisp/sbcl
// für die lateinischen Ziffern.
func fnDigitCharP(args []*Cell) (*Cell, error) {
  r, err := zeichenArg("digit-char-p", args[0])
  if err != nil {
    return nil, err
  }
  radix := 10
  if len(args) == 2 {
    if radix, err = intArg("digit-char-p", args[1]); err != nil {
      return nil, err
    }
    if radix < 2 || radix > 36 {
      return nil, fmt.Errorf("digit-char-p: radix %d außerhalb 2..36", radix)
    }
  }
  wert := -1
  switch {
  case r >= '0' && r <= '9':
    wert = int(r - '0')
  case r >= 'a' && r <= 'z':
    wert = int(r-'a') + 10
  case r >= 'A' && r <= 'Z':
    wert = int(r-'A') + 10
  }
  if wert < 0 || wert >= radix {
    return MakeNil(), nil
  }
  return MakeInt(int64(wert)), nil
}

// string: CL-String-Designator — Zeichen → Ein-Zeichen-String, String →
// derselbe String, Symbol → sein Name.
func fnString(args []*Cell) (*Cell, error) {
  switch args[0].Type {
  case STRING:
    return args[0], nil
  case CHARACTER:
    return MakeStr(string(rune(args[0].Int))), nil
  case ATOM:
    return MakeStr(args[0].Val), nil
  case NIL: // () ist das Symbol nil (CL: (string nil) → "NIL")
    return MakeStr("nil"), nil
  }
  return nil, fmt.Errorf("string: String, Zeichen oder Symbol erwartet, got %s", args[0])
}
