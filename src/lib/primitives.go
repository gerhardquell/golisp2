//**********************************************************************
//  lib/primitives.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260223
//**********************************************************************

package lib

import (
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

// BaseEnv erstellt die globale Umgebung mit allen eingebauten Funktionen
func BaseEnv() *Env {
	env := NewEnv(nil)

	// Arithmetik + Vergleiche (arith_prims.go)
	RegisterArith(env)
	defPrim(env, "values", 0, -1, fnValues)

	// Listen-Primitiven (die klassischen 7!)
	defPrim(env, "car", 1, 1, fnCar)
	defPrim(env, "cdr", 1, 1, fnCdr)
	defPrim(env, "cons", 2, 2, fnCons)
	defPrim(env, "nth", 2, 2, fnNth)
	defPrim(env, "take", 2, 2, fnTake)
	defPrim(env, "drop", 2, 2, fnDrop)
	defPrim(env, "list-tail", 2, 2, fnListTail)
	defPrim(env, "atom", 1, 1, fnAtom)
	defPrim(env, "null", 1, 1, fnNull)
	defPrim(env, "list", 0, -1, fnList)
	defPrim(env, "%make-struct", 1, -1, fnMakeStruct)
	defPrim(env, "append", 0, -1, fnAppend)

	// Typ-Prädikate
	defPrim(env, "string?", 1, 1, fnStringP)
	defPrim(env, "number?", 1, 1, fnNumberP)
	defPrim(env, "list?", 1, 1, fnListP)
	defPrim(env, "symbol?", 1, 1, fnSymbolP)
	// Aliase für Konsistenz
	defPrim(env, "atom?", 1, 1, fnAtom)
	defPrim(env, "null?", 1, 1, fnNull)
	defPrim(env, "eq?", 2, 2, fnEqPtr)

	// Ausgabe
	defPrim(env, "print", 0, -1, fnPrint)
	defPrim(env, "read", 1, 1, fnRead)
	defPrim(env, "read-line", 0, 0, fnReadLine)
	defPrim(env, "println", 0, -1, fnPrintln)
	defPrim(env, "warn", 0, -1, fnWarn)

	// Wahrheitswerte
	_ = env.Set("t", MakeAtom("t"))
	_ = env.Set("nil", MakeNil())

	// apply, funcall
	defZielPrim(env, "apply", 2, -1, func(args []*Cell) (*Cell, []*Cell, error) {
		return applyZiel(env, args)
	})
	defZielPrim(env, "funcall", 1, -1, func(args []*Cell) (*Cell, []*Cell, error) {
		return funcallZiel(env, args)
	})
	defCtxPrim(env, "mapcar", 2, -1, withFnDesignator(env, 0, fnMapcar))
	defPrim(env, "exit", 0, 1, fnExit)

	// gensym
	defPrim(env, "gensym", 0, 1, fnGensym)

	// Symbol-Konstruktion (für Makro-Expansion, z. B. defstruct)
	defPrim(env, "intern", 1, 1, fnIntern)
	defPrim(env, "symbol-name", 1, 1, fnSymbolName)

	// error
	defCtxPrim(env, "error", 1, -1, func(args []*Cell, ectx evalCtx) (*Cell, error) {
		return fnError(env, args, ectx)
	})

	// Memory-Profiling
	defPrim(env, "memstats", 0, 0, fnMemstats)

	// Introspektion
	defPrim(env, "lisp-implementation-version", 0, 0, fnLispImplementationVersion)
	defPrim(env, "env-symbols", 0, 0, func(args []*Cell) (*Cell, error) {
		names := env.Symbols()
		sort.Strings(names)
		cells := make([]*Cell, len(names))
		for i, n := range names {
			cells[i] = MakeStr(n)
		}
		return SliceToCell(cells), nil
	})

	// Zeitfunktionen
	defCtxPrim(env, "sleep", 1, 1, fnSleep)
	RegisterTime(env)

	// sigoREST
	RegisterSigo(env)

	// Goroutinen
	RegisterGoroutines(env)

	// Shared Memory

	// Datei-I/O
	RegisterFileIO(env)

	// Zeilenoperationen auf großen Dateien (rg, sort, Go)
	RegisterBigfile(env)

	// Shell-Kommandos
	RegisterShellCmd(env)

	// String-Funktionen
	RegisterStringFuncs(env)

	// Zeichen (CL-Zeichentyp)
	RegisterCharacters(env)

	// Reguläre Ausdrücke (Go regexp)
	RegisterRegex(env)

	// Vektoren (CL, eindimensional)
	RegisterVector(env)

	// Sequenzfunktionen für Listen und Vektoren
	RegisterSequence(env)

	// Cons-Mutation, copy-tree, Ringlisten-Schutz (cons_mutation.go)
	RegisterConsMutation(env)

	// Hashtables (CL)
	RegisterHashtables(env)

	// JSON (Objekt <-> Hash-Tabelle, jsoncell.go)
	RegisterJSON(env)

	// Kern-Typ für type-of/typep (types.lisp)
	RegisterCellType(env)

	// FORMAT (Common-Lisp-style)
	RegisterFormat(env)

	// C-artige Formatierung (printf/sscanf, übersetzt auf FORMAT)
	RegisterCFormat(env)

	// Kommandozeile + Environment (argv/getenv/environ)
	RegisterSysinfo(env)

	// CL-Kompat: sort/sqrt (Lispbuch-Lückenanalyse, TODO 20260818 Gruppe B)
	RegisterCLCompatPrims(env)

	// PostgreSQL
	RegisterPostgres(env)

	// Maxima (CAS via externen Prozess)
	RegisterMaxima(env)

	// Web-Bridge (HTTP + WebSocket)
	RegisterHTTPFuncs(env)
	RegisterWSFuncs(env)
	RegisterWebservFuncs(env)

	// Genetischer Algorithmus
	RegisterGenAlg(env)

	// Redefine-Guard Policy
	defPrim(env, "redefine-policy", 0, 1, fnRedefinePolicy)
	defPrim(env, "redef-log", 0, 0, fnRedefLog)
	defPrim(env, "redef-log-clear", 0, 0, fnRedefLogClear)
	defPrim(env, "defined-in", 1, 1, fnDefinedIn)
	defPrim(env, "documentation", 2, 2, fnDocumentation)

	// Live-Tracing einzelner Funktionen
	RegisterTrace(env)

	// Dynamische Variablen: special-Namen (defvar/defparameter)
	RegisterDynvar(env)

	// Sandbox für KI-Code (sandbox.go)
	RegisterSandbox(env)

	return env
}

// values: (values ...) → liefert alle Argumente als multiple values (CL).
// Ein Argument bleibt schlichter Wert (kein Wrapper) — wie in CL.
func fnValues(args []*Cell) (*Cell, error) {
	if len(args) == 1 {
		return args[0], nil
	}
	return MakeValues(args), nil
}

// ---- Listen ----

// fnCar: CL-Semantik — (car '()) → nil statt Fehler (TODO.md Punkt 1,
// 20260813). NIL zusätzlich zu LIST/LAMBDA/MACRO akzeptiert.
func fnCar(args []*Cell) (*Cell, error) {
	if len(args) < 1 || (args[0].Type != LIST && args[0].Type != LAMBDA && args[0].Type != MACRO && args[0].Type != NIL) {
		return nil, fmt.Errorf("car: Liste erwartet")
	}
	if args[0].Type == NIL {
		return MakeNil(), nil
	}
	return args[0].Car, nil
}

// fnCdr: CL-Semantik — (cdr '()) → nil statt Fehler (TODO.md Punkt 1,
// 20260813). NIL zusätzlich zu LIST/LAMBDA/MACRO akzeptiert.
func fnCdr(args []*Cell) (*Cell, error) {
	if len(args) < 1 || (args[0].Type != LIST && args[0].Type != LAMBDA && args[0].Type != MACRO && args[0].Type != NIL) {
		return nil, fmt.Errorf("cdr: Liste erwartet")
	}
	if args[0].Type == NIL || args[0].Cdr == nil {
		return MakeNil(), nil
	}
	return args[0].Cdr, nil
}

// dropCells geht n-mal cdr (über fnCdr, damit Fehler und NIL-Regel gleich
// bleiben) und hält am Listenende. Kern von nth/take/drop/list-tail.
func dropCells(lst *Cell, n int) (*Cell, error) {
	var err error
	for ; n > 0 && lst.Type != NIL; n-- {
		if lst, err = fnCdr([]*Cell{lst}); err != nil {
			return nil, err
		}
	}
	return lst, nil
}

// listIndexArgs prüft (name zahl liste) bzw. (name liste zahl) über intArg.
func listIndexArgs(name string, args []*Cell, nPos int) (int, *Cell, error) {
	n, err := intArg(name, args[nPos])
	if err != nil {
		return 0, nil, err
	}
	return n, args[1-nPos], nil
}

func fnNth(args []*Cell) (*Cell, error) {
	n, lst, err := listIndexArgs("nth", args, 0)
	if err != nil {
		return nil, err
	}
	if n < 0 {
		return MakeNil(), nil
	}
	if lst, err = dropCells(lst, n); err != nil {
		return nil, err
	}
	return fnCar([]*Cell{lst})
}

func fnDrop(args []*Cell) (*Cell, error) {
	n, lst, err := listIndexArgs("drop", args, 0)
	if err != nil {
		return nil, err
	}
	return dropCells(lst, n)
}

func fnTake(args []*Cell) (*Cell, error) {
	n, lst, err := listIndexArgs("take", args, 0)
	if err != nil {
		return nil, err
	}
	var out []*Cell
	for ; n > 0 && lst.Type != NIL; n-- {
		car, err := fnCar([]*Cell{lst})
		if err != nil {
			return nil, err
		}
		out = append(out, car)
		if lst, err = fnCdr([]*Cell{lst}); err != nil {
			return nil, err
		}
	}
	return SliceToCell(out), nil
}

func fnListTail(args []*Cell) (*Cell, error) {
	n, lst, err := listIndexArgs("list-tail", args, 1)
	if err != nil {
		return nil, err
	}
	if n < 0 {
		return nil, fmt.Errorf("list-tail: negativer Index %d", n)
	}
	return dropCells(lst, n)
}

func fnCons(args []*Cell) (*Cell, error) {
	return Cons(args[0], args[1]), nil
}

func fnAtom(args []*Cell) (*Cell, error) {
	if args[0].Type == LIST {
		return MakeNil(), nil
	}
	return cellT, nil
}

func fnNull(args []*Cell) (*Cell, error) {
	if args[0].Type == NIL {
		return cellT, nil
	}
	return MakeNil(), nil
}

func fnList(args []*Cell) (*Cell, error) {
	result := MakeNil()
	for i := len(args) - 1; i >= 0; i-- {
		if args[i] == nil {
			return nil, fmt.Errorf("list: Argument %d ist nil", i+1)
		}
		result = Cons(args[i], result)
	}
	return result, nil
}

// %make-struct: (make-struct tag slot1 slot2 ...) → (tag slot1 slot2 ...)
// Internes Primitiv für defstruct. Verwendet statt list, damit ein Slot
// namens "list" das Primitiv nicht shadowed.
func fnMakeStruct(args []*Cell) (*Cell, error) {
	tag := args[0]
	if tag == nil || tag.Type != ATOM {
		return nil, fmt.Errorf("%%make-struct: tag muss Symbol sein")
	}
	result := MakeNil()
	for i := len(args) - 1; i >= 1; i-- {
		if args[i] == nil {
			return nil, fmt.Errorf("%%make-struct: Argument %d ist nil", i+1)
		}
		result = Cons(args[i], result)
	}
	return Cons(tag, result), nil
}

// append: (append l1 l2 ...) → CL-append: Listen verketten, letztes Argument wird geteilt.
// append: alle außer dem letzten Argument müssen echte Listen sein (CL);
// das letzte darf alles sein und wird zum Rest.
func fnAppend(args []*Cell) (*Cell, error) {
	for i := 0; i+1 < len(args); i++ {
		if _, err := properList("append", args[i]); err != nil {
			return nil, err
		}
	}
	return Append(args...), nil
}

// properList: Elemente einer echten Liste. Vektor, Punktpaar oder Atom
// sind ein Fehler — eine Schleife über LIST-Cells sähe sie still als ().
func properList(name string, c *Cell) ([]*Cell, error) {
	var items []*Cell
	ring := neuerRing(c)
	p := c
	for ; p != nil && p.Type == LIST; p = p.Cdr {
		if len(items) > 0 && ring.zirkulaer(p) {
			return nil, errZirkulaer(name)
		}
		items = append(items, p.Car)
	}
	if p != nil && p.Type != NIL {
		return nil, fmt.Errorf("%s: Liste erwartet, got %s", name, c)
	}
	return items, nil
}

// ---- Ausgabe ----

// fnPrint: (print arg1 arg2 ...) → gibt alle Argumente aus,
// ohne Zeilenumbruch. Rückgabewert ist das letzte Argument (Common-Lisp-
// Semantik), damit der REPL nicht `()` hinter die Ausgabe druckt.
func fnPrint(args []*Cell) (*Cell, error) {
	var b strings.Builder
	for _, a := range args {
		b.WriteString(a.String())
	}
	if err := WriteOutput(b.String()); err != nil {
		return nil, fmt.Errorf("print: %w", err)
	}
	if len(args) == 0 {
		return MakeNil(), nil
	}
	return args[len(args)-1], nil
}

// fnPrintln: wie print, aber mit abschließendem Zeilenumbruch pro Argument.
func fnPrintln(args []*Cell) (*Cell, error) {
	var b strings.Builder
	for _, a := range args {
		b.WriteString(a.String())
		b.WriteString("\n")
	}
	if err := WriteOutput(b.String()); err != nil {
		return nil, fmt.Errorf("println: %w", err)
	}
	if len(args) == 0 {
		return MakeNil(), nil
	}
	return args[len(args)-1], nil
}

// warn: (warn arg1 arg2 ...) → schreibt Argumente nach stderr.
// Rückgabewert ist das letzte Argument (wie print/println).
func fnWarn(args []*Cell) (*Cell, error) {
	var b strings.Builder
	for _, a := range args {
		b.WriteString(a.String())
	}
	b.WriteString("\n")
	if err := WriteError(b.String()); err != nil {
		return nil, fmt.Errorf("warn: %w", err)
	}
	if len(args) == 0 {
		return MakeNil(), nil
	}
	return args[len(args)-1], nil
}

// apply: (apply fn arg1 ... liste) → fn auf alle Argumente anwenden
// Letztes Argument muss LIST sein, wird gespliced. Liefert Ziel und
// Argumente; aufgerufen wird in defZielPrim oder im Trampolin.
func applyZiel(env *Env, args []*Cell) (*Cell, []*Cell, error) {
	fn := resolveFn(env, args[0])
	combined := make([]*Cell, 0, len(args))
	// feste Argumente zwischen fn und der letzten Liste
	for i := 1; i < len(args)-1; i++ {
		combined = append(combined, args[i])
	}
	// letzte Liste entfalten
	rest, err := properList("apply", args[len(args)-1])
	if err != nil {
		return nil, nil, err
	}
	return fn, append(combined, rest...), nil
}

// funcall: (funcall fn arg1 arg2 ...) → fn auf Argumente anwenden.
// Ein Symbol wird wie in CL global aufgelöst (Root-Env), nicht lexikalisch.
// Die Argumente teilen den Slice des Aufrufers (Arg-Pool, siehe Trampolin).
func funcallZiel(env *Env, args []*Cell) (*Cell, []*Cell, error) {
	fn := resolveFn(env, args[0])
	if fn.Type == ATOM {
		return nil, nil, fmt.Errorf("funcall: '%s' ist keine Funktion", fn)
	}
	return fn, args[1:], nil
}

// exit: (exit [code]) → beendet den Prozess sofort mit Exit-Code (Default 0).
// Kein unwind-protect, kein Cleanup — hartes os.Exit. Vorsicht im
// SWANK-Daemon: killt den Server. Hauptnutzen: (exit (run-tests)) in
// Testdateien → CI-taugliche Exit-Codes.
func fnExit(args []*Cell) (*Cell, error) {
	code := 0
	if len(args) > 0 {
		var err error
		if code, err = intArg("exit", args[0]); err != nil {
			return nil, err
		}
	}
	os.Exit(code)
	return nil, nil // unreachable
}

// mapcar: (mapcar fn liste &rest weitere) → wendet fn elementweise an,
// Ende bei der kürzesten Liste (CL).
// Primitiv (keine Spezialform): alle Args normal evaluiert, damit mapcar
// first-class bleibt — (funcall mapcar ...), (apply mapcar ...) etc.
func fnMapcar(args []*Cell, ectx evalCtx) (*Cell, error) {
	fn := args[0]
	cols := make([][]*Cell, len(args)-1)
	n := -1
	for j, l := range args[1:] {
		items, err := properList("mapcar", l)
		if err != nil {
			return nil, err
		}
		cols[j] = items
		if n < 0 || len(items) < n {
			n = len(items)
		}
	}
	results := make([]*Cell, 0, n)
	for i := 0; i < n; i++ {
		res, err := applyWithCtx(fn, seqRow(cols, i), ectx)
		if err != nil {
			return nil, err
		}
		results = append(results, Primary(res))
	}
	return SliceToCell(results), nil
}

// read: (read "string") → parst String zu Cell
func fnRead(args []*Cell) (*Cell, error) {
	return ReadForm(args[0].Val)
}

// gensym: global-atomarer Zähler für eindeutige Symbole.
// CLHS: (gensym &optional x) — x String = Prefix, x Int = Suffix.
var gensymCounter int64

func fnGensym(args []*Cell) (*Cell, error) {
	n := atomic.AddInt64(&gensymCounter, 1)
	prefix := "G"
	if len(args) == 1 {
		switch args[0].Type {
		case STRING:
			prefix = args[0].Val
		case NUMBER:
			i, err := intArg("gensym", args[0])
			if err != nil {
				return nil, err
			}
			return MakeAtom(fmt.Sprintf("G%d", i)), nil
		default:
			return nil, fmt.Errorf("gensym: Argument muss String oder Int sein, nicht %v", args[0].Type)
		}
	}
	return MakeAtom(fmt.Sprintf("%s__%d", prefix, n)), nil
}

// intern: (intern string) → Symbol mit diesem Namen.
// ATOM idempotent, STRING → Atom. Benötigt für Makro-Expansion (defstruct),
// die Symbolnamen wie make-op / op-action zur Expansionszeit konstruiert.
func fnIntern(args []*Cell) (*Cell, error) {
	switch args[0].Type {
	case ATOM:
		return args[0], nil
	case STRING:
		return MakeAtom(args[0].Val), nil
	default:
		return nil, fmt.Errorf("intern: String oder Symbol erwartet, got %s", args[0])
	}
}

// symbol-name: (symbol-name sym) → Name als String.
func fnSymbolName(args []*Cell) (*Cell, error) {
	switch args[0].Type {
	case ATOM, STRING:
		return MakeStr(args[0].Val), nil
	default:
		return nil, fmt.Errorf("symbol-name: Symbol erwartet, got %s", args[0])
	}
}

// error: (error msg) → signalisiert Lisp-Laufzeitfehler; (error control
// args…) formatiert wie (format nil …) (CL). Ohne Zusatzargumente bleibt
// der Text unverändert — ein ~ darin war schon immer literal.
func fnError(env *Env, args []*Cell, ectx evalCtx) (*Cell, error) {
	if len(args) == 1 {
		return nil, &LispError{Msg: args[0]}
	}
	if args[0].Type != STRING {
		return nil, fmt.Errorf("error: mit Zusatzargumenten muss das erste ein Format-String sein, got %s", args[0])
	}
	msg, err := fnFormat(env, append([]*Cell{MakeNil()}, args...), ectx)
	if istTiefenFehler(err) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("error: %w", err)
	}
	return nil, &LispError{Msg: msg}
}

// memstats: (memstats) → Go Runtime Memory-Statistiken
func fnMemstats(args []*Cell) (*Cell, error) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Erstelle Property-Liste: ((heapalloc . 123) (heapsys . 456) ...)
	stats := []struct {
		name string
		val  uint64
	}{
		{"heapalloc", m.HeapAlloc},
		{"heapsys", m.HeapSys},
		{"heapobjects", m.HeapObjects},
		{"numgc", uint64(m.NumGC)},
		{"pausetotalns", m.PauseTotalNs},
		{"totalalloc", m.TotalAlloc},
	}

	result := MakeNil()
	for i := len(stats) - 1; i >= 0; i-- {
		pair := Cons(MakeAtom(stats[i].name), MakeInt(int64(stats[i].val)))
		result = Cons(pair, result)
	}
	return result, nil
}

// sleep: (sleep ms) → pausiert für n Millisekunden; bricht mit dem
// Abbruch-Kontext ab (Sandbox-Frist, parfunc :timeout).
func fnSleep(args []*Cell, ectx evalCtx) (*Cell, error) {
	ms := int64(args[0].Num)
	if ms < 0 {
		return nil, fmt.Errorf("sleep: negative Zeit nicht erlaubt")
	}
	timer := time.NewTimer(time.Duration(ms) * time.Millisecond)
	defer timer.Stop()
	select {
	case <-timer.C:
		return MakeNil(), nil
	case <-ectx.done():
		return nil, cancelledErr()
	}
}

// ---- Typ-Prädikate ----

func fnStringP(args []*Cell) (*Cell, error) {
	if args[0].Type == STRING {
		return cellT, nil
	}
	return MakeNil(), nil
}

func fnNumberP(args []*Cell) (*Cell, error) {
	if args[0].Type == NUMBER {
		return cellT, nil
	}
	return MakeNil(), nil
}

func fnListP(args []*Cell) (*Cell, error) {
	if args[0].Type == NIL || args[0].Type == LIST {
		return cellT, nil
	}
	return MakeNil(), nil
}

func fnSymbolP(args []*Cell) (*Cell, error) {
	if args[0].Type == ATOM {
		return cellT, nil
	}

	return MakeNil(), nil
}

// redefine-policy: (redefine-policy) -> aktuelle Policy als Atom
//                  (redefine-policy 'allow|'warn|'error) -> setzt Policy
func fnRedefinePolicy(args []*Cell) (*Cell, error) {
	if len(args) == 0 {
		return MakeAtom(GetRedefinePolicy()), nil
	}
	if len(args) != 1 || args[0] == nil || args[0].Type != ATOM {
		return nil, fmt.Errorf("redefine-policy: Syntax: (redefine-policy ['allow|'warn|'error])")
	}
	if err := SetRedefinePolicy(args[0].Val); err != nil {
		return nil, err
	}
	return args[0], nil
}
