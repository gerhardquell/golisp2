//**********************************************************************
//  lib/eval_core.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260616 (aufgespalten aus eval.go)
//**********************************************************************
// Herzstück: der Eval-Trampolin-Loop mit TCO.
// Die Tail-Spezialformen (if, begin, and, or, let, let*, cond, case, flet, labels,
// macrolet, symbol-macrolet, multiple-value-bind) bleiben hier
// INLINE – sie setzen expr/env und machen continue im for-Loop. Auslagern
// würde das Trampolin zerstören (echter Funktionsaufruf statt O(1)-Loop).
// case, flet & Co. delegieren an Hilfsfunktionen, die (Form, Env, error) liefern.
//**********************************************************************

package lib

import (
  "context"
  "errors"
  "fmt"
  "sync"
  "sync/atomic"
)

// maxEvalDepth begrenzt nicht-tail-rekursive Eval-Aufrufe.
// Wird atomar gelesen/geschrieben, damit parallele Eval-Aufrufe keine
// Data-Race produzieren, während Tests den Wert temporär absenken.
var maxEvalDepth int32 = 100000

// GetMaxEvalDepth liefert das aktuelle Rekursionslimit.
func GetMaxEvalDepth() int { return int(atomic.LoadInt32(&maxEvalDepth)) }

// SetMaxEvalDepth setzt das Rekursionslimit (Thread-sicher).
func SetMaxEvalDepth(v int) {
  if v < 0 { v = 0 }
  atomic.StoreInt32(&maxEvalDepth, int32(v))
}

// evalCtx trägt pro Eval-Lauf: Rekursionstiefe und Cancellation.
// Eine Instanz gehört immer nur einer Goroutine an.
//
// Wird per VALUE durchgereicht, nicht per Pointer. Der Wert ist 24 Byte
// (int + 2 Pointer), passt damit in Register und wird nie
// geschrieben — child() erzeugt immer eine neue Instanz, niemand mutiert
// eine bestehende. Als Pointer kostete jedes child() eine Heap-Allokation
// und machte 84,9 % aller Allokationen des Interpreters aus (PerfTODO §4.5d).
type evalCtx struct {
  depth int
  run   *runState   // laufweite Felder hinter einem Zeiger; nil = keine
  dyn   *dynBinding // dynamische Bindungen, Block-Marken (dynvar.go); nil = keine
}

// runState bündelt, was sich nur an Einstiegen ändert (parfunc, eval, load,
// RunScript). Unveränderlich: wer etwas ändert, baut einen neuen.
type runState struct {
  ctx    context.Context
  script *mainScriptState // nur während RunScript die Hauptdatei lädt; sonst nil
}

func (e evalCtx) context() context.Context {
  if e.run == nil { return nil }
  return e.run.ctx
}

func (e evalCtx) scriptState() *mainScriptState {
  if e.run == nil { return nil }
  return e.run.script
}

// withoutScript liefert e ohne Hauptdatei-Zustand, Cancellation bleibt.
// Ohne Kontext bleibt nichts übrig: run = nil, keine Allokation.
func (e evalCtx) withoutScript() evalCtx {
  if e.run != nil && e.run.script != nil {
    if e.run.ctx == nil {
      e.run = nil
    } else {
      e.run = &runState{ctx: e.run.ctx}
    }
  }
  return e
}

// child liefert einen neuen Kontext für einen nicht-tail-rekursiven Aufruf.
func (e evalCtx) child() evalCtx {
  return evalCtx{depth: e.depth + 1, run: e.run, dyn: e.dyn}
}

// check prüft Depth-Limit und Cancellation.
func (e evalCtx) check() error {
  if e.depth > int(atomic.LoadInt32(&maxEvalDepth)) {
    return &LispError{Msg: tiefenMeldung}
  }
  if e.run != nil && e.run.ctx != nil {
    select {
    case <-e.run.ctx.Done():
      return cancelledErr()
    default:
    }
  }
  return nil
}

var tiefenMeldung = MakeStr("eval: maximum recursion depth exceeded")

// istTiefenFehler: solche Fehler gehen ohne Präfix nach außen und werden nie
// verschluckt. Ein Präfix je Ebene wüchse quadratisch auf Gigabytes.
func istTiefenFehler(err error) bool {
  var le *LispError
  return errors.As(err, &le) && le.Msg == tiefenMeldung
}

// cancelledErr: Fehler bei Abbruch des Kontexts — check() und blockierende
// Primitiven (sleep, chan-*).
func cancelledErr() error {
  return &LispError{Msg: MakeStr("eval: cancelled")}
}

// done: Done-Channel des Abbruch-Kontexts; ohne Kontext nil — ein
// nil-Channel feuert in select nie, das Warten bleibt wie ohne Kontext.
func (e evalCtx) done() <-chan struct{} {
  if ctx := e.context(); ctx != nil {
    return ctx.Done()
  }
  return nil
}

// Eval wertet einen Ausdruck in env aus. Öffentlicher Einstieg.
func Eval(expr *Cell, env *Env) (res *Cell, err error) {
  return evalWithCtx(expr, env, evalCtx{depth: 0})
}

// evalWithCtx wertet einen Ausdruck in env aus. Trampolin: Tail-Positionen
// setzen expr/env und continue'n, statt zu rekursieren – O(1) Stack.
func evalWithCtx(expr *Cell, env *Env, ectx evalCtx) (res *Cell, err error) {
  // call: die Lambda-Anwendung, in deren Rumpf dieser Frame gerade steckt;
  // first: die erste dieses Frames — Tail-Calls überschreiben call, der
  // Einstieg bliebe sonst unsichtbar. Nur für die Aufrufkette im
  // Fehlerfall (errloc.go).
  var call, first *Cell
  defer func() {
    if r := recover(); r != nil {
      res = nil
      err = fmt.Errorf("eval: panic recovered: %v", r)
    }
    if err != nil {
      err = locate(err, expr, call, first)
    }
  }()

  if err := ectx.check(); err != nil {
    return nil, err
  }

  // Iterationszaehler fuer periodische Depth-/Cancellation-Checks im
  // Trampolin-Loop. Reine Tail-Calls inkrementieren die Tiefe nicht, daher
  // wuerde eine endlose Tail-Rekursion sonst nie check() erreichen.
  const checkInterval = 1024
  var iter int

  for {
    if iter%checkInterval == 0 {
      if err := ectx.check(); err != nil {
        return nil, err
      }
    }
    iter++

    if expr == nil { return MakeNil(), nil }

    switch expr.Type {
    case NIL, NUMBER, STRING, FUNC, LAMBDA, MACRO, VECTOR, CHARACTER: return expr, nil
    case ATOM:
      if len(expr.Val) > 0 && expr.Val[0] == ':' { return expr, nil } // Keywords selbst-auswertend
      v, err := lookupSym(expr, env, ectx)
      if err != nil { return nil, err }
      if v.Type == SYMMACRO {
        // symbol-macrolet: Referenz wertet die Expansion im aktuellen
        // env aus (CL: Expansion wird bei jeder Referenz neu evaluiert).
        // Shadowing passiert über die Env-Kette: eine echte innere
        // Bindung wird von env.Get vor dem Marker gefunden.
        return evalWithCtx(v.Car, env, ectx.child())
      }
      return v, nil
    case LIST:  // handled below
    default:    return nil, fmt.Errorf("eval: unbekannter Typ")
    }

    // ── LIST: Spezialformen und Funktionsanwendung ──
    if expr.Car == nil { return MakeNil(), nil }

    if expr.Car.Type == ATOM {
      switch expr.Car.Val {

      // ── Nicht-Tail: Ergebnis sofort zurückgeben ──
      case "quote":
        if a := expr.Cdr; a == nil || a.Type != LIST || (a.Cdr != nil && a.Cdr.Type != NIL) {
          return nil, fmt.Errorf("quote: Syntax: (quote x)")
        }
        return expr.Cdr.Car, nil
      case "macroexpand":  return evalMacroexpand(expr.Cdr, env, ectx, false)
      case "macroexpand-1": return evalMacroexpand(expr.Cdr, env, ectx, true)
      case "bound?":       return evalBound(expr.Cdr, env, ectx)
      case "makunbound":   return evalMakunbound(expr.Cdr, env, ectx)
      case "macroexpand-all": return evalMacroexpandAll(expr.Cdr, env, ectx)
      case "exec":         return evalExec(expr.Cdr, env, ectx)
      case "define":       return evalDefine(expr, env, ectx)
      case "%defglobal":   return defineIn(env.Root(), expr, env, ectx)
      case "setq":         return evalSetq(expr.Cdr, env, ectx)
      case "psetq":        return evalPsetq(expr.Cdr, env, ectx)
      case "defun":        return evalDefun(expr, env, ectx)
      case "defmain":      return evalDefmain(expr, env, ectx)
      case "defmacro":     return evalDefmacro(expr, env, ectx)
      case "progv":        return evalProgv(expr.Cdr, env, ectx)
      case "eval-when":    return evalEvalWhen(expr.Cdr, env, ectx)
      case "lambda":       return evalLambda(expr.Cdr, env, ectx)
      case "set!":         return evalSet(expr.Cdr, env, ectx)
      case "setq*":        return evalSetQStar(expr.Cdr, env, ectx)
      case "load":         return evalLoad(expr.Cdr, env, ectx)
      case "not":          return evalNot(expr.Cdr, env, ectx)
      case "parfunc":      return evalParfunc(expr.Cdr, env, ectx)
      case "lock":         return evalLock(expr.Cdr, env, ectx)
      case "eval":         return evalEval(expr.Cdr, env, ectx)
      case "catch":        return evalCatch(expr.Cdr, env, ectx)
      case "throw":        return evalThrow(expr.Cdr, env, ectx)
      case "trap":         return evalTrap(expr.Cdr, env, ectx)
      case "unwind-protect": return evalUnwindProtect(expr.Cdr, env, ectx)
      case "multiple-value-list":  return evalMultipleValueList(expr.Cdr, env, ectx)
      case "multiple-value-call":  return evalMultipleValueCall(expr.Cdr, env, ectx)
      case "multiple-value-prog1": return evalMultipleValueProg1(expr.Cdr, env, ectx)
      case "multiple-value-setq":  return evalMultipleValueSetq(expr.Cdr, env, ectx)
      case "nth-value":    return evalNthValue(expr.Cdr, env, ectx)
      case "while":        return evalWhile(expr.Cdr, env, ectx)
      case "do":           return evalDo(expr.Cdr, env, ectx)
      case "do*":          return evalDoStar(expr.Cdr, env, ectx)
      case "prog1":        return evalProg1(expr.Cdr, env, ectx)
      case "prog2":        return evalProg2(expr.Cdr, env, ectx)
      case "quasiquote":   return evalQuasiquote(expr.Cdr, env, ectx)
      case "function":     return evalWithCtx(expr.Cdr.Car, env, ectx.child())
      case "block":        return evalBlock(expr.Cdr, env, ectx)
      case "return-from":  return evalReturnFrom(expr.Cdr, env, ectx)
      case "return":       return evalReturn(expr.Cdr, env, ectx)
      case "tagbody":      return evalTagbody(expr.Cdr, env, ectx)
      case "go":           return evalGo(expr.Cdr, env, ectx)
      case "declare":      return MakeNil(), nil // Deklarationen: ignoriert (kein Typsystem)
      case "the":          return evalThe(expr.Cdr, env, ectx)
      case "unquote":      return nil, fmt.Errorf("unquote: außerhalb von quasiquote")
      case "unquote-splice": return nil, fmt.Errorf("unquote-splice: außerhalb von quasiquote")

      // ── Tail: expr/env setzen, Loop weiter ──
      case "if":
        // Nur Pointer-/Typvergleiche: if ist der heißeste Pfad.
        test := expr.Cdr
        if test == nil || test.Type != LIST || test.Cdr == nil || test.Cdr.Type != LIST {
          return nil, fmt.Errorf("if: Syntax: (if test dann [sonst])")
        }
        sonst := test.Cdr.Cdr
        if sonst != nil && sonst.Type != NIL && (sonst.Type != LIST || (sonst.Cdr != nil && sonst.Cdr.Type != NIL)) {
          return nil, fmt.Errorf("if: Syntax: (if test dann [sonst])")
        }
        cond, err := evalWithCtx(test.Car, env, ectx.child())
        if err != nil { return nil, err }
        if IsTruthy(cond) {
          expr = test.Cdr.Car
        } else if sonst != nil && sonst.Type == LIST {
          expr = sonst.Car
        } else {
          return MakeNil(), nil
        }
        continue

      case "begin", "progn", "locally":
        args := expr.Cdr
        for args != nil && args.Cdr != nil && args.Cdr.Type == LIST {
          if _, err := evalWithCtx(args.Car, env, ectx.child()); err != nil { return nil, err }
          args = args.Cdr
        }
        if args == nil || args.Type != LIST { return MakeNil(), nil }
        expr = args.Car
        continue

      // and: () beim ersten falschen Wert, or: Primärwert des ersten wahren;
      // die letzte Form ist Tail und reicht mehrfache Werte durch (CL).
      // (and) → cellT, nie eine frische Cell: eine zweite t-Instanz bräche eq.
      case "and", "or":
        istAnd := expr.Car.Val == "and"
        args := expr.Cdr
        if args == nil || args.Type != LIST {
          if istAnd { return cellT, nil }
          return MakeNil(), nil
        }
        for args.Cdr != nil && args.Cdr.Type == LIST {
          val, err := evalWithCtx(args.Car, env, ectx.child())
          if err != nil { return nil, err }
          if IsTruthy(val) != istAnd {
            if istAnd { return MakeNil(), nil }
            return Primary(val), nil
          }
          args = args.Cdr
        }
        // Ein Atom braucht kein Trampolin; so bleibt expr für die Fehlerzeile
        if args.Car == nil || args.Car.Type != LIST {
          return evalWithCtx(args.Car, env, ectx.child())
        }
        expr = args.Car
        continue

      // special-Namen kommen in die dyn-Kette (außer schon lexikalisch
      // gebunden, Spec §3.2), der Rest ins Child-Env.
      // ectx ist eine lokale Kopie: die Zuweisung gilt für den Rumpf und
      // die Tail-Form, der Aufrufer behält seine Kette (Spec §4).
      case "let":
        localEnv := NewEnv(env)
        dyn := ectx.dyn
        bindings := expr.Cdr.Car
        for bindings != nil && bindings.Type == LIST {
          sym, val, err := letBindung("let", bindings.Car, env, ectx)
          if err != nil { return nil, err }
          if isSpecial(sym) && !lexBound(sym, env) {
            dyn = bindDyn(dyn, sym, val)
          } else {
            _ = localEnv.SetSym(sym, val)
          }
          bindings = bindings.Cdr
        }
        ectx.dyn = dyn
        // Handle multiple body expressions in let
        body := expr.Cdr.Cdr
        if body == nil {
          return MakeNil(), nil
        }
        // Evaluate all but the last expression
        for body.Cdr != nil && body.Cdr.Type == LIST {
          _, err := evalWithCtx(body.Car, localEnv, ectx.child())
          if err != nil { return nil, err }
          body = body.Cdr
        }
        // Tail call optimization for the last expression
        expr = body.Car
        env = localEnv
        continue

      // Lambda-Liste wie bei Makros (verschachtelt), gebunden über bindArgs;
      // Rumpf wie bei let, der letzte Ausdruck per continue (Spec §4).
      case "destructuring-bind":
        if expr.Cdr == nil || expr.Cdr.Type != LIST || expr.Cdr.Cdr == nil || expr.Cdr.Cdr.Type != LIST {
          return nil, fmt.Errorf("destructuring-bind: Syntax: (destructuring-bind lambda-liste ausdruck rumpf…)")
        }
        muster := expr.Cdr.Car
        if err := checkLambdaList("destructuring-bind", muster, true); err != nil { return nil, err }
        val, err := evalWithCtx(expr.Cdr.Cdr.Car, env, ectx.child())
        if err != nil { return nil, err }
        werte, ende, err := musterWerte("destructuring-bind", muster, Primary(val))
        if err != nil { return nil, err }
        localEnv := NewEnv(env)
        if err := bindArgs(muster, werte, ende, localEnv, ectx, true, "destructuring-bind"); err != nil { return nil, err }
        body := expr.Cdr.Cdr.Cdr
        if body == nil || body.Type != LIST {
          return MakeNil(), nil
        }
        for body.Cdr != nil && body.Cdr.Type == LIST {
          if _, err := evalWithCtx(body.Car, localEnv, ectx.child()); err != nil { return nil, err }
          body = body.Cdr
        }
        expr = body.Car
        env = localEnv
        continue

      case "let*":
        localEnv := NewEnv(env)
        bindings := expr.Cdr.Car
        // Sequentielle Bindungen: jede sieht die vorherigen
        for bindings != nil && bindings.Type == LIST {
          sym, val, err := letBindung("let*", bindings.Car, localEnv, ectx)  // Im lokalen env auswerten!
          if err != nil { return nil, err }
          if isSpecial(sym) && !lexBound(sym, localEnv) {
            ectx.dyn = bindDyn(ectx.dyn, sym, val)
          } else {
            _ = localEnv.SetSym(sym, val)
          }
          bindings = bindings.Cdr
        }
        // Body ausführen
        body := expr.Cdr.Cdr
        if body == nil {
          return MakeNil(), nil
        }
        for body.Cdr != nil && body.Cdr.Type == LIST {
          _, err := evalWithCtx(body.Car, localEnv, ectx.child())
          if err != nil { return nil, err }
          body = body.Cdr
        }
        expr = body.Car
        env = localEnv
        continue

      case "cond":
        matched := false
        for c := expr.Cdr; c != nil && c.Type == LIST; c = c.Cdr {
          clause := c.Car
          if clause == nil || clause.Type != LIST {
            return nil, fmt.Errorf("cond: Klausel muss Liste sein")
          }
          test := clause.Car
          hit := test.Type == ATOM && (test.Val == "t" || test.Val == "else")
          var testVal *Cell
          if hit {
            testVal = MakeAtom("t")
          } else {
            val, err := evalWithCtx(test, env, ectx.child())
            if err != nil { return nil, err }
            hit = IsTruthy(val)
            testVal = Primary(val)
          }
          if hit {
            body := clause.Cdr
            for body != nil && body.Cdr != nil && body.Cdr.Type == LIST {
              if _, err := evalWithCtx(body.Car, env, ectx.child()); err != nil { return nil, err }
              body = body.Cdr
            }
            // Klausel ohne Body (z. B. (cond (t))) → Primärwert des Tests (CL),
            // direkt zurück: der Wert ist schon ausgewertet
            if body == nil || body.Type != LIST {
              return testVal, nil
            }
            expr = body.Car
            matched = true
            break
          }
        }
        if !matched { return MakeNil(), nil }
        continue

      case "case":
        e, newEnv, err := evalCase(expr.Cdr, env, ectx)
        if err != nil { return nil, err }
        expr, env = e, newEnv
        continue

      // Bindungen in der Hilfsfunktion, Rumpf wie bei let: der letzte
      // Ausdruck per continue.
      case "flet", "labels", "macrolet", "symbol-macrolet", "multiple-value-bind":
        var body *Cell
        var localEnv *Env
        var err error
        switch expr.Car.Val {
        case "flet":            body, localEnv, err = evalFlet(expr.Cdr, env, ectx)
        case "labels":          body, localEnv, err = evalLabels(expr.Cdr, env, ectx)
        case "macrolet":        body, localEnv, err = evalMacrolet(expr.Cdr, env, ectx)
        case "symbol-macrolet": body, localEnv, err = evalSymbolMacrolet(expr.Cdr, env, ectx)
        default:                body, localEnv, err = evalMultipleValueBind(expr.Cdr, env, ectx)
        }
        if err != nil { return nil, err }
        if body == nil || body.Type != LIST { return MakeNil(), nil }
        for body.Cdr != nil && body.Cdr.Type == LIST {
          if _, err := evalWithCtx(body.Car, localEnv, ectx.child()); err != nil { return nil, err }
          body = body.Cdr
        }
        // Ein Atom braucht kein Trampolin; so bleibt expr für die Fehlerzeile
        if body.Car == nil || body.Car.Type != LIST {
          return evalWithCtx(body.Car, localEnv, ectx.child())
        }
        expr = body.Car
        env = localEnv
        continue
      }
    }

    // ── Funktionsanwendung ──
    fn, err := evalWithCtx(expr.Car, env, ectx.child())
    if err != nil { return nil, err }
    fn = Primary(fn)
    if fn.Type == ATOM {
      fn = resolveFn(env, fn) // (f x) mit f = 'name, so rufen Lisp-HOFs auf
    }

    // Makro → expandieren, Loop weiter (TCO)
    if fn.Type == MACRO {
      expanded, err := applyLambda(fn, CellToSlice(expr.Cdr), ectx)
      if err != nil { return nil, err }
      expr = Primary(expanded)
      continue
    }

    // Lambda → Argumente direkt binden, Loop weiter (TCO)
    if fn.Type == LAMBDA {
      closureEnv, ok := fn.Env.(*Env)
      if !ok {
        return nil, fmt.Errorf("eval: Lambda hat keinen Closure-Env")
      }
      localEnv := NewEnv(closureEnv)
      if err := bindEvalArgs(fn.Car, expr.Cdr, env, localEnv, ectx); err != nil {
        return nil, err
      }
      if call == nil { first = expr }
      call = expr
      expr = fn.Cdr   // body
      env = localEnv
      continue
    }

    // Eingebaute Funktion: Argumente in Slice auswerten
    if fn.Type != FUNC {
      return nil, fmt.Errorf("eval: '%s' ist keine Funktion", fn)
    }
    args, pooled, err := evalArgsPooled(expr.Cdr, env, ectx.child())
    if err != nil { return nil, err }
    // funcall/apply in Tail-Position: eine Lambda als Ziel läuft im
    // Trampolin (TCO), alles andere wie in callFunc.
    if ps, ok := fn.Env.(*primStellen); ok && ps.ziel != nil {
      var z *Cell
      var zargs []*Cell
      var c evalCtx
      z, zargs, c, err = zielAufloesen(ps, args, ectx)
      if err == nil && z.Type == LAMBDA {
        var localEnv *Env
        ectx = ectx.withoutScript()
        localEnv, err = lambdaEnv(z, zargs, ectx)
        if pooled { putArgSlice(args) }
        if err != nil { return nil, err }
        if call == nil { first = expr }
        call = expr
        expr = z.Cdr
        env = localEnv
        continue
      }
      if err == nil { res, err = applyWithCtx(z, zargs, c) }
      if pooled { putArgSlice(args) }
      return res, err
    }
    res, err = callFunc(fn, args, ectx)
    if pooled { putArgSlice(args) }
    return res, err
  }
}

// zielAufloesen folgt einer funcall/apply-Kette, auch verschachtelt
// (funcall 'apply f l), bis zum eigentlichen Ziel. Je Ebene ein child wie in
// callFunc — (apply 'apply l) mit zirkulärem l endet am Tiefenlimit; c ist
// der Kontext für den Aufruf eines FUNC-Ziels.
func zielAufloesen(ps *primStellen, args []*Cell, ectx evalCtx) (z *Cell, zargs []*Cell, c evalCtx, err error) {
  c = ectx.withoutScript()
  for {
    c = c.child()
    if err = c.check(); err != nil {
      return nil, nil, c, err
    }
    if z, zargs, err = ps.ziel(args); err != nil {
      return nil, nil, c, err
    }
    next, ok := z.Env.(*primStellen)
    if !ok || next.ziel == nil {
      return z, zargs, c, nil
    }
    ps, args = next, zargs
  }
}

// Pool fuer kurze Argument-Slices eingebauter Funktionen. Die meisten
// FUNC-Aufrufe haben <= 8 Argumente; der Pool vermeidet eine Heap-Allokation
// pro Aufruf. Groessere Argumentlisten fallen auf make([]*Cell, ...) zurueck.
var argSlicePool = sync.Pool{
  New: func() interface{} { return new([8]*Cell) },
}

// evalArgsPooled wertet Argumente aus und liefert einen Slice. pooled==true
// bedeutet, der Slice stammt aus argSlicePool und muss mit putArgSlice
// zurueckgegeben werden.
func evalArgsPooled(args *Cell, env *Env, ectx evalCtx) ([]*Cell, bool, error) {
  buf := argSlicePool.Get().(*[8]*Cell)
  result := buf[:0]
  pooled := true

  for args != nil && args.Type == LIST {
    if pooled && len(result) >= cap(result) {
      // Mehr als 8 Argumente: auf Heap-Buffer umschalten, Pool-Buffer freigeben.
      heap := make([]*Cell, len(result), len(result)+4)
      copy(heap, result)
      argSlicePool.Put((*[8]*Cell)(buf[:8]))
      result = heap
      pooled = false
    }
    val, err := evalWithCtx(args.Car, env, ectx.child())
    if err != nil {
      if pooled { argSlicePool.Put((*[8]*Cell)(buf[:8])) }
      return nil, false, err
    }
    result = append(result, Primary(val))
    args = args.Cdr
  }
  return result, pooled, nil
}

// putArgSlice gibt einen aus evalArgsPooled stammenden Slice zurueck.
//
// Nullt die Eintraege absichtlich NICHT. sync.Pool wirft seinen Inhalt bei
// jedem GC-Lauf weg, die Retention der alten *Cell-Zeiger reicht also
// hoechstens bis zum naechsten GC — genau bis zu dem Zyklus, in dem sie
// ohnehin einsammelt wuerden. Gemessen (fib 25, A/B in einer Session):
// Nullen kostet +1,1 % ns/op auf dem heissesten Pfad, die Ranges
// ueberlappen nicht. Schlechter Handel, bewusst nicht gemacht.
func putArgSlice(s []*Cell) {
  if cap(s) == 8 {
    argSlicePool.Put((*[8]*Cell)(s[:8]))
  }
}

// resolveFn: CL-Funktionsbezeichner — ein Symbol steht für seine globale
// Funktion (Root-Env, nicht lexikalisch), wie in funcall. Unbekannte
// Symbole und Nicht-Funktionen bleiben unverändert und scheitern danach
// mit der üblichen Meldung; Makros sind keine Funktionen.
func resolveFn(env *Env, fn *Cell) *Cell {
  if fn == nil || fn.Type != ATOM {
    return fn
  }
  root := env.Root()
  v, err := root.GetSym(fn)
  if err == nil && (v.Type == FUNC || v.Type == LAMBDA) {
    return v
  }
  if err != nil {
    // funcall/apply/mapcar 'x in einer Sandbox: Sperrmeldung statt "keine Funktion"
    if serr := sandboxSperre(root, fn.Val); serr != nil {
      return anonFn(func([]*Cell) (*Cell, error) { return nil, serr })
    }
  }
  return fn
}

// withFnDesignator: Primitive, deren i-tes Argument eine Funktion ist,
// akzeptieren dort auch ein Symbol (resolveFn). Kopiert args nur, wenn
// nötig — der Slice kann aus dem Arg-Pool stammen.
func withFnDesignator(env *Env, i int, f ctxFn) ctxFn {
  return func(args []*Cell, ectx evalCtx) (*Cell, error) {
    if i < len(args) && args[i] != nil && args[i].Type == ATOM {
      cp := append([]*Cell(nil), args...)
      cp[i] = resolveFn(env, cp[i])
      args = cp
    }
    return f(args, ectx)
  }
}

// ctxFn: Fassung einer Primitive mit Rückruf, die den evalCtx des Aufrufers
// bekommt (dynamische Bindungen, Spec §4). Die Fassung liegt im Env-Feld
// der FUNC-Cell — wie gaHandle/Vector/FOREIGN, Cell und Cell.Fn bleiben
// unverändert; Fn ist dieselbe Logik ohne Bindungen. Registriert wird mit
// defCtxPrim (stellenzahl.go), anonCtxFn nur für Laufzeit-Funktionen.
type ctxFn func(args []*Cell, ectx evalCtx) (*Cell, error)

func anonCtxFn(f ctxFn) *Cell {
  return &Cell{Type: FUNC, Env: f, Fn: func(args []*Cell) (*Cell, error) {
    return f(args, evalCtx{})
  }}
}

// callFunc ist der einzige FUNC-Aufruf. Primitiven mit Rückruf bekommen
// Bindungen, Frist und Tiefe weiter: begänne die Tiefe im Rückruf neu, risse
// eine Endlosrekursion darüber den Prozess ab. Geprüft wird schon hier, weil
// (apply apply l) ganz ohne evalWithCtx rekursiert. Ohne Hauptdatei-Zustand:
// defmain im Callback bleibt wirkungslos.
func callFunc(fn *Cell, args []*Cell, ectx evalCtx) (*Cell, error) {
  var f ctxFn
  switch e := fn.Env.(type) {
  case *primStellen: f = e.ctx
  case ctxFn: f = e
  }
  if f == nil { return fn.Fn(args) }
  ectx = ectx.withoutScript().child()
  if err := ectx.check(); err != nil { return nil, err }
  return f(args, ectx)
}

func apply(fn *Cell, args []*Cell) (*Cell, error) {
  return applyWithCtx(fn, args, evalCtx{depth: 0})
}

// Apply ruft fn (FUNC oder LAMBDA) mit bereits ausgewerteten Argumenten
// auf. Öffentlicher Einstieg für Go-Code außerhalb von lib, z. B.
// GUI-Callbacks in gogui.
func Apply(fn *Cell, args []*Cell) (*Cell, error) {
  if fn == nil {
    return nil, fmt.Errorf("apply: nil ist keine Funktion")
  }
  return apply(fn, args)
}

func applyWithCtx(fn *Cell, args []*Cell, ectx evalCtx) (*Cell, error) {
  switch fn.Type {
  case FUNC:   return callFunc(fn, args, ectx)
  case LAMBDA: return applyLambda(fn, args, ectx)
  default:   return nil, fmt.Errorf("apply: '%s' ist keine Funktion", fn)
  }
}

// IsTruthy, sliceToCell, CellToSlice sind vereinheitlicht in types_helpers.go
// als exportierte IsTruthy, SliceToCell, CellToSlice – eine Quelle, keine
// Duplikate (Todo #5, 2026-06-16).

// letBindung zerlegt eine let/let*-Bindung: sym, (sym) oder (sym init).
// Ohne init ist der Wert NIL (CL).
func letBindung(who string, b *Cell, env *Env, ectx evalCtx) (*Cell, *Cell, error) {
  if b != nil && b.Type == ATOM {
    return b, MakeNil(), nil
  }
  if b == nil || b.Type != LIST || b.Car == nil || b.Car.Type != ATOM || b.Cdr == nil {
    return nil, nil, fmt.Errorf("%s: Bindung muss Symbol oder (symbol wert) sein, got %s", who, b)
  }
  rest := b.Cdr
  if rest.Type == NIL {
    return b.Car, MakeNil(), nil
  }
  if rest.Type != LIST || rest.Cdr == nil || rest.Cdr.Type != NIL {
    return nil, nil, fmt.Errorf("%s: Bindung muss Symbol oder (symbol wert) sein, got %s", who, b)
  }
  val, err := evalWithCtx(rest.Car, env, ectx.child())
  if err != nil { return nil, nil, err }
  return b.Car, Primary(val), nil
}
