# GoLisp2 – Lisp-Semantik

Referenz für die Stellen, an denen GoLisp2 eine bewusste Entscheidung getroffen
hat. Kompass bei Unklarheiten ist die Common-Lisp-Semantik.

---

## `eq` vs. `equal?`

| Funktion | Vergleicht | Verwendung |
|----------|------------|------------|
| `eq` / `eq?` | Pointer-Identität (dasselbe Objekt im Speicher) | Symbole, Singleton-Objekte, schnelle Identitätsprüfung |
| `equal?` | Strukturelle Gleichheit (rekursiver Inhaltsvergleich) | Listen, Strings, Zahlen gleicher Zahlart (`(equal? 1 1.0)` → `()`) |

```lisp
;; eq prüft, ob es DASSELBE Objekt ist
(eq 'foo 'foo)                 ; t   – Symbole sind interniert (eine Cell pro Name)
(eq (list) (list))             ; t   – Singleton-Nil, identischer Pointer
(eq 5 5)                       ; ()  – Zahlen bewusst nie identisch (s. u.)
(eq "a" "a")                   ; ()  – Strings werden nicht interniert

;; equal? prüft, ob der Inhalt gleich ist
(equal? 'foo 'foo)             ; t
(equal? (list 1 2) (list 1 2)) ; t
(equal? 5 5)                   ; t
```

**Empfehlung:** Im Zweifel `equal?`. `eq` nur, wenn Identität *gemeint* ist.

---

## `let` vs. `let*`

| Form | Bindungsmodus | Verwendung |
|------|---------------|------------|
| `let` | parallel – alle Werte werden im äußeren Env ausgewertet | unabhängige Variablen |
| `let*` | sequentiell – jede Bindung sieht die vorherigen | abhängige Variablen |

```lisp
;; let – parallele Bindungen
(let ((x 5)
      (y (+ x 1)))     ; Fehler: x ist hier noch nicht gebunden
  ...)

;; let* – sequentielle Bindungen
(let* ((x 5)
       (y (+ x 1)))    ; OK: x ist bereits 5
  y)                   ; → 6
```

---

## `setq` und `setq*`

`setq` setzt eine bestehende Variable entlang der Env-Kette und liefert den
Wert (CL):

```lisp
(define x 1)
(setq x 10)            ; → 10
```

Ist die Variable ungebunden, wird sie wie in SBCL **global** angelegt, mit
Warnung auf stderr — auch aus einer Funktion heraus. Gilt gleich für
`setq*`, `setf` (Symbol-Place) und `multiple-value-setq` (`assignVar` in
`eval_specialforms.go`). `set!` ist `setq` mit einem Unterschied: es bleibt
strikt, ungebunden ist ein Fehler. Paare und Rückgabe wie `setq`:
`(set! x 1 y 2)` → `2`.

```lisp
(defun f () (setq neu 5))
(f)                    ; stderr: WARN: undefinierte Variable neu – global angelegt
neu                    ; → 5
```

`setq*` setzt mehrere Variablen **sequentiell** (analog `let*`):

```lisp
(setq* a 1
       b (+ a 1)       ; b sieht a = 1
       c (+ b 1))      ; c sieht b = 2
(list a b c)           ; → (1 2 3)
```

---

## `setf` und Places

`setf` (Stdlib-Makro) schreibt an eine *Place* — generalisierte Variable.
Unterstützte Places:

```lisp
(setf x 42)                        ; Variable
(define l (list 1 2))
(setf (car l) 9)                   ; → l = (9 2)
(defstruct pt (x 0))
(define p (make-pt :x 1))
(setf (pt-x p) 9)                  ; Struct-Slot (von defstruct registriert)
(define h (make-hash-table))
(setf (gethash 'k h) 7)            ; Hash-Eintrag (Expansion: puthash)
```

`incf`/`decf` sind setf-Kurzformen (`(incf x)` = `(setf x (+ x 1))`).
Neue Places registriert `defstruct` automatisch — manuell geht es nicht.

### Listen ändern: `rplaca`, `rplacd`, `nconc` (seit 0.37.0)

Cons-Zellen sind veränderbar wie in CL. `setf` auf einen Listen-Place ändert
die Zelle selbst — wer dieselbe Zelle sieht, sieht die Änderung:

```lisp
(define l (list 1 2 3)) (define m l)
(setf (car l) 9)                   ; = (car (rplaca l 9))
m                                  ; → (9 2 3)
(setf (nth 2 (nth 1 matrix)) 99)   ; verschachtelt: (car (rplaca (nthcdr 2 …) 99))
(rplacd (list 1 2) 3)              ; → (1 . 3)
(nconc (list 1) () (list 2) 3)     ; → (1 2 . 3), ändert die erste Liste
(nthcdr 1 l)                       ; → (2 3), ohne Kopie
```

- Places: `car cdr nth`, dazu `first … fourth rest cadr caddr cadddr cddr caar
  cdar` (umgeschrieben auf `car`/`cdr`). Auswertung links nach rechts,
  Rückgabe ist der neue Wert. `()` oder ein Index jenseits des Endes ist
  keine Cons-Zelle → Fehler. `push`/`pop`/`incf`/`decf` auf diese Places
  mutieren ebenso. `set-nth` bleibt die kopierende Funktion, `last` liefert
  weiter das letzte *Element* (nicht CL).
- Nur Cells mit Typ Liste werden verändert; `()`, Symbole, Zahlen,
  Funktionen nie (Singleton-NIL und Symbol-Interning bleiben heil).
- **Literale:** `'(1 2 3)` ist die Zelle aus dem gelesenen Code. Sie zu
  ändern ist undefiniert (CL) und ändert in golisp2 still den Code:
  `(defun f () '(1 2 3))` liefert nach `(setf (car (f)) 9)` dauerhaft
  `(9 2 3)`. Für veränderbare Daten `(list …)` oder `(copy-list '(…))`.
- **Nebenläufigkeit:** wer Listen zwischen Goroutinen (`spawn`, `parfunc`)
  teilt und ändert, synchronisiert selbst mit `lock` (wie SBCL). Ein
  ungeschützter Wettlauf liefert falsche Werte, keinen Speicherschaden.
- **Ringlisten** lassen sich jetzt bauen (`(rplacd (%last-cons l) l)`, `nconc`
  mit sich selbst). Der Drucker bricht mit Markierung ab —
  `(1 2 3 1 2 3 …zirkulär)`, Car-Tiefe über 10000 als `…` —, `length`,
  `equal?`, `copy-tree`, `append`/`apply` (`properList`), `equal`-Hash-Schlüssel
  melden laut `…: zirkuläre Liste`, seit 0.46.1 auch `filter` (und was darauf
  baut: `remove-if`, `union` …), `flatten`, `zip` (beide Listen Ringe),
  `alist-set` (Schlüssel fehlt) und `remove-duplicates`. Keine `#1=`-Notation.
- **Zyklen über Vektoren und Hash-Tabellen** (0.38.2): ein Vektor auf dem
  eigenen Druckpfad erscheint als `#<…zirkulär>` — `(aset v 0 v)` druckt
  `#(#<…zirkulär> 0)`, auch gemischt `(1 #((1 #<…zirkulär>)))`. Geteilte,
  nicht zirkuläre Vektoren druckt er normal. Die Car-Tiefe 10000 zählt durch
  Listen und Vektoren. Hash-Tabellen druckt er nur als `#<hash-table>`, also
  ohne Zyklus. `equal?` und `equal`-Hash-Schlüssel vergleichen Vektoren und
  Hash-Tabellen nach Identität (CL `equal`) und betreten sie nicht.
  `json-encode` bricht bei Tiefe 64 laut ab, `sandbox-eval` meldet den Zyklus.
- **Sandbox:** `sandbox-eval` kopiert eine als Form übergebene Liste und das
  Ergebnis über die Grenze — Listen, Vektoren und Hash-Tabellen, geteilte
  Teilstrukturen bleiben geteilt (O(n)), ein Zyklus ist ein Fehler. Host und
  Sandbox teilen keine Cons-Zelle. FOREIGN-Handles gehen als dieselben
  Objekte über die Grenze; Funktionen nur heraus, eine Funktion in der Form
  ist ein Fehler (siehe „Funktion aus der Sandbox“).

---

## Multiple Values

`(values a b c)` produziert mehrere Werte; `floor` ist eine MV-liefernde
Primitive. Die Regel „Nicht-MV-Kontexte sehen nur den Primärwert" lebt
genau einmal in `Primary()` (`src/lib/types.go`):

```lisp
(+ 1 (values 2 3))                  ; → 3   (nur Primärwert 2)
(multiple-value-list (values 1 2 3)); → (1 2 3)
(multiple-value-list (floor 7 2))   ; → (3 1)
(nth-value 1 (values 10 20))        ; → 20  (0-basiert)
(multiple-value-bind (a b) (values 1 2)
  (+ a b))                          ; → 3
(multiple-value-setq (a b) (values 1 2))  ; a=1, b=2
```

Wie in CL sehen `apply`/`funcall` nur den Primärwert — auf alle Werte kommt
man über `multiple-value-call`:
`(multiple-value-call #'+ (values 1 2) (values 3 4))` → `10`.

---

## Hash-Tables: `gethash` liefert zwei Werte

`gethash` ist MV-liefernd: `(values wert gefunden?)`. Das unterscheidet
„Key fehlt" von „Key ist auf () gebunden":

```lisp
(define h (make-hash-table))
(puthash 'k h 5)              ; Achtung: (puthash key TABELLE wert) —
                              ; Tabelle ist das ZWEITE Argument
(gethash 'k h)                ; → 5 (nur Primärwert sichtbar)
(multiple-value-list (gethash 'k h))   ; → (5 t)
(multiple-value-list (gethash 'x h))   ; → (() ())
(remhash 'k h)
(clrhash h)
```

`puthash` ist die setf-Expansion von `(gethash key h)`.

**Schlüsselvergleich (`:test`):** Default `eql` (auch `eq`) — Zahlen nach
Wert und Zahlart (`1` ≠ `1.0`), Symbole nach Name, alles andere nach
Identität. Seit 0.40.0 gilt das wie in CL auch für Strings: zwei gleiche
String-Literale oder ein frisch gebauter String sind ein anderer Schlüssel.
`:test 'equal` vergleicht Strings nach Inhalt und Listen strukturell —
die Wahl für String-Schlüssel (JSON-Objekte und sigo-Ergebnisse sind schon
`equal`-Tabellen).

```lisp
(let ((h (make-hash-table)))
  (setf (gethash "a" h) 1)
  (gethash (format nil "~a" "a") h))   ; → ()  (mit :test 'equal → 1)
```

---

## JSON und PostgreSQL (seit 0.49.0, Breaking)

`json`- und `jsonb`-Spalten liest `pg-query` über dieselbe Abbildung wie
`json-parse`: Objekt → Hash-Tabelle (`equal`, String-Schlüssel), Array → Liste,
`true`/`false` → `t`/`()`, JSON-`null` → `:null`; SQL-`NULL` bleibt `()`.
Den Text liefert `spalte::text`; `jsonb[]` bleibt Text. Nicht darstellbare
Werte (`1e400`, tiefer als 64 Ebenen) sind ein Fehler mit Spaltenname:
`pg-query: Spalte "d": JSONToCell: Zahl 1e400 nicht darstellbar`.

Eine Hash-Tabelle als Parameter von `pg-query`/`pg-exec` wird JSON-Text
(wie `json-encode`). Listen und Vektoren als Parameter bleiben Lisp-Text —
für ein JSON-Array `(json-encode liste)`.

```lisp
(define h (make-hash-table :test 'equal))
(setf (gethash "titel" h) "Neu")
;; nur geänderte Felder schreiben, der Rest bleibt
(pg-exec db "UPDATE Dok SET d_daten = d_daten || $1::jsonb WHERE d_id = $2" h 7)
```

**Achtung `()`:** `()` in der Hash-Tabelle (auch verschachtelt) ist beim
Schreiben ein Fehler — es kann aus `false` oder `[]` stammen, und in der
Datenbank bliebe die Verwechslung stehen:
`pg-exec: () unter "aktiv" ist mehrdeutig: :false, :null oder #() einsetzen`
(Pfad wie `"adresse.liste[2]"`, Index ab 0). Also `:false`, `:null` oder
`#()` einsetzen. Eine leere Hash-Tabelle wird `{}`. `json-encode` selbst
schreibt `()` weiter still als `[]`.

---

## `case` – syntaktischer Zucker für `cond`

```lisp
(case 'b
  ((a)   1)            ; einzelner Wert
  ((b c) 2)            ; Liste von Werten
  (else  3))           ; → 2

(case 5
  ((1 2 3) "klein")
  ((4 5 6) "mittel")
  (else    "groß"))    ; → "mittel"
```

Der Vergleich erfolgt mit `equal?` (strukturelle Gleichheit).
`else` oder `t` als Test ist der Default-Fall.

---

## Fehlermodell: `catch`/`throw` vs. `trap`

Zwei getrennte Mechanismen, leicht zu verwechseln:

- **`catch`/`throw`** (`(catch tag body…)` / `(throw tag wert)`) —
  CL-Semantik: dynamischer, nicht-lokaler Sprung zum nächsten `catch` mit
  gleichem Tag (verglichen per `eql`, Strings also nach Identität wie
  in CL: `(catch "x" (throw "x" 1))` mit zwei Literalen fängt nicht —
  Tags als Symbol schreiben). Fängt **ausschließlich** `throw`-Sentinels. Ein Fehler
  (`(error …)`, Go-Primitive-Fehler) läuft **durch** ein `catch` hindurch —
  es ist kein Error-Handler. Fehlt ein passendes `catch`, ist `throw` ein
  Laufzeitfehler.
- **`trap`** (`(trap body handler)`) — projekteigene Fehlerbehandlung, kein
  CL-Konstrukt. Wertet `body` aus; bei `LispError` oder Go-Primitive-Fehler
  wird `handler` mit der Fehlermeldung (String-Cell) aufgerufen. Hat der Handler
  genau zwei Parameter — `(lambda (e ort) ...)` —, bekommt er als zweiten den Fehlerort
  samt Aufrufkette als Text, so wie die CLI ihn unter `ERR:` druckt (`docs/cli.md`).
  `handler-case` gibt den Ort nicht weiter. Kontrollfluss-
  Sentinels (`throw`, `return-from`, `parfunc`-Signale) reicht `trap`
  unverändert durch — es fängt nur echte Fehler.
- **`return-from` ohne aktiven `block`** ist seit 0.44.2 ein solcher echter
  Fehler, fangbar mit `trap`/`ignore-errors`/`handler-case`:
  `return-from: kein umgebender block g – defun legt keinen an`. Anders als
  in CL legt `defun` keinen Block seines Namens an (er würde die
  Tail-Rekursion kosten) — bei Bedarf selbst schreiben:
  `(defun g () (block g … (return-from g 1)))`. Gesucht wird dynamisch: auch
  ein `block` des Aufrufers zählt. Nicht erreichbar ist ein `block` außerhalb
  von `parfunc`-Zweig, `spawn`, `pool-map`, `ga-calc`-Fitness, `load` und
  `sandbox-eval` (seit 0.44.3).

Kurz: **Fehler → `trap`. Nicht-lokaler Sprung ohne Fehler → `catch`/`throw`.**
Quelle: `src/lib/eval_control.go` (`evalCatch`, `evalThrow`, `evalTrap`).

---

## Funktionsbezeichner: `'f` wie `#'f`

Wo eine Funktion erwartet wird (`funcall`, `apply`, `mapcar`, `sort`,
`reduce`, `filter` …), darf wie in CL auch ein gequotetes Symbol stehen.
Es wird **global** aufgelöst (Root-Env), nicht lexikalisch:
`(let ((car cdr)) (mapcar 'car '((1 2))))` → `(1)`. Dasselbe gilt für den
Aufruf einer Variablen, deren Wert ein Symbol ist: `(let ((f '+)) (f 1 2))`
→ `3` — so rufen in Lisp geschriebene Funktionen höherer Ordnung ihr
Argument auf. Unbekannte Symbole und Makros bleiben ein Fehler.
Eine Quelle: `resolveFn` (`src/lib/eval_core.go`).

---

## `(eval form)` – globales Environment

`(eval form)` wertet im **globalen** Environment aus (`Env.Root()`), nicht im
dynamischen Lambda-Scope. Das ist Common-Lisp-Semantik und für GoLisp2
essenziell: Definitionen aus `(eval (read …))` — REPL, `swank-repl:listener-eval`,
das selbsterweiternde Muster — müssen global sichtbar bleiben und dürfen nicht
im Child-Env der aufrufenden Lambda-Kette verschwinden. Dynamische Bindungen
des Aufrufers sieht `eval` trotzdem (CL).

---

## `defun` / `lambda` / `defmacro` mit mehreren Body-Ausdrücken

Erlaubt. `wrapBegin(exprs)` wrappt sie zur **Definitionszeit** in `(begin …)`.
Ein einzelner Ausdruck bleibt unverpackt — kein Overhead.

---

## `redefine-policy`

Steuert das Überschreiben von Go-Primitiven (`Type == FUNC`) im Root-Env.

```lisp
(redefine-policy)           ; → aktuelle Policy als Atom (allow / warn / error)
(redefine-policy 'allow)    ; still durchlassen
(redefine-policy 'warn)     ; Default: Meldung nach stderr, Überschreiben erlaubt
(redefine-policy 'error)    ; Fehler zurückgeben, altes Binding bleibt
```

Nur **existierende Bindungen im Root-Env**, deren alter Wert `FUNC` ist, werden
geschützt. Eigene `defun`s/Lambdas und lokales Shadowing (z. B. Lambda-
Parameter) werden nicht geschützt.

```lisp
(redefine-policy 'error)
(define car 42)             ; Fehler: REDEF: car (war FUNC)

(defun f (x) x)
(defun f (x) (+ x 1))       ; OK: Lambda, kein FUNC

((lambda (car) car) 7)      ; OK: Frame-Env, lokales Shadowing
```

Die Warnung `REDEF: <name> (war FUNC)` geht immer nach **stderr**, nie nach
stdout.

---

## Zahlen

Es gibt zwei Zahlarten: **Ganzzahl** (`int64`) und **Float** (`float64`).
`1` und `1.0` sind verschiedene Werte. Keine Bignums, keine Brüche.

**Lesen:** Nur Vorzeichen und Ziffern ergeben eine Ganzzahl (`42`, `-7`, `+3`).
Alles andere ist ein Float (`3.14`, `1e3`, `1.`). Eine Ganzzahl außerhalb von
`int64` ist ein Lesefehler.

**Drucken:** Ganzzahl ohne Punkt (`3`). Ein Float ist immer als Float
erkennbar: `3.0`, `1000.0`. Sonst die kürzesten Ziffern — Festkomma für
1e-4 ≤ |x| < 1e16, darüber und darunter Exponent (`1e+16`, `1e-05`).
Das gilt für Printer, `~a` und `number->string` (`numberStr`/`FormatNumber`,
`src/lib/types.go`). Eigene Darstellung: `(format nil "~,3f" x)`.

**Rechnen:**

| Operation | Regel | Beispiel |
|---|---|---|
| `+ - *`, `1+ 1-` | alle Ganzzahl → Ganzzahl; ein Float dabei → Float | `(+ 1 2)` → `3`, `(* 1.5 2)` → `3.0` |
| `/` | alle Ganzzahl und teilbar → Ganzzahl, sonst Float; `(/ x)` ≡ `(/ 1 x)` | `(/ 6 2)` → `3`, `(/ 7 2)` → `3.5`, `(/ 5)` → `0.2` |
| `mod rem remainder` | beide Ganzzahl → Ganzzahl, sonst Float | `(mod 7.5 2)` → `1.5` |
| `abs max min` | die Zahlart bleibt erhalten | `(max 1 2.5)` → `2.5`, `(min 1 2.5)` → `1` |
| `floor ceiling truncate round` | Ergebnis immer Ganzzahl | `(floor 3.7)` → `3` |
| `sqrt exp log` | immer Float | `(sqrt 16)` → `4.0` |
| `expt` | Ganzzahl hoch Ganzzahl ≥ 0 → Ganzzahl, sonst Float | `(expt 2 10)` → `1024`, `(expt 2 -1)` → `0.5` |
| `random` | `(random 10)` → Ganzzahl, `(random 1.0)` und `(random)` → Float in [0, 1) | |
| `ash` | nur Ganzzahlen | `(ash 1 10)` → `1024` |

**Überlauf ist ein Fehler**, kein stiller Wechsel zu Float:
`(* 99999999999 99999999999)` → `*: Ganzzahl-Überlauf`. Ebenso
`(+ 9223372036854775807 1)`, `(expt 2 64)`, `(floor 1e30)`.

**Vergleichen:**

- `= /= < > <= >=` vergleichen nach Wert: `(= 1 1.0)` → `t`.
- `eql` und `equal?` verlangen gleiche Zahlart **und** gleichen Wert:
  `(eql 1 1.0)` → `()`. Dem folgen `member`, `position`, `assoc`, `case`
  und die Tags von `catch`/`throw`.
- **Abweichung von CL:** `member` und `remove` vergleichen ohne `:test`
  mit `equal?` (strukturell: `(member "b" (list "a" "b"))` → `("b")`,
  `(member (list 1) (list (list 1)))` trifft). CL nimmt `eql`; das
  verlangt dort `:test #'equal`. `find`/`position`/`count` nehmen wie CL
  `eql`. Bewusste Entscheidung (0.38.0), ein Wechsel wäre Breaking.
- Hash-Tabellen: `1` und `1.0` sind zwei Schlüssel.
- Ganzzahl gegen Ganzzahl ist exakt. Bei Ganzzahl gegen Float wird die
  Ganzzahl nach Float gewandelt. Über 2^53 ist das ungenau:
  `(= 9007199254740993 9007199254740992.0)` → `t`.

**Umwandeln und prüfen:** `(float 3)` → `3.0`. `floor`/`round`/`truncate`/
`ceiling` machen aus einem Float eine Ganzzahl. `integerp` und `floatp`
prüfen die Zahlart. `parse-int` liefert eine Ganzzahl, `parse-float` einen
Float, `string->number` folgt der Leseregel (`"42"` → `42`, `"42.0"` → `42.0`).

**Indizes und Anzahlen** müssen Ganzzahlen sein (`nth`, `aref`, `substring`,
`iota`, `dotimes`, `loop repeat` …). Ein Float ist ein Fehler, auch `2.0`:
`(nth 2.0 lst)` → `nth: ganze Zahl erwartet, got 2.0`. Abhilfe:
`(nth (floor x) lst)`. Zählende Funktionen (`length`, `position` …) liefern
Ganzzahlen.

**JSON:** Eine Zahl ohne Punkt und Exponent wird eine Ganzzahl, sonst ein
Float; liegt sie außerhalb von `int64`, wird sie ein Float. Ganzzahlen werden
exakt geschrieben. Ein Float mit ganzzahligem Wert wird als `3.0` geschrieben
und kommt als Float zurück.

**Sonst:** `(now)` ist ein Float. Postgres liefert `int2/int4/int8` als
Ganzzahl und nimmt Ganzzahl-Parameter als `int64`.

---

## FORMAT

`format` folgt Common-Lisp-HyperSpec 22.3.
Implementierung: `src/lib/format.go`, `format_dirs.go`, `format_blocks.go`.

**Direktiven:**
`~A ~S ~D ~B ~O ~X ~R ~P ~C ~F ~E ~G ~$ ~% ~& ~| ~T ~* ~? ~[ ~{ ~( ~; ~^ ~/fun/ ~~ ~Newline`

Mit Parametern und den Modifiern `:` und `@`.

**Destination:**
- `t` → stdout
- `nil` → Rückgabe als String
- String → anhängen

**Besonderheiten:**
- `~D ~B ~O ~X` drucken Ganzzahlen exakt. Ein Float geht den `~A`-Weg, auch
  `3.0`: `(format nil "~d" 3.0)` → `"3.0"`. `printf` bleibt C-treu: `%d`, `%x`
  und `%o` drucken einen Float mit ganzzahligem Wert als Ganzzahl
  (`(sprintf "%d" 3.0)` → `"3"`), einen echten Bruch wie `~A` (`3.7`).
- `~/name/` ruft eine benannte Funktion aus dem Root-Env, in dem `format`
  registriert wurde (in der Sandbox deren eigene Root); lokale Bindungen
  sieht es nicht
- `~:;` markiert die Default-Klausel
- `~,0:F` (golisp-Erweiterung): wie `~,0F`, aber ohne Punkt am Ende —
  `(format nil "~,0:f" 1.5)` → `"2"` statt `"2."`. Dafür übersetzt
  `printf "%.0f"`, damit es C-treu bleibt.

---

## trace / untrace

Live-Tracing einzelner Root-Env-Funktionen.

```lisp
(trace '+)
(+ 1 2 3)
; stderr: (+ 1 2 3)
; stderr: (+ 1 2 3) => 6

(defun f (n)
  (if (= n 0) 0 (+ 1 (f (- n 1)))))
(trace 'f)
(f 2)
; stderr: (f 2)
; stderr:   (f 1)
; stderr:     (f 0)
; stderr:     (f 0) => 0
; stderr:   (f 1) => 1
; stderr: (f 2) => 2

(untrace 'f)              ; f wiederherstellen
(untrace)                 ; alle getraceden Funktionen wiederherstellen
(trace? 'f)               ; t | ()
```

API:

- `(trace 'name)` — wrappt die aktuelle Root-Env-Bindung. Erlaubt für
  eingebaute Primitiven (`FUNC`) und Lambdas (`LAMBDA`). `name` zurückgeben.
- `(untrace 'name)` — stellt das Original wieder her; `nil` wenn `name` nicht
  getraced war.
- `(untrace)` — stellt alle getraceden Funktionen wieder her und gibt eine
  sortierte Liste ihrer Namen zurück.
- `(trace? 'name)` — `t` wenn getraced, sonst `()`.

Einschränkungen:

- Tracing wirkt nur auf **Root-Env-Bindungen**. Lokale `let`/`lambda`-Shadowing
  oder Frame-Envs werden nicht verfolgt.
- **Makros** (`MACRO`) können nicht getraced werden, weil ein `FUNC`-Wrapper
  die Makro-Expansion nicht korrekt re-evaluiert.
- Getracede Tail-Calls sind nicht mehr TCO-optimiert: der Wrapper fügt einen
  zusätzlichen Go-Stackframe hinzu.
- Trace-Ausgaben gehen immer nach **stderr**.

---

## Lambda-Listen

Ein Bindungsweg für alle Aufrufe (`bindArgs` in `src/lib/eval_lambda.go`; der direkte Aufruf
wertet nur die führenden regulären Parameter ohne Zwischen-Slice aus und übergibt den Rest):

- Reihenfolge wie CL: regulär, `&optional`, `&rest`/`&body`, `&key`, `&allow-other-keys`;
  Dotted-Rest `(a b . rest)` geht ebenfalls.
- Default-Ausdrücke sehen die früheren Parameter: `(a &optional (b a))`.
- `&key` liest die Argumente paarweise aus den **Werten** (`(f k 1)` mit `k` = `:a` bindet `a`),
  das erste Vorkommen gewinnt. Fehler (seit 0.29.0, vorher still ignoriert): unbekanntes
  Schlüsselwort ohne `&allow-other-keys`, Schlüssel ohne Wert, Nicht-Schlüsselwort an
  Schlüsselposition. `&rest` vor `&key` sieht dieselben Argumente.
- `:allow-other-keys t` im Aufruf wird nicht unterstützt — dafür `&allow-other-keys` in der
  Definition.

### Muster: `destructuring-bind` und Makros (seit 0.36.0)

`destructuring-bind` (Spezialform, Rumpf endrekursiv wie bei `let`), `defmacro` und `macrolet`
binden über denselben Weg und zerlegen zusätzlich verschachtelt wie CL; `lambda`/`defun`
bleiben flach.

- Eine Liste an einer Pflichtstelle ist selbst eine Lambda-Liste und wird gegen den Wert
  gebunden, rekursiv. Punktpaare gehen auf jeder Ebene: `(a (b . c) . d)`.
- Muster nur an Pflichtstellen. In `&optional`/`&key`/`&rest` ist ein Muster ein Fehler, auch
  `&key ((:kw var) default)` und `&rest (a b)`. In `lambda`/`defun` ist jedes Muster ein
  Fehler — bei der Definition, mit dem Namen der Form (`defun: Parameter muss Atom sein`).
- Falsche Anzahl ist ein Fehler (`destructuring-bind: zu wenige Werte (brauche 'b')`,
  `… zu viele Werte (2 überzählig)`); trifft ein Muster eine Nicht-Liste:
  `… Liste erwartet für (a b), bekam 5`. In Makros heißt das Präfix `lambda:`.
- `&rest`/`&body` und Punktpaar binden das Original-Listenende (geteilt, O(1) wie CL), das
  keine echte Liste sein muss: `(destructuring-bind (a . b) '(1 . 2) b)` → `2`. Mit `&key`
  wird der Rest kopiert.
- special-Namen im Muster → Fehler (`… ist special — mit let binden`).

```lisp
(destructuring-bind ((a b) c &key (d 4)) '((1 2) 3 :d 5) (list a b c d))  ; → (1 2 3 5)
(defmacro mit-paar ((x y) &body body) `(let ((,x 1) (,y 2)) ,@body))
(mit-paar (p q) (+ p q))                                                ; → 3
```

### Stellenzahl der Go-Primitiven (seit 0.39.0, Breaking)

Bis 0.38.x verwarfen viele Go-Primitiven überzählige Argumente **still**:
`(cons 1 2 3)` → `(1 . 2)`, `(abs 1 2)` → `1`, `(not 1 2)` → `()`. Seit 0.39.0
deklariert jede Registrierung ihre Stellenzahl (`defPrim(env, name, min, max, f)`
in `src/lib/stellenzahl.go`, `max = -1` variadisch), und eine Hülle prüft sie,
bevor die Funktion läuft — wie bei `lambda`:

```lisp
(cons 1 2 3)          ; Fehler: cons: zu viele Argumente (1 überzählig)
(funcall 'cons 1 2 3) ; dasselbe
(cons 1)              ; Fehler: cons: zu wenige Argumente
(not 1 2)             ; Fehler: not: zu viele Argumente (1 überzählig)  (Spezialform)
```

- Optionale Argumente und Schlüsselwort-Paare zählen mit: `(sort l pred :key k)` hat
  max 4, `(member x l :test f :key k)` max 6. Die Zahlen folgen CL, soweit GoLisp2 die
  Argumente unterstützt — nicht unterstützte CL-Schlüssel (`:start`, `:end` …) sind
  ein Fehler statt still ignoriert.
- Inkompatibel nur für Code, der von verworfenen Argumenten lebte. `mapcar`
  nimmt seit 0.39.1 wie CL mehrere Listen, `error` seit 0.42.0 wie CL
  `(error "fmt ~a" x)` (formatiert wie `format nil`; ohne Zusatzargumente
  bleibt der Text unverändert, ein `~` darin literal — CL deutete es als
  Direktive).
- Abfragbar aus Go: `lib.Stellenzahl(cell)`.

## Rekursionstiefe und `parfunc`

- `eval` bricht ab, wenn die nicht-tail-rekursive Tiefe `MaxEvalDepth` (Default 100000) überschreitet. Ergebnis ist ein `LispError`, kein Prozessabbruch.
- Die Tiefe zählt seit 0.46.2 durch jeden Rückruf weiter: Primitiven mit
  Funktionsargument (`mapcar`, `funcall`, `apply`, `sort`, `maphash`, `format`
  `~/f/` …), `eval`, `parfunc`-Zweige und die Fitness von `ga-calc`. Vorher
  begann sie dort bei 0, und Endlosrekursion darüber beendete den Prozess
  (auch aus der Sandbox). Folge: *endliche* Rekursion über Rückrufe reicht
  weniger tief, über `mapcar` rund 16000 statt 165000 Ebenen. `spawn` und
  `sandbox-eval` beginnen bei 0 – eigene Goroutine, eigener Stack.
- Die letzte Form von `and`/`or` ist seit 0.46.2 Tail-Position (O(1) Stack) und
  reicht mehrfache Werte immer durch, auch `(and t (values nil 2))`.
- `(parfunc erg [:timeout N] e1 e2 ...)` wertet die Formen als parallele Zweige aus.
  `:timeout N` (Sekunden, Zahl-Literal direkt nach dem Namen) bricht wartende Zweige ab,
  an ihrer Stelle steht `()`. Scheitert ein Zweig, steht dort `(:error "text")` (seit 0.25.1,
  vorher still `()`); die anderen laufen durch.

---

## Redefinition, Redef-Log, `makunbound`

Das Root-Env bewacht Redefinitionen über `(redefine-policy 'allow|'warn|'error)`
(Default: `warn`):

- **FUNC** (Go-Primitiv) überschreiben → immer Policy, egal aus welcher Quelle.
- **LAMBDA/MACRO** (Lisp-Definition) überschreiben → Policy nur bei *fremder*
  Quelle. Reload derselben Datei (gleiches `SrcFile`, interaktiv = `""`) ist
  still — das ist der normale Entwicklungs-Workflow.
- Alle Redefinitionen landen im Ringpuffer (256 Events), abfragbar via
  `(redef-log)` — Event-Format:
  `(name old-kind new-kind old-file old-line new-file new-line action)`.
  `(redef-log-clear)` leert.
- `(makunbound 'sym)` entfernt eine Root-Bindung samt DefLoc-Eintrag.
  Fehler bei ungebundenem Symbol; auf FUNC/LAMBDA/MACRO greift die Policy.
- `(boundp 'sym)` (CL, seit 0.42.0): `t`, wenn `sym` einen dynamischen
  oder globalen Wert hat — lexikalische Bindungen zählen nicht
  (`(let ((x 1)) (boundp 'x))` → `()`, sofern kein globales `x`). `nil`, `t`
  und Keywords → `t`. golisp2 ist ein Lisp-1: Funktionen sind globale Werte,
  darum `(boundp 'car)` → `t` (CL: `nil`, eigener Funktions-Namensraum).
  `bound?` dagegen sieht auch lexikalische Bindungen.

Bewusste Grenzen: `setq` am Root über LAMBDA bleibt still (kein
Quell-Kontext); `progv` schreibt nicht ins Root-Env. FUNC-Log-Events kennen die neue Quelle nicht (`NewFile ""`).

## Generische Funktionen (CLOS-light)

`defgeneric`/`defmethod` (stdlib.lisp, TODO 20260813 Punkt 2.5):
Single-Dispatch auf den Struct-Tag (`car`) des ersten Arguments.

- Erster Eintrag der Methoden-Lambda-Liste ist `(var tag)` — `var` wird
  im Body gebunden, `tag` ist der Struct-Tag oder `t` (Default/Fallback).
- Dispatch ruft die Methode mit **allen** Originalargumenten auf —
  Extra-Parameter hinter dem Spec-Paar möglich:
  `(defmethod skaliere ((x kreis) faktor) ...)`.
- Ohne passenden Tag und ohne `t`-Methode: Fehler `keine Methode für …`.
- Methoden sind Lambdas in einer Registry-Hashtabelle
  (`*generic-registry*`); `defmethod` desselben Tags überschreibt still
  (Hot-Patching per SWANK).
- Explizit nicht dabei: Vererbung, `call-next-method`, `:before`/`:after`,
  Multi-Dispatch. Implementierung rein Lisp, kein Kernel-Eingriff.

### defclass — Objekte mit Identität

`defstruct` hat seit 0.37.0 ebenfalls Identität: `(setf (punkt-x p) 9)`
ändert die Liste selbst, Aliase sehen es. `defclass` ist die Variante mit
Hashtabelle, Prädikat-Prüfung in jedem Accessor und Inspector-Slots:
`(defclass schiff (name (energie 100)))`.

- Objekt = eql-Hashtabelle mit `:class` → `schiff`; `eq` ist Identität.
- `make-schiff` (&key), `schiff?`, `schiff-SLOT`, `set-schiff-SLOT`.
  Accessoren auf fremden Objekten → Fehler (nicht still `nil`).
- `setf`/`incf`/`decf` ändern in place über `*setf-mutators*`
  (`register-setf-mutator`) — der Place darf ein Ausdruck sein:
  `(setf (schiff-energie (car flotte)) 5)`.
- `defmethod` dispatcht über `(gethash :class obj)` wie über den Struct-Tag.
- `type-of`/`typep`/`typecase` kennen den Klassennamen (`*class-types*`),
  Druckform `#<schiff>`. Siehe „Typen“.
- Jede Tabelle hat ein eigenes Lock — Einzelzugriffe sind sicher,
  Lesen-Ändern-Schreiben aus mehreren Goroutinen nicht: `(lock m ...)`.
- Keine Vererbung. Syntax bewusst nicht CL (`(defclass n (supers) (slots))`).

---

## `defvar` vs. `defparameter`

Beide binden eine globale Variable (CL-Compat, Makros in stdlib.lisp) und
machen den Namen special (siehe „Dynamische Variablen“).
Der Unterschied liegt im Rebind-Verhalten:

| Form | bereits gebunden? | Verhalten |
|------|-------------------|-----------|
| `defvar` | ja | **no-op** — alter Wert bleibt |
| `defparameter` | ja | **überschreibt immer** |

```lisp
(defvar *x* 1)
(defvar *x* 2)         ; no-op, *x* bleibt 1

(defparameter *y* 1)
(defparameter *y* 2)   ; *y* ist jetzt 2
```

Optionaler Docstring (3. Argument) wird akzeptiert und ignoriert.
Wert-Rebinds lösen keinen Redefine-Warn aus (der Guard greift nur bei
FUNC/LAMBDA/MACRO), landen aber im `redef-log`.

---

## Dynamische Variablen (seit 0.33.0)

`defvar` und `defparameter` erklären den Namen für **special** (CL), auch
wenn er schon gebunden ist und `defvar` den Wert stehen lässt. Das gilt
global und für immer; `makunbound` entfernt den Wert, nicht die Eigenschaft.
`define` und `setq` auf Ungebundenes machen nichts special. Ein Name ohne
`*…*` ist ein **Fehler** — sonst würde jedes `let` und jedes stdlib-Lambda
`(lambda (n) …)` auf ihn dynamisch bzw. scheitern:

```
ERR: defvar: n ohne *…* — special-Namen brauchen *n*
```

Kein Teil-Effekt: Nach dem Fehler ist `n` weder gebunden noch special.
Ebenso wird der Name nicht special, wenn das globale Binden scheitert
(z. B. `(redefine-policy 'error)` auf eine FUNC-Bindung).

`defparameter` innerhalb einer dynamischen Bindung desselben Namens setzt
die innerste Bindung (CL `symbol-value`), nicht den globalen Wert:
`(let ((*x* 2)) (defparameter *x* 9) (g))` → `9`, danach `*x*` → `1`.
`makunbound` auf einen dynamisch gebundenen Namen ist ein Fehler
(`makunbound: *x* ist dynamisch gebunden`).

**Binden:** `let`, `let*` und `progv` binden special-Namen dynamisch, für
die Dauer des Rumpfs. Alles, was in dieser Zeit läuft, sieht die Bindung —
aufgerufene Funktionen, Callbacks aus Primitiven (`mapcar`, `sort`,
`reduce`, `maphash`, …), `eval` und `load`. Danach gilt wieder der vorige
Wert, auch nach `error`, `throw` oder `return-from`. Ein `let` darf
special- und normale Namen mischen. Makros, die zu `let` expandieren
(`dolist`, `dotimes`, `loop … for`), binden dadurch ebenfalls dynamisch.

```lisp
(defvar *x* 1)
(defun g () *x*)
(let ((*x* 2)) (g))              ; → 2
(progv '(*x*) '(3) (g))          ; → 3
(g)                              ; → 1
```

**Lesen:** lexikalische Frames, dann die innerste dynamische Bindung, dann
der globale Wert. Eine lexikalische Bindung schützt also vor `progv`:
`(let ((x 2)) (progv '(x) '(1) x))` → `2`.

**Zuweisen:** `setq`, `set!`, `psetq` und `setf` auf einen special-Namen
treffen die innerste dynamische Bindung, ohne Bindung den globalen Wert.
Nach dem `let` ist die Zuweisung weg:
`(let ((*x* 2)) (setq *x* 5)) *x*` → `1`.

**Closures merken sich die Bindung nicht.** Nach dem `let` sehen sie den
dann gültigen Wert:
`(defun mach () (let ((*x* 2)) (lambda () *x*)))  (funcall (mach))` → `1`.

**Binder-Fehler:** Lambda-Parameter (`defun`, `lambda`, `defmacro`,
`flet`/`labels`, `&optional`/`&key`/`&rest`), `do`/`do*` und
`multiple-value-bind` binden lexikalisch und weisen special-Namen ab:
`defun: Parameter *x* ist special — mit let binden`. Ebenso
`destructuring-bind` (seit 0.36.0, auch in verschachtelten Mustern).
Lambda-Listen werden **bei der Definition** geprüft, nicht beim Aufruf;
`do`/`do*`, `multiple-value-bind` und `destructuring-bind` prüfen alle
Variablen, bevor etwas ausgewertet wird.
Grenze: Wird das Lambda vor dem `defvar` definiert, bindet sein Parameter
weiter lexikalisch — und ein `let` auf diesen Namen im Rumpf ebenfalls, so
verhält sich der alte Code durchgehend wie vorher (`progv` bindet immer
dynamisch):

```lisp
(defun lies () *z*)
(defun alt (*z*) (let ((*z* 3)) (list *z* (lies))))
(defvar *z* 1)
(alt 2)                          ; → (3 1)
```

**Goroutinen:** `parfunc`, `spawn`, `pool-map` und die Fitness-Worker von
`ga-calc` erben die Bindungen, die beim Start galten — dieselbe Bindung,
kein Schnappschuss: ein `setq` im Worker sieht auch der Starter. Ein `let`
im Worker gilt nur dort. HTTP-Handler (`http-serve`, `webserv`), WS-Bridge,
GUI-Callbacks und SWANK-Verbindungen beginnen ohne Bindungen und sehen den
globalen Wert.

Nicht vorhanden: `(declare (special x))`, `defconstant`, `symbol-value`/`set`.

---

## Sandbox (seit 0.34.0)

Eigene Root-Umgebung für KI-Code — zusätzlich zu `(eval (read (sigo …)))`,
das unverändert volle Rechte hat (`docs/sigo.md`).

```lisp
(make-sandbox &key zeitlimit erlaube)   ; → #<foreign sandbox>
(sandbox-eval sb form-oder-string)      ; → Wert der (letzten) Form

(define sb (make-sandbox))
(sandbox-eval sb "(defun a () 1) (defun b () 2) (+ (a) (b))")   ; → 3
(sandbox-eval sb '(system "ls"))
; ERR: sandbox: system nicht erlaubt (freigeben mit :erlaube)
```

- Eine **Form** wird in der Sandbox ausgewertet, ein **String** ganz
  gelesen (alle Formen der Reihe nach, Wert der letzten) — `read` nähme
  still nur die erste.
- Definitionen (`defun`, `define`, `defmacro` …) bleiben in der Sandbox und
  gelten für spätere Aufrufe derselben Sandbox. Zwei Sandboxen sehen
  einander nicht, global ist nichts davon sichtbar. `eval` in der Sandbox
  läuft in der Sandbox-Root.
- Form und Ergebnis gehen als Kopie über die Grenze (seit 0.37.0): Listen,
  Vektoren und Hash-Tabellen, Sharing bleibt erhalten, Zyklus → Fehler. Die
  Ergebniskopie läuft unter der Frist der Sandbox. Mutation in der Sandbox
  erreicht keine Host-Liste und umgekehrt. Eine Funktion (Lambda, Makro,
  Primitive) in der Form, auch in Vektor oder Hash-Tabelle, ist ein Fehler:
  `sandbox-eval: Funktion kann nicht in die Sandbox gereicht werden`.
- Fehler kommen als normaler Lisp-Fehler beim Aufrufer an (`trap`,
  `handler-case`, `ignore-errors`), Text und Ort unverändert. Der Fehlerwert
  (`(error l)`, Condition-Slots) ist seit 0.44.4 eine Kopie wie das Ergebnis;
  ist er zyklisch, kommt statt seiner der Fehler
  `sandbox-eval: zirkuläre Liste`.
- Ein Sprung hinaus ist seit 0.44.3 ein solcher Fehler: `return-from`/`return`
  sieht keinen `block` des Aufrufers, `throw` kein `catch`, `go` kein
  `tagbody`:
  `sandbox-eval: throw k verlässt die Sandbox – kein passendes catch in der Sandbox`.
  Vorher verließ der Sprungwert die Sandbox ohne Kopie. Sprünge innerhalb der
  Sandbox gehen wie sonst.

**Whitelist.** Erlaubt ist nur, was `src/lib/sandbox.go` ausdrücklich
freigibt (`sandboxGruppen`, `sandboxEinzeln`); jede andere Primitive aus
`BaseEnv()` — auch jede neue — ist gesperrt. Zwei Tests halten beide Listen
fest (`TestSandboxSperrliste`, `TestSandboxErlaubtListe`): Eine neue
Primitive fällt dort auf und muss bewusst eingeordnet werden. Die stdlib
(Lisp-Code) wird ganz geladen; ruft eine stdlib-Funktion etwas Gesperrtes,
scheitert sie beim Aufruf: `(shell-output "ls")` →
`sandbox: exec nicht erlaubt …`. Die Sperre greift auch über Umwege:
`(funcall 'system …)`, `apply`, `mapcar`, `(eval (list 'system …))`, ein
Makro, das zu `exec` expandiert.

**Erlaubt:** Grundmenge — Rechnen, Listen- und Kern-Primitiven, Strings,
Regex, Vektoren, Sequenzen, Hash-Tabellen, JSON, `type-of`/`typep`,
CL-Kompat (`sort` …), `format`, `sprintf`, Zeit (`now`, `format-time`,
`sleep`), `read`, `documentation`, `memstats`, `env-symbols` — und die
Standard-Freigaben:

| Gruppe | Namen |
|---|---|
| Ausgabe | `print`, `println`, `printf`, `format t`, `warn`, `err-write` |
| Goroutinen | `parfunc`, `spawn`, `chan-*`, `lock-make`, `lock` |
| Datei lesen | `file-read`, `file-readline`, `file-exists?`, `file-stat`, `directory-files`, `get-working-directory`, `get-file-path` |

**Gesperrt** (Stand 0.34.0, Wahrheit ist `TestSandboxSperrliste`):

| Gruppe | Namen |
|---|---|
| Spezialformen | `exec`, `load`, `defmain` |
| sigo (KI-Aufrufe) | `sigo`, `sigo*`, `sigo-request`, `sigo-models`, `sigo-model-info`, `sigo-reference`, `sigo-usage`, `sigo-costs`, `sigo-budget` — mit Datei lesen zusammen wäre das ein Weg nach außen; freigeben mit `:erlaube` |
| Shell | `system` |
| Datei schreiben | `file-write`, `file-writeline`, `file-append`, `file-delete`, `fprintf`, `set-working-directory` |
| Prozess | `exit`, `argv`, `getenv`, `environ`, `lisp-implementation-version` |
| stdin | `read-line`, `gets`, `slurp` |
| Redefinition, Trace | `redefine-policy`, `redef-log`, `redef-log-clear`, `trace`, `trace?`, `untrace` |
| sigo global | `sigo-host`, `sigo-system-prompt`, `sigo-usage-reset` |
| Sandbox | `make-sandbox`, `sandbox-eval` — nie freigebbar: `make-sandbox: sandbox-eval ist nicht freigebbar` |
| Dienste | `pg-*`, `maxima-*`, `http-*`, `ws-*`, `webserv`, `ga-*`, `browser-open` |

**`:erlaube`** schaltet einzelne gesperrte Namen frei:
`(make-sandbox :erlaube '(file-write getenv))`. Ein unbekannter oder ohnehin
erlaubter Name ist ein Fehler — laut statt still:
`make-sandbox: car ist keine sperrbare Funktion`.

**Zeitlimit.** `:zeitlimit` in Sekunden, Zahl > 0, Standard 10. Es gilt pro
`sandbox-eval`-Aufruf, auch in Callbacks (`mapcar`, `sort`, `maphash`,
`format ~/fun/` …), in `parfunc`-Workern und in `spawn`-Goroutinen. Eine
`spawn`-Goroutine, die das `sandbox-eval` überlebt, endet mit der Frist.
Meldungen:

- `sandbox-eval` kehrt immer zur Frist zurück:
  `sandbox: Zeitlimit 1 s überschritten`;
- `spawn`: `spawn: eval: cancelled` auf stderr, im Channel
  `(:error "eval: cancelled")`.

`sleep`, `chan-recv`, `chan-send`, `chan-select`, `pg-query` und `pg-exec`
brechen beim Fristablauf ab (`eval: cancelled`; Postgres bricht auch das
Statement auf dem Server ab) — auch außerhalb der Sandbox, z. B. im
`parfunc`-Worker nach `:timeout`.

Grenzen: Was den Abbruch nicht sieht (`lock`-Deadlock, ein großes `sort`,
ein Regex, ein `sigo`-HTTP-Aufruf), läuft im Hintergrund weiter — bis zum
nächsten Funktionsaufruf oder Schleifendurchlauf, ein Deadlock für immer.
`sandbox-eval` wartet darauf nicht. `sigo` hat seinen eigenen Timeout
(`GOLISP_SIGO_TIMEOUT`) und dauert oft länger als 10 s — KI-Code, der selbst
`sigo` ruft, braucht ein höheres `:zeitlimit`.

**Funktion aus der Sandbox.** `(sandbox-eval sb 'fib)` liefert die Funktion.
Außerhalb aufgerufen bleibt sie eingeschränkt (ihre Umgebung ist die
Sandbox), läuft aber **ohne Zeitlimit** — das gilt nur innerhalb von
`sandbox-eval`. Umgekehrt geht es seit 0.37.0 nicht mehr: eine Funktion in
der Form, die der Aufrufer hineinreicht, ist ein Fehler. Sie liefe mit
vollen Rechten, und die Sandbox könnte über `(car f)`/`(cdr f)` und `rplaca`
ihren Code umschreiben, den der Host danach ausführt.

**Prozessweit bleibt:** Ein `defvar` in der Sandbox macht den Namen auch
außerhalb special. Docstrings (`documentation`) und Redefinitionen
(`(redef-log)`, `REDEF:`-Warnungen) der Sandbox landen in den globalen
Registern.

**Speicher:** Jede Sandbox kostet rund 1 MB (eigenes `BaseEnv` + stdlib) und
wird bis Prozessende nicht freigegeben. Eine Sandbox anlegen und
wiederverwenden, nicht eine pro Aufruf. Speicher- und CPU-Quoten gibt es nicht.

**Datei lesen ist erlaubt:** KI-Code kann damit Geheimnisse lesen
(`~/.netrc`, Schlüsseldateien). `getenv` bleibt gesperrt. `file-read` liest
in der Sandbox nur reguläre Dateien — `/dev/zero`, FIFOs und `sys-stdin`
→ `file-read: in der Sandbox nur reguläre Dateien: /dev/zero`. Ebenso
`file-read` mit `:position`/`:length` und `file-readline` — auch außerhalb der
Sandbox nur reguläre Dateien.

---

## Zeichen (seit 0.43.0)

Zeichen sind ein eigener Typ `character` wie in CL — eine Rune (Unicode-
Codepunkt). Bis 0.42.0 gab es keine; `string->list` lieferte
Ein-Zeichen-Strings.

```lisp
#\a  #\ä  #\(                       ; Literale: ein Zeichen nach #\
#\Space #\Newline #\Tab #\Return    ; Namen, Groß-/Kleinschreibung egal
(char "Käse" 1)                     ; → #\ä (Rune-Index wie subseq)
(char "abc" 3)                      ; → Fehler: Index 3 außerhalb … (Länge 3)
(char-code #\a) (code-char 97)      ; → 97, #\a
(code-char 55296)                   ; → () (Surrogat; ebenso negativ, > #x10FFFF)
(char= #\a #\a #\a) (char< #\a #\b #\c) ; mehrstellig wie CL
(char/= #\a #\b #\a)                ; → () (alle paarweise verschieden?)
(char-equal #\a #\A) (char-lessp #\a #\B) ; ohne Groß-/Kleinschreibung
(upper-case-p #\Ä) (lower-case-p #\ß) ; → t, () (ß hat kein Gegenstück)
(graphic-char-p #\Tab)              ; → () (Steuerzeichen; #\Space ist graphisch)
(standard-char-p #\ä)               ; → () (nur die 96 CL-Standardzeichen)
(digit-char-p #\f 16)               ; → 15 (Ziffernwert, radix 2..36)
(digit-char 11 16)                  ; → #\B (Umkehrung, Buchstaben groß)
(char-name #\Space) (name-char "tab") ; → "Space", #\Tab
(string #\a) (string 'foo)          ; → "a", "foo" (String-Designator)
(character "a") (coerce 'x 'character) ; → #\a, #\x (Designator der Länge 1)
(string-upcase #\a) (string= #\a "a") ; → "A", t (String-Designator)
(string->list "ab")                 ; → (#\a #\b)
(list->string (list #\a #\b))       ; → "ab"
```

- **Reader:** `#\ab`, `#\Foo`, `#\` am Eingabeende sind Lesefehler mit
  Zeile — nie still das erste Zeichen nehmen. Nur die vier Namen oben
  (keine vollständige CL-Namenstabelle).
- **Drucker:** `print`/`~s` → `#\a`, Leerraum immer benannt
  (`#\Space`) — `(read (format nil "~s" c))` liefert dasselbe Zeichen.
  `~a` und `~c` → das Zeichen selbst; `~@c` → `#\a`, `~:c` → Name.
  `princ`/`prin1` gibt es in golisp2 nicht; `print` druckt wie `prin1`.
- **Vergleich:** `eql`/`equal?` nach Wert. Verschiedene Typen sind nie
  gleich: `(equal? #\a "a")` → `()`, `(eql #\a 97)` → `()`. `eq` auf
  Zeichen ist wie bei Zahlen immer `()` (kein Zeichen-Cache; CL lässt es
  offen, clisp/sbcl liefern `t`). `=` und `<` nehmen nur Zahlen —
  `char=`/`char<` verwenden. Hash-Schlüssel nach Wert (`eql` und `equal`).
- **FORMAT `~c`** verlangt ein Zeichen; String oder Zahl → Fehler (CL).
  `printf`/`sprintf` `%c` bleibt C-treu: Codepunkt, Zeichen oder
  Ein-Zeichen-String. `sscanf` `%c` liefert weiter einen Ein-Zeichen-String.
- **JSON:** ein Zeichen wird als Ein-Zeichen-String kodiert.
- **Breaking (0.43.0):** `string->list` liefert Zeichen, `list->string`
  nimmt nur Zeichen, `coerce` folgt (`(coerce "ab" 'list)` → `(#\a #\b)`).
  Altcode mit `(equal? x "a")` auf Elementen von `string->list` liefert
  still `()` — auf `(eql x #\a)` bzw. `char=` umstellen. Strings
  verkettet `string-append`/`string-join`, nicht `list->string`.
- **Vergleiche (0.44.0):** alle zwölf CL-Vergleiche, mehrstellig.
  `char/=`/`char-not-equal` prüfen alle Paare, die übrigen benachbarte.
  Ohne Groß-/Kleinschreibung werden die Großbuchstaben verglichen (wie
  clisp; sbcl nimmt die kleinen — sichtbar nur bei ``[\]^_` `` gegen
  Buchstaben: `(char-lessp #\_ #\a)` → `()`, sbcl `t`).
- **Prädikate:** `alpha-char-p`/`alphanumericp` nach Go-`unicode`
  (Buchstabe, Ziffer — `alphanumericp` erkennt auch arabische Ziffern wie
  clisp/sbcl, `digit-char-p` nur lateinische). `upper-case-p`/`lower-case-p`
  nur mit Gegenstück: `ß` und Titelbuchstaben (`ǅ`) zählen nicht (wie clisp;
  sbcl: `(both-case-p #\ǅ)` → `t`). `graphic-char-p`: alles außer
  Steuerzeichen (C0, DEL, C1).
- **Namen:** `char-name`/`name-char` kennen nur die vier Reader-Namen;
  clisp/sbcl nennen jedes Zeichen (`"LATIN_SMALL_LETTER_A"`) und kennen
  mehr Namen (`"Linefeed"`) — golisp2 liefert dort `()`.
- **String-Designatoren:** `string`, `character`, `name-char`,
  `string-upcase`/`string-downcase` und `string= string/= string<
  string> string<= string>=` nehmen String, Zeichen oder Symbol (eine
  Quelle: `stringDesignator`, `characters.go`). golisp2-eigene
  String-Funktionen (`string-append`, `string-length` …) bleiben bei
  Strings. Zahlen sind keine Designatoren: `(character 65)` → Fehler (CL;
  clisp liefert `#\A`).
- **Typen:** `standard-char` (Untertyp von `character`) und `base-char`
  (jedes Zeichen, wie clisp; sbcl: nur Codes unter 128).
- Keine veränderbaren Strings (`(setf (char s i) …)` gibt es nicht).

## Typen: `type-of` und `typep`

```lisp
(type-of 3)                        ; → integer
(type-of 3.5)                      ; → float
(type-of :k)                       ; → keyword
(typep 3 'number)                  ; → t   (integer → rational → real → number)
(typep x '(or string symbol))
(typep n '(integer 0 (10)))        ; 0 ≤ n < 10
(typep x '(satisfies gerade?))     ; eigenes Prädikat
(typecase x                        ; Verzweigung nach Typ, key einmal ausgewertet
  (integer 'ganz)
  ((or string symbol) 'text)
  (otherwise 'sonst))              ; t geht auch; ohne Treffer → ()
(etypecase x (integer 'ganz))      ; ohne Treffer → Fehler
(check-type x (integer 0 *))       ; → () oder Fehler "check-type: x ist -1, nicht vom Typ …"
(subtypep 'integer 'number)        ; → t, t   (zwei Werte: Untertyp? sicher?)
(subtypep 'integer '(integer 0 9)) ; → (), () (nicht entscheidbar)
(deftype ziffer () '(integer 0 9)) ; eigener Typname
(deftype bis (&optional (n '*))    ; mit Parametern: (typep x '(bis 5))
  (list 'integer 0 n))
```

Hierarchie und Typnamen stehen an genau einer Stelle: `*type-parents*`
in `src/embed/types.lisp`. Structs (`defstruct`) und Conditions
(`define-condition`) sind eigene Typen; ihre Namen kollidieren laut
(`WARN:`), nie still — der eingebaute Typ gewinnt vor Struct, Struct vor
Condition.

**Bewusste Abweichungen von CL:**
- `(typep 3.0 'integer)` → `()`: `integer` und `float` folgen der Zahlart,
  nicht dem Wert (siehe „Zahlen“).
- `type-of` liefert `integer`/`float`, nicht `fixnum`/`double-float`.
- Structs sind Listen: `(typep p 'cons)` → `t`. Ein Literal `'(punkt 1 2)`
  gilt als `punkt`, wenn `punkt` registriert ist und die Länge passt.
- defclass-Objekte sind Hashtabellen: `(type-of s)` → `schiff`,
  `(typep s 'hash-table)` und `(typep s 'atom)` → `t`, `(subtypep 'schiff
  'hash-table)` → `t t`. Druckform `#<schiff>` (nur der Name — Objekte
  dürfen zyklisch sein). Eine Tabelle mit `:class` → unregistriertes Symbol
  bleibt `hash-table` für `type-of`, druckt sich aber als `#<symbol>`.
- Go-Handles (Channel, Lock, GA, Webserver, Maxima-Session,
  pg-Verbindung, Sandbox) sind `foreign`, Druckform `#<foreign channel>`
  usw.; `foreign` und `macro` sind golisp2-eigene Typen.
- `type-of` eines Zeichens ist `character` (clisp/sbcl: `standard-char`).
- Vektoren nur eindimensional, ohne Fill-Pointer. Das
  Literal `#(…)` wertet seine Elemente nicht aus und liefert bei jedem
  Lesen einen neuen Vektor; Vektoren sind selbstauswertend. `equal?`
  vergleicht Vektoren nach Identität (CL `equal`). `sort` nimmt Vektoren
  (neuer Vektor, nicht-destruktiv); `mapcar`/`apply`/`append` sind wie in
  CL nur für Listen und werfen bei Vektoren oder Punktpaaren einen Fehler.
- Sequenzfunktionen (`elt subseq copy-seq concatenate map some find
  find-if position position-if count count-if`) nehmen Listen und Vektoren,
  **keine Strings** (Strings als Sequenzen zurückgestellt, Zeichen-Spec
  2026-12-04 „Stufe 2“) — Ausnahme `subseq`/`copy-seq`:
  `(subseq "hallo" 1 3)` → `"al"`, Indizes nach Zeichen (Runes) wie
  `length`/`substring`. Nur `:test`/`:key`, kein
  `:start`/`:end`/`:from-end`. Default-Test `eql` (Go-Primitive; Zahlen nach Zahlart und
  Wert, sonst Identität) — Strings mit `:test 'equal?` suchen.
- `deftype`: `&optional` ohne Default ist `()`, nicht `*` — `(&optional (n '*))`
  schreiben. Namen eingebauter Typen, Structs und Conditions sind ein Fehler
  (der deftype wäre nie erreichbar); `defstruct`/`define-condition` über einen
  deftype-Namen warnt, der Struct bzw. die Condition gewinnt. Ein deftype,
  der sich selbst enthält, läuft endlos (wie in CL).
- `etypecase`/`check-type` werfen einfachen `error` (fangbar als `error`/
  `lisp-error`), kein `type-error`; `check-type` ohne `store-value`-Restart.

**Nicht vorhanden / keine Typen:**
- Alist/Plist sind keine Typen (auch in CL nicht) → `(satisfies …)`.
- `subtypep` entscheidet eingebaute Typen, `atom`, Structs, Conditions,
  `deftype`, `or`/`and`/`member`/`eql` und Zahlbereiche; `not`, `satisfies`
  und Bereichsfälle, die nicht sicher passen, liefern `() ()`.
- Noch nicht vorhanden: `ctypecase`.

---

## `loop` — Iteration (CL-Praxis-Kern)

`loop` (embed/loop.lisp) ist ein reines Lisp-Makro: die Klauseln werden
zur Expansionszeit geparst und in `let` + `while` übersetzt — keine
Laufzeitkosten gegenüber handgeschriebener Schleife.

**Klauseln:**

```lisp
(loop for i from 1 to 5 collect i)            ; → (1 2 3 4 5)
(loop for i from 0 below 4 by 2 collect i)    ; → (0 2)   below = exklusiv
(loop for i from 5 downto 1 collect i)        ; → (5 4 3 2 1)
(loop for x in '(a b c) collect x)            ; → (a b c)
(loop repeat 3 do (tick))
(loop for i from 1 to 6 when (= 0 (mod i 2)) sum i)   ; → 12
(loop for x in '(3 9 1) maximize x)           ; → 9
(loop for i from 1 to 10 until (> i 3) collect i)     ; → (1 2 3)
(loop for i from 1 to 3 do (log i) finally (fertig))
(loop for x in l do (when (bad? x) (return x)))   ; → erstes bad-Element
(loop (setq n (+ n 1)) (when (> n 9) (return n))) ; einfache Form
```

Jede Expansion steht wie in CL in `(block nil …)`: `(return x)` beendet
die Schleife sofort mit `x`, `finally` läuft dann nicht. Sind alle
Argumente zusammengesetzte Formen (keine Schlüsselwörter), ist `loop` die
einfache CL-Endlosschleife über den Rumpf. `dolist`/`dotimes` stehen
ebenso in `(block nil …)` (seit 0.38.0).

- Iteration: `repeat`, `for … from [to|below|downto] [by]`, `for … in`
- Bedingungen: `when`/`unless` (je eine Folgeklausel), `while`/`until`
- Rumpf: `do`, `finally`
- Akkumulation: `collect`, `append`, `sum`, `count`, `maximize`, `minimize`

**Einschränkungen gegenüber CL (bewusst):**

- Eine Akkumulator-Familie pro loop: `collect`/`append` **oder**
  `sum`/`count` **oder** `maximize`/`minimize`. Familienwechsel ist ein
  Fehler zur Expansionszeit (in CL ebenfalls ein Fehler).
- `when`/`unless` ohne `and`-Kettung und ohne `else`.
- Kein Destructuring in `for`, kein `across`,
  kein `initially`, kein `= / then`-Schritt, kein `named`.
- Syntaxfehler melden sich zur Expansionszeit mit Klausel-Angabe.
