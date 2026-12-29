//**********************************************************************
//  lib/jsoncell.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : kimi-k3
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260807
//**********************************************************************
// JSON <-> Cell — einzige Abbildung, genutzt von json-parse/json-encode
// und der Web-Bridge (wsbridge.go). Seit 20261003:
//
//   JSON      → Cell                 Cell                → JSON
//   Objekt    → Hash-Tabelle (equal) Hash-Tabelle        → Objekt
//   Array     → Liste                Liste (proper)      → Array
//   true      → t                    t                   → true
//   false     → ()                   () / NIL            → []
//   null      → :null                :null / :false      → null / false
//   Zahl/Text → NUMBER/STRING        anderes Symbol      → Name als String
//
// Bewusste Asymmetrie: false kommt als [] zurück. Alists sind keine
// Objekte (mehrdeutig: (("a" "x")) wäre {"a":["x"]} und [["a","x"]]).
// Zyklen fängt die Tiefenbegrenzung ab.
//**********************************************************************

package lib

import (
  "math"
  "bytes"
  "encoding/json"
  "fmt"
  "io"
  "sort"
  "strconv"
)

const jsonMaxDepth = 64

// RegisterJSON hängt json-parse und json-encode ins Environment ein.
func RegisterJSON(env *Env) {
  defPrim(env, "json-parse", 1, 1, fnJSONParse)
  defPrim(env, "json-encode", 1, 1, fnJSONEncode)
}

// json-parse: (json-parse "text") → Cell
func fnJSONParse(args []*Cell) (*Cell, error) {
  if len(args) != 1 || args[0].Type != STRING {
    return nil, fmt.Errorf("json-parse: 1 String erwartet")
  }
  c, err := JSONToCell([]byte(args[0].Val))
  if err != nil {
    return nil, fmt.Errorf("json-parse: %v", err)
  }
  return c, nil
}

// json-encode: (json-encode wert) → kompakter JSON-String
func fnJSONEncode(args []*Cell) (*Cell, error) {
  js, err := CellToJSON(Primary(args[0]))
  if err != nil {
    return nil, fmt.Errorf("json-encode: %v", err)
  }
  return MakeStr(string(js)), nil
}

// CellToJSON kodiert eine Cell als kompaktes JSON (Keys sortiert, kein
// HTML-Escaping).
func CellToJSON(c *Cell) ([]byte, error) {
  v, err := cellToJSONValue(c, 0)
  if err != nil {
    return nil, err
  }
  var buf bytes.Buffer
  enc := json.NewEncoder(&buf)
  enc.SetEscapeHTML(false)
  if err := enc.Encode(v); err != nil {
    return nil, fmt.Errorf("CellToJSON: %v", err)
  }
  return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

func cellToJSONValue(c *Cell, depth int) (interface{}, error) {
  if depth > jsonMaxDepth {
    return nil, fmt.Errorf("CellToJSON: Tiefe %d überschritten", jsonMaxDepth)
  }
  if c == nil {
    return []interface{}{}, nil
  }
  switch c.Type {
  case NIL:
    return []interface{}{}, nil
  case NUMBER:
    if c.NumKind == NumInt {
      return c.Int, nil
    }
    // Ganzzahliger Float als "3.0", damit er beim Lesen ein Float bleibt
    if c.Num == math.Trunc(c.Num) && !math.IsInf(c.Num, 0) {
      return json.Number(FormatNumber(c.Num)), nil
    }
    return c.Num, nil
  case STRING:
    return c.Val, nil
  case CHARACTER: // als Ein-Zeichen-String, Escaping macht der String-Encoder
    return string(rune(c.Int)), nil
  case ATOM:
    switch {
    case c == cellT:
      return true, nil
    case c.Val == ":false":
      return false, nil
    case c.Val == ":null":
      return nil, nil
    }
    return c.Val, nil
  case HASHTABLE:
    return hashToJSONObject(c.Ht, depth)
  case VECTOR:
    v := c.Env.(*Vector)
    v.mu.RLock()
    items := append([]*Cell(nil), v.items...)
    v.mu.RUnlock()
    arr := make([]interface{}, 0, len(items))
    for _, x := range items {
      e, err := cellToJSONValue(x, depth+1)
      if err != nil {
        return nil, err
      }
      arr = append(arr, e)
    }
    return arr, nil
  case LIST:
    arr := []interface{}{}
    ring := neuerRing(c)
    p := c
    for ; p != nil && p.Type == LIST; p = p.Cdr {
      if p != c && ring.zirkulaer(p) {
        return nil, errZirkulaer("CellToJSON")
      }
      v, err := cellToJSONValue(p.Car, depth+1)
      if err != nil {
        return nil, err
      }
      arr = append(arr, v)
    }
    if p != nil && p.Type != NIL {
      return nil, fmt.Errorf("CellToJSON: improper Liste nicht darstellbar (Objekte als Hash-Tabelle)")
    }
    return arr, nil
  default:
    return nil, fmt.Errorf("CellToJSON: Typ %v nicht darstellbar", c.Type)
  }
}

// hashToJSONObject: Keys müssen Strings oder Symbole (Name) sein; zwei
// Keys mit gleichem Namen ("a" und 'a) sind ein Fehler, kein stilles
// Überschreiben.
func hashToJSONObject(ht *HashTable, depth int) (interface{}, error) {
  entries := ht.snapshot()
  m := make(map[string]interface{}, len(entries))
  for _, e := range entries {
    if e.key.Type != STRING && e.key.Type != ATOM {
      return nil, fmt.Errorf("CellToJSON: Objekt-Key muss String oder Symbol sein, got %s", e.key)
    }
    if _, dup := m[e.key.Val]; dup {
      return nil, fmt.Errorf("CellToJSON: Objekt-Key '%s' doppelt", e.key.Val)
    }
    v, err := cellToJSONValue(e.val, depth+1)
    if err != nil {
      return nil, err
    }
    m[e.key.Val] = v
  }
  return m, nil
}

// jsonNilPfad: Pfad zum ersten () in c, z. B. "adresse.liste[2]" (Schlüssel
// sortiert, damit der Treffer stabil ist). Das Listenende zählt nicht. Nur
// nach erfolgreichem CellToJSON aufrufen: dann ist c endlich, ringfrei und
// hat nur String-/Symbol-Schlüssel mit verschiedenen Namen.
func jsonNilPfad(c *Cell, pfad string) (string, bool) {
  if c == nil || c.Type == NIL { // nil kodiert CellToJSON wie () als []
    return pfad, true
  }
  switch c.Type {
  case HASHTABLE:
    entries := c.Ht.snapshot()
    sort.Slice(entries, func(i, j int) bool { return entries[i].key.Val < entries[j].key.Val })
    for _, e := range entries {
      p := e.key.Val
      if pfad != "" {
        p = pfad + "." + p
      }
      if p, ok := jsonNilPfad(e.val, p); ok {
        return p, true
      }
    }
  case VECTOR:
    v := c.Env.(*Vector)
    v.mu.RLock()
    items := append([]*Cell(nil), v.items...)
    v.mu.RUnlock()
    for i, x := range items {
      if p, ok := jsonNilPfad(x, fmt.Sprintf("%s[%d]", pfad, i)); ok {
        return p, true
      }
    }
  case LIST:
    i := 0
    for p := c; p != nil && p.Type == LIST; p = p.Cdr {
      if p, ok := jsonNilPfad(p.Car, fmt.Sprintf("%s[%d]", pfad, i)); ok {
        return p, true
      }
      i++
    }
  }
  return "", false
}

// JSONToCell parst genau einen JSON-Wert (Abbildung siehe Dateikopf).
// Zellen entstehen direkt aus dec.Token(): Decode in interface{} ist
// seit Go 1.27 deutlich langsamer.
func JSONToCell(data []byte) (*Cell, error) {
  // UseNumber: Ganzzahlen jenseits 2^53 kämen über float64 gerundet an.
  dec := json.NewDecoder(bytes.NewReader(data))
  dec.UseNumber()
  tok, err := dec.Token()
  if err != nil { // leere Eingabe: "EOF"
    return nil, fmt.Errorf("JSONToCell: %v", err)
  }
  c, err := jsonTokenToCell(dec, tok, 0)
  if err != nil {
    return nil, err
  }
  if _, err := dec.Token(); err != io.EOF {
    return nil, fmt.Errorf("JSONToCell: Daten nach dem JSON-Wert")
  }
  return c, nil
}

// jsonNextToken: Token innerhalb eines Werts. Token() meldet dort ein
// Eingabeende als io.EOF — das ist abgeschnittenes JSON.
func jsonNextToken(dec *json.Decoder) (json.Token, error) {
  tok, err := dec.Token()
  if err == io.EOF {
    err = io.ErrUnexpectedEOF
  }
  if err != nil {
    return nil, fmt.Errorf("JSONToCell: %v", err)
  }
  return tok, nil
}

// jsonTokenToCell baut den Wert, der mit tok beginnt. Die Tiefenprüfung
// beim Eintritt begrenzt auch die Rekursion. Ein nicht darstellbarer Wert
// ist ein Fehler, auch wenn ein doppelter Schlüssel ihn später ersetzen würde.
func jsonTokenToCell(dec *json.Decoder, tok json.Token, depth int) (*Cell, error) {
  if depth > jsonMaxDepth {
    return nil, fmt.Errorf("JSONToCell: Tiefe %d überschritten", jsonMaxDepth)
  }
  switch x := tok.(type) {
  case json.Delim:
    switch x {
    case '[':
      var items []*Cell
      for {
        t, err := jsonNextToken(dec)
        if err != nil {
          return nil, err
        }
        if t == json.Delim(']') {
          return SliceToCell(items), nil
        }
        c, err := jsonTokenToCell(dec, t, depth+1)
        if err != nil {
          return nil, err
        }
        items = append(items, c)
      }
    case '{':
      obj := newStringHash()
      for {
        t, err := jsonNextToken(dec)
        if err != nil {
          return nil, err
        }
        if t == json.Delim('}') {
          return obj, nil
        }
        k, ok := t.(string)
        if !ok {
          return nil, fmt.Errorf("JSONToCell: Objekt-Key %v ist kein String", t)
        }
        if t, err = jsonNextToken(dec); err != nil {
          return nil, err
        }
        val, err := jsonTokenToCell(dec, t, depth+1)
        if err != nil {
          return nil, err
        }
        obj.Ht.putStr(k, val) // doppelter Schlüssel: letzter gewinnt
      }
    }
    return nil, fmt.Errorf("JSONToCell: unerwartetes %v", x)
  case nil:
    return MakeAtom(":null"), nil
  case bool:
    if x {
      return cellT, nil
    }
    return MakeNil(), nil
  case json.Number:
    // Ohne Punkt und Exponent im int64-Bereich → Ganzzahl, sonst Float.
    if i, err := strconv.ParseInt(x.String(), 10, 64); err == nil {
      return MakeInt(i), nil
    }
    f, err := x.Float64()
    if err != nil {
      return nil, fmt.Errorf("JSONToCell: Zahl %s nicht darstellbar", x)
    }
    return MakeNum(f), nil
  case string:
    return MakeStr(x), nil
  default:
    return nil, fmt.Errorf("JSONToCell: Typ %T nicht darstellbar", tok)
  }
}
