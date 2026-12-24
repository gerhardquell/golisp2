//**********************************************************************
//  lib/stdlib_langelisten_test.go
//  Autor    : Gerhard Quell - gquell@skequell.de
//  CoAutor  : claude-opus-5-6
//  Copyright: 2026 Gerhard Quell - SKEQuell
//  Erstellt : 20261224
//**********************************************************************
// filter, flatten, zip, alist-set, set-nth, %proper-length (0.46.1):
// lange Listen ohne Tiefengrenze, Ergebnisse und Struktur-Teilen wie zuvor,
// Ringlisten enden mit Fehler statt Endlosschleife.
//**********************************************************************

package lib

import "testing"

// listenRinge: r = Ring aus 3 Paaren, ein = Ring aus einem Paar,
// rho = Vorlauf 0 vor r.
const listenRinge = `(define r (list '(a 1) '(b 2) '(c 3))) (nconc r r)
(define ein (list '(a 1))) (rplacd ein ein)
(define rho (cons '(z 0) r)) `

// pruefeFrist: jeder Ausdruck in eigenem Env mit Zeitgrenze (sbFrist).
func pruefeFrist(t *testing.T, faelle map[string]string) {
  t.Helper()
  for src, want := range faelle {
    env := BaseEnv()
    if err := LoadStdlib(env); err != nil {
      t.Fatal(err)
    }
    if _, err := sbRun(env, listenRinge); err != nil {
      t.Fatal(err)
    }
    sbFrist(t, env, src, want)
  }
}

func TestLangeListen(t *testing.T) {
  for src, want := range map[string]string{
    `(length (filter evenp (iota 200000)))`:                                  "100000",
    `(length (remove-if evenp (iota 60000)))`:                                "30000",
    `(length (find-all 1 (make-list 60000 :initial-element 1)))`:             "60000",
    `(length (union '(1) (iota 60000)))`:                                     "60000",
    `(length (set-difference (iota 60000) '(5)))`:                            "59999",
    `(length (flatten (iota 200000)))`:                                       "200000",
    `(length (flatten (mapcar (lambda (i) (list i (list i))) (iota 60000))))`: "120000",
    `(last (zip (iota 200000) (iota 200000)))`:                               "(199999 199999)",
    `(last (set-nth (iota 200000) 199999 'x))`:                               "x",
    `(length (set-nth () 199999 'x))`:                                        "200000",
    `(last (alist-set 'neu 'x (zip (iota 200000) (iota 200000))))`:           "(neu x)",
    `(last (alist-set 59999 'x (zip (iota 60000) (iota 60000))))`:            "(59999 x)",
    `(%proper-length (iota 200000))`:                                         "200000",
  } {
    evalStdlibEq(t, src, want)
  }
}

func TestListenFunktionenVerhalten(t *testing.T) {
  for src, want := range map[string]string{
    // filter: pred einmal je Element, links nach rechts
    `(let ((spur ())) (list (filter (lambda (x) (push x spur) (evenp x)) '(1 2 3 4)) spur))`: "((2 4) (4 3 2 1))",
    `(filter 'evenp '(1 2))`:                   "(2)",
    `(filter evenp ())`:                        "()",
    `(union '(1 2) '(3 2 4 3))`:                "(1 2 3 4 3)",
    `(set-difference '(4 1 2 3 1) '(2))`:       "(4 1 3 1)",
    `(find-all 2 '(1 2 3 4) :test <)`:          "(3 4)",
    `(remove-if-not evenp '(4 1 2))`:           "(4 2)",
    `(set-nth '(1 2) 5 'x)`:                    "(1 2 () () () x)",
    `(set-nth '(1 2) 2 'x)`:                    "(1 2 x)",
    `(set-nth () 0 'x)`:                        "(x)",
    `(set-nth '(1 2 . 3) 1 'x)`:                "(1 x . 3)",
    `(let ((a '(1 2 3))) (eq (cdr a) (cdr (set-nth a 0 9))))`:                        "t",
    `(let ((a (list 1 2 3))) (list (eq (cddr a) (cddr (set-nth a 1 9))) a))`:         "(t (1 2 3))",
    `(let ((a (list '(a 1) '(b 2) '(c 3)))) (list (eq (cddr a) (cddr (alist-set 'b 9 a))) a))`: "(t ((a 1) (b 2) (c 3)))",
    `(alist-set 'b 9 '((a 1) (b 2) (b 3)))`:    "((a 1) (b 9) (b 3))",
    `(alist-set "c" 9 '((a 1) (b 2)))`:         `((a 1) (b 2) ("c" 9))`,
    `(alist-set 'a 9 ())`:                      "((a 9))",
    `(alist-set () 9 '((a 1) ()))`:             "((a 1) (() 9))",
    `(alist-set 'a 9 '((a 1) . 5))`:            "((a 9) . 5)",
    `(zip '(1 2 3) '(a b))`:                    "((1 a) (2 b))",
    `(zip '(1 2 . 3) '(a b))`:                  "((1 a) (2 b))",
    `(zip () 5)`:                               "()",
    `(flatten '(1 (2 () (3 "x")) () ((4))))`:   `(1 2 3 "x" 4)`,
    `(flatten ())`:                             "()",
    `(let ((g '(1 2))) (flatten (list g g (list g))))`: "(1 2 1 2 1 2)", // geteilt ist kein Ring
    `(%proper-length '(1 2 3))`:                "3",
    `(%proper-length ())`:                      "0",
    `(%proper-length '(1 2 . 3))`:              "-1",
    `(%proper-length 5)`:                       "-1",
    `(%proper-length (lambda (x) x))`:          "-1",
    // Ring erlaubt, wo er schon vorher ein Ergebnis gab
    listenRinge + `(zip r '(1 2 3 4))`:                    "(((a 1) 1) ((b 2) 2) ((c 3) 3) ((a 1) 4))",
    listenRinge + `(zip '(1 2) ein)`:                      "((1 (a 1)) (2 (a 1)))",
    listenRinge + `(take 4 (alist-set 'b 9 r))`:           "((a 1) (b 9) (c 3) (a 1))",
    listenRinge + `(take 4 (alist-set 'c 9 rho))`:         "((z 0) (a 1) (b 2) (c 9))",
    listenRinge + `(mapcar car (take 4 (set-nth r 1 '(x))))`: "(a x c a)",
  } {
    evalStdlibEq(t, src, want)
  }
}

// Tiefe über car bleibt rekursiv, aber nicht enger als vor 0.46.1.
func TestFlattenTiefe(t *testing.T) {
  evalStdlibEq(t, `(defun tief (n a) (if (= n 0) a (tief (- n 1) (list a))))
    (flatten (tief 45000 1))`, "(1)")
}

func TestListenFunktionenFehler(t *testing.T) {
  pruefeFrist(t, map[string]string{
    `(filter evenp '(2 4 . 6))`:         "",
    `(filter evenp 5)`:                  "",
    `(filter evenp (vector 2))`:         "",
    `(flatten '(1 2 . 3))`:              "",
    `(flatten '(1 (2 . 3)))`:            "",
    `(flatten 5)`:                       "",
    `(zip '(1 2 . 3) '(1 2 3))`:         "",
    `(zip '(1 . 2) '(1 . 2))`:           "",
    `(zip 5 5)`:                         "",
    `(alist-set 'x 1 '((a 1) . 5))`:     "",
    `(alist-set 'x 1 5)`:                "",
    `(set-nth '(1 2 . 3) 2 'x)`:         "",
    `(set-nth 5 0 'x)`:                  "",
    `(set-nth '(1) 'a 'x)`:              "",
  })
}

// Endlosrekursion über pred bzw. sehr tiefe Listen: Fehler, kein Prozessabbruch.
func TestListenFunktionenTiefe(t *testing.T) {
  grenze := "maximum recursion depth exceeded"
  pruefeFrist(t, map[string]string{
    `(defun rek (x) (filter (lambda (y) (rek y)) (list x))) (rek 1)`:                           grenze,
    `(define l 1) (dotimes (i 200000) (set! l (list l))) (flatten l)`:                           grenze,
  })
}

func TestListenFunktionenRing(t *testing.T) {
  zirkulaer := func(name string) string { return name + ": zirkuläre Liste" }
  pruefeFrist(t, map[string]string{
    `(filter identity r)`:           zirkulaer("filter"),
    `(filter identity ein)`:         zirkulaer("filter"),
    `(remove-if null rho)`:          zirkulaer("filter"),
    `(set-difference r '(1))`:       zirkulaer("filter"),
    `(flatten r)`:                   zirkulaer("flatten"),
    `(flatten ein)`:                 zirkulaer("flatten"),
    `(flatten (list 1 rho))`:        zirkulaer("flatten"),
    // Ring über car, breit: ohne Pfadprüfung füllte er den Speicher
    `(let ((l (iota 100000))) (rplaca l l) (flatten l))`:                          zirkulaer("flatten"),
    `(let ((l (iota 100000))) (rplaca (%last-cons l) (list 1 (cdr l))) (flatten l))`: zirkulaer("flatten"),
    `(zip r r)`:                     zirkulaer("zip"),
    `(zip ein rho)`:                 zirkulaer("zip"),
    `(alist-set 'x 1 r)`:            zirkulaer("alist-set"),
    `(alist-set 'x 1 ein)`:          zirkulaer("alist-set"),
    `(alist-set 'x 1 rho)`:          zirkulaer("alist-set"),
    `(set-nth '(1 2) -1 'x)`:        "set-nth: nicht-negative Ganzzahl erwartet, got -1",
    `(set-nth '(1 2) 0.5 'x)`:       "set-nth: ganze Zahl erwartet, got 0.5",
    `(error "~a" (%proper-length r))`:   "-1",
    `(error "~a" (%proper-length ein))`: "-1",
    `(error "~a" (%proper-length rho))`: "-1",
    `(defstruct p x) (error "~a" (let ((p (make-p :x 1))) (rplacd (cdr p) p) (type-of p)))`: "cons",
  })
}
