# GoLisp2 — KI-Kurzreferenz (tokenoptimiert)

> **Ziel:** Initial-Context für KIs, die GoLisp2-Code schreiben oder verstehen.
> Wird per `go:embed` als Default-Vorspann jedes `(sigo …)`-Calls
> mitgeschickt (`(sigo-reference)`, `(sigo-system-prompt)`).
> **Cache-Regel:** Der Anfang dieser Datei muss stabil bleiben — kein Datum,
> keine Version, nichts Wechselndes in den ersten Zeilen, sonst verfällt der
> Prompt-Cache der Provider.
> **Format:** Tabellen, Präfixe, kein Fluff. Handgepflegt, nicht generiert;
> Vollständigkeitsliste: `docs/referenz-generiert.md`.

---

## 1. Eval-Reihenfolge (immer prüfen)

```
1. ATOM   → Env-Lookup (nil = Singleton-Nil)
2. LIST   → car prüfen:
   a. Spezialform (case in eval_core.go)  → direkt, keine Arg-Eval
   b. MACRO                              → expand, neu evaluieren
   c. FUNC/LAMBDA                        → Args eval, apply
```

Tail-Calls (`if`, `begin`/`progn`/`locally`, `and`, `or`, `let`, `let*`, `cond`, `case`,
`flet`, `labels`, `macrolet`, `symbol-macrolet`, `multiple-value-bind` — Rumpf;
`funcall`/`apply` nur, wenn sie selbst in Tail-Position stehen und das Ziel eine Lambda ist)
setzen `expr`/`env` und `continue` im Eval-Loop — **kein neuer Stack-Frame**.
Tiefe Rekursion O(1) Stack.

---

## 2. Spezialformen (60 Case-Zweige, 62 Schlüsselwörter) + 2 Stdlib-Makros (`dotimes`, `dolist`)

Gezählt direkt aus dem `switch expr.Car.Val` in `eval_core.go` (Stand
20261001) — `begin`/`progn`/`locally` teilen sich einen Case-Zweig (3
Namen, 1 Implementierung), daher 60 Zweige aber 62 Namen.

| Form | Semantik | Anmerkung |
|------|----------|-----------|
| `(quote x)` | `x` unausgewertet | `'x` reader-sugar |
| `(if c t [e])` | Conditional | Tail-fähig |
| `(begin . body)` | Sequenz | Tail; Aliase: `progn`, `locally`; Multi-Body via `wrapBegin` |
| `(let (bind) . body)` | Parallel-Bindung | Tail-fähig |
| `(let* (bind) . body)` | Sequentielle Bindung | Tail-fähig; **native Spezialform** (nicht Stdlib — jede Bindung sieht die vorherigen) |
| `(destructuring-bind lambda-liste expr . body)` | Liste zerlegen | Tail-fähig; Spezialform seit 0.36.0. Lambda-Liste wie CL: verschachtelte Muster an Pflichtstellen, Punktpaare, `&optional`/`&rest`/`&key`. Falsche Anzahl → Fehler (`destructuring-bind: zu wenige Werte (brauche 'b')`); Muster in `&optional`/`&key`/`&rest` → Fehler; special Variable im Muster → Fehler (mit `let` binden) |
| `(lambda (p) . body)` | Closure | `&optional`, `&key`, `&rest`/`&body`, `&allow-other-keys`; `&key` wie CL: paarweise aus den Werten, erstes Vorkommen gewinnt; unbekannter Schlüssel, Schlüssel ohne Wert oder Nicht-Schlüsselwort an Schlüsselposition → Fehler |
| `(defun f (p) . body)` | Globale Funktion | immer global (CL), auch aus `let`/Funktionsrumpf — Closure bleibt lexikalisch; lokale Helfer: `labels`/`flet` oder `(define (f p) ...)`; Multi-Body via `wrapBegin` |
| `(defmacro m (p) . body)` | Globales Makro | immer global, wie `defun`; ebenso `defstruct`. Lambda-Liste zerlegt verschachtelt wie `destructuring-bind` (auch `macrolet`): `(defmacro m ((x y) &body b) …)`; bei `defun`/`lambda` ist ein Muster ein Definitionsfehler (`defun: Parameter muss Atom sein`) |
| `(defmain (args) . body)` | Skript-Einstieg | Nur wenn Datei Hauptprogramm (Shebang/`golisp2 f.lisp`); läuft nach dem Laden; Rückgabe = Exit-Code 0–255; sonst `nil`. `args` ohne Binary/Dateiname; wirkt nur auf oberster Ebene/in Spezialformen der Hauptdatei, nicht über `funcall`/`apply`/`mapcar` |
| `(define sym val)` | Var-Def | Global oder lokal; `(define (f p) body)` = Kurzform für `(define f (lambda (p) body))` |
| `(set! v1 val1 v2 val2 ...)` | Sequentielles Setzen wie `setq` | Paarweise, liefert den letzten **Wert**; ungerade Anzahl → Fehler; aber **Fehler falls ungebunden**, legt nichts neu an |
| `(setq v1 val1 v2 val2 ...)` | Sequentielles Setzen (CL) | Mehrere Paare; ungebunden → **global** angelegt + `WARN` auf stderr (wie SBCL; gilt auch für `setq*`, `setf`, `multiple-value-setq`) |
| `(setq* v1 val1 v2 val2 ...)` | Sequentielles Setzen, ungebunden → global + `WARN` | **Rückgabe:** letztes **Symbol** (nicht dessen Wert) — anders als `setq`, das den letzten **Wert** liefert |
| `(psetq v1 val1 v2 val2 ...)` | Paralleles Setzen | Erst alle Werte auswerten, dann zuweisen |
| `(macrolet ((m . spec)) . body)` | Lokales Makro | Nicht-rekursiv; Rumpf Tail-fähig |
| `(symbol-macrolet ((s expansion)) . body)` | Symbol-Macro | Rumpf Tail-fähig |
| `(flet ((f . spec)) . body)` | Lokale Funktion | Nicht-rekursiv; Rumpf Tail-fähig |
| `(labels ((f . spec)) . body)` | Lokale Funktion | Rekursiv (gegenseitig); Rumpf Tail-fähig |
| `(block name . body)` | Named-Block | Lexikalisch |
| `(return-from name [val])` | Nicht-lokaler Ausstieg | |
| `(return [val])` | `(return-from nil [val])` | |
| `(tagbody stmt ...)` | Sprung-Tags | Atome = Tags |
| `(go tag)` | Sprung | Lexikalisch, nicht evaluiert |
| `(catch tag . body)` | Dynamic-Catch | Tag wird EVALUIERT, Vergleich per `eql` (Strings nach Identität wie CL) — Tag als Symbol: `'tag` |
| `(throw tag val)` | Dynamic-Throw | |
| `(trap expr handler)` | Einfacher Catch | `(trap expr (lambda (e) ...))`, e = Msg-String; mit genau zwei Parametern `(lambda (e ort) ...)` ist `ort` der Fehlerort samt Aufrufkette als Text |
| `(unwind-protect protected cleanup)` | Cleanup immer | |
| `(lock mutex . body)` | Kritischer Abschnitt | `mutex` aus `lock-make`; Body wie `begin` |
| `(eval form)` | Globales Eval | Immer `Env.Root()` |
| `(load "file")` | Datei laden | läuft immer im globalen Env (CL), auch aus einer Funktion; sieht die lokalen Variablen des Aufrufers nicht. Relative Namen: erst Projekt, dann Library-Orte `$GOLISP_PATH`, `/usr/local/lib/golisp2`, `/usr/lib/golisp2` (ebenso `load-system`, `defined-in`, `get-file-path`; `file-read`/`file-exists?` nicht) |
| `(prog1 first . rest)` | Ersten Wert returnen | |
| `(prog2 a b . rest)` | b returnen | |
| `(cond (test result) ...)` | Conditional | `else`/`t` = Default |
| `(case key (vals result) ...)` | Structural dispatch | `equal?`-Vergleich |
| `(the type form)` | Deklaration | Typ **ignoriert** (kein Typsystem) |
| `(declare . decls)` | Deklaration | No-op |
| `(eval-when (situation) . body)` | Situationssteuerung | |
| `(progv syms vals . body)` | Dynamische Bindung | wie CL: aufgerufene Funktionen sehen die Werte; lexikalische Bindungen schützen |
| `(and . exprs)` | Kurzschluss | letzte Form Tail-fähig |
| `(or . exprs)` | Kurzschluss | letzte Form Tail-fähig |
| `(not x)` | Negation | |
| `(parfunc name [:timeout N] . exprs)` | Fork-Join-Parallel-Eval | `name` = Symbol (kein Kombinierer!), wird im aktuellen Env an die Ergebnisliste gebunden und zurückgegeben; `:timeout` in Sekunden, Zweig über Zeit → `()`; scheitert ein Zweig, steht dort `(:error "text")` |
| `(while test . body)` | Schleife | |
| `(do ((var step) ...) (test result) . body)` | Scheme-Iteration | Parallel step |
| `(do* ((var step) ...) (test result) . body)` | Scheme-Iteration | Sequentiell step |
| `(multiple-value-list form)` | Werte→Liste | |
| `(multiple-value-bind (vars) form . body)` | Werte binden | Rumpf Tail-fähig |
| `(multiple-value-call fn . forms)` | Werte übergeben | |
| `(multiple-value-prog1 form . rest)` | Ersten Wert behalten | |
| `(multiple-value-setq vars form)` | Werte setzen | |
| `(nth-value n form)` | n-ter Wert | |
| `(function fn)` | Function-Literal | `#'` reader-sugar |
| `(macroexpand form)` | Makro expandieren, bis kein Makroaufruf bleibt → `(values form expandiert-p)` | Nicht-tail |
| `(macroexpand-1 form)` | genau eine Expansionsstufe → `(values form expandiert-p)` | Nicht-tail |
| `(macroexpand-all form)` | Komplett expandieren | Nicht-tail |
| `(bound? sym)` | Gebunden? | sym wird ausgewertet, auch lexikalisch |
| `(boundp 'sym)` | Globaler/dynamischer Wert? (CL) | lexikalisch zählt nicht; Lisp-1: `(boundp 'car)` → `t` |
| `(makunbound sym)` | Bindung entfernen | |
| `(exec "prog" param: "arg" … stdout: var stderr: var exitcd: var)` | Programm starten (kein Shell!) | `stdout:`/`stderr:`/`exitcd:` sind Variablennamen; `timeout: N` s (Default 60); Exit ≠ 0 kein Fehler |
| `(quasiquote x)` | Quasi-Quote | `` `x ``, `,x`=unquote, `,@x`=splice |
| `(unquote x)` | nur in Quasiquote | Fehler außerhalb |
| `(unquote-splice x)` | nur in Quasiquote | Fehler außerhalb |

**Tail-Positionen** (setzen `expr`/`env`, `continue` im Loop): `if`,
`begin`/`progn`/`locally`, `and`, `or`, `let`, `let*`, `cond`, `case`, Rumpf von
`flet`, `labels`, `macrolet`, `symbol-macrolet`, `multiple-value-bind`; `funcall`/`apply`
in Tail-Position, wenn das Ziel eine Lambda ist (eingebautes Ziel: normaler Aufruf). Alle anderen
Case-Zweige geben sofort zurück oder delegieren an einen `eval*`-Helfer
(z. B. `catch`, `unwind-protect`, `do`/`do*` — kein TCO, aber
`ectx.child()`-begrenzt).

---

## 3. Wichtige Primitiven (FUNC, Go-seitig)

### Arithmetik/Vergleich
`+ - * / mod rem remainder abs floor ceiling truncate round ash random values sqrt exp log expt` — `(log x)` nur natürlich, x > 0; `expt` auch negativ/gebrochen (`(expt 0.9 -2)`), NaN/Inf → Fehler; `mod` wie CL abgerundet (`(mod -3 2)` → 1), `rem`/`remainder` Richtung Null (→ -1)
`(floor x [d])` `ceiling` `truncate` `round` wie CL: zwei Werte (Quotient, Rest) — `(truncate 7 2)` → `3 1`; `round` auf gerade (`(round 2.5)` → 2, `(round 3.5)` → 4); `(ash x n)` Bit-Shift, n < 0 nach rechts
**Zwei Zahlarten:** Ganzzahl (`int64`: `42`, `-7`) und Float (`float64`: `3.14`, `1e3`, `1.`). Float druckt immer mit Punkt: `3.0`. `+ - *`: alle Ganzzahl → Ganzzahl, ein Float dabei → Float (`(* 1.5 2)` → `3.0`). `(/ 6 2)` → `3`, `(/ 7 2)` → `3.5`. `floor ceiling truncate round` → immer Ganzzahl; `sqrt exp log` → immer Float (`(sqrt 16)` → `4.0`). **Überlauf = Fehler** (`*: Ganzzahl-Überlauf`), kein Bignum. Index/Anzahl (`nth aref substring iota dotimes loop repeat` …) muss Ganzzahl sein — `(nth 2.0 l)` → Fehler; nutze `(floor x)`. `(random 10)` → Ganzzahl, `(random 1.0)` und `(random)` → Float in [0, 1). `integerp` `floatp` prüfen die Zahlart, `(float 3)` → `3.0`.
`(parse-int "42")` → Ganzzahl, `(parse-float "4.5")` → Float — nur dezimal, kein Radix; ungültig → Fehler (nicht `nil`)
`= /= < > >= <= equal? eql eq eq?` — numerische Vergleiche als CL-Kette: `(< 1 2 3)` → `t`, `(/= 1 2 3)` → `t` (alle paarweise verschieden); `eq`=Pointer, `=` nach Wert (`(= 1 1.0)` → `t`); `eql` wie CL (Zahlen nach Zahlart und Wert: `(eql 1 1.0)` → `()`, Strings nie), `equal?`=strukturell, Zahlen wie `eql` (Hash-Tabellen, Vektoren, Channels nur nach Identität, wie CL `equal`)

### Listen (klassische 7)
`car cdr cons atom null list append`
`atom? null? string? number? list? symbol?` — Typ-Prädikate
`mapcar sort` — Primitiv (first-class: `funcall`/`apply` ok)

### Symbol/Atom
`gensym intern symbol-name symbol->string`

### Ausgabe
`print println read warn`

### Control/Errors
`error apply funcall exit`  — `error` liefert **nur String**, kein Condition-Objekt
`exit` — Prozess sofort beenden, Code als Zahl (kein Cleanup!)

### Environment/Introspection
`memstats sleep env-symbols lisp-implementation-version` — `(sleep ms)` in Millisekunden; `(env-symbols)` liefert alle Root-Env-Namen
sortiert (Basis von `tools/gen-reference.lisp`); `(lisp-implementation-version)` → `"0.31.1"`

### Domänen (eigene Register-Xxx)
- **sigoREST:** `sigo sigo* sigo-request sigo-models sigo-model-info sigo-costs sigo-budget sigo-host sigo-system-prompt sigo-reference sigo-usage sigo-usage-reset` — `(sigo "prompt" [model] [session-id] [host])` → Text; `sigo*` → Hash-Tabelle (`text model finish-reason prompt-tokens completion-tokens cached-tokens reasoning-tokens cost-usd elapsed`); `(sigo-request h [host])`: Hash mit genau `model messages temperature max_tokens session_id timeout retries system_prompt bare channel` (anderes → Fehler; ohne `temperature` schickt golisp2 0.2, `0` ist Fehler; ohne `max_tokens` gilt das Modell-Maximum), Ergebnis = volle Antwort als Hash plus `elapsed` (s); `(sigo-usage)` Summen inkl. `calls`/`elapsed`; `(sigo-costs [seit [bis]])` (Unix-Sekunden wie `(now)`), `(sigo-budget)`, `(sigo-model-info [modell])` (Preise USD/1 Mio. Tokens, **0 = unbekannt, nicht gratis**); `(sigo-system-prompt "")` → Modell sieht nur den Prompt (plus Session-Verlauf, falls session-id)
- **Goroutinen:** `chan-make chan-send chan-recv chan-try-recv chan-try-send chan-close chan-closed? chan-select spawn lock-make`
  - `(chan-recv ch [:timeout sek])` → `(values x t)`; geschlossen+leer oder Timeout → `(values nil nil)` (`sek` = Sekunden, Bruchteile ok). `(chan-try-recv ch)` wie `chan-recv`, nie blockierend
  - `(chan-send ch x)` blockiert; auf geschlossenem Channel Fehler. `(chan-try-send ch x)` → `t` / `nil` (Puffer voll); `(chan-close ch)` → `t`, zweites Mal Fehler; `(chan-closed? ch)` → `t` nur wenn geschlossen **und** leer
  - `(chan-select chans [:timeout sek])` → `(values x t i)` (`i` = Index in `chans`, ab 0); Timeout oder alle geschlossen+leer → `(values nil nil nil)`
  - `(spawn fn)` → sofort Ergebnis-Channel mit genau einer Nachricht `(:ok wert)` bzw. `(:error "text")`; Fehler gehen zusätzlich auf stderr. Gegenstück zu `parfunc` (wartet)
  - `(pool-map n fn liste)` → wie `mapcar`, aber höchstens `n` Aufrufe gleichzeitig (Arbeiterpool, z. B. für viele `sigo`-Aufrufe); Ergebnisse in Eingabe-Reihenfolge, ein gescheitertes Element wird `(:error "text")`, die anderen laufen durch
- **File I/O:** `file-write file-append file-read file-exists? file-delete set-working-directory get-working-directory get-file-path directory-files gets slurp err-write printf sprintf fprintf sscanf argv getenv environ`
- **Große Dateien** (Zeilenweise, ohne sie zu laden; `ein`/`aus` = Dateinamen, dürfen gleich sein; `aus` wird erst nach Erfolg ersetzt):
  - `(find-bigfile regex ein)` → `((12 "Zeile") …)`, ohne Treffer `()`; `(find-bigfile regex ein :aus datei)` → Anzahl. Dialekt von `rg` (braucht `rg`)
  - `(sort-bigfile ein aus [:art :text|:zahl|:datum] [:feld n] [:trenner ";"] [:absteigend t])` → `aus`; `(merge-bigfiles (list ein1 ein2 …) aus …)` mischt sortierte Dateien, gleiche Schlüsselwörter (beide brauchen GNU `sort`). Byte-Ordnung (Umlaute hinter z), stabil. `:zahl` nur mit Dezimalpunkt, `:datum` = `TT.MM.JJJJ`, ISO-Daten als `:text`; ungültiges Feld oder unsortierte Misch-Eingabe → Fehler mit Zeile
  - `(insert-bigfile ein aus n text)` → `aus`, Text nach Zeile n (0 = vorn); `(delete-bigfile ein aus n|liste|:dubletten)` → Anzahl entfernter Zeilen. `(delete-bigfile f f (mapcar #'car (find-bigfile "^#" f)))`
- **Shell:** `system shell-output file-stat shell-assoc` — `(system "cmd")` → nur Exit-Code; `(shell-output "cmd")` → stdout als String (wie `$(…)`), Exit ≠ 0 → Fehler; `shell-assoc` ist nur `assoc`, kein Shell-Aufruf
- **Zeit:** `now format-time get-universal-time sleep` — `(now)` → Unix-Sekunden als Float; `(format-time "%F %T" [zeit] [:utc])` strftime-artig (`%Y %y %m %d %H %M %S %j %F %T %a %A %b %B %z %Z %s %N %3N %%`, Namen englisch); `get-universal-time` zählt ab 1900
- **Strings:** `string-length string-append substring string-upcase string-downcase string->number number->string string->list list->string string-replace string-trim string-contains string-find string-split string-join string= string/= string< string> string<= string>=` — Vergleiche zeichenweise, Strings oder Symbole: `string=` → t/(), die anderen → Index der ersten Abweichung oder () (CL), `(sort l string<)`; `(string-split s [sep])`: mit sep wörtlich (leere Felder bleiben), ohne an Whitespace; `(string-join liste sep)` sep Pflicht; Argumentreihenfolge: `string-contains`/`string-split` Heuhaufen zuerst, `string-find` Nadel zuerst
- **Zeichen (seit 0.43.0):** `#\a #\ä #\Space #\Newline #\Tab #\Return` — `char characterp char-code char-int code-char char= char/= char< char> char<= char>= char-equal char-not-equal char-lessp char-greaterp char-not-greaterp char-not-lessp char-upcase char-downcase alpha-char-p alphanumericp upper-case-p lower-case-p both-case-p graphic-char-p standard-char-p digit-char-p digit-char char-name name-char string character`; mehrstellige Vergleiche wie CL (`char/=` alle Paare verschieden), die `-equal/-lessp`-Formen ohne Groß-/Kleinschreibung; `char-name`/`name-char` nur für die vier Namen, sonst `()`; `(character "a")`/`(coerce 'x 'character)` → Zeichen, Länge ≠ 1 → Fehler; String-Designator (String/Zeichen/Symbol) nehmen `string character name-char string-upcase string-downcase string= string/= string< string> string<= string>=`, golisp2-eigene (`string-append` …) nur Strings; Typen `standard-char`, `base-char` (= `character`); `(char s i)` Rune-Index, außerhalb → Fehler; `(code-char n)` ungültig → `()`; `(string x)` Zeichen/String/Symbol → String; `(string->list "ab")` → `(#\a #\b)`, `list->string` nimmt nur Zeichen; `eql`/`equal?` nach Wert, `(equal? #\a "a")` → `()`, `eq` auf Zeichen → `()`, `=` nur Zahlen (`char=` nehmen); `~c` nur mit Zeichen, `~s` → `#\a`
- **Regex (Go-RE2, keine Rückverweise, Muster zuerst):** `(regex-match re s)` → `t`/`()`; `(regex-find re s)` → erster Treffer oder `()`, 2. Wert Liste der Gruppen; `(regex-find-all re s)` → Liste; `(regex-replace re s neu)` ersetzt alle, `$1`/`${name}` für Gruppen (wörtliches `$` als `$$`); `(regex-split re s)` → Liste. Backslash im String doppeln: `"\\d+"`.
- **Hashtable:** `make-hash-table gethash puthash remhash clrhash hash-table-count hash-table-p maphash` — `puthash` ist intern: `(puthash key table value)`, Tabelle an 2. Stelle (anders als Emacs Lisp); empfohlen `(setf (gethash k h) v)`. Gleicher Schlüssel → Wert wird überschrieben. `(gethash k h [default])` → Wert, 2. Wert `t`/`()` = vorhanden. `:test` `'eql` (Default) oder `'equal`: Zahlen nach Wert und Zahlart, Symbole nach Name, Strings bei `eql` nach Identität wie CL (zwei `"rot"`-Literale = zwei Schlüssel), bei `'equal` nach Inhalt; Listen nur bei `'equal` strukturell; Hash-Tabellen, Vektoren, Lambdas als Schlüssel immer nach Identität
- **Vektoren (eindimensional, O(1)):** `make-array vector aref aset vector-push-extend vector-pop vectorp arrayp` — `(make-array n [:initial-element x])`, `(aref v i)`, `(aset v i x)` bzw. `(setf (aref v i) x)`, `(vector-push-extend x v)` → neuer Index; `length`, `coerce` (`'list`/`'vector`) und `sort` (liefert neuen Vektor) kennen Vektoren; Listenfunktionen (`mapcar`, `apply`, `append`, `dolist` …) werfen bei Vektoren einen Fehler — vorher `(coerce v 'list)`. Literal/Druckform `#(1 2 3)` (Elemente unausgewertet, selbstauswertend); `(loop for x across v …)`; `json-encode` → JSON-Array. Mutabel und geteilt; `equal?` nur bei Identität (CL `equal`).
- **Sequenzen (Liste oder Vektor, nicht String — außer `subseq`/`copy-seq`: `(subseq "hallo" 1 3)` → `"al"`, Zeichen-Indizes):** `elt subseq copy-seq concatenate map some find find-if position position-if count count-if` — `(subseq s start [end])` und `copy-seq` behalten den Typ; `(map 'vector f s…)`, `(concatenate 'list a b)` (Typ `'list`/`'vector`); `find`/`position`/`count` mit `:test` (Default `eql`, Strings: `:test 'equal?`) und `:key`; nicht-destruktiv.
- **JSON:** `json-parse json-encode` — Objekt ↔ Hash-Tabelle (`:test 'equal`, String-Keys), Array ↔ Liste, `true` ↔ `t`, `null` ↔ `:null`, `false` → `()`, `()` → `[]`, `:false` → `false`. Alists sind **keine** Objekte (Fehler beim Kodieren). Gilt auch für `ws-call`/`ws-export`/`ws-emit`
- **FORMAT:** `format` — CL-HyperSpec 22.3, `~A ~S ~D ~B ~O ~X ~R ~P ~C ~F ~E ~G ~$ ~% ~& ~| ~T ~* ~? ~[ ~{ ~( ~; ~^ ~/fun/ ~~`
  - Rundung: half-to-even (Go-`strconv`), nicht half-up wie C — `%.2f` von `2.25` → `"2.2"`
- **PostgreSQL:** `pg-connect pg-query pg-exec pg-close` — `(pg-query conn sql param…)` → Liste von Zeilen als Alists `((spalte . wert) …)`, `(pg-exec …)` → Anzahl Zeilen. `json`/`jsonb`-Spalten → Hash-Tabelle wie `json-parse` (SQL-`NULL` → `()`, Text per `spalte::text`); Hash-Tabelle als Parameter → JSON-Text, `()` darin ist ein Fehler `pg-exec: () unter "aktiv" ist mehrdeutig: :false, :null oder #() einsetzen`. Listen/Vektoren als Parameter bleiben Lisp-Text (`json-encode` für JSON-Array). Feld ändern: `(pg-exec conn "UPDATE t SET d = d || $1::jsonb WHERE id = $2" h 7)`
- **Maxima (CAS, externer Prozess):** `(maxima-open)` → Session; `(maxima-eval s "integrate(x^2,x)" [timeout-sek])` → Ergebnis als String (Zustand bleibt in der Session); `(maxima-close s)` → `t`. Braucht installiertes `maxima`
- **GenAlg:** `ga-create ga-init ga-cross ga-calc ga-select ga-result ga-mut ga-print ga?`
- **Redefine:** `redefine-policy redef-log redef-log-clear defined-in`
- **Trace:** `trace untrace trace?`
- **Sandbox (KI-Code):** `(make-sandbox [:zeitlimit sek] [:erlaube '(name …)])` → `#<foreign sandbox>`; `(sandbox-eval sb form-oder-string)` → Wert der letzten Form, String: **alle** Formen (anders als `read`). Eigene Root-Umgebung: Definitionen bleiben dort. Erlaubt: Rechnen, Listen, Strings, stdlib, Ausgabe, `parfunc`/`spawn`/`chan-*`, Datei lesen; `sigo` nur per `:erlaube '(sigo)`; gesperrt: `system exec load` Datei schreiben, `getenv exit argv`, `redefine-policy trace`, Dienste (`pg-* http-* ws-* webserv maxima-* ga-*`) → Fehler `sandbox: system nicht erlaubt (freigeben mit :erlaube)`. Zeitlimit Standard 10 s, auch in Callbacks und Goroutinen; `sleep`/`chan-*`/`pg-query`/`pg-exec` brechen ab, `sandbox-eval` kehrt immer zur Frist zurück → `sandbox: Zeitlimit 10 s überschritten`. `make-sandbox`/`sandbox-eval` nie freigebbar; `file-read` dort nur reguläre Dateien
- **defsystem-lite:** `defsystem load-system unload-system loaded-systems system-symbols`
- **Web-Bridge (golisp2web):** `http-serve http-static http-stop http-port http-upload http-wait webserv ws-call ws-clients ws-emit ws-emit-to ws-eval ws-export ws-unexport browser-open`
- **Condition-lite:** `define-condition signal handler-case documentation` (siehe Abschnitt 7)

Vollständige, generierte Liste (kein Ausschnitt): `docs/referenz-generiert.md`.

---

## 4. Stdlib (embed/stdlib.lisp, ~90 Definitionen)

### Accessoren/Shortcuts
`cadr caddr cadddr cddr cdar caar first second third fourth rest`
`zero? positive? negative? pair?` — CL-Namen: `zerop plusp minusp evenp oddp 1+ 1-` (`evenp`/`oddp` nur für ganze Zahlen)

### Higher-Order/Functional
`identity constantly complement compose reverse length nth last member assoc filter drop take reduce for-each any every flatten zip list-tail iota shuffle randomlist max min square gcd` — `(shuffle l)` → neue, zufällig gemischte Liste (nur Listen, Original bleibt); `(randomlist n)` = `(shuffle (iota n))`
Funktionsargument: Lambda, `#'f`, `f` oder gequotetes Symbol `'f` (global aufgelöst wie CL) — `(mapcar 'string->number l)`, `(reduce '+ l)`, `(sort l '<)`.

### Listen-Helfer
`alist-set alist-get union set-difference find-all set-nth`
`remove remove-if remove-if-not remove-duplicates butlast copy-list copy-tree make-list getf` — nur Listen (`remove` auch Vektoren); `(remove x l &key test test-not key)` und `(member x l &key test test-not key)` vergleichen ohne `:test` mit `equal?`; `(butlast l [n])`; `(every p s1 s2 …)` über mehrere Sequenzen; `(notany p s…)` / `(notevery p s…)` = `not` von `some` bzw. `every` (Ergebnis t oder ()); `(make-list n :initial-element x)`; `(getf plist key [default])`

### Makros
`when unless let* dotimes dolist push pop incf decf defvar defparameter setf defstruct defgeneric defmethod ignore-errors assert macroexpand-1`
- `(incf place [d])`/`(decf place [d])` über `setf`; `defparameter` überschreibt immer, `defvar` nur wenn ungebunden
- **Dynamische Variablen** (CL `special`, seit 0.33.0): `defvar`/`defparameter` machen den Namen special (ohne `*…*` → Fehler, nichts gebunden). `let`/`let*`/`progv` (damit auch `dolist`/`dotimes`/`loop`) binden ihn dynamisch: aufgerufene Funktionen, Callbacks (`mapcar`, `sort` …), `eval`/`load` und Worker von `parfunc`/`spawn`/`pool-map` sehen die Bindung. `setq` trifft die innerste Bindung; nach dem `let` gilt wieder der alte Wert. `defparameter` im `let` setzt die Bindung; `makunbound` darin → Fehler. Ist der Name schon lexikalisch gebunden (Parameter von vor dem `defvar`), bindet `let` lexikalisch. Closures merken sich die Bindung nicht. HTTP-/WS-/GUI-Handler sehen nur den globalen Wert
- `(ignore-errors . body)` → Wert oder `()` bei Fehler (nur ein Wert, kein Condition-Objekt; `throw`/`return-from` laufen durch)
- `(assert form [places datum args…])` → `()` oder Fehler `assert failed: form`; mit `datum` lautet die Meldung `(format nil datum args…)`, `places` wird ignoriert
- `macroexpand-1` = eine Stufe, `macroexpand` expandiert bis zum Ende

**Achtung:** `let*` steht hier nur als CL-Gewohnheits-Anker — die
tatsächliche Implementierung ist die native Spezialform aus Abschnitt 2
(`src/embed/stdlib.lisp` definiert sie absichtlich **nicht**).

### Iteratoren
`dotimes (var n) body` — `(dotimes (i 10) ...)`
`dolist (var lst) body` — `(dolist (x xs) ...)`; beide in `(block nil …)`: `(return x)` beendet sie

### Strukturen
`(defstruct name [doc] slot|(slot default) ...)` — erzeugt: `(make-name :slot v ...)`, `name-slot`, `name?` (+ `name-p`)
`(setf place val)` — generisch, `(defstruct ...)` registriert Accessoren automatisch. Listen-Places (`car cdr nth cadr second …`) und Struct-Slots ändern die Zelle selbst (CL): Aliase sehen die Änderung, `(setf (nth 2 (nth 1 m)) 99)` geht. `(rplaca c v)`/`(rplacd c v)` → c, `(nconc l1 l2 …)` destruktiv, `(nthcdr n l)` ohne Kopie. Gequotete Literale `'(…)` nie ändern (ändert still den Code) — `(list …)` nehmen. Geteilte Listen zwischen Goroutinen nur unter `lock` ändern. Ringlisten: Drucker zeigt `…zirkulär` (Vektor in sich selbst: `#<…zirkulär>`), `length`/`equal?` melden Fehler

### Typen
- `(type-of x)` → `integer` `float` `string` `character` `symbol` `keyword` `boolean` `null` `cons` `function` `compiled-function` `macro` `hash-table` `vector` `foreign` (Go-Handle), Struct-, Klassen- (defclass) oder Condition-Name; Klassen sind Untertyp von `hash-table`. `(typep x spec)` mit Typnamen, `(or …)` `(and …)` `(not …)` `(member …)` `(eql x)` `(satisfies f)` `(integer lo hi)` (`(n)` = exklusiv, `*` = offen). `3.0` ist `float`, nicht `integer`: `(typep 3.0 'integer)` → `()`, `(typep 3.0 'real)` → `t`.
  Als Typnamen zusätzlich gültig (nicht von `type-of` geliefert, aber `typep`-Obertypen): `rational` `real` `number` `atom` `list` `sequence` `structure-object` `t`. Nicht vorhanden → `typep: unbekannter Typ '…'`: `fixnum` `double-float` `single-float`. Typnamen sind case-sensitiv — `'INTEGER` ist unbekannt, nur `'integer`. `(typecase x (integer …) ((or string symbol) …) (otherwise …))` verzweigt nach Typ, `etypecase` wirft ohne Treffer. `(check-type x (integer 0 *) ["Beschreibung"])` → `()` oder Fehler. Beide werfen einfachen `error`, kein `type-error`. `(deftype ziffer () '(integer 0 9))` definiert Typnamen, mit Parametern `(deftype bis (&optional (n '*)) (list 'integer 0 n))` → `(typep x '(bis 5))`; Namen eingebauter Typen, Structs, Klassen, Conditions → Fehler. `(subtypep 'integer 'number)` → zwei Werte `t t`; nicht entscheidbar (`not`, `satisfies`, Teilbereiche) → `() ()`.

---

## 5. Wahrheitswerte / Nil

- `()` / `nil` / `NIL` → Singleton-Nil (Pointer-Identität!)
- `t` → Wahr, aber *nicht* der einzige wahre Wert — alles außer Nil ist wahr
- `(eq '() '())` → `t` (Singleton)
- `(eq 5 5)` → `()` — **Design:** `eq` auf Zahlen liefert immer `()` (siehe 10.6). Zahlen mit `=` vergleichen, sonst im Zweifel `equal?`

---

## 6. Quasiquote-Muster

```lisp
`(a b c)           ; reines quote
`(a ,x c)          ; unquote
`(a ,@xs c)        ; unquote-splice
```

---

## 7. Fehlerhandling

```lisp
; Fehler werfen
(error "Nachricht")           ; bricht, liefert nur String
(error "n=~a zu groß" n)      ; mit Argumenten: wie (format nil …); ohne bleibt ~ literal

; Fangen
(trap expr (lambda (e) ...))  ; e = "msg" (Message-String)

; Dynamisch
(catch 'tag body ...)
(throw 'tag value)
```

**Condition-lite** (`embed/condition.lisp`, automatisch geladen) —
strukturierte Fehler mit Typ-Hierarchie und Slots:

```lisp
(define-condition file-error (io-error) (path))  ; Typ + Eltern + Slots
(signal 'file-error :path "x.lisp")              ; wirft, unwindet immer!
(handler-case (load "x.lisp")
  (file-error (e) (file-error-path e))  ; Reader automatisch: typ-slot
  (io-error  (e) "irgendein io-fehler") ; matcht auch Subtypen
  (error     ()  "ohne Var-Bindung"))   ; Var darf () sein
```

- Basis-Hierarchie: `condition` → `error` → `lisp-error`
- **Go-Fehler** (file-read o. ä.) werden in `handler-case` zu `lisp-error`,
  Message via `(lisp-error-msg e)`
- Kein Match → **Re-Signal** an äußeren Handler
- Neudefinition eines Typs ersetzt still (Reload-Semantik)
- **CL-Abweichung:** `signal` unwindet immer (verhält sich wie CLs `error`,
  nicht wie CLs `signal`). Keine Restarts, kein `handler-bind`.
- Slot-Namen müssen über die Vererbungshierarchie hinweg eindeutig sein
  (flache plist, keine Verdeckung).

**Test-Framework:** `tests/test-framework.lisp` — `defsuite`, `deftest`
(`:suite`, `:expected-failure`), `is`, `run-tests` → FAIL-Anzahl.
Typisch: `(exit (run-tests))` → Exit-Code = FAILs.

---

## 8. Eval-Umgebung

- `(eval form)` → **immer `Env.Root()`**, nie Lambda-Scope
- `load` → **immer `Env.Root()`**, wie `eval`; ebenso binden `defun`/`defmacro`/`defstruct`/`defvar`/`defparameter` immer global. Nur `define` bindet lokal
- `redefine-policy` → `'allow` / `'warn` / `'error` (Default `warn`)

---

## 9. Gotchas / Abweichungen CL

| Fall | GoLisp2 | CL |
|------|---------|-----|
| `(eq 5 5)` | `()` — `eq` auf Zahlen immer `()` (Design) | oft `t` (Small-Int) |
| Lambda-Parameter, `do`, `multiple-value-bind` auf `defvar`-Namen | Fehler „… ist special — mit let binden“ | bindet dynamisch |
| `declare` | No-op | Type-Checks |
| `(return-from f x)` in `(defun f …)` | Fehler „kein umgebender block“ (fangbar) — `(block f …)` selbst schreiben | `defun` legt den Block an |
| `the` | Typ ignoriert | Type-Checks |
| `(eval form)` | Global | Global (ok) |
| `macrolet` | Nicht-rekursiv | Rekursiv |
| `(define (f p) ...)` | Kurzform für `(define f (lambda (p) ...))` (Scheme-Stil) | Nicht vorhanden — `defun` |
| Structs sind Listen | `(typep p 'cons)` → `t` | eigener Typ, nicht `cons` |
| Zahlen | nur `int64` und `float64`; `(/ 7 2)` → `3.5`; Überlauf = Fehler; `(type-of 3.0)` → `float` | Bignum, Brüche (`7/2`), `single-float`/`double-float` |
| `(format nil "~d" 3.0)` | `"3.0"` (Float geht den `~a`-Weg) | `"3.0"` |
| `(puthash k h v)` | Tabelle an 2. Stelle; `(setf (gethash k h) v)` bevorzugen | Emacs Lisp: `(puthash k v h)` |
| `stringp` `consp` `equal` `numberp` `listp` `symbolp` | fehlen → Fehler „unbekanntes Symbol“; nutze `string?`, `(typep x 'cons)`, `equal?`, `number?`, `list?`, `symbol?` | vorhanden |
| Muster in `&optional`/`&key`/`&rest` (`destructuring-bind`, `defmacro`) | Fehler — Muster nur an Pflichtstellen | erlaubt |
| `(member x l)`, `(remove x l)` | Default `equal?` statt CL-`eql` (bewusst): vergleicht Strings und Listen strukturell; `find`/`position`/`count` nehmen `eql` | `eql` (Strings nur mit `:test 'equal`) |
| `(last l)` | liefert das **Element**, nicht die Zelle | letzte Cons-Zelle |
| `(slurp)` | liest **stdin**; Datei → `(file-read pfad)` | – |
| `(gets)` am Eingabeende | Fehler `gets: EOF`, nicht `nil` | `read-line` → `nil`/EOF-Wert |
| `(sleep ms)` vs. `:timeout sek` | `sleep` in **Millisekunden**, `:timeout` in **Sekunden** — `(sleep 0.05)` wirkt nicht | `sleep` in Sekunden |
| `(parfunc r :timeout N …)` | `N` nur Zahl-Literal (nicht ausgewertet), Zahl ≥ 0, Bruchteile ok; `:timeout 0` = **kein** Timeout (bei `chan-recv`/`chan-select` dagegen: sofort zurück) | – |
| `(string-trim s)` | **1 Argument**: entfernt Leerraum inkl. CR; `(string-trim menge s)`: entfernt Zeichen aus menge (String, Liste oder Vektor von Zeichen) an Anfang und Ende, Fehler mit Präfix `string-trim:`; `string-left-trim`/`string-right-trim` fehlen | `(string-trim bag s)`, `-left-`/`-right-` vorhanden |
| `*error-output*` | fehlt; nach stderr schreibt `err-write` | `*error-output*`-Stream |
| `quotient` | fehlt; Ganzzahldivision über `(floor a b)` oder `(truncate a b)` (erster Wert = Quotient) | fehlt auch (Scheme); `floor`/`truncate` |
| `(argv)` im Skript | `("golisp2" "skript.lisp" "a" …)`: Programmname (wie aufgerufen), Skriptpfad, Argumente; nur `defmain` bekommt ohne beides nur die Argumente | – |

---

## 10. Schwächen (bewusst, eigener Abschnitt)

Diese Einschränkungen sind **Design-Entscheidungen**, keine Bugs. KI muss sie
kennen, um nicht zu raten:

### 10.1 Kein Package-System
- Alle Symbole in einem globalen Namespace.
- Kein `defpackage`, `in-package`, `export`, `import`.
- Kollisionen nur durch Namenskonvention vermeiden (Präfixe wie `ga-`, `pg-`).

### 10.2 Kein volles CLOS
- `defstruct` (Constructor, Accessoren, Prädikat).
- CLOS-light: `defgeneric`/`defmethod` — Single-Dispatch auf Struct-Tag oder defclass-Klasse, `t` = Default-Methode.
- `(defclass name (slot (slot default) ...))` — Objekte mit Identität (Hashtabelle, `:class`); `make-name`, `name?`, `name-slot`; `setf` ändert in place; druckt als `#<name>`. **Nicht** CL-Syntax: keine Superklassen-Liste, kein `:initarg`.
- Keine Vererbung, kein `call-next-method`, keine Method-Combination, kein `call-method`.

### 10.3 Nur Condition-lite, kein volles CL-Condition-System
- `define-condition`/`signal`/`handler-case` vorhanden (Hierarchie, Slots,
  Vererbungs-Dispatch, `lisp-error`-Fallback für Go-Fehler).
- **Aber:** `signal` unwindet immer (wie CLs `error`), keine Restarts,
  kein `handler-bind`, kein `restart-case`, kein MOP.
- Slot-Namen flach — keine Verdeckung über Vererbung hinweg.

### 10.4 Dynamische Variablen: Grenzen
- Lambda vor dem `defvar` definiert → sein Parameter gleichen Namens bindet weiter lexikalisch (Prüfung nur bei Definition).
- Kein `(declare (special x))`, kein `defconstant`, kein `symbol-value`/`set`.

### 10.5 Kein Compile-File
- Reiner Interpreter. Kein `compile-file`, `load` von FASLs.
- Kein `eval-when`-Setup für Compiler/Kombilierzeit.

### 10.6 `eq` auf Zahlen liefert immer `()`
- `(eq 5 5)` → `()`. `(eq 1000 1000)` → `()`. Auch bei identischem Wert.
- Intern existiert ein Small-Int-Cache (-32768..32767, `MakeInt` in `types.go`)
  zur Allokations-Vermeidung — `eq` behandelt Zahlen trotzdem bewusst als nie
  identisch (`fnEqPtr` in `arith_prims.go`).
- Zahlen mit `=` vergleichen (nach Wert), nie mit `eq`. `equal?`/`eql` unterscheiden `1` und `1.0`.

### 10.7 Makros nicht-rekursiv (macrolet)
- `macrolet`-Bodies sehen nicht die anderen Makros derselben Ebene.
- `labels` für Funktionen ist rekursiv — Asymmetrie zu CL.

### 10.8 Keine Continuations, kein MOP
- Kein `call/cc`.
- `catch`/`throw` vorhanden (Abschnitt 2), aber ohne Restart-Semantik.
- Kein CLOS Meta-Object-Protocol.

### 10.9 `define` in Funktionen bindet lokal
- Scheme-Semantik, anders als `defun`/`defmacro`/`defstruct`/`defvar`/`defparameter` und `load` (alle immer global, seit 0.28.0).
- Für lokale Helfer gedacht: `(define (f p) ...)`; alternativ `labels`/`flet`.

### 10.10 Kein GC-Feinsteuerung
- `memstats` liefert Go-Runtime-Stats.
- Kein `tweak`, `make-hash-table` ohne Weak-Refs.

### 10.11 Schlankes Typ-System
- `declare` und `the` sind No-ops.
- `type-of`, `typep`, `typecase`, `etypecase`, `check-type`, `deftype`,
  `subtypep` vorhanden (siehe Typen). Kein `ctypecase`, `ccase`.

### 10.12 LOOP nur als Praxis-Kern, kein Series, kein Iterate
- `loop`: `for x in`/`from … to`/`below`/`by`, `repeat`, `while`/`until`,
  `when`/`unless`, `collect`/`sum`/`count`/`maximize`/`minimize`, `do`,
  `finally`, `for x across vektor`. Jede Expansion in `(block nil …)`: `(return x)` beendet sie; `(loop form…)` ohne Schlüsselwörter = Endlosschleife. Nicht vorhanden: Destructuring, `named`.
- Kein `series`, kein `iterate`.

### 10.13 `define` mit Funktions-Zucker
- `(define (f p) body)` ist Kurzform für `(define f (lambda (p) body))`.

---

## 11. Dateistruktur (KI-Scan)

```
src/
  lib/
    types*.go          Cell-Datenstruktur
    reader.go          Read / ReadAll
    env.go             Env (RWMutex, Pool)
    eval_core.go       Eval-Trampolin + Spezialformen-Dispatch
    eval_*.go          Spezialformen, Lambda, Control, Quasiquote
    primitives.go      BaseEnv() — alle Go-Primitiven
    *.go               goroutine, fileio, shellcmd, postgres, genalg, sigorest
    stdlib.go          //go:embed stdlib.lisp
    format*.go         CL-HyperSpec 22.3
    trace.go           trace/untrace
  embed/               //go:embed Assets (stdlib.lisp, condition.lisp, ...)
  main.go              CLI
```

---

## 12. Schnell-Lookup (KI-Cheatsheet)

| Brauche ich... | Nutze |
|----------------|-------|
| Arithmetik | `+ - * / mod` |
| Vergleich | `=` (Zahlen), `equal?` (Struktur), `eq` (Pointer) |
| Liste bauen | `cons list append` |
| Iteration | `dolist dotimes loop mapcar reduce` |
| Parallel | `parfunc` |
| Fehler | `error` + `trap` |
| Dynamisch | `catch/throw` |
| Struktur | `defstruct` |
| String | `string-append substring string-replace` |
| Datei | `file-read file-write` |
| DB | `pg-connect pg-query` |
| KI | `sigo` |
| Web-Bridge | `http-serve webserv ws-emit` |
| Debug | `trace` |
| Alle Symbole | `(env-symbols)` bzw. `docs/referenz-generiert.md` |

---

## 11. Konventionen für Dateien (Pflicht)

Jede `.lisp`-Datei beginnt mit diesem Kopf, vor jeder Funktion steht die Trennzeile. Beides entfällt, wenn nur ein einzelner Ausdruck verlangt ist (z. B. für `eval`).

```lisp
;;      zaehler.lisp
;;  Autor     : <Auftraggeber>
;;  CoAutor   : <dein Modell>
;;  Copyright : <Jahr> <Auftraggeber>
;;  Erstellt  : <YYYYMMDD>

;; ########################################
(defun zaehle (x liste)
  "Wie oft kommt x in liste vor?"
  (count x liste))
```

---

**Ende KI-Referenz.** Menschliche Version: `docs/golisp2-cheatsheet.md`.
Vollständige generierte Funktionsreferenz: `docs/referenz-generiert.md`.
English: `docs/ki/referenz_en.md` · 中文: `docs/ki/referenz_cn.md`.
