//**********************************************************************
//  lib/append_lang_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5-5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261229
//**********************************************************************
// append (0.50.0): iterativ statt rekursiv über die Listenlänge — lange
// Listen ohne Go-Stacküberlauf, Teilen der letzten Liste wie zuvor.
//**********************************************************************

package lib

import (
  "context"
  "os"
  "os/exec"
  "runtime/debug"
  "testing"
  "time"
)

// appendEq: src in BaseEnv mit Stdlib (iota, last).
func appendEq(t *testing.T, src, want string) {
  t.Helper()
  env := BaseEnv()
  if err := LoadStdlib(env); err != nil {
    t.Fatal(err)
  }
  got, err := sbRun(env, src)
  if err != nil {
    t.Fatalf("%s: %v", src, err)
  }
  if got.String() != want {
    t.Errorf("%s = %s, want %s", src, got, want)
  }
}

func TestAppendVerhalten(t *testing.T) {
  for src, want := range map[string]string{
    `(append)`:                                      "()",
    `(let ((l (list 1 2))) (eq (append l) l))`:      "t",
    `(let ((l (list 1 2))) (eq (append () l) l))`:   "t",
    `(let ((l (list 3))) (eq (cdr (cdr (append (list 1) (list 2) l))) l))`: "t",
    `(let ((a (list 1 2))) (eq (append a ()) a))`:   "()", // nicht-letzte Liste wird kopiert
    `(append (list 1 2) 5)`:                         "(1 2 . 5)",
    `(append () () 5)`:                              "5",
    `(append (list 1) () (list 2 3) (list 4))`:      "(1 2 3 4)",
  } {
    evalEq(t, src, want)
  }
  evalErrText(t, `(let ((r (list 1 2))) (nconc r r) (append r (list 3)))`, "zirkul")
  evalErr(t, `(append (cons 1 2) (list 3))`)
}

const appendKindVar = "GOLISP2_APPEND_KIND"

// TestAppendLangKind: nur im Unterprozess von TestAppendLangeListe. Mit 4 MB
// Stack sprengte das rekursive Append schon 200 000 Elemente.
func TestAppendLangKind(t *testing.T) {
  if os.Getenv(appendKindVar) == "" {
    t.Skip("nur als Unterprozess")
  }
  debug.SetMaxStack(4 << 20)
  appendEq(t, `(length (append (iota 200000) (list 1)))`, "200001")
  appendEq(t, `(length (append (iota 200000) (iota 200000) ()))`, "400000")
  appendEq(t, `(sandbox-eval (make-sandbox) '(length (append (iota 200000) (list 1))))`, "200001")
}

// TestAppendLangeListe: Unterprozess, weil ein Go-Stacküberlauf sonst die
// ganze Suite mitrisse.
func TestAppendLangeListe(t *testing.T) {
  ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
  defer cancel()
  cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestAppendLangKind$")
  cmd.Env = append(os.Environ(), appendKindVar+"=1")
  out, err := cmd.CombinedOutput()
  if err != nil {
    t.Fatalf("%v\n%.600s", err, out)
  }
}

func BenchmarkAppend1000(b *testing.B) {
  l := SliceToCell(make([]*Cell, 1000))
  for i := l; i.Type == LIST; i = i.Cdr {
    i.Car = MakeInt(1)
  }
  tail := List(MakeInt(2))
  b.ReportAllocs()
  for b.Loop() {
    Append(l, tail)
  }
}
