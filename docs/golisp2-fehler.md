# golisp2 — Fehler- und Fallstrick-Archiv

> Sammlung aller bekannten golisp2-Stolperfallen, Dokubugs und
> Dialekt-Limitationen, gesammelt bei der Lispbuch-Überarbeitung.
> Quelle der Wahrheit für Fallstricke bleibt CLAUDE.md (Abschnitt
> „Kritische Fallstricke"); diese Datei archiviert sie TODO-gerecht
> mit Status + Kontext für spätere Nachbereitung.
>
> Status-Legende:
> - **[FIXED]** — im golisp2-Quellcode behoben
> - **[DOKU-FIXED]** — Doku-Fehler korrigiert (Code unverändert)
> - **[OPEN-DOKU]** — Doku lückenhaft/irreführend, Code korrekt
> - **[LIMITATION]** — bewusste Dialekt-Entscheidung, kein Bug
> - **[KNOWN]** — Verhalten bestätigt, beim Arbeiten beachten

Stand: 20260815

---

## A. Korrigierte Doku-Fehler (CLAUDE.md)

### A1. Fehlermodell: `catch` vs `trap`  [DOKU-FIXED]
**Datum:** 20260815 (Kap15)
**Symptom:** CLAUDE.md zeigte `(catch (/ 1 0) (lambda (e) ...))` als
Fehlerfänger. Tatsächlich crasht das — `catch` fängt nur `throw`-Sentinels,
keine errors.
**Korrektur:** CLAUDE.md-Abschnitt „Fehlermodell" auf `(trap ...)` umgestellt
+ Warnung ergänzt. Memory-Eintrag `golisp2-catch-vs-trap-fehlermodell.md`.
**Wahrheit (Quelle `src/lib/eval_control.go`):**
- `catch`/`throw` = CL-dynamischer Kontrollsprung `(catch tag body...)` /
  `(throw tag wert)` — fängt **nur** `*throwValue`, keine errors.
- `trap` = error-handler `(trap body handler)` — Handler kriegt Fehler-String,
  fängt LispError + Go-Primitive-Fehler, lässt throw/return-from durch.
**Kapitel-Lehre:** Kap15 Abschnitt 5 + Aufgabe 5.

---

## B. Bestätigte Dialekt-Limitationen (bewusst, keine Bugs)

### B1. `defstruct` generiert kein `-p`-Prädikat  [LIMITATION]
**Datum:** 20260815 (Kap15)
**Symptom:** `(punkt-p x)` → „unbekanntes Symbol". CL generiert das Prädikat
automatisch, golisp2 nicht.
**Workaround:** selbst bauen —
`(defun X-p (v) (and (list? v) (equal? (car v) (quote X))))`
(Typ-Tag = erstes Symbol der Listen-Repräsentation).
**Grund:** bewusst klein gehalten (Kapitel 1: „Was kann weg?").
**Kapitel-Lehre:** Kap15 Abschnitt defstruct + Aufgabe 2.

### B2. `defstruct` ohne `:include` (Vererbung)  [LIMITATION]
**Datum:** 20260815 (Kap15)
**Symptom:** `(defstruct (sportwagen :include fahrzeug) ...)` →
`make-sportwagen` unbekannt. Vererbung nicht unterstützt.
**Workaround:** Felder manuell koppeln oder flache Struktur.
**Grund:** golisp2 verzichtet auf CLOS-Nähe.
**Kapitel-Lehre:** Kap15 CL-Tabelle + Aufgabe 7.

### B3. `setf` nur eine Place pro Form  [LIMITATION]
**Datum:** 20260815 (Kap15)
**Symptom:** `(setf a 1 b 2)` → „zu viele Argumente". CL erlaubt Multi-Place.
**Workaround:** separate `(setf a 1)` `(setf b 2)`.
**Kapitel-Lehre:** Kap15 Abschnitt setf + Aufgabe 7.

### B4. `setf (nth i ...)` braucht Symbol als Place  [FIXED 0.37.0]
**Behoben 0.37.0:** `setf` auf `car`/`cdr`/`nth`/`cadr`/`second` … ändert die
Zelle selbst (`rplaca`), verschachtelte Places gehen: `(setf (nth 2 (nth 1 m)) 99)`.

**Datum:** 20260815 (Kap15)
**Symptom:** `(setf (nth 2 (nth 1 matrix)) 99)` →
„nth-Place-Argument muss ein Symbol sein". Kein Chaining wie CL.
**Ursache:** immutable cells → golisp2 rebindet äusserste Variable; Rebinding
gibt es nur für Symbole, nicht Ausdrücke.
**Workaround:** Zeile extrahieren, ändern, Matrix rebinden.
**Kapitel-Lehre:** Kap15 Aufgabe 1.

### B5. Keine `rplaca`/`rplacd` (immutable cells)  [FIXED 0.37.0]
**Behoben 0.37.0:** `rplaca`, `rplacd`, `nconc`, `nthcdr` sind Primitiven
(`src/lib/cons_mutation.go`), `setf` mutiert, defstruct-Objekte haben Identität.
0.38.2: Zyklen über Vektoren (`(aset v 0 v)`, Liste ↔ Vektor) rissen beim Drucken den Prozess mit `fatal error: stack overflow` (kein `recover`, auch SWANK tot). Behoben: Drucker markiert `#<…zirkulär>`, Tiefenlimit zählt durch Vektoren. Hash-Tabellen, `equal?` und `equal`-Schlüssel waren nie betroffen (nur Name bzw. Identität).
0.37.1: `copy-list` ist ebenfalls Go-Primitive (iterativ, Ring-sicher): Ringliste → „copy-list: zirkuläre Liste“, lange Listen (200000 Elemente) gehen.
Bewusst offen (Spec 2026-11-22 §6): `car`/`cdr` auf LAMBDA/MACRO liefern die
echte Parameterliste bzw. den Rumpf — `rplaca` auf `(car f)` ändert den Code und
umgeht `checkLambdaList`. Darum sperrt `sandbox-eval` Funktionen in der
hineingereichten Form (sonst schriebe die Sandbox Host-Code um); aus der
Sandbox zurückgegebene Funktionen bleiben erlaubt. Gequotete Literale zu ändern ändert still den Code
(CL: undefiniert). `equal`-Hash-Tabellen finden einen danach mutierten Schlüssel
nicht mehr.

**Bereits bekannt** (CLAUDE.md Rekursion & Performance). Hier bestätigt:
`rplaca`/`rplacd` = unbekannte Symbole. `setf` simuliert Mutation via Rebinding.
**Kapitel-Lehre:** Kap13 (Immutable Cells), Kap15 CL-Tabelle.

### B6. Arithmetik-Namen: `floor`/`mod`, nicht `div`/`quotient`  [TEILWEISE BEHOBEN]
**Datum:** 20260815 (Kap15), aktualisiert 20260903
**Symptom:** `div`/`quotient`/`modulo` → unbekannt.
**Verfügbar:** `floor`, `ceiling`, `truncate`, `round` (alle CL-Semantik, 2 Werte:
Quotient + Rest), `mod`/`remainder` (Rest).
**Achtung:** CL-Code-Port braucht weiterhin Namensanpassung für `div`/`quotient`/`modulo`.

### B7. Kein `ignore-errors`, kein `handler-case`  [LIMITATION]
**Datum:** 20260815 (Kap15)
**Symptom:** `ignore-errors` unbekannt. Fehlerbehandlung nur via `trap`
(ein Handler, ein String, kein Typ-Dispatch).
**Workaround:** `trap` mit String-Parsing für differnzierte Behandlung, oder
vorab `if`-Prüfung (vorzuziehen).
**Kapitel-Lehre:** Kap15 Abschnitt trap + Aufgabe 5.

---

## C. Bestätigte Verhaltens-Fallstricke (beim Arbeiten beachten)

### C1. `throw` ohne `catch` ist fatal — `trap` fängt nicht  [KNOWN]
**Datum:** 20260815 (Kap15)
**Symptom:** `(throw 'lost 1)` ohne umschliessendes catch → crash.
`trap` fängt es **nicht** (throw ist Kontrollfluss-Sentinel, wird durchgereicht).
**Kapitel-Lehre:** Kap15 Fallstrick 2.

### C2. `catch` fängt keine errors  [KNOWN]
**Datum:** 20260815 (Kap15)
**Symptom:** `(catch 'tag (error "boom"))` → crash (nicht gefangen).
`catch` fängt nur `throw`, nie `error`. Fehler → `trap`.
**Kapitel-Lehre:** Kap15 Fallstrick 1 (der zentrale).

### C3. `define (name args) body` ist ungültig  [FIXED 20260902]
**Datum:** 20260813 (Kap13), 20260815 (Kap15)
**Symptom:** `(define (f x) ...)` → „define: Syntax: (define name value)".
golisp2 `define` nimmt nur `(define name value)`, keine Funktionsdefinition.
**Fix:** `defun` nutzen. (CL/Gewohnheits-Falle.)
**Kapitel-Lehre:** Kap13.
**Fix 20260902:** `evalDefine` akzeptiert jetzt auch
`(define (name params...) body...)` als Zucker für
`(define name (lambda (params...) body...))` — Semantik identisch zu
`defun`. Die Gewohnheits-Falle existiert nicht mehr.

### C4. Mehrfachwerte kollabieren in single-value-Kontext  [KNOWN]
**Datum:** 20260815 (Kap15)
**Symptom:** `(define x (values 1 2 3))` → `x` ist `1`, nicht `(1 2 3)`.
Wer alle Werte will: `multiple-value-bind` / `multiple-value-list`.
**Kapitel-Lehre:** Kap15 Abschnitt Mehrfachwerte + Konzept 5.

### C5. `set!` gibt Symbol (Variablenname) zurueck, nicht den Wert  [FIXED 0.44.1]
**Datum:** 20260815 (Kap17)
**Symptom:** `(set! x (cons "neu" x))` → Rueckgabe ist das Symbol `x`,
nicht die neue Liste. `(define r (set! x 5))` → `r` = Symbol `x`, nicht `5`.
**Ursache:** golisp2 `set!` (Rebinding) evaluiert zum Namen, nicht zum Wert
(abweichend von CL `setq`, das den Wert liefert; Scheme `set!` ist
unspezifiziert).
**Workaround:** nach `set!` den Variablennamen explizit als Rueckgabe
angeben — in `cond`/Lambda-Bodies via `begin`:
`(begin (set! tasks (cons arg tasks)) tasks)`.
**Kapitel-Lehre:** Kap17 todo-System + Aufgabe 3 (make-todo-system).
**Achtung:** Viele Closure-basierte Zustandssysteme (let-over-lambda)
brauchen diese `begin`-Form — sonst gibt die Aktion den Namen statt des
aktuellen Werts zurueck.
**Fix (0.44.1):** `set!` teilt sich die Paar-Schleife mit `setq`
(`setzePaare`): liefert den letzten Wert, setzt mehrere Paare
(`(set! x 1 y 2)` → `2`; vorher still nur `x`, Rückgabe `x`), ungerade
Anzahl → Fehler. Einziger Unterschied bleibt: ungebunden → Fehler statt
globaler Neuanlage. Die `begin`-Form ist nicht mehr nötig.

---

## D. Aus CLAUDE.md „Kritische Fallstricke" (Referenz, dort detailliert)

Diese 8 sind in CLAUDE.md dokumentiert und gültig — hier nur Index:

1. Kein `undefine` — letzter Schreiber gewinnt (Primitiv-Überschreibung warnt REDEF).
2. Spezialformen vor Makros geprüft — `defmacro if` ist toter Code.
3. `eq` = Pointer, `equal?` = strukturell; nil ist Singleton.
4. `(eval form)` läuft im globalen Env, nicht Lambda-Scope.
5. `rg` muss `*.lisp` einschließen.
6. SWANK: kein Reverse-RPC, `read-line` nur am TTY.
7. `(car '())`/`(cdr '())` → `()` ab Commit b18ce54 (20260813) [FIXED].
8. `(sigo-models)` kann Alias+Kanonisch doppelt liefern — dedupen.

---

## E. Offene TODOs / Nachbereitung

- **[TODO]** Bei nächster golisp2-Quellcode-Arbeit prüfen, ob `defstruct -p`
  und/oder `:include` leicht nachrüstbar — aktuell per Workaround umgangen.
- **[TODO]** `setf`-Multi-Place und verschachtelte Places evtl. als
  Makro-Erweiterung in golisp2 möglich (Kap14-Wissen) — falls Bedarf.
- **[TODO]** `ignore-errors`-Äquivalent als dünnes Makro über `trap` bauen?
- **[TODO]** Bei Kapitel-Portierung CL→golisp2 stets Arithmetik-Namen
  anpassen (`floor`/`mod` statt `div`/`quotient`/`truncate`).

---

## F. Runde golisp2dfs: Mehrfachwerte, Channels, Gotchas (20261018, 0.5.1)

Fund-Quelle: golisp2dfs (DataFlowSystem, `exp/dfs`). Umgesetzt (Plan
20261018): Mehrfachwerte in Spezialformen, Channels mit Timeout/Schließen,
`spawn` mit Ergebnis-Channel, `chan-select`.

### F1. Mehrfachwerte in Spezialformen (`lock`, `case`, 21 Formen)  [FIXED 0.2.1]
**Symptom:** Spezialformen, die das Ergebnis eines Teilausdrucks inspizieren,
sahen die Mehrfachwert-Zelle statt des Primärwerts: `lock` meldete „kein
Mutex“ (Mutex aus `gethash` o. ä.), `case` nahm still den falschen Zweig.
**Fix:** 21 Spezialformen packen Mehrfachwerte über `Primary()` aus
(u. a. `lock`, `case`, `catch`/`throw`, `do`, `define`, `,@`, `exec`, `load`).
Eine Quelle: `Primary()` in `types.go`.

### F2. `cond`-Klausel ohne Körper wertete den Test doppelt aus  [FIXED 0.5.1]
**Symptom:** `(cond ('foo))` → Fehler „unbekanntes Symbol 'foo'“;
`(cond ((list 1 2)))` rief `(1 2)` als Funktion auf.
**Fix:** Klausel ohne Körper liefert den **Primärwert** des Tests (CL).

### F3. `prog1`/`prog2`/`or` reichten Mehrfachwerte durch  [FIXED 0.5.1]
**Symptom:** `(multiple-value-list (prog1 (values 1 2) 3))` → `(1 2)`.
**Fix:** `prog1`, `prog2` und vordere Formen von `or` liefern nur den
Primärwert (CL). Die letzte Form von `or` bleibt Tail; `and` unverändert.

### F4. `parfunc :timeout` ignorierte Bruchteile  [FIXED 0.5.1]
**Symptom:** `:timeout 0.2` wirkte nicht (kein Timeout), ohne Fehlermeldung.
**Fix:** Bruchteile werden gelesen; Nicht-Zahl oder negativ → Fehler
`parfunc: :timeout erwartet Zahl >= 0 (Sekunden)`.
**Beachten [KNOWN]:** Das Argument wird nicht ausgewertet — nur Zahl-Literal.
**Beachten:** `:timeout 0` heißt bei `parfunc` „kein Timeout“, bei
`chan-recv` und `chan-select` dagegen „sofort zurück, nicht warten“.

### F5. Channels ohne Timeout, try, close, select  [FIXED 0.3.0 / 0.5.0]
**Symptom:** `chan-recv` blockierte ewig (auch auf geschlossenem Channel).
**Fix:** `(chan-recv ch [:timeout sek])` → `(values x t)` / `(values nil nil)`;
neu `chan-try-recv`, `chan-try-send`, `chan-close`, `chan-closed?`
(geschlossen **und** leer); `chan-send` auf geschlossenem Channel → Fehler;
`(chan-select chans [:timeout sek])` → `(values x t i)` / `(values nil nil nil)`.

### F6. `spawn`-Fehler nur auf stderr  [FIXED 0.4.0]
**Symptom:** `(spawn fn)` lieferte `nil`; Ergebnis und Fehler gingen verloren.
**Fix:** `spawn` liefert einen Ergebnis-Channel mit genau einer Nachricht
`(:ok wert)` bzw. `(:error "text")`. Die stderr-Meldung bleibt.

### F7. `puthash`-Argumentreihenfolge  [KNOWN]
`(puthash key table value)` — Tabelle an 2. Stelle, anders als Emacs Lisp
`(puthash key value table)`. Empfohlen: `(setf (gethash k h) v)`.

### F8. `sleep` in Millisekunden, `:timeout` in Sekunden  [KNOWN]
`(sleep ms)` erwartet Millisekunden; `:timeout` (`chan-recv`, `chan-select`,
`parfunc`) Sekunden. `(sleep 0.05)` wirkt praktisch nicht.

### F9. Fehlende CL-Namen, `last`, `member :test`  [LIMITATION]
- `stringp`, `consp`, `string=`, `equal` fehlen → `string?`,
  `(typep x 'cons)`, `equal?`.
- `(member x l)` kennt kein `:test` und vergleicht Strings strukturell.
- `(last l)` liefert das Element, nicht die letzte Zelle.
- `(slurp)` liest stdin (Datei → `file-read`); `(gets)` am Eingabeende
  → Fehler `gets: EOF`, nicht `nil`.

---

## G. Ganzzahl-Typ: zwei Zahlarten (20261116, 0.31.0)

Seit 0.31.0 gibt es Ganzzahl (`int64`) und Float (`float64`). Vorher war jede
Zahl ein `float64`. Regeln: `docs/lisp-semantik.md`, Abschnitt „Zahlen“.

### G1. Ganzzahlen über 2^53 wurden still gerundet  [FIXED 0.31.0]
**Symptom:** `(+ 9007199254740992 1)` → `9007199254740992`.
**Fix:** Ganzzahlen rechnen exakt auf `int64`: → `9007199254740993`.

### G2. Überlauf ist ein Fehler  [KNOWN]
`(* 99999999999 99999999999)` → Fehler `*: Ganzzahl-Überlauf` (vorher
`9.9999999998e+21`). Es gibt kein Bignum. Wer den Näherungswert will, rechnet
mit Floats: `(* 99999999999.0 99999999999)` → `9.9999999998e+21`.

### G3. Floats drucken mit Punkt  [KNOWN]
`(sqrt 16)` → `4.0`, `(* 1.5 2)` → `3.0`, `1e3` → `1000.0` (vorher `4`, `3`,
`1000`). Auch `(format nil "~d" 3.0)` → `"3.0"`. Für eine Ganzzahl:
`(round x)`, `(floor x)` oder `(format nil "~,0:f" x)`.

### G4. `1` und `1.0` sind bei `eql`/`equal?` verschieden  [KNOWN]
`(eql 1 1.0)` und `(equal? 1 1.0)` → `()` (vorher `t`). `(= 1 1.0)` → `t`.
Folgen: `(member 1.0 (list 1 2))` → `()`, `(case 1.0 (1 …))` trifft nicht,
`1` und `1.0` sind zwei Hash-Schlüssel, `(catch 1 (throw 1.0 …))` passt nicht.
`(typep 3.0 'integer)` → `()`.

### G5. Float als Index oder Anzahl ist ein Fehler  [KNOWN]
`(nth 1.7 l)` → Fehler `nth: ganze Zahl erwartet, got 1.7` (vorher `()`).
Das gilt auch für `2.0` und für `aref`, `substring`, `iota`, `dotimes`,
`loop repeat`, `evenp`. Typische Falle: `(nth (/ n 2) l)` geht nur, wenn `n`
gerade ist — `(/ 7 2)` → `3.5`. Abhilfe: `(nth (floor n 2) l)`.

### G6. `(random 1.0)` liefert einen Float  [FIXED 0.31.0]
`(random 1.0)` → Float in [0, 1) (vorher immer `0`). `(random 10)` → Ganzzahl.

### G7. JSON behält die Zahlart  [KNOWN]
`(json-encode 3.0)` → `"3.0"`, `(json-parse "3.0")` → `3.0`,
`(json-parse "3")` → `3` (Ganzzahl). Ganzzahlen bis `int64` bleiben exakt:
`(json-parse "9007199254740993")` → `9007199254740993`.

### G8. Ganzzahl gegen Float über 2^53 ist ungenau  [LIMITATION]
`(= 9007199254740993 9007199254740992.0)` → `t`. Beim gemischten Vergleich
wird die Ganzzahl nach Float gewandelt. Ganzzahl gegen Ganzzahl ist exakt.

### G9. `(random)`, `~va`, `(length "abc")`, `~r` mit Float  [FIXED 0.32.0, 20261117]
- `(random)` ohne Argument liefert einen Float aus [0, 1) (vorher eine große Ganzzahl —
  `(< (random) 0.4)` in den Demos war dadurch fast nie wahr).
- `~va`/`~vs` verbrauchen den Breiten-Parameter vor dem Wert (CL 22.3), wie schon `~vd`:
  `(format nil "~va|" 5 3)` → `"3    |"`.
- `(length "abc")` → `3` (vorher `cdr: Liste erwartet`).
- `~r` ohne Basis mit Float ist ein Fehler (CL verlangt eine Ganzzahl), vorher still gekürzt;
  `~nr` druckt einen Float wie `~a`, wie `~d`.


## H. Dynamische Variablen (20261117, 0.33.0)

Seit 0.33.0 sind `defvar`-/`defparameter`-Namen special wie in CL. Regeln:
`docs/lisp-semantik.md`, Abschnitt „Dynamische Variablen“.

### H1. `let` auf einen `defvar`-Namen bindet dynamisch  [FIXED 0.33.0]
**Symptom:** `(defvar *x* 1) (defun g () *x*) (let ((*x* 2)) (g))` → `1`;
die aufgerufene Funktion sah die Bindung nie.
**Fix:** → `2`. Gilt für `let`, `let*` und Makros, die zu `let` expandieren
(`dolist`, `dotimes`, `loop … for`). `destructuring-bind` ist seit 0.36.0
eine Spezialform und weist special-Namen ab (J5).

### H2. `progv` wirkt jetzt auf aufgerufene Funktionen  [FIXED 0.33.0]
**Symptom:** `(progv '(*x*) '(3) (g))` → `1`; `progv` legte nur ein
lexikalisches Child-Env an und überdeckte lexikalische Bindungen.
**Fix:** → `3`. Eine lexikalische Bindung schützt jetzt wie in CL:
`(let ((x 2)) (progv '(x) '(1) x))` → `2`.

### H3. Lambda-Parameter, `do`, `multiple-value-bind` mit special-Namen  [KNOWN]
`(defvar *x* 1) (defun f (*x*) …)` → Fehler
`defun: Parameter *x* ist special — mit let binden`. Ebenso `do`/`do*`
(`do: Variable *x* ist special …`) und `multiple-value-bind`. CL bände
dynamisch; golisp2 bindet dort nur lexikalisch und meldet es laut.
Abhilfe: anderer Parametername oder `(let ((*x* p)) …)` im Rumpf.

### H4. Lambda vor dem `defvar` bindet weiter lexikalisch  [LIMITATION]
Lambda-Listen werden bei der Definition geprüft, nicht beim Aufruf (kostet
sonst auf dem heißesten Pfad). `(defun alt (*z*) (list *z* (lies)))
(defvar *z* 1) (alt 2)` → `(2 1)`: `alt` bindet `*z*` lexikalisch, `lies`
sieht den globalen Wert. Abhilfe: `defvar` vor den Funktionen. Siehe H8.

### H5. Closure merkt sich die Bindung nicht  [KNOWN]
`(defun mach () (let ((*x* 2)) (lambda () *x*)))  (funcall (mach))` → `1`
(vor 0.33.0: `2`). Wie CL: die Bindung endet mit dem `let`. Wer den Wert
festhalten will, bindet ihn lexikalisch: `(let ((w *x*)) (lambda () w))`.

### H6. Handler beginnen ohne Bindungen  [KNOWN]
HTTP-Handler (`http-serve`, `webserv`), WS-Bridge, GUI-Callbacks und
SWANK-Verbindungen sehen nur die globalen Werte, auch wenn der Server in
einem `let` gestartet wurde. `parfunc`, `spawn`, `pool-map` und `ga-calc`
erben dagegen die Bindungen; ein `setq` im Worker trifft dieselbe Bindung
und ist für den Starter sichtbar.

### H7. `defvar` ohne `*…*` ist ein Fehler; interne Variablen umbenannt  [KNOWN]
`(defvar n 1)` → `defvar: n ohne *…* — special-Namen brauchen *n*`
(ebenso `defparameter`). Zuerst war es nur eine Warnung — dann scheiterten
nach `(defvar x)` `remove`, `handler-case`, `ignore-errors`, `defstruct` und
`typecase`, weil die stdlib zur Laufzeit `(lambda (x) …)` erzeugt. Kein
Teil-Effekt: Nach dem Fehler ist der Name weder gebunden noch special.
Interne Variablen heißen deshalb `*generic-registry*` (vorher
`%generic-registry`), `*swank--insp-…*` (vorher `swank--insp-…`) und
`*tf-err-tag*` (vorher `%tf-err-tag`). Wer sie direkt benutzt hat, muss
nachziehen.

### H8. `let` auf einen lexikalisch gebundenen special-Namen  [FIXED 0.33.0]
**Symptom:** `(defun dbl (*p*) (let ((*p* (* *p* 2))) *p*)) (defvar *p* 0)
(dbl 5)` → `5`: das `let` band dynamisch, gelesen wurde aber der Parameter.
**Fix:** → `10`. Hält ein lexikalischer Frame den Namen (Parameter von vor
dem `defvar`), bindet `let`/`let*` ihn lexikalisch weiter; `progv` bleibt
dynamisch.

### H9. `defparameter` in einer dynamischen Bindung  [FIXED 0.33.0]
**Symptom:** `(let ((*x* 2)) (defparameter *x* 9) (g))` → `2`, danach
`*x*` → `9`: der globale Wert wurde gesetzt, die Bindung nicht.
**Fix:** → `9`, danach `1` — wie CL (`symbol-value`).

### H10. `makunbound` in einer dynamischen Bindung  [FIXED 0.33.0]
`(let ((*x* 2)) (makunbound '*x*))` entfernte still den globalen Wert. Jetzt
Fehler `makunbound: *x* ist dynamisch gebunden`.

## I. Sandbox (20261117, 0.34.0)

Seit 0.34.0 gibt es `make-sandbox`/`sandbox-eval` für KI-Code. Regeln:
`docs/lisp-semantik.md`, Abschnitt „Sandbox“. Jede Sandbox baut ein eigenes
`BaseEnv` — dabei fielen zwei globale Zustände auf, die nur das zuletzt
gebaute Env kannten. Sie betrafen vorher schon jede weitere
SWANK-Verbindung (`handleConn` baut je Verbindung ein `BaseEnv`).

### I1. `~/fun/` suchte im zuletzt gebauten Env  [FIXED 0.34.0]
**Symptom:** `format` merkte sich das Env in der globalen `globalFormatEnv`,
der letzte `RegisterFormat`-Aufruf gewann. Nach `(make-sandbox)` hätte
`(format nil "~/up/" "hi")` die globale Funktion `up` nicht mehr gefunden.
**Fix:** `format` fängt sein Env bei der Registrierung: global → `"HI"`; in
der Sandbox findet `~/fun/` nur Sandbox-Funktionen
(`format: ~/up/: env: unbekanntes Symbol 'up'`).

### I2. `trace`-Zustand war global  [FIXED 0.34.0]
**Symptom:** `RegisterTrace` setzte Root und Originale global zurück. Nach
`(trace 'tr) (make-sandbox)` fand `(untrace 'tr)` das Original nicht mehr.
**Fix:** Zustand je Root-Env → `(untrace 'tr)` → `tr`.

### I3. Zeitlimit hielt bei blockierenden Operationen nicht  [FIXED 0.34.0, Rest LIMITATION]
**Symptom:** Mit `:zeitlimit 1` hing `sandbox-eval` bei `(sleep 3000)` 3 s,
bei `chan-recv`/`chan-send`/`chan-select` ohne Partner und beim
`lock`-Deadlock für immer.
**Fix:** `sandbox-eval` wertet in eigener Goroutine aus und kehrt immer zur
Frist zurück; `sleep` und `chan-*` brechen mit dem Kontext ab.
**Rest:** Was den Abbruch nicht sieht (`lock`, großes `sort`, Regex,
`sigo`-HTTP-Aufruf), läuft im Hintergrund weiter, ein `lock`-Deadlock für
immer. `sigo` hat seinen eigenen Timeout (`GOLISP_SIGO_TIMEOUT`).

### I4. Speicher pro Sandbox bleibt  [LIMITATION]
Jede Sandbox kostet rund 1 MB (eigenes `BaseEnv` + stdlib, gemessen mit
`(memstats)`: 10 Sandboxen ≈ +11 MB) und wird bis Prozessende nicht
freigegeben (Zustandstabelle in `sandbox.go`). Eine Sandbox wiederverwenden
statt eine pro Aufruf. Quoten für Speicher und CPU gibt es nicht.

### I5. Callbacks sehen den Abbruch-Kontext auch außerhalb der Sandbox  [KNOWN]
Verhaltensänderung: Callbacks aus Primitiven (`mapcar`, `sort`, `maphash`,
`format ~/fun/` …) erben jetzt den Abbruch-Kontext des Aufrufers — nötig,
damit das Zeitlimit dort greift. Eine Endlosschleife in einem
`mapcar`-Callback innerhalb eines abgebrochenen `parfunc :timeout` bricht
jetzt ab; vorher lief sie still weiter. Ebenso brechen `sleep` und `chan-*`
im abgebrochenen Worker jetzt mit `eval: cancelled` ab.

### I6. Verschachtelte Sandbox hatte volle Rechte  [FIXED 0.34.0]
**Symptom:** `(make-sandbox :erlaube '(make-sandbox sandbox-eval))` — darin
konnte eine neue Sandbox sich `system` freigeben.
**Fix:** `make-sandbox`/`sandbox-eval` sind nie freigebbar →
`make-sandbox: make-sandbox ist nicht freigebbar`.

### I7. `file-read` auf Gerätedateien  [FIXED 0.34.0]
**Symptom:** `(file-read "/dev/zero")` in der Sandbox las ohne Ende und fraß
Speicher bis zum Absturz.
**Fix:** In der Sandbox liest `file-read` nur reguläre Dateien (auch nicht
`sys-stdin`); außerhalb unverändert.

## J. destructuring-bind und Makro-Lambda-Listen (20261118, 0.36.0)

`destructuring-bind` ist seit 0.36.0 eine Spezialform und bindet über
denselben Weg wie Lambda-Listen. Regeln: `docs/lisp-semantik.md`,
Abschnitt „Lambda-Listen“.

### J1. `destructuring-bind` nur flach  [FIXED 0.36.0]
**Symptom:** Verschachtelte Muster, Punktpaare und `&optional`/`&rest`/`&key`
waren ein Fehler (`destructuring-bind: &rest nicht unterstützt …`).
**Fix:** Lambda-Liste wie CL:
`(destructuring-bind (a (b &optional (c 9)) . r) '(1 (2) 3 4) (list a b c r))`
→ `(1 2 9 (3 4))`.

### J2. Falsche Anzahl ging still durch  [FIXED 0.36.0, Breaking]
**Symptom:** `(destructuring-bind (a b) '(1) b)` → `()`; überzählige Werte
wurden ignoriert.
**Fix:** Fehler `destructuring-bind: zu wenige Werte (brauche 'b')` bzw.
`destructuring-bind: zu viele Werte (2 überzählig)`. `&optional` und `&rest`
erlauben die Abweichung.

### J3. Makros zerlegten nicht verschachtelt  [FIXED 0.36.0]
**Symptom:** `(defmacro mit-paar ((x y) &body body) …)` wurde angenommen, der
Aufruf scheiterte mit `lambda: Parameter muss Atom sein`.
**Fix:** `defmacro` und `macrolet` zerlegen verschachtelt wie CL. Fehler beim
Makro-Aufruf behalten das Präfix `lambda:`
(`lambda: Liste erwartet für (x y), bekam p`).

### J4. Muster in `lambda`/`defun` erst beim Aufruf gemeldet  [FIXED 0.36.0]
**Symptom:** `(lambda ((a b)) a)`, `(lambda (&key ((:kw v) 1)) v)` und
`(lambda (&rest (a b)) a)` wurden angenommen und scheiterten erst beim
Aufruf, teils irreführend (`unbekanntes Schlüsselwort :kw`,
`unbekanntes Symbol 'a'`).
**Fix:** Definitionsfehler mit dem Namen der definierenden Form:
`lambda: Parameter muss Atom sein`, `defun: Parameter muss Atom sein`; in
`defmacro`: `defmacro: verschachteltes Muster nur an Pflichtstellen`.

### J5. special-Name in `destructuring-bind`  [KNOWN]
Vor 0.36.0 expandierte `destructuring-bind` zu `let` und band
`(defvar *x* 1)`-Namen dynamisch. Jetzt Fehler wie bei Lambda-Parametern (H3):
`destructuring-bind: Parameter *x* ist special — mit let binden`.
`macroexpand` liefert für `destructuring-bind` keine `let`-Kette mehr.

### J6. Muster in `&optional`/`&key`/`&rest`  [LIMITATION]
CL erlaubt sie, golisp2 nicht:
`destructuring-bind: verschachteltes Muster nur an Pflichtstellen`. `&whole`
und `&environment` gibt es nicht.

## K. Kleinkram (20261118, 0.36.1)

### K1. `(quote)` und `(if)` gingen still durch  [FIXED 0.36.1, Breaking]
**Symptom:** `(quote)` → `()`, `(if)` und `(if t)` → `()`; überzählige Teile
(`(quote a b)`, `(if t 1 2 3)`) wurden still ignoriert.
**Fix:** Wie CL: `quote` braucht genau 1 Argument, `if` 2 oder 3. Sonst
`quote: Syntax: (quote x)` bzw. `if: Syntax: (if test dann [sonst])`.

### K2. Zweites `maxima-close` war ein Fehler  [FIXED 0.36.1]
**Symptom:** `(maxima-close s)` zweimal → `maxima-close: Session bereits
geschlossen`; der Zustand wurde dabei ohne Lock gelesen (Datenrennen mit
nebenläufigem `maxima-eval`).
**Fix:** Zweites `maxima-close` → `t`. `maxima-eval` nach dem Schließen
meldet weiter `maxima-eval: Session bereits geschlossen`.

### K3. Postgres ignorierte Sandbox-Frist und `parfunc :timeout`  [FIXED 0.36.1]
**Symptom:** `(pg-query db "select pg_sleep(5)")` lief nach Ablauf der Frist
weiter — `sandbox-eval` kehrte zwar zurück, das Statement lief aber im
Hintergrund und auf dem Server bis zum Ende.
**Fix:** `pg-query`/`pg-exec` brechen mit dem Kontext ab (`eval: cancelled`),
der Treiber bricht das Statement auf dem Server ab. Kein eigenes `:timeout`:
die Frist kommt von Sandbox oder `parfunc`.

## L. Kleinkram (20261118, 0.36.2)

### L1. `load` einer leeren Datei lieferte rohes Go-nil  [FIXED 0.36.2]
**Symptom:** `(handler-case (load "leer.lisp") (error (e) …))` →
`panic recovered: … nil pointer dereference in (pair? RAW__1)`;
`(list (load "leer.lisp"))` → `list: Argument 1 ist nil`. Ebenso Dateien
nur mit Leerraum oder Kommentar.
**Fix:** `load` liefert wie bisher den Wert der letzten Form, bei leerer
Datei `()` (wie `sandbox-eval` mit leerem String).

### L2. KI-Referenz: „`3.0` ist `integer`"  [FIXED 0.36.2, nur Doku]
**Symptom:** `ki-referenz.md` (Abschnitt Typen), `referenz_cn.md` und das
Tutorial (`type-of`) beschrieben noch das Float-only-Modell vor 0.31.
**Fix:** `3.0` ist `float`: `(typep 3.0 'integer)` → `()`.

### L3. `(-)` ohne Argumente lieferte `0`  [FIXED 0.36.2]
**Symptom:** `(-)` → `0`; Common Lisp verlangt mindestens ein Argument.
Ebenso `(apply - '())`.
**Fix:** `(-)` → Fehler `-: min. 1 Argument`. `(- x)` negiert weiter,
`(+)` → `0` und `(*)` → `1` bleiben (wie CL). `(/)` war schon ein Fehler
(`/: min. 2 Argumente`; seit 0.36.5 `/: min. 1 Argument`, und `(/ x)` ist
jetzt `(/ 1 x)`, siehe L8).

### L4. `flatten` übernahm leere Teillisten als Atom  [FIXED 0.36.2]
**Symptom:** `(flatten '((1 2) () (3 (4 5))))` → `(1 2 () 3 4 5)`, weil
`(pair? ())` falsch ist.
**Fix:** `()` trägt nichts bei (wie `alexandria:flatten`) →
`(1 2 3 4 5)`. Da `nil` und `()` dasselbe sind, fällt auch `nil` weg:
`(flatten '(1 nil 2))` → `(1 2)`.

### L5. `push` lieferte das Symbol statt der neuen Liste  [FIXED 0.36.3]
**Symptom:** `(let ((xs '(2 3))) (push 1 xs))` → `xs` (Folge von C5:
das Makro expandierte zu `set!`). `push`/`pop` auf Places
(`(push x (car l))`, `(gethash k h)`, Struct-Slot) → `set!: Syntax`.
**Fix:** `push` und `pop` expandieren zu `setf` → `push` liefert die
neue Liste `(1 2 3)` (CL), beide gehen auf jeden `setf`-Place.
Place-Teilformen werden wie bei `incf`/`decf` zweimal ausgewertet.
`pushnew` gibt es nicht. `set!` lieferte damals noch das Symbol (C5, seit 0.44.1 behoben).

### L6. Go-Handles als leere Liste oder Schein-Funktion  [FIXED 0.36.4]
**Symptom:** `pg-connect`, `maxima-open` und `http-serve`/`webserv`
lieferten eine LIST-Cell mit leerem Car/Cdr: Druckform `(NIL)`,
`(length s)` → `1`, `(type-of s)` → Go-Panic in `%cons-type`.
`chan-make`, `lock-make` und `ga-create` lieferten eine FUNC-Cell mit
Platzhalter: `type-of` → `compiled-function`, `(funcall (chan-make))`
→ rohes Go-nil.
**Fix:** alle sechs über `MakeForeign`/`ForeignObj` (Tags
`pg-connection`, `maxima-session`, `webserver`, `channel`, `mutex`,
`ga`): `type-of` → `foreign`, Druckform `#<foreign channel>` usw.,
`length`/`funcall` → Fehler. Die Port-Angabe in der Webserver-Druckform
entfällt (`(http-port srv)`).

### L7. `length` meldete den Fehler des inneren `cdr`  [FIXED 0.36.5]
**Symptom:** `(length 5)` und `(length '(1 2 . 3))` → `cdr: Liste erwartet`
statt einer Meldung, die `length` nennt.
**Fix:** `length` prüft Nicht-Sequenzen und unechte Listen selbst:
`length: Sequenz erwartet: 5`, `length: keine echte Liste: (1 2 . 3)`.

### L8. `(/ x)` mit einem Argument war ein Fehler  [FIXED 0.36.5]
**Symptom:** `(/ 5)` → `/: min. 2 Argumente`; CL verlangt `(/ x)` ≡ `(/ 1 x)`.
**Fix:** `fnDiv` setzt bei einem Argument `1` davor und nutzt denselben
Codepfad. `(/ 5)` → `0.2`, `(/ 0)` → `Division durch 0`, `(/)` → `/: min. 1 Argument`.

## M. Fehlermeldungen (20261204, 0.39.2)

### M1. `(let (x) …)` panikte  [FIXED 0.39.2]
**Symptom:** `(let (x) (print x))` und `let*` ebenso → `eval: panic recovered:
… nil pointer dereference`; `(let ((x 1 2)) x)` verwarf `2` still.
**Fix:** `letBindung` (`eval_core.go`) für `let`/`let*` samt dynamischem
Pfad: `x` und `(x)` binden NIL (CL), `(x init)` wie bisher, alles andere →
`let: Bindung muss Symbol oder (symbol wert) sein, got 5`.

### M2. `dolist` über Nicht-Liste meldete `car: Liste erwartet`  [FIXED 0.39.2]
**Symptom:** `(dolist (z "a b") …)` → `car: Liste erwartet` an `(car G__1)`.
**Fix:** das Makro prüft einmal vor der Schleife mit `%liste-pruefen`
(O(1), nur der Kopf): `dolist: Liste erwartet, got "a b"`. Ein unechter
Rest wie `(1 . 2)` fällt weiterhin erst im `car` auf.

### M3. Überzählige `)` hieß `reader: leeres Token`  [FIXED 0.39.2]
**Symptom:** `(print 1))` → `reader: leeres Token`, ohne Zeile.
**Fix:** `readExpr` erkennt `)` selbst. Außerhalb jeder Liste:
`reader: überzählige ')' in Zeile N`; nach `'`, `` ` ``, `,`, `#'` oder
`.` in einer Liste: `reader: Ausdruck erwartet, ')' gefunden in Zeile N`.
Zeilen zählen ab dem Anfang des gelesenen Texts (bei `Read` nach `TrimSpace`).

## N. catch/throw-Tags (20261204, 0.41.0)

### N1. String-Tags passten nach Inhalt  [FIXED 0.41.0, Breaking]
**Symptom:** `(catch "x" (throw "x" 1))` → `1`, obwohl die zwei Literale
verschiedene Strings sind (bewusste Abweichung von CL).
**Fix:** Tags vergleicht `catch` jetzt nur per `eql` wie CL: Strings nach
Identität. Zwei Literale → `throw: kein passendes catch für Tag "x"`;
`(let ((tag "x")) (catch tag (throw tag 1)))` → `1`. Tags am besten als
Symbol: `(catch 'x (throw 'x 1))`.

## O. Lücken (20261204, 0.42.0)

### O1. `subseq` lehnte Strings ab  [FIXED 0.42.0]
**Symptom:** `(subseq "hallo" 1 3)` → `subseq: Sequenz (Liste oder Vektor)
erwartet, got "hallo"`.
**Fix:** `subseq` und `copy-seq` nehmen Strings (CL), Indizes nach Zeichen
(Runes) wie `length`/`substring`: `(subseq "hallo" 1 3)` → `"al"`.
Bereichsfehler wie bei Listen. Die übrigen Sequenzfunktionen (`elt`, `find`,
`position`, `count`, `remove`, `member`, `map`, `some`, `concatenate 'string`,
`reverse`) lehnen Strings weiter ab (Strings als Sequenzen zurückgestellt;
seit 0.43.0 gibt es Zeichen, siehe P1).

### O2. `boundp` fehlte  [FIXED 0.42.0]
**Symptom:** `(boundp 'x)` → `env: unbekanntes Symbol 'boundp'`.
**Fix:** `boundp` (CL) über `lookupSym` ab Root-Env: globaler oder
dynamischer Wert → `t`, lexikalische Bindung nicht (anders als `bound?`).
Lisp-1: `(boundp 'car)` → `t`.

### O3. `(error "x ~a" 5)` → `zu viele Argumente`  [FIXED 0.42.0]
**Fix:** mit Zusatzargumenten formatiert `error` wie `(format nil …)` (CL).
**Abweichung CL:** ohne Zusatzargumente bleibt der Text unverändert, ein `~`
darin literal (CL deutete ihn als Direktive). `(error 'typ :slot v)` ist
weiterhin kein CL-Condition-Aufruf — dafür `signal`.

### O4. Reader-Fehler ohne Zeile  [FIXED 0.42.0]
**Symptom:** `reader: fehlendes )`, `reader: ungeschlossener String`,
`reader: unbekanntes Dispatch-Zeichen #q` — ohne Ort.
**Fix:** alle Reader-Fehler nennen die Zeile. Offene Konstrukte nennen ihre
Startzeile: `reader: fehlendes ) zu '(' aus Zeile N` (auch für das frühere
`unerwartetes EOF in Liste`), `reader: ungeschlossener String aus Zeile N`;
sonst `… in Zeile N`. Kein Code wertet die Texte aus (stdin/REPL zählen
Klammern selbst), darum kein Sentinel-Fehler.

---

*Pflegehinweis:* Neue Funde unten anfügen (Datum + Kapitel + Status).
Quelle der Wahrheit für die 8 Kern-Fallstricke bleibt CLAUDE.md.

## P. Zeichen-Typ (20261204, 0.43.0)

### P1. Keine Characters  [FIXED 0.43.0]
**Symptom:** `#\a` → `reader: unbekanntes Dispatch-Zeichen #\ in Zeile 1`;
`char`, `char-code`, `code-char`, `characterp` unbekannt;
`(string->list "ab")` → `("a" "b")`; `(format nil "~c" "a")` → `"a"`.
**Fix:** eigener Typ `character` (Rune in `Cell.Int`, Cell wächst nicht),
Reader `#\a`/`#\Space`…, Drucker mit Round-Trip, `eql`/`equal?`/Hash nach
Wert, Primitive `char characterp char-code code-char char= char<
char-upcase char-downcase alpha-char-p digit-char-p string` (CL).
**Breaking:** `string->list` liefert Zeichen, `list->string` nimmt nur
Zeichen, `coerce` folgt; `~c` verlangt ein Zeichen. **Falle:** Altcode,
der Elemente von `string->list` mit `(equal? z "(")` vergleicht, liefert
still `()` — auf `(eql z #\()` oder `char=` umstellen.
**Nebenbei:** die Klammerzähler von stdin-Modus und REPL (`countParens`,
`countDepth`) überspringen `#\x` — sonst hielten sie `#\(` für eine offene
Klammer und `#\"` für einen String-Anfang.

### P2. Zwei eigene Klammerzähler neben dem Reader  [FIXED 0.43.1]

`countParens` (stdin) und `countDepth` (REPL) entschieden mit eigenen
Regeln, ob eine Eingabe vollständig ist, und wichen vom Reader ab:
`(` / `)` / `"` in `;`-Kommentaren zählten (stdin hing bis „unbalanced
expression“ oder trennte mitten in der Form), `countDepth` ignorierte ab dem
ersten `;` den ganzen Rest (mehrzeilige REPL-Form mit Kommentar endete
nie), Shebang-Zeilen zählten, `a#\(` galt als Zeichen statt als Atom + `(`.
**Fix:** eine Quelle `KlammerTiefe` in `reader.go`, sie läuft mit dem
Reader selbst (`skipWS`, `readString`, `readZeichen`, `atomEnde`). Ein
offener String gilt jetzt als unvollständig (Fortsetzung statt Lesefehler).

## Q. return-from (20261224, 0.44.2)

### Q1. `return-from` ohne `block`: nichtssagend und nicht fangbar  [FIXED 0.44.2]
**Symptom:** `(defun g () (return-from g 1)) (g)` → `ERR: return-from: g`
ohne Ort; `trap`/`ignore-errors`/`handler-case` fingen es nicht, weil das
Sprungsignal als Kontrollfluss durchlief.
**Fix:** aktive Blöcke stehen als Marken in `ectx.dyn` (`mitBlock`,
`hatBlock` in `dynvar.go`). Ohne passende Marke gibt es einen normalen
Fehler mit Ort und Aufrufkette. `defun` legt bewusst weiter keinen Block an
(TCO).
**Offen:** `(go tag)` ohne `tagbody` hat dasselbe Problem.

### Q2. Sprung aus der Sandbox in den Host  [FIXED 0.44.3]
**Symptom:** `(block b (sandbox-eval (make-sandbox) "(return-from b 5)"))` → 5:
Sandbox-Code steuerte den Kontrollfluss des Hosts, und der Sprungwert kam ohne
`sandboxKopie` heraus.
**Fix:** `sandbox-eval` gibt keine Block-Marken mehr hinein; es gilt der
Fehler aus Q1 („kein umgebender block …“), fangbar mit `trap`. Entkommende
`throw`- und `go`-Signale macht `grenzFehler` (`sandbox.go`) an der Grenze zu
normalen Fehlern (`sandbox-eval: throw k verlässt die Sandbox …`).

### Q3. Fehlerwert verließ die Sandbox ohne Kopie  [FIXED 0.44.4]
**Symptom:** Sandbox-Code warf `(error l)`; änderte der Host den mit `trap`
oder `handler-case` gefangenen Wert (`rplaca`), änderte er auch `l` in der
Sandbox.
**Fix:** `grenzFehler` ersetzt den Wert des `LispError` durch seine
`sandboxKopie`; Ort und Aufrufkette bleiben. Ein zyklischer Fehlerwert ergibt
`sandbox-eval: zirkuläre Liste`.

## R. Tiefengrenze und Tail-Position (20261224, 0.46.2)

### R1. Endlosrekursion über Rückrufe riss den Prozess ab  [FIXED 0.46.2]
**Symptom:** `(defun f (x) (mapcar f (list x))) (f 1)` → Go `fatal error: stack
overflow`, von `trap` nicht fangbar; aus `sandbox-eval` starb der Host mit.
Ebenso über `funcall`, `apply`, `sort`, `maphash`, `some`/`find`/… mit `:test`/
`:key`, `eval`, `format` `~/f/`, getracte Funktionen; `parfunc` in sich selbst
füllte den Speicher.
**Ursache:** FUNC-Aufrufe ohne `dyn`/`run` liefen über `fn.Fn(args)`, die Hülle
setzte `evalCtx{}` ein; `callFuncCtx`, `eval` und `parfunc` begannen bei Tiefe 0.
**Fix:** ein FUNC-Aufrufweg `callFunc` (`eval_core.go`), der die Tiefe erhöht und
prüft. Ohne eigene Zählung rekursierten außerdem `quasiquote` (jetzt iterativ
über cdr), `format`-Blöcke/`~?`, `macroexpand-all` und verschachtelte Muster.
Der Tiefenfehler geht ohne Präfix durch `load`, `format`, `error`, `exec`: ein
Präfix je Ebene wüchse quadratisch.
**Merke:** Go verdoppelt den Stack und bricht bei 1 GB ab, nutzbar sind 512 MiB,
also 5368 Byte je Tiefeneinheit; `TestStackJeTiefe` misst jeden Weg.
**Offen war:** Go-Rekursion über *Daten* statt Aufrufe — `append` mit 12 Mio.
Elementen und der Reader bei Millionen offener Klammern; beides behoben in 0.50.0
(U2, U3). Weiter rekursiv über die Länge: `readRest` (flache Liste mit Millionen
Elementen im Quelltext) und `macroexpand-all` (über cdr, aber tiefengeprüft, also
fangbar).

### R2. Letzte Form von `and`/`or` war keine Tail-Position  [FIXED 0.46.2]
**Symptom:** `(defun ta (n) (and t (if (= n 0) 'ok (ta (- n 1))))) (ta 200000)`
→ Tiefengrenze.
**Fix:** beide laufen im Trampolin von `evalWithCtx`; `evalAnd`/`evalOr` entfallen.
**Nicht Tail** (bewusst offen): `cond`-Klausel ohne Rumpf, `the`, `eval-when`,
`eval`, Ergebnisform von `do`/`do*` (`flet` & Co. siehe R3, `funcall`/`apply` R4).

### R3. Rumpf von `flet`/`labels`/`macrolet`/`symbol-macrolet`/`multiple-value-bind` war keine Tail-Position  [FIXED 0.49.1]
**Symptom:** `(defun f (n) (if (= n 0) 'ok (flet ((g (x) (- x 1))) (f (g n))))) (f 300000)`
→ Tiefengrenze.
**Fix:** die Hilfsfunktionen liefern Rumpf und Env, `evalWithCtx` wertet den Rumpf
wie bei `let` aus (letzte Form per `continue`, ein Atom direkt, damit die Fehlerzeile
bleibt). Ohne `wrapBegin`-Zelle zeigt ein Fehler im Rumpf jetzt die Zeile der Form
statt `in (begin …)`.
**Merke:** wie bei `if`/`let` nennt die Aufrufkette je Frame nur den ersten und
letzten Tail-Aufruf; `(flet ((g () (h))) (g))` zeigt `(g)` nicht mehr. Endlose
Tail-Rekursion darüber endet nur noch per Abbruch/`:zeitlimit`.

### R4. `funcall`/`apply` in Tail-Position verbrauchten Tiefe  [FIXED 0.49.2]
**Symptom:** `(defun f (n) (if (= n 0) 'ok (funcall f (- n 1)))) (f 300000)` → Tiefengrenze;
ebenso `apply`, Continuation-Passing.
**Fix:** `defZielPrim` (`stellenzahl.go`) gibt funcall/apply ein Feld `ziel`, das Ziel und
Argumente liefert (Env der Registrierung, Stellenzahl geprüft). `evalWithCtx` folgt der
Kette (`zielAufloesen`, auch `(funcall 'apply f l)`) und bindet eine Lambda über
`lambdaEnv` wie `applyLambda`, dann `continue`. **Nur** wenn `funcall`/`apply` selbst in
Tail-Position steht **und** das Ziel eine Lambda ist; ein FUNC-Ziel und `(mapcar funcall …)`
gehen den alten Weg über `callFunc`. Ein umdefiniertes `funcall` hat kein `ziel`.
**Merke:** die Aufrufkette nennt jetzt die `funcall`-/`apply`-Form (auch als Argument,
dort ist sie Tail ihres Frames). Endlose Tail-Rekursion über funcall/apply endet nur noch
per Abbruch/`:zeitlimit`; `rueckruf_tiefe_test.go` prüft die Tiefe darum über Nicht-Tail-Wege.

## S. FORMAT-Bedingung (20261229, 0.48.0)

### S1. `~[ ~]` lief auf einer Kopie des Zustands  [FIXED 0.48.0]
**Symptom:** `(format nil "~[~a~]|~a" 0 5 6)` → `5|5` statt `5|6` (ebenso
`~:[`, `~@[`); `(format nil "~[~a~]" 0)` → `()` statt Fehler, `~[~q~]` → `""`;
`~^` in einer Klausel beendete die umgebende `~{` nicht; `~&` in einer Klausel
sah die Spalte nicht.
**Ursache:** `klausel` (`format_blocks.go`) baute einen eigenen `fmtState` und
übernahm nur dessen Ausgabe — Index, Fehler und `~^` gingen verloren. Das
`~^`-Flag verlor auch `~( ~)`.
**Fix:** die Klausel läuft auf demselben `st`; danach wird `st.ectx` auf den
vorigen Wert gesetzt, sonst wüchse die Tiefe mit jeder Klausel. `emitConditional`
und `emitCase` reichen `~^` nach außen. Breaking: laute statt stiller Fehler.
Dazu wie CL:
- `~n[` nimmt n, `~#[` die Zahl der restlichen Argumente, `~v[` das nächste
  Argument (nil → Argument verbrauchen); keins wird sonst verbraucht.
- Index keine Ganzzahl (`'x`, `"a"`, nil, 1.5) → `format: ~[ braucht eine
  Ganzzahl, nicht …` statt still 0.
- Fehlt `~]`, `~}` oder `~)` → `format: schließendes ~] fehlt` (`findBlock`).
- `~&` am Zeilenanfang schrieb trotzdem einen Umbruch (`"a~%~&b"` → `a\n\nb`).

## T. JSON-Kodierung von Ringlisten (20261229, 0.49.0)

### T1. `json-encode` lief bei einer Cdr-Ringliste endlos  [FIXED 0.49.0]
**Symptom:** `(let ((l (list 1 2))) (nconc l l) (json-encode l))` kehrte nie
zurück und füllte den Speicher, auch in `sandbox-eval`; ebenso eine
Hash-Tabelle mit Ringliste als Parameter von `pg-query`/`pg-exec`, `ws-emit`,
Rückgaben von `ws-export`-Handlern.
**Ursache:** `cellToJSONValue` (`jsoncell.go`) lief im Fall LIST ohne
Ringprüfung über die Cdr-Kette. Die Tiefengrenze 64 fängt nur Ringe über
Car, Hash-Tabelle und Vektor.
**Fix:** derselbe Brent-Wächter wie `properList`/`CellToSlice`
(`neuerRing`/`errZirkulaer`, O(1) Speicher, ohne messbare Bremse) →
`CellToJSON: zirkuläre Liste`. `pgParams` ruft jetzt zuerst `CellToJSON` und
sucht erst danach mit `jsonNilPfad` nach `()`: die Suche läuft nur noch über
endliche, gültige Strukturen. Vorher hätte sie bei einer Liste, deren beide
Elemente auf sie selbst zeigen, an der Tiefengrenze in den Nachbarn
weitergesucht (2^64 Wege).

## U. FORMAT-Zeile, Teillisten, append, Reader-Tiefe (20261229, 0.50.0)

### U1. FORMAT: `~&`, `~T`, `~:{`, `~n{` wichen von CL ab  [FIXED 0.50.0]
**Symptom:** `"~&a"` → `\na` statt `a`, `"a~0&b"` → `a\nb`; `~&` in `~( ~)`/`~?`
sah die äußere Zeile nicht; `"a~%b~10Tx"` zählte die Spalte ab Ausgabebeginn;
`"~:{~a ~}" '((1 2) (3 4))` → `1 2 3 4 ` statt `1 3 `, `~^` in `~:{` brach die
ganze Ausgabe ab (Text nach der Schleife fehlte); `~1{` ignorierte die Höchstzahl.
**Fix:** eine Hilfe `zeile` (`format_dirs.go`) liefert Zeilentext und Zeilenanfang,
Unterzustände (`kind`) erben die äußere Zeile; Ziel-String zählt mit (wie sbcl).
`~:{` führt den Rumpf je Teilliste einmal aus, `~^` beendet den Schritt, `~:^` nach
der letzten Teilliste die Iteration; `~n{`/`~v{` begrenzen die Durchläufe.
**Merke:** bei Ziel `t` ist die Terminalspalte unbekannt: `~&` am Anfang schreibt
einen Umbruch, `~2&` zwei, `~0&` keinen. Breaking: `"~:{~a~}" '((1 2))` → `1`.

### U2. `append` lief rekursiv über die Listenlänge  [FIXED 0.50.0]
**Symptom:** `(append (iota 12000000) (list 1))` → Go-Stacküberlauf, nicht fangbar,
auch aus `sandbox-eval`.
**Fix:** `Append`/`appendCopy` (`types_helpers.go`) iterativ; letzte Liste geteilt,
Punktpaare und Fehler wie zuvor. Nebenbei ~17 % schneller (1000 Elemente).

### U3. Reader-Verschachtelung ohne Grenze  [FIXED 0.50.0]
**Symptom:** Millionen `(` oder `'` rekursierten unbegrenzt im Go-Stack.
**Fix:** `readExpr` zählt laufende Ebenen, über `maxTiefe` (10000) →
`reader: Verschachtelung über 10000 Ebenen in Zeile …`; gilt für `'` `` ` `` `,` `,@` `#'` `#(`.
Die Listenlänge zählt nicht, `KlammerTiefe` bleibt unverändert.

## V. `function`, Referenz (20270102, 0.53.0)

### V1. `function` wertete jeden Ausdruck aus  [FIXED 0.53.0]
**Symptom:** `(function (+ 1 2))` → `3`, `(function 5)` → `5`, `(function 'car)` →
`car`, `(function)` → `()`, `(function car cdr)` → Funktion `car`.
**Fix:** genau ein Argument, ein Name oder `(lambda …)` (`evalFunction`,
`eval_specialforms.go`); sonst `function: Name oder (lambda …) erwartet, got (+ 1 2)`
bzw. bei falscher Anzahl `function: Syntax: …`, beides fangbar.
Breaking: `(function 'f)` → `#'f`, `(function (ausdruck))` → `(ausdruck)`.

### V2. Referenz widersprach dem Programm  [DOKU-FIXED 0.53.0]
`return-from`/`go` suchen dynamisch, nicht lexikalisch; `macrolet` verhält sich wie CL
(mit sbcl verglichen), keine Abweichung; `chan-try-send` auf geschlossenem Channel ist
ein Fehler; Spaltennamen von `pg-query` sind Symbole, keine Strings.
