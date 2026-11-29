//**********************************************************************
//  lib/shellcmd.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude sonnet 4.6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20260306
//**********************************************************************
// Shell & Dateisystem-Primitiven:
//   (system "cmd")         → Exit-Code als Zahl (0 = OK)
//   (file-stat "path")     → ((size . N) (mtime . N)) oder nil
//**********************************************************************

package lib

import (
  "os"
  "os/exec"
)

// RegisterShellCmd fügt system, file-stat, shell-assoc und symbol->string in env ein
func RegisterShellCmd(env *Env) {
  defPrim(env, "system", 1, 1, fnSystem)
  defPrim(env, "file-stat", 1, 1, fnFileStat)
  defPrim(env, "shell-assoc", 2, 2, fnAssoc)
  defPrim(env, "symbol->string", 1, 1, fnSymbolToString)
}

// symbol->string: (symbol->string 'foo) → "foo"
func fnSymbolToString(args []*Cell) (*Cell, error) {
  return MakeStr(args[0].String()), nil
}

// shell-assoc: (shell-assoc key alist) → erstes Paar (key . val) oder nil
// Vergleicht mit equal? (strukturell)
func fnAssoc(args []*Cell) (*Cell, error) {
  key := args[0]
  pairs, err := properList("shell-assoc", args[1])
  if err != nil {
    return nil, err
  }
  for _, pair := range pairs {
    if pair == nil || pair.Type != LIST {
      continue
    }
    gleich, err := cellEqual(pair.Car, key)
    if err != nil {
      return nil, err
    }
    if gleich {
      return pair, nil
    }
  }
  return MakeNil(), nil
}


// system: (system "shell-kommando") → Exit-Code (Zahl)
// Führt Kommando via /bin/sh -c aus, gibt Exit-Code zurück.
// Kein Fehler bei non-zero Exit — Aufrufer prüft selbst.
func fnSystem(args []*Cell) (*Cell, error) {
  cmd := exec.Command("/bin/sh", "-c", args[0].Val)
  err := cmd.Run()
  if err != nil {
    if exitErr, ok := err.(*exec.ExitError); ok {
      return MakeInt(int64(exitErr.ExitCode())), nil
    }
    return MakeInt(1), nil
  }
  return MakeInt(0), nil
}

// file-stat: (file-stat "path") → ((size . N) (mtime . N)) oder nil
func fnFileStat(args []*Cell) (*Cell, error) {
  info, err := os.Stat(args[0].Val)
  if err != nil {
    return MakeNil(), nil
  }
  // Baue Assoziationsliste: ((size . N) (mtime . N))
  sizePair  := Cons(MakeAtom("size"),  MakeInt(info.Size()))
  mtimePair := Cons(MakeAtom("mtime"), MakeInt(info.ModTime().Unix()))
  return SliceToCell([]*Cell{sizePair, mtimePair}), nil
}
