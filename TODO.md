# 20261129 - Anpassungen und Aufgaben

## Advocatus diabolo
Ich möchte allgemein die Funktion eines Advocatus diabolo für die Planungsphasen einführen. Einen Skill, der die Notwendigkeit der Entscheidungen in Frage stellt und mit mir direkt diskutiert. Am liebsten wäre mir ein alternativer, cleaner Agent, der von dir unabhängig ist!

**Erledigt 29.11.:** Skill `advocatus` (`~/.claude/skills/advocatus/`), Nicht-Claude-Modell über sigoREST (Default `zai-glm53`, Kimi geht auch), Protokoll `<datei>.advocatus.md`. Erster Einsatz: WASM-Spec.

## WASM
Überprüfen ob WASM zu golisp2 passt. WASM unterstützt unsere golisp2-Basis go.

**Erledigt 29.11.:** machbar (einzige Blockade `isTerminal`), aber kein Anwendungsfall – abgelegt. Befund: `docs/superpowers/specs/2026-11-29-wasm-design.md`.

# 20261204 - aus der Code-Mode-Messung (golisp2code)
Quelle: /u/golisp2-projekte/golisp2code/docs/20261204-fehlerauswertung.md

## Absturz bei `(let (x) …)`
**Erledigt 04.12. (0.39.2):** `(let (x))`/`(let ((x)))` binden nil wie CL, ungültige Bindung meldet laut.

`(let (x) (print x))` → `eval: panic recovered: runtime error: invalid memory address or nil pointer dereference` (0.39.1).
In CL gültig: bindet `x` an `nil`. Soll: entweder wie CL binden oder eine klare Fehlermeldung („let: Bindung (x wert) erwartet“).

## Unklare Fehlermeldung bei `dolist` über einen String
**Erledigt 04.12. (0.39.2):** `dolist: Liste erwartet, got "a b"`.

`(dolist (z "a b") …)` meldet nur `car: Liste erwartet` am Ort `(car G__1)`.
Die Meldung nennt weder `dolist` noch den übergebenen Wert. Ein Modell (qwen3-coder) scheiterte daran 13-mal hintereinander.
Soll: z. B. „dolist: Liste erwartet, erhalten String \"a b\"“.

## Irreführende Meldung bei überzähliger schließender Klammer
**Erledigt 04.12. (0.39.2):** `reader: überzählige ')' in Zeile N`.

`(print 1))` → `reader: leeres Token` (0.39.1, auch in sandbox-eval). Keine Zeile, kein Hinweis auf „)“.
kimi-k2.7 scheiterte daran in einem Lauf 9-mal hintereinander, weil die Meldung nicht zur Ursache führt.
Soll: z. B. „reader: überzählige ')' in Zeile N“.

## eql-Hash-Tabellen und Strings
**Erledigt 04.12. (0.40.0, Breaking):** eql/eq-Tabellen unterscheiden Strings nach Identität wie CL; für String-Schlüssel `:test 'equal`.

## Strings als Sequenzen (Stufe 2 des Zeichen-Typs) — zurückgestellt
Spec: docs/superpowers/specs/2026-12-04-character-typ-design.md, Abschnitt „Stufe 2“.
Erst angehen, wenn gezählte Modellfehler es zeigen. Regel statt Liste: Strings sind Sequenzen für alles in sequence.go;
map/concatenate 'string verlangen Zeichen, keine Koersion. Risiko: seqItems trifft auch Listen/Vektoren.

# 20261214 - aus dem KI-Codevergleich (Strata/Qwen4, Haiku, Opus)
Quelle: /u/ki-projekte/Strata/docs/vergleich-golisp2/ (bericht.md, review/bewertung.md). Alle Punkte geprüft gegen golisp2 0.44.1.

## `return-from` aus einer `defun` ohne `block`
`(defun g () (return-from g 1))` → `(g)` meldet nur `ERR: return-from: g`; `defun` legt keinen impliziten Block an (anders als CL).
`(trap (g) handler)` fängt das **nicht** – das Laden bricht ab. Mehrere Modelle griffen zu dieser CL-Gewohnheit.
Soll: entweder impliziter Block wie CL, oder klare Meldung („return-from: kein umgebender block g – defun legt keinen an“) und Eintrag in ki-referenz.md Abschnitt 9 (Gotchas).

## ki-referenz.md: fehlende Angaben
- `string-trim` nimmt nur **ein** Argument (Leerraum inkl. CR); die CL-Form `(string-trim zeichen s)` ist ein Fehler. `string-right-trim`/`string-left-trim` fehlen.
- `*error-output*` fehlt; nach stderr schreibt man mit `err-write` (nur in der Liste genannt, nicht als Ersatz).
- `numberp`, `listp`, `symbolp` fehlen (nur `?`-Formen); Zeile 297 nennt bisher nur `stringp`/`consp`.
- `quotient` fehlt (Ganzzahldivision über `floor`/`truncate`).
- `(argv)` liefert im Skript auch `"golisp2"` und den Skriptnamen (`("golisp2" "s.lisp" "a" "b")`); nur die `defmain`-Argumente lassen beide weg.
Soll: in Abschnitt 3/9 ergänzen (und prüfen, ob `string-trim` mit Zeichenmenge sinnvoll wäre).

## Konventionen in KI-Prompts
Keine der 15 KI-Lösungen hielt Kopf und `;;;;`-Trenner aus lisp.md ein. Wenn das zählt: in ki-referenz.md oder im `sigo`-Vorspann ausdrücklich verlangen.
