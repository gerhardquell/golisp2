//**********************************************************************
//  lib/characters.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : Claude Opus 5.5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261204
//**********************************************************************
// Zeichen-Primitive nach CL (CLHS Kap. 13, Spec 2026-12-04): Zugriff,
// Codes, Vergleiche (mit und ohne Groß-/Kleinschreibung), Prädikate,
// Umwandlungen und der String-Designator (string, character). Ein Zeichen
// ist eine CHARACTER-Cell mit der Rune in Int (types.go, MakeChar).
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
  defPrim(env, "char-code", 1, 1, zeichenCode("char-code"))
  defPrim(env, "char-int", 1, 1, zeichenCode("char-int"))
  defPrim(env, "code-char", 1, 1, fnCodeChar)
  for _, v := range zeichenVergleiche {
    defPrim(env, v.name, 1, -1, zeichenKette(v.name, v.ok))
    defPrim(env, v.ohneFall, 1, -1, zeichenKette(v.ohneFall, ohneFall(v.ok)))
  }
  defPrim(env, "char/=", 1, -1, zeichenVerschieden("char/=", func(r rune) rune { return r }))
  defPrim(env, "char-not-equal", 1, -1, zeichenVerschieden("char-not-equal", unicode.ToUpper))
  defPrim(env, "char-upcase", 1, 1, zeichenAbbildung("char-upcase", unicode.ToUpper))
  defPrim(env, "char-downcase", 1, 1, zeichenAbbildung("char-downcase", unicode.ToLower))
  defPrim(env, "alpha-char-p", 1, 1, zeichenPraedikat("alpha-char-p", unicode.IsLetter))
  defPrim(env, "upper-case-p", 1, 1, zeichenPraedikat("upper-case-p", istGross))
  defPrim(env, "lower-case-p", 1, 1, zeichenPraedikat("lower-case-p", istKlein))
  defPrim(env, "both-case-p", 1, 1, zeichenPraedikat("both-case-p", func(r rune) bool { return istGross(r) || istKlein(r) }))
  defPrim(env, "alphanumericp", 1, 1, zeichenPraedikat("alphanumericp", func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }))
  // CL: alles außer Steuerzeichen (C0, DEL, C1) ist graphisch, auch Space
  defPrim(env, "graphic-char-p", 1, 1, zeichenPraedikat("graphic-char-p", func(r rune) bool { return !unicode.IsControl(r) }))
  // die 96 Standardzeichen (CLHS 2.1.3): druckbares ASCII und Newline
  defPrim(env, "standard-char-p", 1, 1, zeichenPraedikat("standard-char-p", func(r rune) bool { return r == '\n' || (r >= ' ' && r <= '~') }))
  defPrim(env, "digit-char-p", 1, 2, fnDigitCharP)
  defPrim(env, "digit-char", 1, 2, fnDigitChar)
  defPrim(env, "char-name", 1, 1, fnCharName)
  defPrim(env, "name-char", 1, 1, fnNameChar)
  defPrim(env, "string", 1, 1, fnString)
  defPrim(env, "character", 1, 1, fnCharacter)
}

// zeichenVergleiche: CL-Paare mit und ohne Groß-/Kleinschreibung, je über
// benachbarte Argumente (char/= und char-not-equal: zeichenVerschieden).
var zeichenVergleiche = []struct {
  name, ohneFall string
  ok             func(a, b rune) bool
}{
  {"char=", "char-equal", func(a, b rune) bool { return a == b }},
  {"char<", "char-lessp", func(a, b rune) bool { return a < b }},
  {"char>", "char-greaterp", func(a, b rune) bool { return a > b }},
  {"char<=", "char-not-greaterp", func(a, b rune) bool { return a <= b }},
  {"char>=", "char-not-lessp", func(a, b rune) bool { return a >= b }},
}

// ohneFall vergleicht die Großbuchstaben (wie clisp; sbcl nimmt die
// kleinen — CL lässt das offen, sichtbar nur bei [\]^_` gegen Buchstaben).
func ohneFall(ok func(a, b rune) bool) func(a, b rune) bool {
  return func(a, b rune) bool { return ok(unicode.ToUpper(a), unicode.ToUpper(b)) }
}

// istGross/istKlein: CL-Sinn — Buchstabe mit Gegenstück in der anderen
// Schreibung (ß und Titelbuchstaben wie ǅ zählen nicht, wie clisp).
func istGross(r rune) bool { return unicode.IsUpper(r) && unicode.ToLower(r) != r }
func istKlein(r rune) bool { return unicode.IsLower(r) && unicode.ToUpper(r) != r }

// zeichenArg prüft, dass c ein Zeichen ist, und liefert die Rune.
func zeichenArg(name string, c *Cell) (rune, error) {
  if c == nil || c.Type != CHARACTER {
    return 0, fmt.Errorf("%s: Zeichen erwartet, got %s", name, c)
  }
  return rune(c.Int), nil
}

// zeichenArgs: alle Argumente als Runen, jedes muss ein Zeichen sein.
func zeichenArgs(name string, args []*Cell) ([]rune, error) {
  runes := make([]rune, len(args))
  for i, a := range args {
    r, err := zeichenArg(name, a)
    if err != nil {
      return nil, err
    }
    runes[i] = r
  }
  return runes, nil
}

func wahrheit(b bool) *Cell {
  if b {
    return cellT
  }
  return MakeNil()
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
  return wahrheit(args[0].Type == CHARACTER), nil
}

// zeichenCode: char-code und char-int (in golisp2 gleich: ein Zeichen hat
// keine Attribute außer dem Codepunkt).
func zeichenCode(name string) func([]*Cell) (*Cell, error) {
  return func(args []*Cell) (*Cell, error) {
    r, err := zeichenArg(name, args[0])
    if err != nil {
      return nil, err
    }
    return MakeInt(int64(r)), nil
  }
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

// zeichenKette: char=, char<, … über beliebig viele Zeichen (CL), paarweise
// benachbart; jedes Argument muss ein Zeichen sein.
func zeichenKette(name string, ok func(a, b rune) bool) func([]*Cell) (*Cell, error) {
  return func(args []*Cell) (*Cell, error) {
    runes, err := zeichenArgs(name, args)
    if err != nil {
      return nil, err
    }
    for i := 1; i < len(runes); i++ {
      if !ok(runes[i-1], runes[i]) {
        return MakeNil(), nil
      }
    }
    return cellT, nil
  }
}

// zeichenVerschieden: char/= und char-not-equal — CL verlangt, dass alle
// Argumente paarweise verschieden sind, nicht nur benachbarte.
func zeichenVerschieden(name string, key func(rune) rune) func([]*Cell) (*Cell, error) {
  return func(args []*Cell) (*Cell, error) {
    runes, err := zeichenArgs(name, args)
    if err != nil {
      return nil, err
    }
    gesehen := make(map[rune]bool, len(runes))
    for _, r := range runes {
      if gesehen[key(r)] {
        return MakeNil(), nil
      }
      gesehen[key(r)] = true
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

func zeichenPraedikat(name string, p func(rune) bool) func([]*Cell) (*Cell, error) {
  return func(args []*Cell) (*Cell, error) {
    r, err := zeichenArg(name, args[0])
    if err != nil {
      return nil, err
    }
    return wahrheit(p(r)), nil
  }
}

// radixArg: optionales radix-Argument (2..36, Default 10).
func radixArg(name string, args []*Cell) (int, error) {
  if len(args) < 2 {
    return 10, nil
  }
  radix, err := intArg(name, args[1])
  if err != nil {
    return 0, err
  }
  if radix < 2 || radix > 36 {
    return 0, fmt.Errorf("%s: radix %d außerhalb 2..36", name, radix)
  }
  return radix, nil
}

// digit-char-p: (digit-char-p c [radix]) → Ziffernwert in radix (2..36,
// Default 10) oder (). Nur ASCII-Ziffern und -Buchstaben, wie clisp/sbcl
// für die lateinischen Ziffern.
func fnDigitCharP(args []*Cell) (*Cell, error) {
  r, err := zeichenArg("digit-char-p", args[0])
  if err != nil {
    return nil, err
  }
  radix, err := radixArg("digit-char-p", args)
  if err != nil {
    return nil, err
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

// digit-char: (digit-char gewicht [radix]) → Ziffer (Buchstaben groß, wie
// CL) oder (), wenn gewicht ≥ radix. Negatives Gewicht → Fehler.
func fnDigitChar(args []*Cell) (*Cell, error) {
  w, err := intArg("digit-char", args[0])
  if err != nil {
    return nil, err
  }
  if w < 0 {
    return nil, fmt.Errorf("digit-char: Gewicht %d ist negativ", w)
  }
  radix, err := radixArg("digit-char", args)
  if err != nil {
    return nil, err
  }
  if w >= radix {
    return MakeNil(), nil
  }
  return MakeChar(rune("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"[w])), nil
}

// char-name: nur die vier benannten Zeichen des Readers, sonst ().
func fnCharName(args []*Cell) (*Cell, error) {
  r, err := zeichenArg("char-name", args[0])
  if err != nil {
    return nil, err
  }
  if name, ok := zeichenNamen[r]; ok {
    return MakeStr(name), nil
  }
  return MakeNil(), nil
}

// name-char: String-Designator → Zeichen mit diesem Namen (wie #\Name im
// Reader, Groß-/Kleinschreibung egal) oder ().
func fnNameChar(args []*Cell) (*Cell, error) {
  s, err := stringDesignator("name-char", args[0])
  if err != nil {
    return nil, err
  }
  if r, ok := zeichenAusName(s); ok {
    return MakeChar(r), nil
  }
  return MakeNil(), nil
}

// stringDesignator: CL-String-Designator — String → er selbst, Zeichen →
// Ein-Zeichen-String, Symbol → sein Name. Einzige Quelle dieser Regel.
func stringDesignator(name string, c *Cell) (string, error) {
  switch c.Type {
  case STRING, ATOM:
    return c.Val, nil
  case CHARACTER:
    return string(rune(c.Int)), nil
  case NIL: // () ist das Symbol nil (CL: (string nil) → "NIL")
    return "nil", nil
  }
  return "", fmt.Errorf("%s: String, Zeichen oder Symbol erwartet, got %s", name, c)
}

// string: (string x) → String-Designator als String; ein String bleibt
// derselbe (eq).
func fnString(args []*Cell) (*Cell, error) {
  if args[0].Type == STRING {
    return args[0], nil
  }
  s, err := stringDesignator("string", args[0])
  if err != nil {
    return nil, err
  }
  return MakeStr(s), nil
}

// character: (character x) → Zeichen; x ist ein Zeichen oder ein
// String-Designator der Länge 1 (CL). Zahlen sind keine Designatoren.
func fnCharacter(args []*Cell) (*Cell, error) {
  s, err := stringDesignator("character", args[0])
  if err != nil {
    return nil, err
  }
  runes := []rune(s)
  if len(runes) != 1 {
    return nil, fmt.Errorf("character: %s bezeichnet kein einzelnes Zeichen", args[0])
  }
  return MakeChar(runes[0]), nil
}
