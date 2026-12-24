//**********************************************************************
//  lib/sequence.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : Claude Opus 5.5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261029
//**********************************************************************
// CL-Sequenzfunktionen für Listen und Vektoren (Strings nur bei subseq und
// copy-seq — golisp2 hat keine Characters, Indizes zählen Runes):
//   (elt s i)  (subseq s start [end])  (copy-seq s)
//   (concatenate 'list|'vector s…)  (map 'list|'vector|nil f s…)
//   (some p s…)  find/position/count x s &key test key
//   find-if/position-if/count-if p s &key key
//   member x liste / remove x s &key test test-not key
//   remove-duplicates liste
// Alles nicht-destruktiv. Default-Test ist eql (arith_prims.go), bei
// member/remove equal? (historisch, CL wäre eql).
//**********************************************************************

package lib

import (
  "fmt"
  "hash/maphash"
)

func RegisterSequence(env *Env) {
  defPrim(env, "elt", 2, 2, fnElt)
  defPrim(env, "subseq", 2, 3, fnSubseq)
  defPrim(env, "copy-seq", 1, 1, fnCopySeq)
  defPrim(env, "concatenate", 1, -1, fnConcatenate)
  defCtxPrim(env, "map", 3, -1, withFnDesignator(env, 1, fnMap))
  defCtxPrim(env, "some", 2, -1, withFnDesignator(env, 0, fnSome))
  for _, name := range []string{"find", "position", "count"} {
    defCtxPrim(env, name,         2, 6, seqSearchFn(env, name, false))
    defCtxPrim(env, name + "-if", 2, 4, seqSearchFn(env, name + "-if", true))
  }
  defCtxPrim(env, "member", 2, 6, seqSearchFn(env, "member", false))
  defCtxPrim(env, "remove", 2, 6, seqSearchFn(env, "remove", false))
  defCtxPrim(env, "remove-duplicates", 1, 1, fnRemoveDuplicates)
}

// seqItems: Elemente einer Liste (properList) oder eine Kopie der
// Vektor-Elemente; isVec meldet den Typ für gleichartige Ergebnisse.
func seqItems(name string, c *Cell) ([]*Cell, bool, error) {
  if c != nil && c.Type == VECTOR {
    v, err := asVector(name, c)
    if err != nil {
      return nil, false, err
    }
    v.mu.RLock()
    defer v.mu.RUnlock()
    return append([]*Cell(nil), v.items...), true, nil
  }
  if c == nil || (c.Type != LIST && c.Type != NIL) {
    return nil, false, fmt.Errorf("%s: Sequenz (Liste oder Vektor) erwartet, got %s", name, c)
  }
  items, err := properList(name, c)
  return items, false, err
}

func makeSeq(items []*Cell, isVec bool) *Cell {
  if isVec {
    return makeVector(items)
  }
  return SliceToCell(items)
}

// seqResultType: Typ-Argument von map/concatenate → isVec; nil nur bei map.
func seqResultType(name string, c *Cell, allowNil bool) (isVec, isNil bool, err error) {
  switch {
  case c != nil && c.Type == ATOM && c.Val == "list":
    return false, false, nil
  case c != nil && c.Type == ATOM && c.Val == "vector":
    return true, false, nil
  case allowNil && c != nil && c.Type == NIL:
    return false, true, nil
  }
  return false, false, fmt.Errorf("%s: Ergebnistyp list oder vector erwartet, got %s", name, c)
}

func fnElt(args []*Cell) (*Cell, error) {
  items, _, err := seqItems("elt", args[0])
  if err != nil {
    return nil, err
  }
  i, err := vectorIndex("elt", args[1], len(items))
  if err != nil {
    return nil, err
  }
  return items[i], nil
}

func fnSubseq(args []*Cell) (*Cell, error) {
  var runes []rune
  var items []*Cell
  var isVec bool
  var err error
  n := 0
  if args[0] != nil && args[0].Type == STRING {
    runes = []rune(args[0].Val)
    n = len(runes)
  } else {
    if items, isVec, err = seqItems("subseq", args[0]); err != nil {
      return nil, err
    }
    n = len(items)
  }
  start, err := intArg("subseq", args[1])
  if err != nil {
    return nil, err
  }
  end := n
  if len(args) == 3 {
    if end, err = intArg("subseq", args[2]); err != nil {
      return nil, err
    }
  }
  if start < 0 || start > end || end > n {
    return nil, fmt.Errorf("subseq: Bereich %d..%d außerhalb 0..%d", start, end, n)
  }
  if args[0] != nil && args[0].Type == STRING {
    return MakeStr(string(runes[start:end])), nil
  }
  return makeSeq(items[start:end], isVec), nil
}

func fnCopySeq(args []*Cell) (*Cell, error) {
  if args[0] != nil && args[0].Type == STRING {
    return MakeStr(args[0].Val), nil
  }
  items, isVec, err := seqItems("copy-seq", args[0])
  if err != nil {
    return nil, err
  }
  return makeSeq(items, isVec), nil
}

func fnConcatenate(args []*Cell) (*Cell, error) {
  isVec, _, err := seqResultType("concatenate", args[0], false)
  if err != nil {
    return nil, err
  }
  var all []*Cell
  for _, s := range args[1:] {
    items, _, err := seqItems("concatenate", s)
    if err != nil {
      return nil, err
    }
    all = append(all, items...)
  }
  return makeSeq(all, isVec), nil
}

// seqColumns: Elemente mehrerer Sequenzen, gekürzt auf die kürzeste.
func seqColumns(name string, seqs []*Cell) ([][]*Cell, int, error) {
  if len(seqs) == 0 {
    return nil, 0, fmt.Errorf("%s: mindestens eine Sequenz nötig", name)
  }
  cols := make([][]*Cell, len(seqs))
  n := -1
  for j, s := range seqs {
    items, _, err := seqItems(name, s)
    if err != nil {
      return nil, 0, err
    }
    cols[j] = items
    if n < 0 || len(items) < n {
      n = len(items)
    }
  }
  return cols, n, nil
}

func seqRow(cols [][]*Cell, i int) []*Cell {
  row := make([]*Cell, len(cols))
  for j := range cols {
    row[j] = cols[j][i]
  }
  return row
}

func fnMap(args []*Cell, ectx evalCtx) (*Cell, error) {
  isVec, isNil, err := seqResultType("map", args[0], true)
  if err != nil {
    return nil, err
  }
  cols, n, err := seqColumns("map", args[2:])
  if err != nil {
    return nil, err
  }
  results := make([]*Cell, 0, n)
  for i := 0; i < n; i++ {
    r, err := applyWithCtx(args[1], seqRow(cols, i), ectx)
    if err != nil {
      return nil, err
    }
    results = append(results, Primary(r))
  }
  if isNil {
    return MakeNil(), nil
  }
  return makeSeq(results, isVec), nil
}

func fnSome(args []*Cell, ectx evalCtx) (*Cell, error) {
  cols, n, err := seqColumns("some", args[1:])
  if err != nil {
    return nil, err
  }
  for i := 0; i < n; i++ {
    r, err := applyWithCtx(args[0], seqRow(cols, i), ectx)
    if err != nil {
      return nil, err
    }
    if r = Primary(r); IsTruthy(r) {
      return r, nil
    }
  }
  return MakeNil(), nil
}

// seqSearchFn baut find/position/count, ihre -if-Varianten sowie member
// und remove. Das erste Argument ist bei -if ein Prädikat, sonst das
// gesuchte Objekt (kann selbst ein Symbol sein — daher kein
// withFnDesignator). :key nil heißt wie in CL: kein Schlüssel.
func seqSearchFn(env *Env, name string, isIf bool) ctxFn {
  return func(args []*Cell, ectx evalCtx) (*Cell, error) {
    if name == "member" && args[1].Type == VECTOR {
      return nil, fmt.Errorf("member: Liste erwartet, got %s", args[1])
    }
    items, isVec, err := seqItems(name, args[1])
    if err != nil {
      return nil, err
    }
    var test, key *Cell
    testNot := false
    rest := args[2:]
    if len(rest)%2 != 0 {
      return nil, fmt.Errorf("%s: Keyword ohne Wert", name)
    }
    for i := 0; i < len(rest); i += 2 {
      kw := rest[i]
      switch {
      case kw.Type == ATOM && kw.Val == ":key":
        if rest[i+1].Type != NIL {
          key = resolveFn(env, rest[i+1])
        }
      case kw.Type == ATOM && (kw.Val == ":test" || kw.Val == ":test-not") && !isIf:
        if test != nil {
          return nil, fmt.Errorf("%s: :test und :test-not schließen sich aus", name)
        }
        test = resolveFn(env, rest[i+1])
        testNot = kw.Val == ":test-not"
      default:
        return nil, fmt.Errorf("%s: unbekanntes Keyword %s", name, kw)
      }
    }
    item := args[0]
    if isIf {
      test = resolveFn(env, item)
    }
    listenSuche := name == "member" || name == "remove"
    count := 0
    var behalten []*Cell
    for i, x := range items {
      k := x
      if key != nil {
        r, err := applyWithCtx(key, []*Cell{x}, ectx)
        if err != nil {
          return nil, err
        }
        k = Primary(r)
      }
      var hit bool
      switch {
      case isIf:
        r, err := applyWithCtx(test, []*Cell{k}, ectx)
        if err != nil {
          return nil, err
        }
        hit = IsTruthy(Primary(r))
      case test != nil:
        r, err := applyWithCtx(test, []*Cell{item, k}, ectx)
        if err != nil {
          return nil, err
        }
        hit = IsTruthy(Primary(r)) != testNot
      case listenSuche:
        if hit, err = cellEqual(item, k); err != nil {
          return nil, err
        }
      default:
        hit = eql(item, k)
      }
      if name == "remove" {
        if !hit {
          behalten = append(behalten, x)
        }
        continue
      }
      if !hit {
        continue
      }
      switch name {
      case "member":
        return dropCells(args[1], i)
      case "find", "find-if":
        return x, nil
      case "position", "position-if":
        return MakeInt(int64(i)), nil
      }
      count++
    }
    if name == "count" || name == "count-if" {
      return MakeInt(int64(count)), nil
    }
    if name == "remove" {
      return makeSeq(behalten, isVec), nil
    }
    return MakeNil(), nil
  }
}

// korbKnoten: so viele Knoten eines Elements gehen in seinen Korb-Schlüssel
// ein. Listen mit längerem gemeinsamem Anfang teilen sich einen Korb. Muss
// unter maxTiefe bleiben.
const korbKnoten = 256

// korbBytes: so viele Bytes von Anfang und Ende eines Strings gehen neben der
// Länge in den Schlüssel ein. Nur der Anfang genügt nicht: gleich lange Pfade
// mit langem gemeinsamem Anfang lägen alle in einem Korb.
const korbBytes = 4096

// remove-duplicates: (remove-duplicates liste) → frische Liste, erstes
// Vorkommen je Wert bleibt, Vergleich wie member (cellEqual). Der Schlüssel
// verteilt nur auf Körbe, darin entscheidet cellEqual, neueste zuerst —
// Ergebnis und Fehler sind die des paarweisen Vergleichs aller Elemente.
func fnRemoveDuplicates(args []*Cell, ectx evalCtx) (*Cell, error) {
  items, err := properList("remove-duplicates", args[0])
  if err != nil {
    return nil, err
  }
  schluessel := make([]uint64, len(items))
  var h maphash.Hash
  for i, x := range items {
    if err := ectx.check(); err != nil {
      return nil, err
    }
    h.Reset()
    rest := korbKnoten
    if korbSchluessel(&h, x, &rest) {
      clear(schluessel) // alle in einen Korb
      break
    }
    schluessel[i] = h.Sum64()
  }
  var behalten []*Cell
  var davor []int              // je behaltenem Element das vorige im Korb, -1 = keins
  korb := make(map[uint64]int) // Schlüssel → neuestes behaltenes Element
naechstes:
  for i, x := range items {
    neuestes, belegt := korb[schluessel[i]]
    if !belegt {
      neuestes = -1
    }
    for j := neuestes; j >= 0; j = davor[j] {
      if err := ectx.check(); err != nil {
        return nil, err
      }
      gleich, err := cellEqual(x, behalten[j])
      if err != nil {
        return nil, fmt.Errorf("remove-duplicates: %w", err)
      }
      if gleich {
        continue naechstes
      }
    }
    korb[schluessel[i]] = len(behalten)
    behalten = append(behalten, x)
    davor = append(davor, neuestes)
  }
  return SliceToCell(behalten), nil
}

// korbSchluessel schreibt die ersten rest Knoten von c nach h, in der
// Reihenfolge, in der cellEqual sie besucht: verschiedene Schlüssel heißen,
// dass cellEqual vorher einen Unterschied findet. Das gilt nicht, wenn
// cellEqual auf dem Weg dorthin einen Ring meldet — dann true.
func korbSchluessel(h *maphash.Hash, c *Cell, rest *int) bool {
  ring := neuerRing(c)
  for c != nil && *rest > 0 {
    *rest--
    h.WriteByte(byte(c.Type))
    switch c.Type {
    case NIL:
      return false
    case NUMBER:
      switch {
      case c.NumKind == NumInt:
        maphash.WriteComparable(h, c.Int)
      case c.Num != c.Num: // NaN gleicht nur sich selbst (Zeiger)
        maphash.WriteComparable(h, c)
      default: // 0.0 und -0.0 gleich
        maphash.WriteComparable(h, c.Num)
      }
      return false
    case CHARACTER:
      maphash.WriteComparable(h, c.Int)
      return false
    case ATOM, STRING:
      maphash.WriteComparable(h, len(c.Val))
      if len(c.Val) <= 2*korbBytes {
        h.WriteString(c.Val)
      } else {
        h.WriteString(c.Val[:korbBytes])
        h.WriteString(c.Val[len(c.Val)-korbBytes:])
      }
      return false
    case LIST, LAMBDA, MACRO:
      if korbSchluessel(h, c.Car, rest) {
        return true
      }
      c = c.Cdr
      if c != nil && c.Type == LIST && ring.zirkulaer(c) {
        return true
      }
    default: // Vektor, Hash-Tabelle, Go-Funktion …: Identität
      maphash.WriteComparable(h, c)
      return false
    }
  }
  return false
}
