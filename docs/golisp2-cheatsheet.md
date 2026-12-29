# GoLisp2 — Cheatsheet + Semantik-Überblick (Mensch-Referenz)

> **Ziel:** Ausführliche Referenz für Menschen, die GoLisp2-Code schreiben oder
> verstehen wollen. Kompakte KI-Version: `src/embed/ki-referenz.md`.
> **Stand:** 20260827 · **Quelle:** `src/lib/eval_core.go`,
> `src/lib/primitives.go`, `src/embed/stdlib.lisp`, `docs/lisp-semantik.md`.

---

## Inhaltsverzeichnis

1. [Eval-Reihenfolge](#1-eval-reihenfolge)
2. [Spezialformen](#2-spezialformen)
3. [Primitiven](#3-primitiven)
4. [Stdlib](#4-stdlib)
5. [Wahrheitswerte und Gleichheit](#5-wahrheitswerte-und-gleichheit)
6. [Makros und Quasiquote](#6-makros-und-quasiquote)
7. [Fehlerhandling](#7-fehlerhandling)
8. [Closures, TCO, Environment](#8-closures-tco-environment)
9. [Gotchas und CL-Abweichungen](#9-gotchas-und-cl-abweichungen)
10. [Schwächen (bewusst)](#10-schwächen-bewusst)
11. [Schnell-Lookup-Tabelle](#11-schnell-lookup-tabelle)

---

## 1. Eval-Reihenfolge

GoLisp2 wertet einen Ausdruck `expr` in Umgebung `env` aus:

1. **ATOM** → Wert aus `env` nachschlagen (unbekannt → Fehler)
2. **LIST** → `car` prüfen:
   - **Spezialform** (in `eval_core.go` per `case` dispatchen) → direkt ausführen,
     Argumente **nicht** automatisch auswerten
   - **MACRO** → expandieren, Ergebnis neu evaluieren
   - **FUNC/LAMBDA** → Argumente auswerten, `apply`

Tail-Calls (`if`, `begin`/`progn`/`locally`, `and`, `or`, `let`, `let*`,
`destructuring-bind`, `cond`, `case`, Rumpf von `flet`, `labels`, `macrolet`, `symbol-macrolet`, `multiple-value-bind`;
`funcall`/`apply`, wenn sie selbst in Tail-Position stehen und das Ziel eine Lambda ist)
setzen `expr`/`env` und machen `continue`
im `for {}-Loop` — **kein neuer Stack-Frame**, O(1) Stack bei beliebig tiefer
Tail-Rekursion.

**Beispiel — TCO:**
```lisp
(defun sum-acc (n acc)
  (if (= n 0) acc (sum-acc (- n 1) (+ acc n))))

(sum-acc 1000000 0)   ; → 500000500000, kein Stack-Overflow
```

---

## 2. Spezialformen

GoLisp2 hat **55 Spezialformen** (alle in `src/lib/eval_core.go` dispatchend) —
plus `dotimes` und `dolist` als Stdlib-Makros.
Wichtige:

### Definitionen und Bindungen

```lisp
(define sym val)                  ; Variable definieren (global/lokal)
(set! a 1 b 2)                    ; wie setq (→ 2), aber ungebunden = Fehler
(setq a 1 b 2)                    ; paarweise setzen, liefert letzten Wert
(setq* s1 v1 s2 v2 ...)           ; Sequentiell setzen
(psetq s1 v1 s2 v2 ...)           ; Parallel setzen

(defun f (params) body...)        ; Funktion definieren
(defmacro m (params) body...)     ; Makro definieren
(defmain (args) body...)          ; Skript-Einstieg: nur als Hauptprogramm, Rückgabe = Exit-Code
(lambda (params) body...)         ; Closure erzeugen

(let ((x 1) (y 2) ...) body...)   ; Parallel binden
(let* ((x 1) (y (+ x 1)) ...)     ; Sequentiell binden (Stdlib)
(destructuring-bind ((a b) c &key (d 4)) '((1 2) 3 :d 5) body...)
                                  ; Liste zerlegen wie CL (verschachtelt, &optional/&rest/&key, Punktpaar);
                                  ; falsche Anzahl = Fehler, Muster nur an Pflichtstellen

(macrolet ((m (p) body)) ...)     ; Lokale Makros (nicht-rekursiv)
(symbol-macrolet ((s exp)) ...)   ; Lokale Symbol-Makros
(flet ((f (p) body)) ...)         ; Lokale Funktionen (nicht-rekursiv)
(labels ((f (p) body)) ...)       ; Lokale Funktionen (rekursiv, gegenseitig)

(eval-when (situation) body...)   ; Situationssteuerung
(progv (syms) (vals) body...)     ; Dynamisches Binding (wie CL)
```

### Kontrollfluss

```lisp
(if cond then)                    ; Ein-Zweig
(if cond then else)              ; Zwei-Zweige

(cond
  (test1 result1)
  (test2 result2)
  (else default))                 ; else oder t = Default-Fall

(case key
  ((a b) 1)                       ; Mehrfach-Match
  ((c)   2)
  (else  3))                      ; → 1 für key=a oder key=b

(when test body...)               ; → nil wenn test falsy
(unless test body...)             ; → nil wenn test truthy

(and a b c)                       ; Kurzschluss, erster Falsch-Wert
(or a b c)                        ; Kurzschluss, erster Wahr-Wert
(not x)                           ; Negation

(begin expr1 expr2 expr3)         ; Sequenz, letzter Wert
(progn expr1 expr2)               ; Alias für begin
(prog1 first rest...)             ; Liefert first
(prog2 first second rest...)      ; Liefert second

(while test body...)              ; Schleife
(do ((i 0 (+ i 1)) (s 0 (+ s i))) ; Scheme-Iteration
    ((= i 5) s)                   ; → 10 (0+1+2+3+4)
  body...)

(do* ((i 0 (+ i 1))              ; Wie do, aber sequentiell (let*-Semantik)
      (j (+ i 1) (+ j 1)))
    ((= i 5) j))

(dotimes (var n) body...)         ; Zählschleife (Stdlib)
(dolist (var lst) body...)        ; Listeniteration (Stdlib)
                                  ; beide in (block nil …): (return x) beendet sie

(block name body...)              ; Named-Block (lexikalisch)
(return-from name value)          ; Nicht-lokaler Ausstieg
(return value)                    ; = (return-from nil value)

(tagbody                          ; Sprung-Marken
  start
  (set! x (+ x 1))
  (if (< x 10) (go start))       ; Sprung zu start
  x)

(catch 'tag body...)              ; Dynamic catch (tag wird EVALUIERT, eql)
(throw 'tag value)                ; Dynamic throw
(trap expr (lambda (e) ...))      ; Einfacher catch, e = "msg" (String)
(unwind-protect                   ; Cleanup IMMER, auch bei Fehler
  protected-expr
  cleanup-expr1 cleanup-expr2)

(eval form)                       ; Globales Eval (in Env.Root())
(load "file.lisp")                ; Datei laden: Projekt, dann Library-Orte (⚠️ siehe §9)
```

### Multiple Values

```lisp
(values 1 2 3)                    ; Liefert nur ersten Wert weiter!
(multiple-value-list (values 1 2 3))  ; → (1 2 3)
(multiple-value-bind (a b c) (values 1 2 3)
  (+ a b c))                      ; → 6
(multiple-value-call #'+ (values 1 2) (values 3 4))  ; → 10
(multiple-value-prog1 (values 1 2) (print "side"))     ; → 1, dann side-effect
(multiple-value-setq (a b) (values 1 2))               ; a=1, b=2
(nth-value 1 (values 10 20 30))   ; → 20 (0-basiert)
```

### Deklarationen und Introspektion

```lisp
(the type form)                   ; Typ-Deklaration (Typ wird ignoriert!)
(declare (type int x))            ; Deklaration (No-op)
(macroexpand form)                ; Makro expandieren, bis kein Makroaufruf bleibt
(macroexpand-1 form)              ; genau eine Stufe; beide → (values form expandiert-p)
(macroexpand-all form)            ; Komplett expandieren
(bound? sym)                      ; → t wenn gebunden (auch lexikalisch), sonst nil
(boundp 'sym)                     ; → t bei globalem/dynamischem Wert (CL); Lisp-1: (boundp 'car) → t
(makunbound sym)                  ; Bindung entfernen
(function fn)                     ; Function-Literal (#' reader-sugar)
(exec "shell-cmd")                ; Shell-Kommando ausführen
(parfunc name [:timeout N] e1 ...) ; bindet name an Ergebnisliste; :timeout in s
                                  ; Zweig scheitert → (:error "text") an der Stelle, Zeit um → ()
(documentation 'f 'function)      ; Docstring (nur Lisp-Definitionen)
```

### Quasiquote

```lisp
`(a b c)                          ; Reines Quote
`(a ,x c)                         ; Unquote
`(a ,@xs c)                       ; Unquote-Splice
```

---

## 3. Primitiven

GoLisp2 hat **~150 eingebaute Funktionen** (Type `FUNC`), registriert in
`BaseEnv()` (`src/lib/primitives.go`). Vollständige Liste: `(env-symbols)`.

### Arithmetik
Zwei Zahlarten: Ganzzahl (`int64`) und Float (`float64`). `42` ist eine
Ganzzahl, `42.0` ein Float. Details: `docs/lisp-semantik.md`, Abschnitt „Zahlen“.
```lisp
(+ 1 2 3)                         ; → 6
(+ 1 2.5)                         ; → 3.5   ein Float dabei → Float
(* 1.5 2)                         ; → 3.0   Float druckt immer mit Punkt
(- 10 3 2)                        ; → 5
(* 2 3 4)                         ; → 24
(/ 6 2)                           ; → 3     teilbar → Ganzzahl
(/ 7 2)                           ; → 3.5   sonst Float (kein Bruch-Typ)
(/ 5)                              ; → 0.2   (/ x) ≡ (/ 1 x)
(* 99999999999 99999999999)       ; Fehler "*: Ganzzahl-Überlauf" (kein Bignum)
(mod 10 3)                        ; → 1
(remainder 10 3)                  ; → 1 (wie rem: Richtung Null)
(abs -5)                          ; → 5
(floor 3.7)                       ; → 3     floor/ceiling/truncate/round → Ganzzahl
(sqrt 16)                         ; → 4.0   sqrt/exp/log → immer Float
(expt 2 10)                       ; → 1024; (expt 2 0.5) → 1.4142135623730951
(float 3)                         ; → 3.0   Ganzzahl → Float
(integerp 3) (floatp 3.0)         ; → t t   Zahlart prüfen
(random 10)                       ; → Ganzzahl in [0,10)
(random 1.0)                      ; → Float in [0,1)
(random)                          ; → Float in [0,1)
(values 1 2 3)                    ; Multi-Values
```
Index und Anzahl müssen Ganzzahlen sein: `(nth 2.0 l)` ist ein Fehler,
`(nth (floor x) l)` geht.

### Vergleiche
```lisp
(= 5 5)                           ; Zahlen-Vergleich nach Wert: (= 1 1.0) → t
(eql 1 1.0)                       ; → () eql/equal? verlangen gleiche Zahlart
(/= 1 2 3)                        ; ungleich: t, wenn paarweise verschieden
(< 3 5) (> 5 3) (>= 5 5) (<= 3 5)
(equal? "a" "a")                  ; Strukturell (für Listen, Strings, Zahlen gleicher Zahlart)
(eq 'foo 'foo)                    ; Pointer-Identität (⚠️ für Zahlen immer ())
(eq? (list) (list))               ; t (Singleton-Nil)
```

### Listen (klassische 7)
```lisp
(cons 'a '(b c))                  ; → (a b c)
(car '(a b c))                    ; → a
(cdr '(a b c))                    ; → (b c)
(list 1 2 3)                      ; → (1 2 3)
(append '(1 2) '(3 4))            ; → (1 2 3 4)
(atom 'foo)                       ; → t
(null '())                        ; → t
```

### Typ-Prädikate
```lisp
(string? "a") (number? 42) (list? '(1))
(symbol? 'foo) (atom? 'foo) (null? '())
(type-of x)                       ; Typ als Symbol: integer, string, character, cons, Struct-Name …
(typep x 'typ)                    ; Typprüfung inkl. (or …), (and …), (not …), (integer lo hi), (satisfies f)
(typecase x (integer …) (otherwise …)) ; Verzweigung nach Typ; etypecase: ohne Treffer Fehler
(check-type x (integer 0 *))      ; Typ zusichern → () oder Fehler
(deftype ziffer () '(integer 0 9)) ; eigener Typname für typep/typecase/check-type
(subtypep 'integer 'number)       ; → t t (Untertyp? sicher?); unentscheidbar → () ()
```

### Symbol-Konstruktion
```lisp
(gensym)                          ; → G000001
(gensym "P")                      ; → P000002
(intern "FOO")                    ; → Symbol foo (downcased)
(symbol-name 'foo)                ; → "foo"
(symbol->string 'foo)             ; → "foo"
```

### Ausgabe
```lisp
(print "hallo")                   ; unreadable, kein newline
(println "hallo")                 ; + newline
(read-line)                      ; eine Zeile von stdin lesen (EOF: Fehler)
(warn "Achtung")                  ; nach stderr
```

### Fehler und Apply
```lisp
(error "Nachricht")               ; wirft Fehler (Text unverändert, ~ literal)
(error "n=~a zu groß" n)          ; mit Argumenten: formatiert wie (format nil …)
(trap expr (lambda (e) ...))      ; fängt, e = Message-String
(trap expr (lambda (e ort) ...))  ; zwei Parameter: ort = Fehlerort + Aufrufkette als Text
; Condition-lite: strukturierte Fehler mit Typ + Slots
(define-condition file-error (io-error) (path))
(signal 'file-error :path "x.lisp")        ; unwindet immer (CL-Abweichung!)
(handler-case (load "x.lisp")
  (file-error (e) (file-error-path e))     ; Reader automatisch
  (io-error  (e) "io allgemein"))          ; matcht Subtypen
(apply + '(1 2 3))               ; → 6
(funcall + 1 2 3)                 ; → 6
(mapcar #'car '((1 2) (3 4)))     ; → (1 3) — Primitiv, first-class:
(funcall mapcar #'car '((1 2)))   ; → (1)   ✓ funcall/apply möglich
(mapcar '+ '(1 2 3) '(10 20))     ; → (11 22) mehrere Listen, Ende bei der kürzesten
(exit 0)                          ; Prozess sofort beenden mit Code
                                  ; (kein Cleanup — Vorsicht im SWANK-Daemon!)
```

### Zeit/Memory
```lisp
(sleep 1000)                      ; Milliseconds
(memstats)                        ; Go-Runtime-Stats
(get-universal-time)              ; Sekunden seit 1900-01-01 (CL)
```

### sigoREST (KI-Anbindung)
```lisp
(sigo "prompt")                   ; KI-Call, Default-Modell zai-glm53-f (GOLISP_SIGO_MODEL)
(sigo* "prompt" "modell")         ; → Hash: text, Tokens, cost-usd, elapsed …
(sigo-models)                     ; Verfügbare Modelle
(sigo-host)                       ; Aktueller Host
```
Ohne Angabe schickt golisp2 `temperature` 0.2 (`GOLISP_SIGO_TEMPERATURE`), `0` ist ein
Fehler (sigoREST liest 0 als „nicht gesetzt" → 1.0). `max_tokens` bleibt beim
Modell-Maximum. Viele Calls parallel, aber begrenzt: `pool-map`. Details: `docs/sigo.md`.

### Sandbox (KI-Code, seit 0.34.0)
```lisp
(define sb (make-sandbox))                 ; :zeitlimit sek (Default 10), :erlaube '(getenv …)
(sandbox-eval sb (sigo "schreibe defun …")) ; String: alle Formen, Wert der letzten
(sandbox-eval sb '(fib 10))                ; Definitionen bleiben in sb
(sandbox-eval sb '(system "ls"))           ; ERR: sandbox: system nicht erlaubt (freigeben mit :erlaube)
```
Gesperrt: `system`, `exec`, `load`, Datei schreiben, `getenv`, `exit`, Dienste (`pg-*`, `http-*` …).
Erlaubt: Rechnen, Listen, Strings, stdlib, Ausgabe, Goroutinen, Datei lesen (nur reguläre Dateien). `sigo` nur per `:erlaube`; `make-sandbox`/`sandbox-eval` nie.
Details: `docs/lisp-semantik.md`, Abschnitt „Sandbox“.

### Goroutinen und Concurrency
```lisp
(define c (chan-make 10))         ; Channel erstellen
(chan-send c "msg")               ; Senden (blockiert; geschlossen -> Fehler)
(chan-recv c)                     ; Empfangen -> (values x t); geschlossen+leer -> (values nil nil)
(chan-recv c :timeout 0.5)        ; wie oben, nach 0.5 s -> (values nil nil)
(chan-try-recv c)                 ; nie blockierend -> (values x t) / (values nil nil)
(chan-try-send c "msg")           ; t gesendet / nil (Puffer voll)
(chan-close c)                    ; schliessen -> t; zweites Mal Fehler
(chan-closed? c)                  ; t nur wenn geschlossen UND leer
(chan-select (list c1 c2) :timeout 1)  ; -> (values x t i) / (values nil nil nil)
(define r (spawn (lambda () (+ 1 2))))  ; sofort Ergebnis-Channel
(chan-recv r)                     ; -> (:ok 3) bzw. (:error "text")
(pool-map 4 fn zellen)            ; wie mapcar, max. 4 gleichzeitig; Fehler → (:error "text") an der Stelle
(define l (lock-make))            ; Mutex
```
`:timeout` ist in **Sekunden** (Bruchteile ok), `(sleep ms)` in Millisekunden.

### File I/O
```lisp
(file-write "f.txt" "inhalt")     ; Schreiben
(file-append "f.txt" "mehr")      ; Anhängen
(file-read "f.txt")               ; Lesen
(file-exists? "f.txt")            ; → t ()
(file-delete "f.txt")             ; Löschen
(set-working-directory "./projekt") ; Arbeitsverzeichnis setzen
(get-working-directory)            ; → Pfad oder ()
(get-file-path "f.txt")           ; Gefundener Pfad, gesucht wie load (auch Library-Orte)
(file-read "sys-stdin")           ; stdin bis EOF
(file-write "sys-stdout" "x")     ; stdout (SWANK-sichtbar)
(file-write "sys-stderr" "x")     ; stderr
(gets)                            ; Zeile von stdin
(slurp)                           ; stdin bis EOF
(err-write "text")                ; auf stderr schreiben
```

### Große Dateien (zeilenweise, ohne sie zu laden)
```lisp
(find-bigfile "^#" "f.txt")              ; → ((12 "# …") …), () ohne Treffer (braucht rg)
(find-bigfile "^#" "f.txt" :aus "t.txt") ; Trefferzeilen in Datei → Anzahl
(sort-bigfile "f.csv" "s.csv" :art :zahl :feld 2)   ; :art :text :zahl :datum, :trenner ";"
(merge-bigfiles '("a.csv" "b.csv") "ab.csv" :absteigend t) ; Eingaben müssen sortiert sein
(insert-bigfile "f.txt" "f.txt" 0 "Kopf")  ; Text nach Zeile n, 0 = ganz vorn
(delete-bigfile "f.txt" "f.txt" '(12 97))  ; → Anzahl; auch 12 oder :dubletten
```
Ein- und Ausgabe dürfen dieselbe Datei sein, das Ziel wird erst nach Erfolg ersetzt.
Byte-Ordnung: Großbuchstaben vor kleinen, Umlaute hinter z. `:zahl` nur mit Punkt
(`1,5` → Fehler mit Zeile), `:datum` nur `TT.MM.JJJJ`. Sortieren und Mischen brauchen GNU `sort`.

### C-Formatierung (printf-Familie)
```lisp
(printf "%5d %s %.2f" 42 "x" 3.14159)  ; auf stdout
(sprintf "%05d" 42)                    ; → "00042"
(fprintf "sys-stderr" "err:%s" "x")    ; auf stderr / Datei (append)
(sscanf "x=7,y=8" "x=%d,y=%d")         ; → (7 8)
; Kern-Set: %d %i %s %f %e %x %o %c %%, Flags - 0 +, width, .precision (%g: Fehler)
; Rundung: half-to-even (Go), nicht half-up (C) — %.2f von 2.25 → "2.2"
```

### CLOS-light (generische Funktionen)
```lisp
(defgeneric fläche (x))
(defmethod fläche ((x kreis))    (* 3.14 (* (kreis-radius x) (kreis-radius x))))
(defmethod fläche ((x rechteck)) (* (rechteck-a x) (rechteck-b x)))
(defmethod fläche ((x t))        -1)     ; t = Default
(fläche (make-kreis :radius 2))          ; Single-Dispatch auf Struct-Tag
; Extra-Params: (defmethod skaliere ((x kreis) f) ...)
(defclass schiff (name (energie 100)))   ; Objekt mit Identität (Hashtabelle)
(define s (make-schiff :name "Beagle"))
(decf (schiff-energie s) 30)             ; ändert s in place, alle Aliase sehen es
(defmethod fläche ((x schiff)) 0)        ; Dispatch auf Klasse
(type-of s)  ; → schiff   s ; → #<schiff>
; Kein: Vererbung, call-next-method, :before/:after, Auto-Lock (→ lock)
```

### CLI & Environment
```lisp
(argv)                ; → ("/pfad/golisp2" "skript.lisp" "arg1" ...)
; Kommandozeile: golisp2 --version  →  golisp2 <version> (<commit>, <datum>[, dirty])
; golisp2 -e '(+ 1 2)' → 3; Wert nur, wenn die Form nichts selbst ausgibt:
; golisp2 -e '(println 1)' → einmal 1
(getenv "HOME")       ; → String oder () wenn nicht gesetzt
(environ)             ; → Alist aller Variablen
```

### Shell
```lisp
(system "ls -la")                 ; Shell-Kommando
(file-stat "f.txt")               ; Datei-Info
```

### Strings
```lisp
(string-length "abc")             ; → 3
(string-append "a" "b" "c")       ; → "abc"
(substring "abc" 0 2)             ; → "ab"
(string-upcase "abc")             ; → "ABC"  auch Zeichen/Symbol (#\a → "A")
(string-downcase "ABC")           ; → "abc"
(string->number "42")             ; → 42 (Ganzzahl); "42.0" → 42.0 (Float)
(number->string 42)               ; → "42"
(number->string 1792441863.5)     ; → "1792441863.5" (Festkomma 1e-4 ≤ |x| < 1e16, sonst 1e-05)
(string->list "abc")              ; → (#\a #\b #\c)  Zeichen seit 0.43.0
(list->string (list #\a #\b))     ; → "ab"  nur Zeichen
(char "abc" 1)                    ; → #\b
(char-code #\a) (code-char 97)    ; → 97, #\a
(char= #\a #\a) (char< #\a #\b)   ; Zeichenvergleich (= nur für Zahlen)
(char/= #\a #\b) (char> #\b #\a) (char<= #\a #\a) (char>= #\b #\a)
(char-equal #\a #\A) (char-lessp #\a #\B) ; ohne Groß-/Kleinschreibung
(upper-case-p #\A) (lower-case-p #\a) (both-case-p #\1) ; → t t ()
(alphanumericp #\7) (graphic-char-p #\Space) (standard-char-p #\ä) ; → t t ()
(digit-char 11 16) (char-name #\Space) (name-char "tab") ; → #\B "Space" #\Tab
(string #\a)                      ; → "a"  auch String/Symbol
(character "a") (coerce 'x 'character) ; → #\a #\x
(string= #\a "a")                 ; → t  string=, string< … nehmen Designatoren
(format nil "~c|~s" #\a #\Space)  ; → "a|#\\Space"
(string-replace "abc" "b" "X")    ; → "aXc"
(string-trim "  abc  ")           ; → "abc"
(string-trim "xy" "xxaybyy")      ; → "ayb"  Zeichenmenge (String/Liste/Vektor)
(string-contains "abc" "b")       ; → t
(string= "abc" "abc")             ; → t
(string< "abc" "abd")             ; → 2  (Index der Abweichung, CL) / ()
(sort (list "b" "a") string<)     ; → ("a" "b")   auch > <= >= /=
```

### Reguläre Ausdrücke (Go-RE2, Muster zuerst)
```lisp
(regex-match "^[0-9]+$" "123")    ; → t
(regex-find "[a-z]+" "12abc34")   ; → "abc"; 2. Wert: Gruppen-Liste (() = Gruppe nicht beteiligt)
(regex-find-all "[0-9]+" "a1b22") ; → ("1" "22")
(regex-replace "(\\w+)@(\\w+)" "gq@sk" "$2/$1") ; → "sk/gq"
(regex-split ",\\s*" "a, b,c")     ; → ("a" "b" "c")
```

### Vektoren (eindimensional, O(1)-Zugriff)
```lisp
(define v (make-array 3 :initial-element 0))  ; → #(0 0 0)
(aset v 1 42)                     ; oder (setf (aref v 1) 42)
(aref v 1)                        ; → 42
(vector-push-extend 7 v)          ; → 3 (Index des neuen Elements)
(length v)                        ; → 4
(coerce v 'list)                  ; → (0 42 0 7); (coerce '(1 2) 'vector) → #(1 2)
(vector-pop v)                    ; → 7          #(1 2 3) ist ein Literal
(loop for x across #(1 2 3) sum x) ; → 6
```

### Sequenzen (Listen und Vektoren, Strings nur subseq/copy-seq)
```lisp
(elt '(a b c) 1)                  ; → b
(subseq #(1 2 3) 1)               ; → #(2 3)   Typ bleibt
(subseq "hallo" 1 3)              ; → "al"     Indizes nach Zeichen
(map 'vector '1+ '(1 2))          ; → #(2 3)
(concatenate 'list '(1) #(2))     ; → (1 2)
(find 3 '((1 . a) (3 . b)) :key 'car)  ; → (3 . b)   Default-Test eql
(find "a" '("a") :test 'equal?)   ; → "a"
(position 'c '(a b c))            ; → 2
(count-if 'evenp #(2 4 5))        ; → 2
(some 'evenp '(1 2))              ; → t
```

### Hashtable (CL-kompatibel)
```lisp
(define h (make-hash-table))         ; Default eql: Strings nach Identität (CL)
(define hs (make-hash-table :test 'equal)) ; String-Schlüssel nach Inhalt
(puthash 'key h "val")            ; (puthash key TABELLE wert) — Tabelle 2.!
(gethash 'key h)                  ; → "val"; als MV: (wert gefunden?)
(remhash 'key h)
(clrhash h)
(hash-table-count h)              ; → Anzahl
(hash-table-p h)                  ; → t
(maphash (lambda (k v) (println k v)) h)
```

### FORMAT (CL-HyperSpec 22.3)
```lisp
(format nil "~A ~D" "x" 42)      ; → "x 42"
(format t "Hallo ~A" "Welt")      ; → stdout
(format nil "~{~A~^, ~}" '(1 2 3)); → "1, 2, 3"
(format nil "~D" 3.0)             ; → "3.0" (~D ~B ~O ~X: Float geht den ~A-Weg)
(format nil "~,2F" 3.14159)       ; → "3.14"
(format nil "~,0F" 1.5)           ; → "2."  (~F immer mit Punkt, nie Exponent)
(format nil "~E" 1.5)             ; → "1.5e+0"
(format nil "~G" 1.5)             ; → "1.5    " (~F + 4 Leerzeichen, sonst ~E)
```
`printf "%g"` ist ein Fehler (C-%g hat kein FORMAT-Gegenstück); `%.0f` → `"2"` wie C.

Direktiven: `~A ~S ~D ~B ~O ~X ~R ~P ~C ~F ~E ~G ~$ ~% ~& ~| ~T ~* ~? ~[ ~{ ~( ~; ~^ ~/fun/ ~~`

### PostgreSQL
```lisp
(define conn (pg-connect "conninfo"))
(pg-query conn "SELECT 1")
(pg-exec conn "INSERT ...")
(pg-close conn)
```
`json`/`jsonb`-Spalten kommen als Hash-Tabelle (wie `json-parse`, SQL-`NULL` → `()`,
Text per `spalte::text`); eine Hash-Tabelle als Parameter wird JSON-Text. `()` darin
ist ein Fehler (false oder []?): `:false`, `:null` oder `#()` schreiben.
```lisp
(pg-exec conn "UPDATE Dok SET d = d || $1::jsonb WHERE id = $2" h 7)  ; nur Änderung
```

### Genetischer Algorithmus
```lisp
(define ga (ga-create 'bit1 5 4 (lambda (g) (apply + g))))
(ga-init ga)
(ga-calc ga)
(ga-result ga)
(ga-cross ga)
(ga-select ga)
(ga-mut ga)
(ga-print ga)
(ga? ga)
```

### Redefine-Guard
```lisp
(redefine-policy)                 ; → aktuelle Policy (allow/warn/error)
(redefine-policy 'warn)           ; Setzen
(redef-log)                       ; Ringpuffer (256 Events)
(redef-log-clear)                 ; Leeren
(defined-in 'foo)                 ; → (file . line)
```

### Trace
```lisp
(trace '+)                        ; Aktivieren
(+ 1 2 3)                         ; stderr: (+ 1 2 3) => 6
(trace? '+)                       ; → t
(untrace '+)                      ; Deaktivieren
```

### Web-Bridge (Browser-Integration)
```lisp
(define s (webserv :port 8090 :html "<h1>Hi</h1>"))  ; 1 Aufruf: Server+Browser
(ws-export s "echo" (lambda (c text) (string-append "Echo: " text)))
(ws-emit s 'tick 42)              ; Push an alle Clients
(http-upload s "/up" (lambda (name content) ...))  ; POST-Dateiupload
(http-static s "/js" "./public/js" :headers '(("Cache-Control" "no-cache")))  ; Antwort-Header
(http-wait s)                     ; blockiert bis http-stop
(http-stop s)
; Bausteine einzeln: http-serve (:host, :tls), http-static, http-port,
; browser-open, ws-call (Server ruft JS im Browser, blockierend)
```

**Achtung bei `:host` (LAN-Bind):** Es gibt keine Anmeldung. Wer den Rechner im Netz erreicht,
darf alles aufrufen, was per `ws-export` exportiert ist, Dateien an `http-upload` schicken und
`http-static` lesen. Die Origin-Prüfung der WebSocket-Bridge schützt nur vor fremden Webseiten im
Browser (erlaubt ist der eigene Ursprung, Host als IP oder `localhost`), nicht vor Programmen im
Netz. Ohne `:host` bindet der Server an `127.0.0.1`.

---

## 4. Stdlib (src/embed/)

**~110 Definitionen** (stdlib.lisp 85 + condition.lisp 10 + defsystem.lisp 14),
bei Start automatisch geladen.

### Accessoren
```lisp
(first '(a b c))                  ; → a  = car
(second '(a b c))                 ; → b  = cadr
(third '(a b c))                  ; → c  = caddr
(fourth '(a b c d))               ; → d  = cadddr
(rest '(a b c))                   ; → (b c) = cdr
(cadr x) (caddr x) (cadddr x) (cddr x) (cdar x) (caar x)
```

### Prädikate
```lisp
(zero? 0) (positive? 5) (negative? -3)
(pair? '(a b))                    ; → t
```

### Higher-Order / Funktional
```lisp
(reverse '(1 2 3))                ; → (3 2 1)
(length '(a b c))                 ; → 3
(nth 1 '(a b c))                  ; → b
(last '(a b c))                   ; → (c)
(member 'b '(a b c))              ; → (b c)   Default equal? — Abweichung von CL (eql)
(member 'b '((a 1) (b 2)) :key #'car)   ; → ((b 2))   auch :test/:test-not
(remove 3 '(1 2 4 1 3 4 5) :test #'>)   ; → (4 3 4 5)  auch :key/:test-not
(butlast '(a b c d) 2)            ; → (a b)
(assoc 'key '((a 1) (key 2)))      ; → (key 2)
(filter number? '(1 a 2 b 3))      ; → (1 2 3)
(drop 2 '(1 2 3 4))               ; → (3 4)
(take 2 '(1 2 3 4))               ; → (1 2)
(reduce + '(1 2 3 4 5))           ; → 15
(for-each println '(1 2 3))
(any number? '(a b 1))            ; → t
(every number? '(1 2 3))          ; → t
(every #'< '(1 2) '(2 3 0))       ; → t   mehrere Sequenzen, Ende bei der kürzesten
(notany #'oddp '(2 4 6))          ; → t   = (not (some …))
(notevery #'evenp '(2 3))         ; → t   = (not (every …))
(flatten '(1 (2 (3) 4)))          ; → (1 2 3 4)
(zip '(a b) '(1 2))               ; → ((a 1) (b 2))
(list-tail '(1 2 3) 1)            ; → (2 3)
(iota 5)                          ; → (0 1 2 3 4)
(shuffle '(a b c d))              ; → z. B. (c a d b) — neue Liste, Original bleibt
(randomlist 5)                    ; → z. B. (3 0 4 1 2) — (shuffle (iota 5))
(max 3 1 4 1 5)                   ; → 5
(min 3 1 4 1 5)                   ; → 1
(square 5)                        ; → 25
(expt 2 10)                       ; → 1024
(gcd 12 8)                        ; → 4
(sort '(3 1 2) <)                 ; → (1 2 3) — Prädikat ist Lisp-Fn
(sort (vector 3 1 2) <)           ; → #(1 2 3) — neuer Vektor
```

### Funktor-Muster
```lisp
(identity 5)                      ; → 5
(constantly 42)                   ; → (lambda (args) 42)
(complement null)                 ; → Negation von null
(compose car cdr)                 ; → cadr
```

### Listen-Helfer
```lisp
(alist-set 'key 'val '())         ; → ((key val))
(alist-get 'key '((a 1) (key 2))) ; → 2
(union '(1 2 3) '(3 4 5))         ; → (1 2 3 4 5)
(set-difference '(1 2 3 4) '(2 4)) ; → (1 3)
(find-all 2 '(1 2 3 2))           ; → (2 2)
```

### Makros
```lisp
(when test body...)
(unless test body...)
(let* ((x 1) (y (+ x 1))) body...)

(dotimes (i 10)
  (println i))

(dolist (x '(1 2 3))
  (println x))

(push 1 var)                      ; (setf var (cons 1 var)) → neue Liste; auch Places
(pop var)                         ; car + setf

(defvar *v* 1)                    ; Definiert, wenn nicht gebunden; *v* wird special
(defvar *v* 2)                    ; Erstzugriff gewinnt (idempotent)

(setf (car x) 42)                 ; ändert die Zelle (rplaca), Aliase sehen es
(setf (nth 2 (nth 1 m)) 99)       ; verschachtelt; auch cadr/second …, defstruct-Slots
(rplaca c v) (rplacd c v)         ; Cons-Zelle ändern → c
(nconc l1 l2)                     ; destruktiv anhängen; (nthcdr n l) ohne Kopie
; Literale '(…) nicht ändern (CL: undefiniert, ändert den Code) — (list …) nehmen
(incf x) (decf x)                 ; setf-Kurzformen (+1/-1)
```

### Systeme (defsystem)
```lisp
(defsystem mein-system
  (:depends-on utils)             ; topologisch, mit Zyklenerkennung
  (:components "teil1.lisp" "teil2.lisp"))
(load-system 'mein-system)        ; idempotent
(unload-system 'mein-system)
(loaded-systems)                  ; geladene Systeme
```

### Strukturen
```lisp
(defstruct pt (x 0) (y 0))
; Erzeugt:
; (make-pt :x 1 :y 2)            ; → (pt 1 2)
; (pt-x (make-pt :x 7))          ; → 7
; (pt-y (make-pt))               ; → 0
; (pt? (make-pt))                ; → t
; (pt? '(not-a-pt))              ; → ()

(setf (pt-x p) 9)                 ; Update via setf
```

---

## 5. Wahrheitswerte und Gleichheit

### Wahrheitswerte
```lisp
()  nil  NIL                       ; Falsch (Singleton-Nil, Pointer-Identisch)
t                                  ; Wahr
42  'foo  "string"                 ; Alles andere: wahr
```

### Gleichheit
```lisp
(eq 'foo 'foo)                     ; → t (Symbole interniert, Pointer-identisch)
(eq (list) (list))                 ; → t (Singleton-Nil, identischer Pointer)
(eq 5 5)                           ; → ()! eq auf Zahlen ist immer () (Design, s. 10.6)

(equal? 'foo 'foo)                 ; → t
(equal? (list 1 2) (list 1 2))     ; → t
(equal? 5 5)                       ; → t
(equal? 1 1.0)                     ; → () verschiedene Zahlart; (= 1 1.0) → t
(equal? "a" "a")                   ; → t
```

**Empfehlung:** Zahlen mit `=` vergleichen, sonst im Zweifel `equal?`. `eq` nur für Singleton-Objekte (nil) oder
wenn Pointer-Identität *explizit* gemeint ist.

---

## 6. Makros und Quasiquote

### Makro-Definition
```lisp
(defmacro when (test . body)
  `(if ,test (progn ,@body) nil))
(defmacro mit-paar ((x y) &body body)  ; Lambda-Liste zerlegt verschachtelt (CL),
  `(let ((,x 1) (,y 2)) ,@body))       ; defun/lambda: Muster = Definitionsfehler
```

### Macroexpand
```lisp
(macroexpand '(when t 1 2))        ; → (if t (progn 1 2) nil)
(macroexpand-1 '(m1 5))            ; nur eine Stufe, macroexpand expandiert weiter
(macroexpand-all '`(a ,(+ 1 1)))   ; → (quasiquote (a 2))
```

### Quasiquote
```lisp
(setq x 42)
`(a b c)                           ; → (a b c)
`(a ,x c)                          ; → (a 42 c)
`(a ,@(list 1 2) c)               ; → (a 1 2 c)
```

### Makro-Schichten
```lisp
(macrolet ((when (tst . body) ...)) ...)   ; Lokal, nicht-rekursiv
(symbol-macrolet ((x 42)) ...)             ; Symbol-Makros
```

---

## 7. Fehlerhandling

### Fehler werfen
```lisp
(error (format nil "Datei nicht gefunden: ~a" path))   ; error nimmt genau 1 Argument
```

### Fehler fangen
```lisp
; trap — einfach, Handler bekommt die Fehlermeldung als String
(trap (error "oops") (lambda (e) (println e)))
; → "oops"

; catch/throw — dynamisch, nicht-lokal
(catch 'done
  (dolist (f files)
    (if (bad? f) (throw 'done (cons 'error f))))
  'ok)

; unwind-protect — Cleanup immer
(unwind-protect
  (with-handle h (process h))
  (close-handle h))
```

### Block/Return-From
```lisp
(block search
  (dolist (x data)
    (when (match? x) (return-from x)))
  'not-found)
```

---

## 8. Closures, TCO, Environment

### Closures
```lisp
(defun make-adder (n)
  (lambda (x) (+ x n)))

(define add5 (make-adder 5))
(add5 10)                          ; → 15
```

### TCO (Tail-Call Optimization)
```lisp
; Tail-Position: kein neuer Stack-Frame
(defun fact-trampoline (n acc)
  (if (= n 0) acc (fact-trampoline (- n 1) (* acc n))))

(fact-trampoline 100000 1)         ; O(1) Stack

; auch der Rumpf von flet/labels/macrolet/symbol-macrolet/
; multiple-value-bind ist Tail-Position (seit 0.49.1)
(defun zaehle (n)
  (if (= n 0) 'ok (flet ((dec (x) (- x 1))) (zaehle (dec n)))))
(zaehle 300000)                    ; → ok

; funcall/apply in Tail-Position mit einer Lambda als Ziel (seit 0.49.2);
; ein eingebautes Ziel (funcall '+ …) oder (list (funcall f …)) zählt Tiefe
(defun cps (n k)
  (if (= n 0) (funcall k 0) (cps (- n 1) (lambda (v) (funcall k (+ v 1))))))
(cps 300000 (lambda (v) v))        ; → 300000
```

### Environment
- Lexikalische Scopes über `Env`-Kette (parent-Verweis)
- `define` im Root → global
- `define` in `let`/`lambda` → lokal (Frame-Env)
- `defun`/`defmacro`/`defstruct`/`defvar`/`defparameter` → immer global (CL), auch aus `let`/Funktionsrumpf;
  `load` wertet die Datei immer im globalen Env aus. Die Closure
  bleibt lexikalisch. Lokale Helfer: `labels`/`flet` oder `(define (f p) ...)`
- `(eval form)` → **immer in `Env.Root()`**, nie im Lambda-Scope
- Dynamische Variablen (seit 0.33.0): `defvar`/`defparameter` machen den Namen special
  (Name ohne `*…*` → Fehler).
  `let`/`let*`/`progv` binden ihn dann dynamisch — aufgerufene Funktionen, Callbacks,
  `eval`/`load` und `parfunc`/`spawn`/`pool-map`-Worker sehen die Bindung:
  `(defvar *t* 1) (defun g () *t*) (let ((*t* 2)) (g))` → `2`.
  Lambda-Parameter, `do`, `multiple-value-bind` mit special-Namen → Fehler.
  `defparameter` im `let` setzt die Bindung, `makunbound` darin → Fehler.
  Details: `docs/lisp-semantik.md`.

### Redefine-Policy
```lisp
(redefine-policy 'error)
(define car 42)                    ; Fehler: REDEF: car (war FUNC)

(redefine-policy 'warn)            ; Default
(defun f (x) x)
(defun f (x) (+ x 1))              ; OK: Lambda, still

(redefine 'allow)
```

---

## 9. Gotchas und CL-Abweichungen

| Fall | GoLisp2-Verhalten | CL-Verhalten |
|------|-------------------|--------------|
| `(eq 5 5)` | `()` — `eq` auf Zahlen immer `()` (Design) | Oft `t` (Small-Int-Cache) |
| Zahlen | nur `int64` und `float64`; `(/ 7 2)` → `3.5`; Überlauf = Fehler | Bignum, Brüche (`7/2`) |
| Lambda-Parameter, `do`, `multiple-value-bind` auf `defvar`-Namen | Fehler „… ist special — mit let binden“ | bindet dynamisch |
| `declare` | No-op | Type-Checks, Optimierungen |
| `the` | Typ ignoriert | Type-Checks zur Laufzeit |
| `(macrolet ...)` | Nicht-rekursiv | Rekursiv |
| `(eval form)` | Global (ok) | Global — identisch |

---

## 10. Schwächen (bewusst, eigener Abschnitt)

Diese Einschränkungen sind **Design-Entscheidungen**, keine Bugs. Sie sind
bewusst so, weil GoLisp2 einen anderen Fokus hat (Interpreter für KI-Workflows,
kein CL-Port).

### 10.1 Kein Package-System

- Alle Symbole in einem globalen Namespace.
- Kein `defpackage`, `in-package`, `export`, `import`.
- Kollisionen nur durch Namenskonvention vermeiden (Präfixe: `ga-`, `pg-`).

**Auswirkung:** Bei großen Projekten mit mehreren Entwicklern/Modulen
können Namenskonflikte entstehen. Workaround: Prefix-Konvention.

### 10.2 CLOS-light statt vollem CLOS

- `defstruct` — erzeugt Constructor (`make-pt`), Accessoren (`pt-x`), Prädikat (`pt?`).
- `defgeneric`/`defmethod` — Single-Dispatch auf Struct-Tag (siehe §3
  „CLOS-light"), `(eql wert)`-Specializer möglich.
- **Nicht vorhanden:** Vererbung, `call-next-method`, `:before`/`:after`,
  Method-Combination, `defclass`, Multi-Methoden, MOP.

**Auswirkung:** Polymorphismus über generische Funktionen ja — aber ohne
Klassen-Hierarchien; Dispatch allein auf Struct-Tag.

### 10.3 Nur Condition-lite, kein volles CL-Condition-System

- **Vorhanden** (`src/embed/condition.lisp`, automatisch geladen):
  `define-condition` (Typ-Hierarchie, Slots, Reader automatisch `typ-slot`),
  `signal`, `handler-case` (Vererbungs-Dispatch, Re-Signal bei Nicht-Match).
  Go-Fehler werden zur `lisp-error`-Condition (`lisp-error-msg`).
- **Nicht vorhanden:** `handler-bind`, `restart-case`, `restart-bind`, MOP.
- **CL-Abweichung:** `signal` unwindet immer (verhält sich wie CLs `error`).
- Slot-Namen flach — keine Verdeckung über Vererbung hinweg.

**Beispiel:**
```lisp
(define-condition file-error (io-error) (path))

(handler-case (load "x.lisp")
  (file-error (e) (format nil "fehlt: ~a" (file-error-path e)))
  (io-error  (e) "irgendein io-fehler")
  (error     ()  "generisch, ohne Var"))
```

**Auswirkung der Lücken:** Kein nicht-unwindendes Signalisieren, keine
Recovery-Mechanismen (Retry, Use-Value) — dafür weiterhin manuell über
`catch`/`throw`.

### 10.4 Dynamische Variablen: Grenzen

- Lambda vor dem `defvar` definiert → sein Parameter gleichen Namens bindet
  weiter lexikalisch (geprüft wird nur bei der Definition).
- Eine Closure merkt sich die Bindung nicht: nach dem `let` sieht sie den
  dann gültigen Wert.
- HTTP-/WS-/GUI-Handler und SWANK beginnen ohne Bindungen.
- Kein `(declare (special x))`, kein `defconstant`, kein `symbol-value`/`set`.

### 10.5 Kein Compile-File

- Reiner Interpreter. Kein `compile-file`, kein Laden von FASLs.
- `eval-when` hat keine Compiler-Situationen.

**Auswirkung:** Kein statisches Kompiliergeschwindigkeits-Boost. Alles läuft
interpretiert.

### 10.6 eq auf Zahlen liefert immer ()

- `(eq 5 5)` → `()`. `(eq 1000 1000)` → `()`. Auch bei identischem Wert.
- Intern existiert ein Small-Int-Cache (-32768..32767, `MakeInt` in
  `src/lib/types.go`) zur Allokations-Vermeidung — `eq` behandelt Zahlen trotzdem
  bewusst als nie identisch (`fnEqPtr` in `src/lib/arith_prims.go`).

**Auswirkung:** Zahlen mit `=` vergleichen (nach Wert), nie mit `eq`.
`equal?` und `eql` unterscheiden `1` und `1.0`.

### 10.7 Makros nicht-rekursiv (macrolet)

- `macrolet`-Bodies sehen nicht die anderen Makros derselben Ebene.
- `labels` für Funktionen ist rekursiv — Asymmetrie zu CL.

**Auswirkung:** Verschachtelte Makro-Definitionen in `macrolet` können sich nicht
gegenseitig rekursiv aufrufen.

### 10.8 Kein Continuations, kein MOP

- Kein `call/cc`.
- `catch`/`throw` vorhanden (Abschnitt 2), aber ohne Restart-Semantik.
- Kein CLOS Meta-Object-Protocol.

**Auswirkung:** Fortgeschrittene Kontrollfluss-Muster (Backtracking, Coroutinen)
nur über Goroutinen emulierbar.

### 10.9 define in Funktionen bindet lokal

- Scheme-Semantik, anders als `defun`/`defmacro`/`defstruct`/`defvar`/`defparameter` und `load`
  (alle immer global, seit 0.28.0). Für lokale Helfer: `(define (f p) ...)`, `labels`, `flet`.

### 10.10 Kein GC-Feinsteuerung

- `memstats` liefert Go-Runtime-Stats.
- Kein `tweak`, `make-hash-table` ohne Weak-Refs.

**Auswirkung:** Keine Weak-Pointer, keine Ephemeral GC-Tuning.

### 10.11 Kein Typ-System

- `declare` und `the` sind No-ops.
- **Nicht vorhanden:** `check-type`, `typecase`, `ctypecase`, `etypecase`.

**Auswirkung:** Type-Checks nur manuell implementierbar.

### 10.12 LOOP nur als Praxis-Kern, kein Series, kein Iterate

- `loop` kennt `for`/`repeat`/`while`/`until`/`when`/`unless`, `do`,
  `finally` und die Akkumulation `collect`/`sum`/… (siehe
  `docs/lisp-semantik.md`). Jede Expansion steht in `(block nil …)`:
  `(return x)` beendet die Schleife. `(loop form…)` ohne Schlüsselwörter
  ist die einfache CL-Endlosschleife.
- **Nicht vorhanden:** Destructuring, `named`, `series`, `iterate`.

---

## 11. Schnell-Lookup-Tabelle

| Ich will... | Nutze |
|-------------|-------|
| Zwei Zahlen addieren | `(+ 1 2)` |
| Liste durchlaufen | `(dolist (x xs) ...)`, `(mapcar f xs)` |
| Parallel auswerten | `(parfunc name [:timeout N] e1 e2 ...)` |
| Fehler werfen | `(error "msg")` |
| Fehler fangen | `(trap expr (lambda (e) ...))` |
| Dynamisch springen | `(catch 'tag ... (throw 'tag val))` |
| Struktur definieren | `(defstruct name (slot default) ...)` |
| String bauen | `(string-append "a" "b")` |
| Datei lesen/schreiben | `(file-read "f")`, `(file-write "f" "content")` |
| SQL ausführen | `(pg-query conn "SELECT ...")` |
| KI aufrufen | `(sigo "prompt")` |
| KI-Code eingeschränkt ausführen | `(sandbox-eval (make-sandbox) code)` |
| Formatierte Ausgabe | `(format nil "~A ~D" "x" 42)` |
| Makro schreiben | `(defmacro m (p) body...)` |
| Global definieren | `(define x 42)`, `(defun f () ...)` |
| Lokal binden | `(let ((x 1)) ...)` |
| Iterieren (CL-style) | `(do ((i 0 (+ i 1))) ((= i 10) result) body...)` |
| Debug-Trace | `(trace 'f)`, `(untrace 'f)` |
| Browser-GUI | `(webserv :port 8090 :html "...")` + `ws-export` |
| Datei-Upload (Browser) | `(http-upload s "/up" handler)` |

---

**Ende Cheatsheet.** KI-Version: `src/embed/ki-referenz.md`.
