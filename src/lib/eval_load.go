//**********************************************************************
//  lib/eval_load.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260616 (aufgespalten aus eval.go)
//**********************************************************************
// Laden von Lisp-Dateien via zentraler Pfadauflösung in fileio.go.
//**********************************************************************

package lib

import (
  "fmt"
  "os"
  "path/filepath"
)

// load: (load "datei.lisp") → liest und wertet alle Ausdrücke aus
func evalLoad(args *Cell, env *Env, ectx evalCtx) (*Cell, error) {
  if err := sandboxSperre(env.Root(), "load"); err != nil {
    return nil, err
  }
  filenameCell, err := evalWithCtx(args.Car, env, ectx.child())
  if err != nil { return nil, err }
  filenameCell = Primary(filenameCell)
  if filenameCell == nil || filenameCell.Type != STRING {
    return nil, fmt.Errorf("load: Dateiname muss String sein")
  }
  // Nachgeladene Dateien sind nie Hauptprogramm: defmain darin bleibt
  // wirkungslos (eval_script.go).
  inner := ectx.withoutScript()
  // CL: die Datei läuft im globalen Env, nicht im Scope des Aufrufers
  return loadFile(filenameCell.Val, env.Root(), inner)
}

// loadFile ist der einzige Dateilade-Pfad: genutzt von evalLoad und
// RunScript (eval_script.go). Pfadauflösung zentral über resolveLibPath.
func loadFile(filename string, env *Env, ectx evalCtx) (*Cell, error) {
  resolvedPath, err := resolveLibPath(filename)
  if err != nil {
    return nil, fmt.Errorf("load: %v", err)
  }
  if abs, aerr := filepath.Abs(resolvedPath); aerr == nil {
    resolvedPath = abs
  }

  data, err := os.ReadFile(resolvedPath)
  if err != nil {
    return nil, fmt.Errorf("load: '%s' nicht lesbar: %w", resolvedPath, err)
  }

  src := string(data) // nicht trimmen: führende Leerzeilen zählen für SrcLine
  result := MakeNil() // leere Datei → (), nie rohes Go-nil

  // Ein Pointer für die ganze Datei: alle Formen teilen denselben String,
  // statt jede ihren eigenen Header zu tragen.
  srcPath := &resolvedPath

  // Der Fehler unten wird umhüllt: ein return-from erreicht keinen block um load.
  ectx.dyn = ectx.dyn.ohneBlocks()

  // Mehrere Ausdrücke in der Datei nacheinander auswerten
  r := NewReader(src)
  r.file = srcPath
  for {
    r.skipWS()
    if r.pos >= len(r.src) { break }

    expr, err := r.readExpr()
    if err != nil { return nil, fmt.Errorf("load %s: %w", resolvedPath, err) }

    if expr.Type == LIST {
      expr.SetSrcFilePtr(srcPath)
    }

    result, err = evalWithCtx(expr, env, ectx.child())
    if istTiefenFehler(err) { return nil, err }
    if err != nil { return nil, fmt.Errorf("load %s: %w", resolvedPath, err) }
  }
  return result, nil
}

// LoadString: Mehrere Ausdrücke aus einem String auswerten
func LoadString(src string, env *Env) (*Cell, error) {
  return loadStringWithCtx(src, env, evalCtx{depth: 0})
}

func loadStringWithCtx(src string, env *Env, ectx evalCtx) (*Cell, error) {
  result := MakeNil()
  r := NewReader(src)
  for {
    r.skipWS()
    if r.pos >= len(r.src) { break }
    expr, err := r.readExpr()
    if err != nil { return nil, fmt.Errorf("stdlib: %w", err) }
    result, err = evalWithCtx(expr, env, ectx.child())
    if err != nil { return nil, fmt.Errorf("stdlib: %w", err) }
  }
  return result, nil
}
