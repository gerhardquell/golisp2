//**********************************************************************
//  lib/jsoncell_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : kimi-k3
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260807
//**********************************************************************
// Round-Trip-Tests fuer JSON <-> Cell (Abbildung seit 20261003):
// Objekt <-> Hash-Tabelle, Array <-> Liste, true <-> t, null <-> :null,
// false -> (), () -> []; :false kodiert zu false. Bewusste Asymmetrie:
// false kommt als [] zurueck. Alists sind KEINE Objekte mehr.
//**********************************************************************

package lib

import (
  "bytes"
  "encoding/json"
  "fmt"
  "io"
  "math/rand"
  "strconv"
  "strings"
  "testing"
  "time"
)

// roundTrip prueft JSON -> Cell -> JSON. expected darf sich von input
// unterscheiden (dokumentierte Asymmetrien, Map-Key-Sortierung).
func roundTrip(t *testing.T, input, expected string) {
  t.Helper()
  c, err := JSONToCell([]byte(input))
  if err != nil {
    t.Fatalf("JSONToCell(%q): %v", input, err)
  }
  out, err := CellToJSON(c)
  if err != nil {
    t.Fatalf("CellToJSON(%q): %v", input, err)
  }
  if string(out) != expected {
    t.Errorf("RoundTrip(%q) = %s, erwartet %s", input, out, expected)
  }
}

func TestJSONCellRoundTrip(t *testing.T) {
  cases := []struct{ in, want string }{
    {"null", "null"},
    {"true", "true"},
    {"false", "[]"},                      // Asymmetrie: false -> () -> []
    {"42", "42"},                         // Ganzzahl ohne .0
    {"3.14", "3.14"},
    {"-7", "-7"},
    {`"hallo"`, `"hallo"`},
    {`"mit \"quote\""`, `"mit \"quote\""`},
    {`"Umlaut äöü"`, `"Umlaut äöü"`},
    {`"<b>&</b>"`, `"<b>&</b>"`},         // kein HTML-Escaping
    {"[1,2,3]", "[1,2,3]"},
    {"[]", "[]"},
    {"{}", "{}"},
    {`{"a":1}`, `{"a":1}`},
    {`{"b":2,"a":1}`, `{"a":1,"b":2}`},   // Keys sortiert
    {`{"a":{"b":2}}`, `{"a":{"b":2}}`},
    {`{"a":["x"]}`, `{"a":["x"]}`},       // war mit Alists: [["a","x"]]
    {`{"a":"x","b":[1,2]}`, `{"a":"x","b":[1,2]}`}, // war: Fehler
    {`{"aktiv":false,"n":null}`, `{"aktiv":[],"n":null}`},
    {"[[1,2],[3,4]]", "[[1,2],[3,4]]"},
    {`[["a",1],["b",2]]`, `[["a",1],["b",2]]`},
    {`[{"k":1},{"k":2}]`, `[{"k":1},{"k":2}]`},
  }
  for _, tc := range cases {
    roundTrip(t, tc.in, tc.want)
  }
}

func TestJSONToCellAbbildung(t *testing.T) {
  cases := []struct{ in, want string }{
    {"null", ":null"},
    {"true", "t"},
    {"false", "()"},
    {"[]", "()"},
    {`["a",1]`, `("a" 1)`},
  }
  for _, tc := range cases {
    c, err := JSONToCell([]byte(tc.in))
    if err != nil {
      t.Fatalf("JSONToCell(%q): %v", tc.in, err)
    }
    if c.String() != tc.want {
      t.Errorf("JSONToCell(%q) = %s, erwartet %s", tc.in, c, tc.want)
    }
  }
  c, err := JSONToCell([]byte(`{"a":1}`))
  if err != nil || c.Type != HASHTABLE || len(c.Ht.m) != 1 {
    t.Errorf(`{"a":1} soll Hash-Tabelle mit 1 Eintrag sein, got %v %v`, c, err)
  }
  if c != nil && c.Type == HASHTABLE && c.Ht.test != "equal" {
    t.Errorf("Hash-Test = %q, erwartet equal", c.Ht.test)
  }
}

func TestCellToJSONLispSeite(t *testing.T) {
  ht := func(pairs ...*Cell) *Cell {
    c, _ := fnMakeHashTable([]*Cell{MakeAtom(":test"), MakeAtom("equal")})
    for i := 0; i+1 < len(pairs); i += 2 {
      if _, err := fnPuthash([]*Cell{pairs[i], c, pairs[i+1]}); err != nil {
        t.Fatal(err)
      }
    }
    return c
  }
  ok := []struct {
    name string
    c    *Cell
    want string
  }{
    {"t und Symbol", List(MakeAtom("t"), MakeAtom("foo")), `[true,"foo"]`},
    {":false/:null", List(MakeAtom(":false"), MakeAtom(":null")), `[false,null]`},
    {"nil", MakeNil(), `[]`},
    {"Symbol-Key", ht(MakeAtom("rot"), MakeInt(1)), `{"rot":1}`},
    {"Hash mit Array", ht(MakeStr("m"), List(MakeInt(1))), `{"m":[1]}`},
  }
  for _, tc := range ok {
    out, err := CellToJSON(tc.c)
    if err != nil {
      t.Errorf("%s: %v", tc.name, err)
      continue
    }
    if string(out) != tc.want {
      t.Errorf("%s = %s, erwartet %s", tc.name, out, tc.want)
    }
  }
  bad := []struct {
    name string
    c    *Cell
  }{
    // Alist ist kein Objekt mehr: dotted pair = improper Liste
    {"dotted Alist", List(Cons(MakeStr("a"), MakeNum(1)))},
    {"Zahl-Key", ht(MakeNum(1), MakeNum(2))},
    {"Key-Kollision", ht(MakeStr("a"), MakeNum(1), MakeAtom("a"), MakeNum(2))},
    {"Funktion", anonFn(fnNow)},
  }
  for _, tc := range bad {
    if out, err := CellToJSON(tc.c); err == nil {
      t.Errorf("%s: Fehler erwartet, got %s", tc.name, out)
    }
  }
}

func TestJSONCellTiefenbegrenzung(t *testing.T) {
  // 64 Ebenen sind erlaubt, 65 muessen fehlschlagen.
  tiefe := func(n int) string { return strings.Repeat("[", n) + "1" + strings.Repeat("]", n) }

  if _, err := JSONToCell([]byte(tiefe(64))); err != nil {
    t.Errorf("Tiefe 64 muss gehen: %v", err)
  }
  if _, err := JSONToCell([]byte(tiefe(65))); err == nil {
    t.Error("Tiefe 65 muss Fehler liefern")
  }

  deepCell, err := JSONToCell([]byte(tiefe(64)))
  if err != nil {
    t.Fatalf("Aufbau deepCell: %v", err)
  }
  if _, err := CellToJSON(deepCell); err != nil {
    t.Errorf("CellToJSON Tiefe 64 muss gehen: %v", err)
  }
  wrapped := List(deepCell) // 65 Ebenen
  if _, err := CellToJSON(wrapped); err == nil {
    t.Error("CellToJSON Tiefe 65 muss Fehler liefern")
  } else if !strings.Contains(err.Error(), "Tiefe 64 überschritten") {
    t.Errorf("Fehlermeldung = %q, erwartet 'Tiefe 64 überschritten'", err)
  }
}

func TestJSONToCellKaputt(t *testing.T) {
  if _, err := JSONToCell([]byte("{kaputt")); err == nil {
    t.Error("kaputtes JSON muss Fehler liefern")
  }
}

// Lisp-Seite: json-parse / json-encode.
func TestJSONPrimitiven(t *testing.T) {
  evalEq(t, `(gethash "model" (json-parse "{\"model\":\"glm\",\"n\":2}"))`, `"glm"`)
  evalEq(t, `(json-encode (json-parse "{\"a\":[1,2],\"b\":null}"))`, `"{\"a\":[1,2],\"b\":null}"`)
  evalEq(t, `(json-parse "[1,\"x\",true,false,null]")`, `(1 "x" t () :null)`)
  evalEq(t, `(json-encode (list 1 "x" t () :false :null))`, `"[1,\"x\",true,[],false,null]"`)
  evalEq(t, `(let ((h (make-hash-table :test 'equal)))
                (puthash "bare" h :false)
                (puthash "messages" h ())
                (json-encode h))`, `"{\"bare\":false,\"messages\":[]}"`)
  evalEq(t, `(hash-table-count (json-parse "{}"))`, "0")
  for _, src := range []string{
    `(json-parse)`,
    `(json-parse 5)`,
    `(json-parse "{kaputt")`,
    `(json-parse "1 2")`,             // Müll nach dem Wert
    `(json-encode)`,
    `(json-encode 1 2)`,
    `(json-encode (list (cons "a" 1)))`, // Alist ist kein Objekt
  } {
    evalErr(t, src)
  }
}

// jsonReferenz ist die bis 0.47.0 produktive Fassung von JSONToCell
// (Decode in interface{}, danach Umbau). Nur Testreferenz für den
// Vergleich mit dem Token-Parser — kein zweiter Parser im Produktivcode.
func jsonReferenz(data []byte) (*Cell, error) {
  var v interface{}
  dec := json.NewDecoder(bytes.NewReader(data))
  dec.UseNumber()
  if err := dec.Decode(&v); err != nil {
    return nil, fmt.Errorf("JSONToCell: %v", err)
  }
  if _, err := dec.Token(); err != io.EOF {
    return nil, fmt.Errorf("JSONToCell: Daten nach dem JSON-Wert")
  }
  return jsonReferenzWert(v, 0)
}

func jsonReferenzWert(v interface{}, depth int) (*Cell, error) {
  if depth > jsonMaxDepth {
    return nil, fmt.Errorf("JSONToCell: Tiefe %d überschritten", jsonMaxDepth)
  }
  switch x := v.(type) {
  case nil:
    return MakeAtom(":null"), nil
  case bool:
    if x {
      return cellT, nil
    }
    return MakeNil(), nil
  case json.Number:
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
  case []interface{}:
    items := make([]*Cell, 0, len(x))
    for _, e := range x {
      c, err := jsonReferenzWert(e, depth+1)
      if err != nil {
        return nil, err
      }
      items = append(items, c)
    }
    return SliceToCell(items), nil
  case map[string]interface{}:
    obj := newStringHash()
    for k, raw := range x {
      val, err := jsonReferenzWert(raw, depth+1)
      if err != nil {
        return nil, err
      }
      obj.Ht.putStr(k, val)
    }
    return obj, nil
  default:
    return nil, fmt.Errorf("JSONToCell: Typ %T nicht darstellbar", v)
  }
}

// jsonZellenGleich: struktureller Vergleich inkl. Zahlart, Hash-Tabellen
// nach Inhalt (cellEqual vergleicht Hash-Tabellen nur per Identität).
func jsonZellenGleich(a, b *Cell) bool {
  if a == nil || b == nil || a.Type != b.Type {
    return a == b
  }
  switch a.Type {
  case NIL:
    return true
  case NUMBER:
    if a.NumKind != b.NumKind {
      return false
    }
    if a.NumKind == NumInt {
      return a.Int == b.Int
    }
    return a.Num == b.Num
  case ATOM:
    return a == b
  case STRING:
    return a.Val == b.Val
  case LIST:
    return jsonZellenGleich(a.Car, b.Car) && jsonZellenGleich(a.Cdr, b.Cdr)
  case HASHTABLE:
    ea := a.Ht.snapshot()
    if len(ea) != len(b.Ht.snapshot()) || a.Ht.test != b.Ht.test {
      return false
    }
    for _, e := range ea {
      if e.key.Type != STRING {
        return false
      }
      vb, ok := b.Ht.getStr(e.key.Val)
      if !ok || !jsonZellenGleich(e.val, vb) {
        return false
      }
    }
    return true
  }
  return false
}

func TestJSONToCellRandfaelle(t *testing.T) {
  tiefe := func(n int, innen string) string {
    return strings.Repeat("[", n) + innen + strings.Repeat("]", n)
  }
  ok := []struct{ in, want string }{
    {"0", "0"},
    {"-0", "0"},
    {"9223372036854775807", "9223372036854775807"},
    {"-9223372036854775808", "-9223372036854775808"},
    {"9223372036854775808", "9.223372036854776e+18"}, // jenseits int64 → Float
    {"1.0", "1.0"},
    {"1e2", "100.0"},
    {"null", ":null"},
    {"true", "t"},
    {"false", "()"},
    {"[]", "()"},
    {" [ 1 , [ ] , \"x\" ] ", `(1 () "x")`},
    {`"\u00e4\n"`, `"ä\n"`},
    {`"\ud83d\ude00"`, `"😀"`},
  }
  for _, tc := range ok {
    c, err := JSONToCell([]byte(tc.in))
    if err != nil {
      t.Errorf("JSONToCell(%q): %v", tc.in, err)
      continue
    }
    if got := c.String(); got != tc.want {
      t.Errorf("JSONToCell(%q) = %s, erwartet %s", tc.in, got, tc.want)
    }
  }

  // Zahlart: 1.0 bleibt Float, 1 ist Ganzzahl
  if c, _ := JSONToCell([]byte("[1,1.0]")); c == nil || c.Car.NumKind != NumInt || c.Cdr.Car.NumKind != NumFloat {
    t.Errorf("[1,1.0]: Zahlarten falsch: %v", c)
  }

  // Objekt: Hash-Tabelle (equal), doppelter Schlüssel → letzter gewinnt
  c, err := JSONToCell([]byte(`{"a":1,"b":{"c":[true,null]},"a":2}`))
  if err != nil || c.Type != HASHTABLE || c.Ht.test != "equal" {
    t.Fatalf("Objekt: %v %v", c, err)
  }
  if js, _ := CellToJSON(c); string(js) != `{"a":2,"b":{"c":[true,null]}}` {
    t.Errorf("Objekt = %s", js)
  }

  // Ungültiges UTF-8 und einsame Surrogate: Ersatzzeichen (IST-Verhalten)
  for _, in := range []string{"\"a\xffb\"", `"a\ud800b"`, `"a\udc00b"`} {
    c, err := JSONToCell([]byte(in))
    if err != nil || c.Type != STRING || c.Val != "a\uFFFDb" {
      t.Errorf("JSONToCell(%q) = %v %v, erwartet \"a\\uFFFDb\"", in, c, err)
    }
  }

  // Tiefe: auch ein Skalar in Ebene 65 ist zu tief, Objekte zählen mit
  if _, err := JSONToCell([]byte(tiefe(64, `{"a":1}`))); err == nil || !strings.Contains(err.Error(), "Tiefe 64 überschritten") {
    t.Errorf("Objekt in Ebene 64 mit Wert in 65: %v", err)
  }
  if _, err := JSONToCell([]byte(tiefe(63, `{"a":1}`))); err != nil {
    t.Errorf("Wert in Ebene 64 muss gehen: %v", err)
  }

  bad := []struct{ in, want string }{
    {"", "JSONToCell: EOF"},
    {"   ", "JSONToCell: EOF"},
    {"[1,2", "unexpected EOF"},
    {`{"a":`, "unexpected EOF"},
    {`{"a"`, "unexpected EOF"},
    {"[", "unexpected EOF"},
    {"nul", "unexpected EOF"},
    {`"abc`, "unexpected EOF"},
    {"1e400", "JSONToCell: Zahl 1e400 nicht darstellbar"},
    {"[1e400]", "JSONToCell: Zahl 1e400 nicht darstellbar"},
    {"1 2", "JSONToCell: Daten nach dem JSON-Wert"},
    {"[1]]", "JSONToCell: Daten nach dem JSON-Wert"},
    {"{} x", "JSONToCell: Daten nach dem JSON-Wert"},
    {"01", "JSONToCell: Daten nach dem JSON-Wert"},
    {tiefe(65, "1"), "JSONToCell: Tiefe 64 überschritten"},
    {"[1,]", ""},
    {"[1 2]", ""},
    {"{a:1}", ""},
    {`{"a" 1}`, ""},
    {`{"a":1,}`, ""},
    {`{"a":1 "b":2}`, ""},
    {"[,1]", ""},
    {"[01]", ""},
    {"]", ""},
    {"}", ""},
    {"[}", ""},
    {`{"a":1]`, ""},
    {"{1:2}", ""},
    {"[tru]", ""},
    {"+1", ""},
    {".5", ""},
    {"1.", ""},
    {"\"a\tb\"", ""}, // Steuerzeichen im String
    {`"\x"`, ""},
    {"\xff", ""},
  }
  for _, tc := range bad {
    c, err := JSONToCell([]byte(tc.in))
    if err == nil {
      t.Errorf("JSONToCell(%q) = %v, Fehler erwartet", tc.in, c)
      continue
    }
    if !strings.HasPrefix(err.Error(), "JSONToCell: ") || !strings.Contains(err.Error(), tc.want) {
      t.Errorf("JSONToCell(%q): Fehler %q, erwartet %q", tc.in, err, tc.want)
    }
    if tc.want == "JSONToCell: EOF" && err.Error() != tc.want {
      t.Errorf("JSONToCell(%q): Fehler %q, erwartet genau %q", tc.in, err, tc.want)
    }
  }
}

// Doppelter Schlüssel: letzter gewinnt. Ein nicht darstellbarer Wert ist
// aber ein Fehler, auch wenn er überschrieben würde (bis 0.47.0 still
// verworfen; seit 0.47.1 bewusst laut).
func TestJSONToCellDoppelterSchluessel(t *testing.T) {
  tiefe := func(n int) string { return strings.Repeat("[", n) + "1" + strings.Repeat("]", n) }
  c, err := JSONToCell([]byte(`{"a":1,"b":2,"a":[3]}`))
  if err != nil {
    t.Fatal(err)
  }
  if js, _ := CellToJSON(c); string(js) != `{"a":[3],"b":2}` {
    t.Errorf("letzter gewinnt: %s", js)
  }
  for _, tc := range []struct{ in, want string }{
    {`{"a":1e400,"a":1}`, "nicht darstellbar"},
    {`{"a":[2,1e400],"a":1}`, "nicht darstellbar"},
    {`{"a":` + tiefe(70) + `,"a":1}`, "Tiefe 64 überschritten"},
  } {
    if _, err := JSONToCell([]byte(tc.in)); err == nil || !strings.Contains(err.Error(), tc.want) {
      t.Errorf("%.40q: Fehler %v, erwartet %q", tc.in, err, tc.want)
    }
  }
}

// Sehr tiefe Eingabe endet früh an jsonMaxDepth, ohne die ganze
// Verschachtelung zu durchlaufen.
func TestJSONToCellSehrTief(t *testing.T) {
  in := []byte(strings.Repeat("[", 100000) + strings.Repeat("]", 100000))
  start := time.Now()
  _, err := JSONToCell(in)
  if err == nil || err.Error() != "JSONToCell: Tiefe 64 überschritten" {
    t.Errorf("Fehler %v, erwartet Tiefe 64 überschritten", err)
  }
  if d := time.Since(start); d > 100*time.Millisecond {
    t.Errorf("dauerte %v", d)
  }
}

// jsonZufall erzeugt einen gültigen JSON-Text.
func jsonZufall(r *rand.Rand, tiefe int) string {
  if tiefe > 8 || tiefe > 0 && r.Intn(4) == 0 {
    return jsonZufallSkalar(r)
  }
  container := r.Intn(8)
  n := r.Intn(4)
  if tiefe > 3 {
    n = 1 // tiefe Ketten nicht exponentiell aufblähen
  }
  switch container {
  case 0, 1:
    teile := make([]string, n)
    for i := range teile {
      teile[i] = jsonZufall(r, tiefe+1)
    }
    return "[" + strings.Join(teile, ",") + "]"
  case 2, 3:
    teile := make([]string, n)
    for i := range teile {
      teile[i] = jsonZufallString(r) + ":" + jsonZufall(r, tiefe+1)
    }
    return "{" + strings.Join(teile, ",") + "}"
  }
  return jsonZufallSkalar(r)
}

func jsonZufallSkalar(r *rand.Rand) string {
  switch r.Intn(8) {
  case 0:
    return []string{"null", "true", "false"}[r.Intn(3)]
  case 1:
    return strconv.FormatInt(r.Int63()-r.Int63(), 10)
  case 2:
    return []string{"9223372036854775808", "-9223372036854775809", "1e400", "-0", "0.0", "1E-3", "2.5e+10"}[r.Intn(7)]
  case 3:
    return strconv.FormatFloat(r.NormFloat64()*1e6, 'g', -1, 64)
  case 4, 5:
    return jsonZufallString(r)
  }
  return strconv.Itoa(r.Intn(100))
}

func jsonZufallString(r *rand.Rand) string {
  stuecke := []string{"a", "k", "ä", "😀", `\n`, `\"`, `\\`, `\/`, `\u00e4`, `\ud83d\ude00`, `\ud800`, " ", "<&>"}
  var sb strings.Builder
  sb.WriteByte('"')
  for n := r.Intn(4); n > 0; n-- {
    sb.WriteString(stuecke[r.Intn(len(stuecke))])
  }
  sb.WriteByte('"')
  return sb.String()
}

// jsonVerstuemmeln löscht, ersetzt oder fügt Bytes ein oder schneidet ab.
func jsonVerstuemmeln(r *rand.Rand, s string) string {
  b := []byte(s)
  alphabet := []byte("[]{}:,\" \\0123456789eE.-+tfnulr\xff\x00\t")
  for n := r.Intn(3) + 1; n > 0 && len(b) > 0; n-- {
    i := r.Intn(len(b))
    switch r.Intn(4) {
    case 0:
      b = append(b[:i:i], b[i+1:]...)
    case 1:
      b[i] = alphabet[r.Intn(len(alphabet))]
    case 2:
      b = append(b[:i:i], append([]byte{alphabet[r.Intn(len(alphabet))]}, b[i:]...)...)
    case 3:
      b = b[:i]
    }
  }
  return string(b)
}

// TestJSONToCellVergleich: Token-Parser gegen die alte Fassung —
// gleich angenommen/abgelehnt, gleiche Zelle; der Fehlertext darf abweichen.
// Einzige erlaubte Abweichung: neu lehnt einen nicht darstellbaren Wert ab,
// den die Referenz wegen eines doppelten Schlüssels still verworfen hat.
func TestJSONToCellVergleich(t *testing.T) {
  const maxUeberschrieben = 10 // mit diesem Seed: 3
  r := rand.New(rand.NewSource(20261229))
  var gepr, angenommen, zuTief, ueberschrieben, fehler int
  vergleiche := func(in string) {
    gepr++
    neu, errNeu := JSONToCell([]byte(in))
    alt, errAlt := jsonReferenz([]byte(in))
    if errAlt != nil && strings.Contains(errAlt.Error(), "Tiefe") {
      zuTief++
    }
    if errNeu != nil && errAlt == nil &&
      (strings.Contains(errNeu.Error(), "nicht darstellbar") || strings.Contains(errNeu.Error(), "Tiefe")) {
      ueberschrieben++
      return
    }
    if (errNeu == nil) != (errAlt == nil) {
      fehler++
      if fehler <= 10 {
        t.Errorf("%q: neu %v / %v, alt %v / %v", in, neu, errNeu, alt, errAlt)
      }
      return
    }
    if errNeu != nil {
      return
    }
    angenommen++
    if !jsonZellenGleich(neu, alt) {
      fehler++
      if fehler <= 10 {
        t.Errorf("%q: neu %v, alt %v", in, neu, alt)
      }
    }
  }
  for i := 0; i < 3000; i++ {
    s := jsonZufall(r, 0)
    if r.Intn(10) == 0 { // bis knapp über jsonMaxDepth verschachteln
      for n := 55 + r.Intn(15); n > 0; n-- {
        if r.Intn(2) == 0 {
          s = "[" + s + "]"
        } else {
          s = `{"k":` + s + "}"
        }
      }
    }
    if r.Intn(3) == 0 {
      s = " " + s + "\n"
    }
    vergleiche(s)
    for j := 0; j < 8; j++ {
      vergleiche(jsonVerstuemmeln(r, s))
    }
  }
  if fehler > 0 {
    t.Errorf("%d von %d Eingaben weichen ab", fehler, gepr)
  }
  if angenommen < gepr/10 || angenommen > gepr*9/10 || zuTief == 0 {
    t.Errorf("Mischung schief: %d von %d angenommen, %d zu tief", angenommen, gepr, zuTief)
  }
  if ueberschrieben > maxUeberschrieben {
    t.Errorf("%d Abweichungen durch überschriebene Werte, erlaubt %d", ueberschrieben, maxUeberschrieben)
  }
  t.Logf("%d Eingaben, %d angenommen, %d zu tief, %d überschrieben", gepr, angenommen, zuTief, ueberschrieben)
}

func jsonBenchDaten() []string {
  texte := make([]string, 0, 20000)
  for i := 0; i < 20000; i++ {
    if i%2 == 0 {
      texte = append(texte, fmt.Sprintf(`[%d,"wert-%d",true,null,%d.5]`, i, i, i))
    } else {
      texte = append(texte, fmt.Sprintf(`{"id":%d,"name":"n%d","tags":["a","b"],"ok":false}`, i, i))
    }
  }
  return texte
}

// BenchmarkJSONToCell: 20000 kleine Listen und Objekte, einzeln und als
// ein großes Array.
func BenchmarkJSONToCell(b *testing.B) {
  texte := jsonBenchDaten()
  gross := []byte("[" + strings.Join(texte, ",") + "]")
  b.Run("einzeln", func(b *testing.B) {
    daten := make([][]byte, len(texte))
    for i, s := range texte {
      daten[i] = []byte(s)
    }
    b.ReportAllocs()
    for n := 0; n < b.N; n++ {
      for _, d := range daten {
        if _, err := JSONToCell(d); err != nil {
          b.Fatal(err)
        }
      }
    }
  })
  b.Run("gross", func(b *testing.B) {
    b.ReportAllocs()
    for n := 0; n < b.N; n++ {
      if _, err := JSONToCell(gross); err != nil {
        b.Fatal(err)
      }
    }
  })
}

// BenchmarkCellToJSON: flache Liste mit 100000 Zahlen (Ringprüfung je Cdr).
func BenchmarkCellToJSON(b *testing.B) {
  items := make([]*Cell, 100000)
  for i := range items {
    items[i] = MakeInt(int64(i))
  }
  liste := SliceToCell(items)
  b.ReportAllocs()
  for n := 0; n < b.N; n++ {
    if _, err := CellToJSON(liste); err != nil {
      b.Fatal(err)
    }
  }
}

// mitFrist: eine Endlosschleife beendet den Testprozess, statt im
// Hintergrund weiter Speicher zu füllen.
func mitFrist(name string, f func()) {
  fertig := make(chan struct{})
  go func() { f(); close(fertig) }()
  select {
  case <-fertig:
  case <-time.After(3 * time.Second):
    panic(name + ": nach 3 s nicht fertig (Endlosschleife)")
  }
}

// Ringfälle für CellToJSON und pgParams: Cdr-Ring direkt und mit Vorlauf,
// Car-Ring (zwei Verweise auf sich selbst), Ring in Hash-Tabelle und Vektor.
var jsonRingFaelle = []struct{ src, want string }{
  {`(let ((h (make-hash-table :test 'equal)) (l (list 1 2))) (nconc l l) (puthash "l" h l) h)`, "CellToJSON: zirkuläre Liste"},
  {`(let ((h (make-hash-table :test 'equal)) (l (list 1 2 3 4))) (rplacd (cdr (cdr (cdr l))) (cdr l)) (puthash "l" h l) h)`, "CellToJSON: zirkuläre Liste"},
  {`(let ((h (make-hash-table :test 'equal)) (l (list 1 2))) (nconc l l) (puthash "v" h (vector 0 l)) h)`, "CellToJSON: zirkuläre Liste"},
  {`(let ((h (make-hash-table :test 'equal)) (l (list 1 2))) (rplaca l l) (rplaca (cdr l) l) (puthash "l" h l) h)`, "CellToJSON: Tiefe 64 überschritten"},
  {`(let ((h (make-hash-table :test 'equal))) (puthash "h" h h) h)`, "CellToJSON: Tiefe 64 überschritten"},
  {`(let ((h (make-hash-table :test 'equal)) (v (vector 1 2))) (aset v 1 v) (puthash "v" h v) h)`, "CellToJSON: Tiefe 64 überschritten"},
}

// Ringe sind ein Fehler, geteilte Teillisten nicht.
func TestJSONRing(t *testing.T) {
  faelle := append([]struct{ src, want string }{
    {`(let ((l (list 1 2))) (nconc l l))`, "CellToJSON: zirkuläre Liste"},
    {`(let ((l (list 1 2 3 4))) (rplacd (cdr (cdr (cdr l))) (cdr l)) l)`, "CellToJSON: zirkuläre Liste"},
    {`(let ((l (list 1 2))) (rplaca l l) (rplaca (cdr l) l) l)`, "CellToJSON: Tiefe 64 überschritten"},
    {`(let ((v (vector 1 2))) (aset v 1 v) v)`, "CellToJSON: Tiefe 64 überschritten"},
  }, jsonRingFaelle...)
  for _, tc := range faelle {
    c, err := evalStr(tc.src)
    if err != nil {
      t.Fatal(err)
    }
    var js []byte
    mitFrist(tc.src, func() { js, err = CellToJSON(c) })
    if err == nil || err.Error() != tc.want {
      t.Errorf("%s: %s, err = %v, want %s", tc.src, js, err, tc.want)
    }
  }
  geteilt, err := evalStr(`(let ((a (list 1))) (list a a (vector a)))`)
  if err != nil {
    t.Fatal(err)
  }
  if js, err := CellToJSON(geteilt); err != nil || string(js) != "[[1],[1],[[1]]]" {
    t.Errorf("geteilte Liste: %s, %v", js, err)
  }
}

// json-encode einer Ringliste in der Sandbox: fangbarer Fehler.
func TestJSONRingSandbox(t *testing.T) {
  env := sbEnv(t, "(make-sandbox :zeitlimit 2)")
  mitFrist("sandbox", func() {
    sbWant(t, env, `(sandbox-eval sb "(let ((l (list 1 2))) (nconc l l) (trap (json-encode l) (lambda (e) e)))")`,
      `"json-encode: CellToJSON: zirkuläre Liste"`)
  })
}
