//**********************************************************************
//  lib/postgres_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5.5
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261118
//**********************************************************************
// Postgres gegen eine lokale Test-DB: Verbindungs-String aus
// GOLISP2_PG_TEST (z. B. "dbname=golisp2lernen_test sslmode=disable"),
// ohne Variable übersprungen. Nur SELECTs, nichts Dauerhaftes.
//**********************************************************************

package lib

import (
  "context"
  "fmt"
  "os"
  "testing"
  "time"
)

func pgTestEnv(t *testing.T) *Env {
  t.Helper()
  dsn := os.Getenv("GOLISP2_PG_TEST")
  if dsn == "" {
    t.Skip("GOLISP2_PG_TEST nicht gesetzt")
  }
  env := sbEnv(t, "(make-sandbox :zeitlimit 1 :erlaube '(pg-connect pg-query pg-close))")
  if _, err := sbRun(env, fmt.Sprintf("(define dsn %q) (define db (pg-connect dsn))", dsn)); err != nil {
    t.Fatalf("pg-connect: %v", err)
  }
  t.Cleanup(func() { _, _ = sbRun(env, "(pg-close db)") })
  return env
}

// Ganzzahlen kommen exakt zurück und gehen als int64 an den Treiber.
func TestPgZahlen(t *testing.T) {
  env := pgTestEnv(t)
  sbWant(t, env, `(pg-query db "select 7::int2 as a, 70000::int4 as b, 9007199254740993::int8 as c, 1.5::float8 as f")`,
    "(((a . 7) (b . 70000) (c . 9007199254740993) (f . 1.5)))")
  sbWant(t, env, `(let ((z (car (pg-query db "select 9007199254740993::int8 as c, 1.5::float8 as f"))))
                    (list (integerp (cdr (assoc 'c z))) (floatp (cdr (assoc 'f z)))))`, "(t t)")
  sbWant(t, env, `(pg-query db "select $1::int8 + 0 as c, $2::float8 as f" 9007199254740993 2.5)`,
    "(((c . 9007199254740993) (f . 2.5)))")
}

// Abbruch-Kontext mit Frist: pg-query kehrt nach der Frist zurück,
// mit dem Fehler von cancelledErr statt der Treibermeldung.
func TestPgQueryAbbruch(t *testing.T) {
  env := pgTestEnv(t)
  for _, name := range []string{"pg-query", "pg-exec"} {
    ctx, cancel := context.WithTimeout(context.Background(), time.Second)
    form, err := Read(`(` + name + ` db "select pg_sleep(5)")`)
    if err != nil {
      t.Fatal(err)
    }
    start := time.Now()
    _, err = evalWithCtx(form, env, evalCtx{run: &runState{ctx: ctx}})
    d := time.Since(start)
    cancel()
    t.Logf("%s mit Frist 1 s: Abbruch nach %v", name, d)
    if err == nil || err.Error() != cancelledErr().Error() {
      t.Errorf("%s: Fehler %v, want %v", name, err, cancelledErr())
    }
    if d > 3*time.Second {
      t.Errorf("%s: Abbruch erst nach %v", name, d)
    }
  }
}

// In der Sandbox: Zeitlimit greift, und das Statement läuft auf dem
// Server nicht weiter.
func TestPgSandboxZeitlimit(t *testing.T) {
  env := pgTestEnv(t)
  start := time.Now()
  _, err := sbRun(env, `(sandbox-eval sb (list 'let (list (list 'c (list 'pg-connect dsn)))
                          '(pg-query c "select pg_sleep(5) /* golisp2-sbtest */")))`)
  d := time.Since(start)
  t.Logf("sandbox-eval :zeitlimit 1: Abbruch nach %v", d)
  if err == nil || err.Error() != "sandbox: Zeitlimit 1 s überschritten" {
    t.Errorf("Fehler %v", err)
  }
  if d > 3*time.Second {
    t.Errorf("Abbruch erst nach %v", d)
  }
  // Treiber-Cancel braucht einen Moment bis zum Server.
  for i := 0; ; i++ {
    res, err := sbRun(env, `(pg-query db "select count(*) as n from pg_stat_activity
                              where state = 'active' and query like '%golisp2-sbtest */'")`)
    if err != nil {
      t.Fatal(err)
    }
    if res.String() == "(((n . 0)))" {
      break
    }
    if i == 20 {
      t.Fatalf("Statement läuft auf dem Server weiter: %s", res)
    }
    time.Sleep(100 * time.Millisecond)
  }
}

// Ohne DB: eine normale Liste ist keine Verbindung. Mit DB: das Handle
// ist FOREIGN.
func TestPgConnectionIstForeign(t *testing.T) {
  for name, err := range map[string]error{
    "pg-query": second(fnPgQuery([]*Cell{keinHandle, MakeStr("select 1")}, evalCtx{})),
    "pg-exec":  second(fnPgExec([]*Cell{keinHandle, MakeStr("select 1")}, evalCtx{})),
    "pg-close": second(fnPgClose([]*Cell{keinHandle})),
  } {
    if err == nil || err.Error() != name+": not a postgres connection" {
      t.Errorf("%s mit Liste: err = %v", name, err)
    }
  }
  dsn := os.Getenv("GOLISP2_PG_TEST")
  if dsn == "" {
    t.Skip("GOLISP2_PG_TEST nicht gesetzt")
  }
  conn, err := fnPgConnect([]*Cell{MakeStr(dsn)})
  if err != nil {
    t.Fatalf("pg-connect: %v", err)
  }
  t.Cleanup(func() { _, _ = fnPgClose([]*Cell{conn}) })
  pruefeHandle(t, conn, "pg-connection")
}

func second(_ *Cell, err error) error { return err }

// json/jsonb-Spalten kommen über JSONToCell als Hash-Tabelle/Liste;
// SQL-NULL bleibt (), ::text und jsonb[] bleiben Text.
func TestPgJSONLesen(t *testing.T) {
  env := pgTestEnv(t)
  if _, err := sbRun(env, `(define z (car (pg-query db "select '{\"a\":1,\"b\":[1,2],\"t\":true,\"f\":false,\"n\":null}'::jsonb as d,
                null::jsonb as s, '[1, {\"k\":\"v\"}]'::json as j, '{\"a\":1}'::jsonb::text as x,
                array['{\"a\":1}'::jsonb] as arr")))
              (define d (cdr (assoc 'd z)))`); err != nil {
    t.Fatal(err)
  }
  sbWant(t, env, `(list (hash-table-p d) (gethash "a" d) (gethash "b" d) (gethash "t" d) (gethash "f" d) (gethash "n" d))`,
    "(t 1 (1 2) t () :null)")
  sbWant(t, env, `(cdr (assoc 's z))`, "()")
  sbWant(t, env, `(let ((j (cdr (assoc 'j z)))) (list (car j) (gethash "k" (cadr j))))`, `(1 "v")`)
  sbWant(t, env, `(cdr (assoc 'x z))`, `"{\"a\": 1}"`)
  sbWant(t, env, `(cdr (assoc 'arr z))`, `"{\"{\\\"a\\\": 1}\"}"`)
  sbWantErr(t, env, `(pg-query db "select '1e400'::json as d_daten")`,
    `pg-query: Spalte "d_daten": JSONToCell: Zahl 1e400 nicht darstellbar`)
  sbWantErr(t, env, `(pg-query db "select '1e400'::jsonb as d_daten")`, `pg-query: Spalte "d_daten": JSONToCell: Zahl 1`)
}

// Hash-Tabelle als Parameter wird JSON. TEMP-Tabellen gelten je
// Verbindung, deshalb der Pool auf genau eine Verbindung begrenzt.
func TestPgJSONSchreiben(t *testing.T) {
  env := pgTestEnv(t)
  dbCell, err := env.Get("db")
  if err != nil {
    t.Fatal(err)
  }
  conn, _ := asPgConn(dbCell)
  conn.db.SetMaxOpenConns(1)
  if _, err := sbRun(env, `(pg-exec db "create temp table jsonb_test (id int, d jsonb, tx text)")
      (define h (make-hash-table :test 'equal))
      (puthash "titel" h "Alt") (puthash "aktiv" h :false) (puthash "leer" h #()) (puthash "nix" h :null)
      (puthash "liste" h (list 1 2.5 "x"))`); err != nil {
    t.Fatal(err)
  }
  sbWant(t, env, `(pg-exec db "insert into jsonb_test values (7, $1, $2)" h h)`, "1")
  sbWant(t, env, `(pg-query db "select d::text as d, tx from jsonb_test")`,
    `(((d . "{\"nix\": null, \"leer\": [], \"aktiv\": false, \"liste\": [1, 2.5, \"x\"], \"titel\": \"Alt\"}") (tx . "{\"aktiv\":false,\"leer\":[],\"liste\":[1,2.5,\"x\"],\"nix\":null,\"titel\":\"Alt\"}")))`)
  sbWant(t, env, `(let ((d (cdr (assoc 'd (car (pg-query db "select d from jsonb_test"))))))
                    (list (gethash "titel" d) (gethash "aktiv" d) (gethash "leer" d) (gethash "liste" d)))`,
    `("Alt" () () (1 2.5 "x"))`)
  sbWant(t, env, `(let ((u (make-hash-table :test 'equal)))
                    (puthash "titel" u "Neu")
                    (pg-exec db "update jsonb_test set d = d || $1::jsonb where id = $2" u 7))`, "1")
  sbWant(t, env, `(pg-query db "select d->>'titel' as titel, d->>'nix' as nix from jsonb_test")`,
    `(((titel . "Neu") (nix)))`)
  sbWant(t, env, `(gethash "a" (cdr (assoc 'r (car (pg-query db "select $1::jsonb as r"
                    (let ((u (make-hash-table))) (puthash 'a u 1) u))))))`, "1")
  sbWantErr(t, env, `(begin (puthash "aktiv" h ()) (pg-exec db "insert into jsonb_test values (8, $1)" h))`,
    `pg-exec: () unter "aktiv" ist mehrdeutig: :false, :null oder #() einsetzen`)
  sbWant(t, env, `(pg-query db "select count(*) as n from jsonb_test")`, "(((n . 1)))")
}

// Ohne DB: nur eine Hash-Tabelle wird JSON, alles andere wie bisher.
func TestPgParams(t *testing.T) {
  h, err := evalStr(`(let ((h (make-hash-table :test 'equal))) (puthash "a" h (vector 1 :false)) (puthash "b" h (make-hash-table)) h)`)
  if err != nil {
    t.Fatal(err)
  }
  liste := SliceToCell([]*Cell{MakeInt(1), MakeInt(2)})
  params, err := pgParams("pg-exec", []*Cell{keinHandle, MakeStr("q"), h, MakeInt(3), liste, MakeNil()})
  if err != nil {
    t.Fatal(err)
  }
  want := []interface{}{`{"a":[1,false],"b":{}}`, int64(3), "(1 2)", nil}
  if fmt.Sprintf("%#v", params) != fmt.Sprintf("%#v", want) {
    t.Errorf("params = %#v, want %#v", params, want)
  }
}

// Ohne DB: () irgendwo in der Hash-Tabelle ist ein Fehler mit Pfad.
func TestPgParamsMehrdeutig(t *testing.T) {
  const neu = `(let ((h (make-hash-table :test 'equal))) `
  for _, tc := range []struct{ src, pfad string }{
    {neu + `(puthash "aktiv" h ()) h)`, "aktiv"},
    {neu + `(puthash "adresse" h (let ((a (make-hash-table :test 'equal))) (puthash "liste" a (list 1 2 () 3)) a)) h)`, "adresse.liste[2]"},
    {neu + `(puthash "v" h (vector 1 (list (vector ())))) h)`, "v[1][0][0]"},
    {neu + `(puthash "b" h ()) (puthash "a" h (list ())) (puthash 'c h ()) h)`, "a[0]"},
    {neu + `(puthash "x" h (list 1 :false :null #() (make-hash-table) (list ()))) h)`, "x[5][0]"},
  } {
    h, err := evalStr(tc.src)
    if err != nil {
      t.Fatal(err)
    }
    want := `pg-query: () unter "` + tc.pfad + `" ist mehrdeutig: :false, :null oder #() einsetzen`
    for i := 0; i < 20; i++ { // Map-Reihenfolge: der Pfad muss stabil sein
      _, err = pgParams("pg-query", []*Cell{keinHandle, MakeStr("q"), h})
      if err == nil || err.Error() != want {
        t.Fatalf("%s: err = %v, want %s", tc.src, err, want)
      }
    }
  }
}

// Ohne DB: ein Go-nil als letztes Cdr ist wie in CellToJSON das Listenende.
func TestPgParamsCdrNil(t *testing.T) {
  h, err := evalStr(`(make-hash-table :test 'equal)`)
  if err != nil {
    t.Fatal(err)
  }
  h.Ht.putStr("l", &Cell{Type: LIST, Car: MakeInt(1)})
  if p, err := pgParams("pg-exec", []*Cell{keinHandle, MakeStr("q"), h}); err != nil || p[0] != `{"l":[1]}` {
    t.Errorf("Cdr nil: %v, %v", p, err)
  }
}

// Ohne DB: Ringe meldet CellToJSON, bevor nach () gesucht wird; geteilte
// Teillisten gehen.
func TestPgParamsRing(t *testing.T) {
  for _, tc := range jsonRingFaelle {
    h, err := evalStr(tc.src)
    if err != nil {
      t.Fatal(err)
    }
    mitFrist(tc.src, func() { _, err = pgParams("pg-exec", []*Cell{keinHandle, MakeStr("q"), h}) })
    if err == nil || err.Error() != "pg-exec: "+tc.want {
      t.Errorf("%s: err = %v, want pg-exec: %s", tc.src, err, tc.want)
    }
  }
  h, err := evalStr(`(let ((h (make-hash-table :test 'equal)) (a (list 1))) (puthash "a" h (list a a)) h)`)
  if err != nil {
    t.Fatal(err)
  }
  if p, err := pgParams("pg-exec", []*Cell{keinHandle, MakeStr("q"), h}); err != nil || p[0] != `{"a":[[1],[1]]}` {
    t.Errorf("geteilte Liste: %v, %v", p, err)
  }
}
