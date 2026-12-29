//**********************************************************************
//  lib/types_helpers.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260301
//**********************************************************************
// Zusätzliche Hilfsfunktionen für Cell-Manipulation
//**********************************************************************

package lib

// List baut eine Lisp-Liste aus beliebig vielen Cells
func List(cells ...*Cell) *Cell {
  return SliceToCell(cells)
}

// SliceToCell konvertiert einen Go-Slice von Cells in eine Lisp-Liste
func SliceToCell(slice []*Cell) *Cell {
  result := MakeNil()
  for i := len(slice) - 1; i >= 0; i-- {
    result = Cons(slice[i], result)
  }
  return result
}

// Append konkateniert Listen nach Common-Lisp-Semantik (variadisch):
// alle Argumente außer dem letzten werden als Listen kopiert, das letzte
// Argument wird unverändert als Cdr gesetzt. (append) → nil, (append x) → x.
// Früher war Append single-element ("snoc"); swank.lisp/flatten nutzen aber
// CL-Stil, daher diese Semantik. appendCopy kopiert list mit tail als Cdr.
// Iterativ: Rekursion über die Länge sprengte bei Millionen Elementen den Go-Stack.
// Ringlisten prüft der Aufrufer (fnAppend über properList), hier liefe es endlos.
func Append(lists ...*Cell) *Cell {
  if len(lists) == 0 {
    return MakeNil()
  }
  result := lists[len(lists)-1]
  for i := len(lists) - 2; i >= 0; i-- {
    result = appendCopy(lists[i], result)
  }
  return result
}

// appendCopy kopiert list elementweise und setzt tail als Cdr der Kopie.
// NIL/nicht-Liste als list: tail direkt bzw. dotted pair.
func appendCopy(list, tail *Cell) *Cell {
  if list == nil || list.Type == NIL {
    return tail
  }
  if list.Type != LIST {
    return Cons(list, tail)
  }
  head := Cons(list.Car, tail)
  last := head
  for l := list.Cdr; l != nil && l.Type != NIL; l = l.Cdr {
    if l.Type != LIST { // Punktpaar: Rest wird Element wie zuvor
      last.Cdr = Cons(l, tail)
      break
    }
    c := Cons(l.Car, tail)
    last.Cdr = c
    last = c
  }
  return head
}

// MakeString erstellt eine STRING-Cell (Alias für MakeStr für Konsistenz)
func MakeString(s string) *Cell {
  return MakeStr(s)
}

// CellToSlice konvertiert eine Lisp-Liste in einen Go-Slice.
// Eine Ringliste ist ein panic („CellToSlice: zirkuläre Liste“) — die
// Signatur hat keinen Fehlerweg, Eval fängt den panic als Fehler; sonst
// wüchse der Slice bis zum Speicherende. Mit Fehlerweg: properList.
func CellToSlice(list *Cell) []*Cell {
  var result []*Cell
  ring := neuerRing(list)
  for list != nil && list.Type == LIST {
    if len(result) > 0 && ring.zirkulaer(list) {
      panic(errZirkulaer("CellToSlice"))
    }
    result = append(result, list.Car)
    list = list.Cdr
  }
  return result
}

// IsTruthy prüft ob ein Wert "wahr" ist (nicht nil)
func IsTruthy(c *Cell) bool {
  c = Primary(c) // MVALUES zählt nach Primärwert (CL)
  return c != nil && c.Type != NIL
}
