//**********************************************************************
//  lib/format_blocks.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260625
//**********************************************************************
// FORMAT-Block-Direktiven + Struktur-Helper (aufgeteilt aus format_dirs.go).
// ~/fun/ ~? ~[ ~{ ~( ~^  +  findBlock/splitClauses/ctrlSlice/Sub-Helper.
// Siehe format.go für Engine und Semantik.
//**********************************************************************

package lib

import (
  "fmt"
  "strings"
  "unicode"
)

// ---- ~/fun/ User-Funktion ----

// emitUserFunc: ~/name/ ruft die benannte Funktion (st.env) mit
// dem nächsten format-arg auf, schreibt das Ergebnis aesthetic. GoLisp hat
// keine Packages → ~/<symbol>/ (kein package:prefix). CL übergibt ferner
// stream/colon/atsign/params an f; hier vereinfacht auf (f arg).
func emitUserFunc(st *fmtState, ctrl []rune, pos int, params []pval, colon, at bool) int {
  _ = params
  _ = colon
  _ = at
  pos++ // skip öffnendes /
  nameStart := pos
  for pos < len(ctrl) && ctrl[pos] != '/' {
    pos++
  }
  name := string(ctrl[nameStart:pos])
  if pos < len(ctrl) {
    pos++ // skip schließendes /
  }
  if name == "" {
    st.err = fmt.Errorf("format: ~/fun/ braucht Funktionsnamen")
    return pos
  }
  if st.env == nil {
    st.err = fmt.Errorf("format: ~/fun/ kein Environment registriert")
    return pos
  }
  fn, err := st.env.Get(name)
  if err != nil {
    st.err = fmt.Errorf("format: ~/%s/: %v", name, err)
    return pos
  }
  arg := st.consume()
  if st.err != nil {
    return pos
  }
  result, err := applyWithCtx(fn, []*Cell{arg}, st.ectx)
  if istTiefenFehler(err) {
    st.err = err
    return pos
  }
  if err != nil {
    st.err = fmt.Errorf("format: ~/%s/: %v", name, err)
    return pos
  }
  st.out.WriteString(aesthetic(Primary(result)))
  return pos
}

// ---- ~? Recursive ----

func emitRecursive(st *fmtState, ctrl []rune, pos int, at bool) int {
  cstr := st.consume()
  if cstr.Type != STRING {
    st.err = fmt.Errorf("format: ~? control muss String sein")
    return pos
  }
  var subArgs []*Cell
  if at {
    subArgs = st.args[st.idx:]
    st.idx = len(st.args)
  } else {
    lst := st.consume()
    subArgs = cellToSlice(lst)
  }
  sub := st.kind(subArgs, 0)
  formatRun(sub, []rune(cstr.Val), 0)
  if sub.err != nil {
    st.err = sub.err
    return pos
  }
  st.out.WriteString(sub.out.String())
  return pos
}

// ---- ~[ ~] Conditional ----

// emitConditional liefert neben der Position das ~^-Flag aus der Klausel.
func emitConditional(st *fmtState, ctrl []rune, pos int, params []pval, colon, at bool) (int, bool) {
  body, npos, err := findBlock(ctrl, pos, '[', ']')
  if err != nil {
    st.err = err
    return npos, false
  }
  clauses, defaultIdx := splitClauses(ctrl, body)
  if at {
    // ~@[...]: wenn nächstes arg wahr (≠nil), body ausführen, arg NICHT verbrauchen
    if st.idx < len(st.args) && st.args[st.idx].Type != NIL {
      return npos, st.klausel(ctrl, clauses[0])
    }
    st.consume()
    return npos, false
  }
  if colon {
    // ~:[a~;b]: arg=false→clause0, arg=true→clause1
    c := st.consume()
    if st.err != nil {
      return npos, false
    }
    idx := 0
    if c.Type != NIL {
      idx = 1
    }
    if idx < len(clauses) {
      return npos, st.klausel(ctrl, clauses[idx])
    }
    return npos, false
  }
  // normal: Index aus Parameter oder arg; ~:; markiert Default-Klausel (defaultIdx)
  idx := bedingungsIndex(st, paramGet(params, 0))
  if st.err != nil {
    return npos, false
  }
  if idx >= 0 && idx < len(clauses) && idx != defaultIdx {
    return npos, st.klausel(ctrl, clauses[idx])
  }
  if defaultIdx >= 0 {
    return npos, st.klausel(ctrl, clauses[defaultIdx])
  }
  return npos, false
}

// bedingungsIndex: ~n[ nimmt n, ~#[ die Zahl der restlichen args, ~v[ das
// nächste arg; ohne Parameter (oder v-Wert nil) wird ein arg verbraucht (CL).
func bedingungsIndex(st *fmtState, p pval) int {
  switch p.kind {
  case pInt:
    return p.ival
  case pHash:
    return len(st.args) - st.idx
  case pV:
    if c := st.consume(); c.Type != NIL {
      return ganzzahlIndex(st, c)
    }
  }
  if st.err != nil {
    return 0
  }
  return ganzzahlIndex(st, st.consume())
}

func ganzzahlIndex(st *fmtState, c *Cell) int {
  if st.err != nil {
    return 0
  }
  if c.Type == NUMBER && c.NumKind == NumInt {
    return int(c.Int)
  }
  st.err = fmt.Errorf("format: ~[ braucht eine Ganzzahl, nicht %s", readable(c))
  return 0
}

// ---- ~{ ~} Iteration ----

// emitIteration: ~n{ läuft höchstens n-mal (CL); ~^ endet nie über den Block hinaus.
func emitIteration(st *fmtState, ctrl []rune, pos int, params []pval, colon, at bool) (int, bool) {
  body, npos, err := findBlock(ctrl, pos, '{', '}')
  if err != nil {
    st.err = err
    return npos, false
  }
  bodyRunes := ctrlSlice(ctrl, body)
  hoechstens := resolveInt(st, paramGet(params, 0), -1) // ~v{: Wert vor der Liste (CL 22.3)
  weiter := func(i int) bool { return hoechstens < 0 || i < hoechstens }

  var items []*Cell
  if at {
    items = st.args[st.idx:]
    st.idx = len(st.args)
  } else {
    lst := st.consume()
    items = cellToSlice(lst)
  }

  if st.err != nil {
    return npos, false
  }

  // sub: Zustand für einen Schritt — derselbe Builder, dieselbe Zeile.
  sub := func(args []*Cell) *fmtState {
    return &fmtState{out: st.out, args: args, ectx: st.ectx, env: st.env,
      vor: st.vor, vorUnbekannt: st.vorUnbekannt}
  }

  if colon {
    // ~:{ — jedes Element ist eine Teilliste, Rumpf je Teilliste genau einmal;
    // ~^ beendet den Schritt, ~:^ die ganze Iteration
    for i := 0; i < len(items) && weiter(i); i++ {
      s := sub(cellToSlice(items[i]))
      s.inTeilliste, s.letzteTeilliste = true, i == len(items)-1
      formatRun(s, bodyRunes, 0)
      if s.err != nil {
        st.err = s.err
        return npos, false
      }
      if s.ganzEnde {
        break
      }
    }
    return npos, false
  }

  // normal / @: Rumpf verbraucht items, bis sie alle sind oder ~^ greift
  for i := 0; len(items) > 0 && weiter(i); i++ {
    s := sub(items)
    _, esc := formatRun(s, bodyRunes, 0)
    if s.err != nil {
      st.err = s.err
      return npos, false
    }
    if esc || s.idx == 0 { // s.idx == 0: Body verbraucht nichts → Endlosschleifen-Schutz
      break
    }
    items = items[s.idx:]
  }
  return npos, false
}

// ---- ~( ~) Case Conversion ----

// emitCase liefert neben der Position das ~^-Flag; der Text bis dahin bleibt umgewandelt.
func emitCase(st *fmtState, ctrl []rune, pos int, colon, at bool) (int, bool) {
  body, npos, err := findBlock(ctrl, pos, '(', ')')
  if err != nil {
    st.err = err
    return npos, false
  }
  sub := st.kind(st.args, st.idx)
  sub.inTeilliste, sub.letzteTeilliste = st.inTeilliste, st.letzteTeilliste
  _, esc := formatRun(sub, ctrlSlice(ctrl, body), 0)
  if sub.err != nil {
    st.err = sub.err
    return npos, false
  }
  st.idx = sub.idx
  st.ganzEnde = sub.ganzEnde
  st.out.WriteString(convertCase(sub.out.String(), colon, at))
  return npos, esc
}

func convertCase(s string, colon, at bool) string {
  rs := []rune(s)
  switch {
  case colon && at: // ~:@(...~) → upcase all
    return strings.ToUpper(s)
  case colon: // ~:(...~) → capitalize each word
    var b strings.Builder
    cap := true
    for _, r := range rs {
      if unicode.IsSpace(r) || unicode.IsPunct(r) {
        b.WriteRune(r)
        cap = true
      } else if cap {
        b.WriteRune(unicode.ToUpper(r))
        cap = false
      } else {
        b.WriteRune(unicode.ToLower(r))
      }
    }
    return b.String()
  case at: // ~@(...~) → capitalize first word only, rest downcased
    var b strings.Builder
    cap := true
    done := false
    for _, r := range rs {
      if unicode.IsSpace(r) || unicode.IsPunct(r) {
        b.WriteRune(r)
      } else if cap && !done {
        b.WriteRune(unicode.ToUpper(r))
        cap = false
        done = true
      } else {
        b.WriteRune(unicode.ToLower(r))
      }
    }
    return b.String()
  default: // ~(...~) → downcase all
    return strings.ToLower(s)
  }
}

// ---- ~^ Escape ----

// emitEscape: true = Block abbrechen. ~:^ im Rumpf von ~:{ beendet die ganze
// Iteration, ohne Parameter nach der letzten Teilliste (CL 22.3.9.2).
func emitEscape(st *fmtState, params []pval, colon, at bool) bool {
  ganz := colon && st.inTeilliste
  if escapeBedingung(st, params, ganz) {
    st.ganzEnde = ganz
    return true
  }
  return false
}

func escapeBedingung(st *fmtState, params []pval, ganz bool) bool {
  a := paramGet(params, 0)
  b := paramGet(params, 1)
  c := paramGet(params, 2)
  // Keine Parameter: abbrechen wenn keine args (bei ~:^ keine Teillisten) mehr
  if a.kind == pMissing {
    if ganz {
      return st.letzteTeilliste
    }
    return st.idx >= len(st.args)
  }
  av := resolveInt(st, a, 0)
  if b.kind == pMissing {
    return av == 0
  }
  bv := resolveInt(st, b, 0)
  if c.kind == pMissing {
    return av <= bv
  }
  cv := resolveInt(st, c, 0)
  return av <= bv && bv <= cv
}

// ---- Block-Helper ----

// findBlock sucht das zur öffnenden Direktiv-Char gehörende schließende ~X.
// Liefert [start, end) Indizes des Inhalts (zwischen ~{ ... ~}), sowie
// npos = Position NACH dem schließenden ~}. Fehlt es, ein Fehler.
func findBlock(ctrl []rune, pos int, open, close rune) ([2]int, int, error) {
  depth := 1
  start := pos
  for pos < len(ctrl) {
    r := ctrl[pos]
    if r == '~' {
      tildeStart := pos
      pos++
      // Parameter/Modifier überspringen
      for pos < len(ctrl) && (ctrl[pos] == ',' || ctrl[pos] == ':' || ctrl[pos] == '@' ||
        ctrl[pos] == '\'' || ctrl[pos] == 'v' || ctrl[pos] == 'V' || ctrl[pos] == '#' ||
        (ctrl[pos] >= '0' && ctrl[pos] <= '9') || ctrl[pos] == '-' || ctrl[pos] == '+') {
        if ctrl[pos] == '\'' {
          pos++
        }
        pos++
      }
      if pos >= len(ctrl) {
        break
      }
      d := ctrl[pos]
      if d == open || unicode.ToUpper(d) == unicode.ToUpper(open) {
        depth++
        pos++
      } else if d == close || unicode.ToUpper(d) == unicode.ToUpper(close) {
        depth--
        pos++
        if depth == 0 {
          // Body endet VOR der schließenden Tilde
          return [2]int{start, tildeStart}, pos, nil
        }
      } else {
        pos++
      }
    } else {
      pos++
    }
  }
  return [2]int{start, pos}, pos, fmt.Errorf("format: schließendes ~%c fehlt", close)
}

// splitClauses teilt Block-Inhalt bei top-level ~; . Liefert Klauseln und
// defaultIdx = Index der Klausel nach einem ~:; (-1 falls kein Default).
// ~:; markiert die *folgende* Klausel als Default (CLHS 22.3.8.3).
func splitClauses(ctrl []rune, body [2]int) ([][2]int, int) {
  var clauses [][2]int
  defaultIdx := -1
  start := body[0]
  pos := body[0]
  depth := 0
  for pos < body[1] {
    r := ctrl[pos]
    if r == '~' {
      save := pos
      pos++
      // Parameter überspringen (keine Modifier hier — die tracken wir extra)
      for pos < body[1] && (ctrl[pos] == ',' || ctrl[pos] == '\'' ||
        ctrl[pos] == 'v' || ctrl[pos] == 'V' || ctrl[pos] == '#' ||
        (ctrl[pos] >= '0' && ctrl[pos] <= '9') || ctrl[pos] == '-' || ctrl[pos] == '+') {
        if ctrl[pos] == '\'' {
          pos++
        }
        pos++
      }
      // Modifier tracken (: markiert ~:; als Default-Separator)
      colon2 := false
      for pos < body[1] && (ctrl[pos] == ':' || ctrl[pos] == '@') {
        if ctrl[pos] == ':' {
          colon2 = true
        }
        pos++
      }
      if pos < body[1] {
        d := ctrl[pos]
        if d == '{' || d == '[' || d == '(' {
          depth++
        } else if d == '}' || d == ']' || d == ')' {
          depth--
        } else if d == ';' && depth == 0 {
          if colon2 {
            defaultIdx = len(clauses) + 1
          }
          clauses = append(clauses, [2]int{start, save})
          start = pos + 1
        }
        pos++
      }
    } else {
      pos++
    }
  }
  clauses = append(clauses, [2]int{start, body[1]})
  return clauses, defaultIdx
}

// ctrlSlice extrahiert ctrl[start:end] als separaten Slice.
func ctrlSlice(ctrl []rune, rng [2]int) []rune {
  if rng[1] > len(ctrl) {
    rng[1] = len(ctrl)
  }
  if rng[0] >= rng[1] {
    return nil
  }
  return ctrl[rng[0]:rng[1]]
}

// ---- fmtState-Helper für Sub-Kontexte ----

// klausel führt eine ~[-Klausel auf demselben Zustand aus: args, Fehler und
// out (Spalte für ~& und ~T) gehen durch. Liefert das ~^-Flag.
func (st *fmtState) klausel(ctrl []rune, rng [2]int) bool {
  ectx := st.ectx
  _, esc := formatRun(st, ctrlSlice(ctrl, rng), 0)
  st.ectx = ectx // formatRun nimmt ein Kind; sonst wüchse die Tiefe je Klausel
  return esc
}

// cellToSlice: Liste → []*Cell. Nutzt types_helpers.
func cellToSlice(c *Cell) []*Cell {
  var out []*Cell
  for c != nil && c.Type == LIST {
    out = append(out, c.Car)
    c = c.Cdr
  }
  return out
}
