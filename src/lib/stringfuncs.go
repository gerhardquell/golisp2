//**********************************************************************
//  lib/stringfuncs.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260224
//**********************************************************************
// String-Primitiven für GoLisp
// string-length, string-append, substring,
// string-upcase, string-downcase, string->number, number->string
//**********************************************************************

package lib

import (
  "fmt"
  "strconv"
  "strings"
)

func RegisterStringFuncs(env *Env) {
  defPrim(env, "string-length", 1, 1, fnStringLength)
  defPrim(env, "string-append", 0, -1, fnStringAppend)
  defPrim(env, "substring", 3, 3, fnSubstring)
  defPrim(env, "string-upcase", 1, 1, fnStringUpcase)
  defPrim(env, "string-downcase", 1, 1, fnStringDowncase)
  defPrim(env, "string->number", 1, 1, fnStringToNumber)
  defPrim(env, "number->string", 1, 1, fnNumberToString)
  defPrim(env, "parse-int", 1, 1, fnParseInt)
  defPrim(env, "parse-float", 1, 1, fnParseFloat)
  defPrim(env, "string->list", 1, 1, fnStringToList)
  defPrim(env, "list->string", 1, 1, fnListToString)
  defPrim(env, "string-replace", 3, 3, fnStringReplace)
  defPrim(env, "string-trim", 1, 2, fnStringTrim)
  defPrim(env, "string-contains", 2, 2, fnStringContains)
  defPrim(env, "string-split", 1, 2, fnStringSplit)
  defPrim(env, "string-join", 2, 2, fnStringJoin)
  for _, c := range stringCompares {
    defPrim(env, c.name, 2, 2, stringCompareFn(c.name, c.ok))
  }
}

// string=, string/=, string<, … (CL): Vergleich nach Zeichen (Runen).
// string= liefert t/(), die anderen den Index der ersten Abweichung oder ().
// Keine :start/:end-Keywords, keine case-insensitiven Varianten.
var stringCompares = []struct {
  name string
  ok   func(cmp int) bool
}{
  {"string=", func(c int) bool { return c == 0 }},
  {"string/=", func(c int) bool { return c != 0 }},
  {"string<", func(c int) bool { return c < 0 }},
  {"string>", func(c int) bool { return c > 0 }},
  {"string<=", func(c int) bool { return c <= 0 }},
  {"string>=", func(c int) bool { return c >= 0 }},
}

func stringCompareFn(name string, ok func(int) bool) func([]*Cell) (*Cell, error) {
  return func(args []*Cell) (*Cell, error) {
    a, err := stringDesignator(name, args[0])
    if err != nil {
      return nil, err
    }
    b, err := stringDesignator(name, args[1])
    if err != nil {
      return nil, err
    }
    i, cmp := runeMismatch([]rune(a), []rune(b))
    if !ok(cmp) {
      return MakeNil(), nil
    }
    if name == "string=" {
      return MakeAtom("t"), nil
    }
    return MakeInt(int64(i)), nil
  }
}

// runeMismatch: Index der ersten Abweichung (bei Gleichheit len(a)) und
// Vergleichsergebnis -1/0/1.
func runeMismatch(a, b []rune) (int, int) {
  for i := 0; i < len(a) && i < len(b); i++ {
    if a[i] != b[i] {
      if a[i] < b[i] {
        return i, -1
      }
      return i, 1
    }
  }
  switch {
  case len(a) < len(b):
    return len(a), -1
  case len(a) > len(b):
    return len(b), 1
  }
  return len(a), 0
}

// string-split: (string-split s [sep]) → Liste von Strings
// Mit sep: wörtlich trennen, leere Felder bleiben. Ohne sep: an Whitespace,
// leere Felder entfallen (wie awk).
func fnStringSplit(args []*Cell) (*Cell, error) {
  if args[0].Type != STRING {
    return nil, fmt.Errorf("string-split: String erwartet, got %s", args[0])
  }
  var parts []string
  if len(args) == 1 {
    parts = strings.Fields(args[0].Val)
  } else {
    if args[1].Type != STRING || args[1].Val == "" {
      return nil, fmt.Errorf("string-split: Trenner muss nichtleerer String sein, got %s", args[1])
    }
    parts = strings.Split(args[0].Val, args[1].Val)
  }
  cells := make([]*Cell, len(parts))
  for i, p := range parts {
    cells[i] = MakeStr(p)
  }
  return SliceToCell(cells), nil
}

// string-join: (string-join liste sep) → String; sep Pflicht — ohne
// Trenner: (apply string-append liste).
func fnStringJoin(args []*Cell) (*Cell, error) {
  if args[1].Type != STRING {
    return nil, fmt.Errorf("string-join: Trenner muss String sein, got %s", args[1])
  }
  var parts []string
  lst := args[0]
  for lst != nil && lst.Type == LIST {
    if lst.Car.Type != STRING {
      return nil, fmt.Errorf("string-join: Alle Elemente müssen Strings sein, got %s", lst.Car)
    }
    parts = append(parts, lst.Car.Val)
    lst = lst.Cdr
  }
  if lst != nil && lst.Type != NIL {
    return nil, fmt.Errorf("string-join: echte Liste erwartet, got %s", args[0])
  }
  return MakeStr(strings.Join(parts, args[1].Val)), nil
}

// string-replace: (string-replace str old new) → str mit allen Ersetzungen
func fnStringReplace(args []*Cell) (*Cell, error) {
  return MakeStr(strings.ReplaceAll(args[0].Val, args[1].Val, args[2].Val)), nil
}

// string-trim: (string-trim str) → str ohne führende/abschließende Whitespace;
// (string-trim menge str) entfernt stattdessen die Zeichen aus menge (CL).
func fnStringTrim(args []*Cell) (*Cell, error) {
  if len(args) == 1 {
    return MakeStr(strings.TrimSpace(args[0].Val)), nil
  }
  if args[1].Type != STRING {
    return nil, fmt.Errorf("string-trim: String erwartet, got %s", args[1])
  }
  menge, err := zeichenMenge(args[0])
  if err != nil {
    return nil, err
  }
  return MakeStr(strings.TrimFunc(args[1].Val, func(r rune) bool { return menge[r] })), nil
}

// zeichenMenge: String, Liste oder Vektor von Zeichen → Menge der Runen.
func zeichenMenge(c *Cell) (map[rune]bool, error) {
  menge := map[rune]bool{}
  if c != nil && c.Type == STRING {
    for _, r := range c.Val {
      menge[r] = true
    }
    return menge, nil
  }
  items, _, err := seqItems("string-trim", c)
  if err != nil {
    return nil, err
  }
  for _, it := range items {
    r, err := zeichenArg("string-trim", it)
    if err != nil {
      return nil, err
    }
    menge[r] = true
  }
  return menge, nil
}

// string-contains: (string-contains str sub) → t oder nil
func fnStringContains(args []*Cell) (*Cell, error) {
  if strings.Contains(args[0].Val, args[1].Val) {
    return MakeAtom("t"), nil
  }
  return MakeNil(), nil
}

func fnStringLength(args []*Cell) (*Cell, error) {
  if len(args) < 1 || args[0].Type != STRING {
    return nil, fmt.Errorf("string-length: String erwartet")
  }
  return MakeInt(int64(len([]rune(args[0].Val)))), nil
}

func fnStringAppend(args []*Cell) (*Cell, error) {
  var sb strings.Builder
  for i, a := range args {
    if a == nil {
      return nil, fmt.Errorf("string-append: Argument %d ist nil", i+1)
    }
    if a.Type != STRING {
      return nil, fmt.Errorf("string-append: Argument %d ist kein String", i+1)
    }
    sb.WriteString(a.Val)
  }
  return MakeStr(sb.String()), nil
}

func fnSubstring(args []*Cell) (*Cell, error) {
  if args[0].Type != STRING {
    return nil, fmt.Errorf("substring: erstes Argument muss String sein")
  }
  runes := []rune(args[0].Val)
  start, err := intArg("substring", args[1])
  if err != nil {
    return nil, err
  }
  end, err := intArg("substring", args[2])
  if err != nil {
    return nil, err
  }
  if start < 0 || end > len(runes) || start > end {
    return nil, fmt.Errorf("substring: Index außerhalb des Bereichs")
  }
  return MakeStr(string(runes[start:end])), nil
}

// string-upcase/-downcase nehmen wie CL einen String-Designator.
func fnStringUpcase(args []*Cell) (*Cell, error) {
  s, err := stringDesignator("string-upcase", args[0])
  if err != nil {
    return nil, err
  }
  return MakeStr(strings.ToUpper(s)), nil
}

func fnStringDowncase(args []*Cell) (*Cell, error) {
  s, err := stringDesignator("string-downcase", args[0])
  if err != nil {
    return nil, err
  }
  return MakeStr(strings.ToLower(s)), nil
}

func fnStringToNumber(args []*Cell) (*Cell, error) {
  if len(args) < 1 || args[0].Type != STRING {
    return nil, fmt.Errorf("string->number: String erwartet")
  }
  n, zuGross := parseNumberToken(args[0].Val)
  if zuGross {
    return nil, fmt.Errorf("string->number: '%s' liegt außerhalb des int64-Bereichs", args[0].Val)
  }
  if n == nil {
    return nil, fmt.Errorf("string->number: '%s' ist keine Zahl", args[0].Val)
  }
  return n, nil
}

func fnParseInt(args []*Cell) (*Cell, error) {
  if len(args) < 1 || args[0].Type != STRING {
    return nil, fmt.Errorf("parse-int: String erwartet")
  }
  n, err := strconv.ParseInt(strings.TrimSpace(args[0].Val), 10, 64)
  if err != nil {
    return nil, fmt.Errorf("parse-int: '%s' ist keine Ganzzahl", args[0].Val)
  }
  return MakeInt(n), nil
}

func fnParseFloat(args []*Cell) (*Cell, error) {
  if len(args) < 1 || args[0].Type != STRING {
    return nil, fmt.Errorf("parse-float: String erwartet")
  }
  n, err := strconv.ParseFloat(strings.TrimSpace(args[0].Val), 64)
  if err != nil {
    return nil, fmt.Errorf("parse-float: '%s' ist keine Fließkommazahl", args[0].Val)
  }
  return MakeNum(n), nil
}

func fnNumberToString(args []*Cell) (*Cell, error) {
  if len(args) < 1 || args[0].Type != NUMBER {
    return nil, fmt.Errorf("number->string: Zahl erwartet")
  }
  return MakeStr(numberStr(args[0])), nil
}

// string->list: String → Liste von Zeichen
func fnStringToList(args []*Cell) (*Cell, error) {
  if len(args) < 1 || args[0].Type != STRING {
    return nil, fmt.Errorf("string->list: String erwartet")
  }
  runes := []rune(args[0].Val)
  result := MakeNil()
  for i := len(runes) - 1; i >= 0; i-- {
    result = Cons(MakeChar(runes[i]), result)
  }
  return result, nil
}

// list->string: Liste von Zeichen → String. Keine Koersion: ein
// Ein-Zeichen-String ist kein Zeichen (Verketten: string-join/string-append).
func fnListToString(args []*Cell) (*Cell, error) {
  lst := args[0]
  var sb strings.Builder
  for lst != nil && lst.Type == LIST {
    r, err := zeichenArg("list->string", lst.Car)
    if err != nil {
      return nil, err
    }
    sb.WriteRune(r)
    lst = lst.Cdr
  }
  if lst != nil && lst.Type != NIL {
    return nil, fmt.Errorf("list->string: echte Liste erwartet, got %s", lst.String())
  }
  return MakeStr(sb.String()), nil
}
