//**********************************************************************
//  lib/reader.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260223
//**********************************************************************
// Der Reader: String → Cell-Baum
// Beispiel: "(+ 1 2)" → LIST[ATOM(+), NUMBER(1), NUMBER(2)]
//**********************************************************************

package lib

import (
  "fmt"
  "strconv"
  "strings"
  "unicode"
)

type Reader struct {
  src  []rune
  pos  int
  line  int
  tiefe int     // offene Listen; ')' bei 0 ist überzählig
  ebene int     // laufende readExpr-Aufrufe, begrenzt auf maxTiefe
  file  *string // Quelldatei für die Stempelung, nil = keine (REPL, -e)
}

func NewReader(s string) *Reader {
  return &Reader{src: []rune(s), pos: 0, line: 1}
}

// Read liest einen Ausdruck aus dem Eingabestring
func Read(s string) (*Cell, error) {
  r := NewReader(s) // nicht trimmen: führende Leerzeilen zählen für SrcLine
  return r.readExpr()
}

// ReadForm wie Read, meldet aber eine Eingabe ohne Form (nur Leerraum oder
// Kommentar) als end-of-file statt als (). Nur für die Primitive read.
func ReadForm(s string) (*Cell, error) {
  r := NewReader(s) // nicht trimmen: führende Leerzeilen zählen für SrcLine
  r.skipWS()
  if r.pos >= len(r.src) { return nil, fmt.Errorf("read: end-of-file") }
  return r.readExpr()
}

// ReadAll liest alle Ausdrücke aus dem String und gibt sie als Liste
// zurück. Leerer/Whitespace-only-String → NIL. Für REPL-Eingaben mit
// mehreren Formen pro Block (z.B. swank:listener-eval).
func ReadAll(s string) (*Cell, error) {
  return ReadAllAb(s, 1)
}

// ReadAllAb wie ReadAll, zählt Zeilen aber ab zeile — für Blöcke aus einer
// größeren Eingabe (stdin-Modus), damit Fehlerorte die Gesamtzeile nennen.
func ReadAllAb(s string, zeile int) (*Cell, error) {
  r := NewReader(s)
  r.line = zeile
  var forms []*Cell
  for {
    r.skipWS()
    if r.pos >= len(r.src) { break }
    cell, err := r.readExpr()
    if err != nil { return nil, err }
    forms = append(forms, cell)
  }
  return SliceToCell(forms), nil
}

func (r *Reader) peek() (rune, bool) {
  if r.pos >= len(r.src) { return 0, false }
  return r.src[r.pos], true
}

func (r *Reader) next() (rune, bool) {
  ch, ok := r.peek()
  if ok {
    r.pos++
    if ch == '\n' {
      r.line++
    }
  }
  return ch, ok
}

func (r *Reader) skipWS() {
  for {
    ch, ok := r.peek()
    if !ok { break }
    if ch == ';' {           // Kommentar bis Zeilenende
      for {
        c, ok := r.next()
        if !ok || c == '\n' { break }
      }
      continue
    }
    // Shebang (#!/usr/local/bin/golisp2): überall Kommentar bis Zeilenende
    // (SBCL-Konvention). Muss vor readDispatch greifen, sonst Fehler
    // "unbekanntes Dispatch-Zeichen #!".
    if ch == '#' && r.pos+1 < len(r.src) && r.src[r.pos+1] == '!' {
      for {
        c, ok := r.next()
        if !ok || c == '\n' { break }
      }
      continue
    }
    if !unicode.IsSpace(ch) { break }
    r.next()
  }
}

// readExpr begrenzt die Verschachtelung (Listen, ' ` , ,@ #' #( ) auf maxTiefe:
// ein lauter Fehler statt unbegrenzter Go-Rekursion. Die Länge zählt nicht.
func (r *Reader) readExpr() (*Cell, error) {
  if r.ebene >= maxTiefe {
    return nil, fmt.Errorf("reader: Verschachtelung über %d Ebenen in Zeile %d", maxTiefe, r.line)
  }
  r.ebene++
  c, err := r.readEbene()
  r.ebene--
  return c, err
}

func (r *Reader) readEbene() (*Cell, error) {
  r.skipWS()
  ch, ok := r.peek()
  if !ok { return MakeNil(), nil }

  switch {
  case ch == '(':  return r.readList()
  case ch == '\'': return r.readQuote()
  case ch == '`':  return r.readQuasiquote()
  case ch == ',':  return r.readUnquote()
  case ch == '"':  return r.readString()
  case ch == '#':  return r.readDispatch()
  case ch == ')':
    if r.tiefe == 0 { return nil, fmt.Errorf("reader: überzählige ')' in Zeile %d", r.line) }
    return nil, fmt.Errorf("reader: Ausdruck erwartet, ')' gefunden in Zeile %d", r.line)
  default:         return r.readAtomOrNum()
  }
}

// readList liest (a b c) → verschachtelte Cons-Zellen
func (r *Reader) readList() (*Cell, error) {
  startLine := r.line
  r.next() // '(' überspringen
  r.skipWS()

  ch, ok := r.peek()
  if !ok { return nil, errFehlendeKlammer(startLine) }
  if ch == ')' { r.next(); return MakeNil(), nil }  // leere Liste ()
  r.tiefe++ // Fehler brechen das Lesen ab, nur der Erfolgsweg zählt zurück

  // erstes Element
  car, err := r.readExpr()
  if err != nil { return nil, err }

  // Rest der Liste rekursiv
  cdr, err := r.readRest(startLine)
  if err != nil { return nil, err }

  r.tiefe--
  cell := Cons(car, cdr)
  cell.SrcLine = startLine
  cell.srcFile = r.file
  return cell, nil
}

// errFehlendeKlammer: EOF in einer Liste — die Zeile der öffnenden Klammer
// hilft mehr als das Dateiende.
func errFehlendeKlammer(startLine int) error {
  return fmt.Errorf("reader: fehlendes ) zu '(' aus Zeile %d", startLine)
}

func (r *Reader) readRest(startLine int) (*Cell, error) {
  r.skipWS()
  ch, ok := r.peek()
  if !ok { return nil, errFehlendeKlammer(startLine) }

  if ch == ')' { r.next(); return MakeNil(), nil }

  // Punkt-Notation: (a . b)
  if ch == '.' {
    r.next()
    cdr, err := r.readExpr()
    if err != nil { return nil, err }
    r.skipWS()
    // Explizit ')' prüfen – früher blind r.next() (verschluckte Müll
    // wie "(a . b x)" still). Siehe Todo #7, Reader-Test-Erkenntnis.
    closer, ok := r.peek()
    if !ok { return nil, errFehlendeKlammer(startLine) }
    if closer != ')' {
      return nil, fmt.Errorf("reader: ) nach dotted pair erwartet, got %q in Zeile %d", closer, r.line)
    }
    r.next() // ')' konsumieren
    return cdr, nil
  }

  car, err := r.readExpr()
  if err != nil { return nil, err }
  cdr, err := r.readRest(startLine)
  if err != nil { return nil, err }
  return Cons(car, cdr), nil
}

// readQuote: 'x → (quote x)
func (r *Reader) readQuote() (*Cell, error) {
  r.next() // '\'' überspringen
  expr, err := r.readExpr()
  if err != nil { return nil, err }
  return Cons(MakeAtom("quote"), Cons(expr, MakeNil())), nil
}

// readQuasiquote: `x → (quasiquote x)
func (r *Reader) readQuasiquote() (*Cell, error) {
  r.next() // '`' überspringen
  expr, err := r.readExpr()
  if err != nil { return nil, err }
  return Cons(MakeAtom("quasiquote"), Cons(expr, MakeNil())), nil
}

// readUnquote: ,x → (unquote x)  und  ,@x → (unquote-splice x)
func (r *Reader) readUnquote() (*Cell, error) {
  r.next() // ',' überspringen
  if ch, ok := r.peek(); ok && ch == '@' {
    r.next()
    expr, err := r.readExpr()
    if err != nil { return nil, err }
    return Cons(MakeAtom("unquote-splice"), Cons(expr, MakeNil())), nil
  }
  expr, err := r.readExpr()
  if err != nil { return nil, err }
  return Cons(MakeAtom("unquote"), Cons(expr, MakeNil())), nil
}

// readString: "hallo welt"
func (r *Reader) readString() (*Cell, error) {
  startLine := r.line
  r.next() // öffnendes " überspringen
  var sb strings.Builder
  for {
    ch, ok := r.next()
    if !ok { return nil, fmt.Errorf("reader: ungeschlossener String aus Zeile %d", startLine) }
    if ch == '"' { break }
    if ch == '\\' {
      esc, ok := r.next()
      if !ok { return nil, fmt.Errorf("reader: EOF nach \\ in Zeile %d", r.line) }
      switch esc {
      case 'n':  sb.WriteRune('\n')
      case 't':  sb.WriteRune('\t')
      case '"':  sb.WriteRune('"')
      case '\\': sb.WriteRune('\\')
      default:   sb.WriteRune(esc)
      }
      continue
    }
    sb.WriteRune(ch)
  }
  return MakeStr(sb.String()), nil
}

// readDispatch: #' → (function expr), #(…) → Vektor
func (r *Reader) readDispatch() (*Cell, error) {
  startLine := r.line
  r.next() // '#'
  ch, ok := r.peek()
  if !ok { return nil, fmt.Errorf("reader: EOF nach # in Zeile %d", startLine) }
  if ch == '\'' {
    r.next()
    expr, err := r.readExpr()
    if err != nil { return nil, err }
    return Cons(MakeAtom("function"), Cons(expr, MakeNil())), nil
  }
  if ch == '\\' {
    r.next()
    return r.readZeichen(startLine)
  }
  if ch == '(' { // #(…) → Vektor, Elemente unausgewertet (CL)
    lst, err := r.readList()
    if err != nil { return nil, err }
    items, err := properList("reader", lst)
    if err != nil { return nil, fmt.Errorf("reader: Punktnotation in #(…) nicht erlaubt in Zeile %d", startLine) }
    return makeVector(items), nil
  }
  return nil, fmt.Errorf("reader: unbekanntes Dispatch-Zeichen #%c in Zeile %d", ch, startLine)
}

// readZeichen: #\a, #\ä, #\Space/#\Newline/#\Tab/#\Return (Namen ohne
// Groß-/Kleinschreibung). Das erste Zeichen nach #\ gilt immer, auch ein
// Trenner wie ( oder Leerraum; danach läuft das Token bis zum nächsten
// Trenner. Mehr als ein Zeichen muss ein bekannter Name sein — nie still
// das erste nehmen und den Rest liegen lassen.
func (r *Reader) readZeichen(startLine int) (*Cell, error) {
  erstes, ok := r.next()
  if !ok { return nil, fmt.Errorf("reader: #\\ ohne Zeichen am Eingabeende in Zeile %d", startLine) }
  token := []rune{erstes}
  for {
    ch, ok := r.peek()
    if !ok || unicode.IsSpace(ch) || strings.ContainsRune("()\"'`,;", ch) { break }
    token = append(token, ch)
    r.next()
  }
  if len(token) == 1 { return MakeChar(erstes), nil }
  if code, ok := zeichenAusName(string(token)); ok { return MakeChar(code), nil }
  return nil, fmt.Errorf("reader: unbekannter Zeichenname #\\%s in Zeile %d", string(token), startLine)
}

// readAtomOrNum: Symbol oder Zahl
func (r *Reader) readAtomOrNum() (*Cell, error) {
  var sb strings.Builder
  for {
    ch, ok := r.peek()
    if !ok { break }
    if atomEnde(ch) { break }
    sb.WriteRune(ch)
    r.next()
  }
  token := sb.String()
  if token == "" { return nil, fmt.Errorf("reader: leeres Token in Zeile %d", r.line) }

  n, zuGross := parseNumberToken(token)
  if zuGross {
    return nil, fmt.Errorf("reader: Ganzzahl %s außerhalb des int64-Bereichs in Zeile %d", token, r.line)
  }
  if n != nil {
    return n, nil
  }
  // Sonderfälle
  if token == "nil" || token == "NIL" { return MakeNil(), nil }

  return MakeAtom(token), nil
}

// atomEnde: Trenner, an dem ein Symbol- oder Zahl-Token endet. ; und '
// gehören mitten im Token dazu (a;b ist ein Symbol).
func atomEnde(ch rune) bool {
  return unicode.IsSpace(ch) || strings.ContainsRune("()\"`,", ch)
}

// KlammerTiefe: offene Listen am Ende von s, gelesen mit den lexikalischen
// Regeln des Readers (Kommentare, Shebang, Strings, #\x, Atome). Die eine
// Quelle für „ist die Eingabe vollständig?“ (stdin-Modus, REPL).
// > 0: es fehlen ) oder ein String ist offen; < 0: überzählige ) — der
// Reader meldet sie, also sofort zurück; 0: vollständig.
// Baut keine Cells außer Strings/Zeichen und interniert keine Symbole.
func KlammerTiefe(s string) int {
  r := NewReader(s)
  for {
    r.skipWS()
    ch, ok := r.peek()
    if !ok { return r.tiefe }
    switch {
    case ch == '(':
      r.next()
      r.tiefe++
    case ch == ')':
      r.next()
      r.tiefe--
      if r.tiefe < 0 { return r.tiefe }
    case ch == '"':
      if _, err := r.readString(); err != nil { return r.tiefe + 1 } // nur EOF-Fehler möglich
    case ch == '#' && r.pos+1 < len(r.src) && r.src[r.pos+1] == '\\':
      r.next()
      r.next()
      r.readZeichen(r.line) // unbekannter Name: Fehler meldet später der Reader
    case strings.ContainsRune("'`,#", ch):
      r.next() // Quote-/Dispatch-Präfix; #( öffnet im nächsten Schritt
    default:
      for ok && !atomEnde(ch) {
        r.next()
        ch, ok = r.peek()
      }
    }
  }
}

// parseNumberToken ist die eine Zahlenregel für Reader und string->number:
// Vorzeichen + Ziffern ist eine Ganzzahl (außerhalb int64 → zuGross),
// alles andere, was ParseFloat annimmt, ein Float. Keine Zahl → nil.
func parseNumberToken(token string) (c *Cell, zuGross bool) {
  if isIntToken(token) {
    i, err := strconv.ParseInt(token, 10, 64)
    if err != nil {
      return nil, true
    }
    return MakeInt(i), false
  }
  if n, err := strconv.ParseFloat(token, 64); err == nil {
    return MakeNum(n), false
  }
  return nil, false
}

// isIntToken: optionales Vorzeichen, dann nur Ziffern (mindestens eine).
func isIntToken(token string) bool {
  if token == "" {
    return false
  }
  digits := strings.TrimLeft(token[:1], "+-") + token[1:]
  if digits == "" {
    return false
  }
  for _, ch := range digits {
    if ch < '0' || ch > '9' {
      return false
    }
  }
  return true
}
