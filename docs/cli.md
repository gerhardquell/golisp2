# GoLisp2 – Unix-Style CLI

GoLisp2 verhält sich wie ein typisches Unix-Tool: Ergebnisse nach stdout,
Fehler nach stderr, Exit-Code sagt die Wahrheit.

## Flags

| Flag | Beschreibung | Beispiel |
|------|--------------|----------|
| *(default)* | Liest von stdin, gibt nur das Ergebnis aus | `echo "(+ 1 2)" \| ./build/golisp2` |
| `-i` | Interaktiver REPL (go-prompt, braucht TTY) | `./build/golisp2 -i` |
| `-e EXPR` | Expression(en) direkt ausführen | `./build/golisp2 -e "(* 6 7)"` |
| `-t` | Lisp-Testsuite ausführen (Exit-Code = Anzahl Fehler, höchstens 255) | `./build/golisp2 -t` |
| `--swank HOST:PORT` | SWANK-Server starten (Emacs/SLIME) | `./build/golisp2 --swank 127.0.0.1:4242` |
| `--version` | Version ausgeben (`golisp2 <version> (<commit>, <datum>[, dirty])`, Beispiel: `golisp2 0.6.1 (f7dca7a, 2026-10-18)`) und beenden | `./build/golisp2 --version` |
| `DATEI` | Lisp-Datei laden und ausführen | `./build/golisp2 script.lisp` |

**Shebang:** Eine Zeile `#!…` (typisch `#!/usr/local/bin/golisp2`) gilt
überall im Quelltext als Kommentar bis Zeilenende (SBCL-Konvention).
Skripte sind damit direkt ausführbar (`chmod +x script.lisp`) und bleiben
gleichzeitig per `(load "script.lisp")` ladbar.

### Skripte mit `defmain`

`(defmain (args) body…)` bzw. `(defmain () body…)` legt den
Einstiegspunkt eines Skripts fest. Er läuft **nur**, wenn die Datei
Hauptprogramm ist (`golisp2 datei.lisp …` oder `./datei.lisp …` per
Shebang — beides ist für golisp2 dasselbe).

```lisp
#!/usr/local/bin/golisp2
(defun greet (name) (format t "Hallo, ~a!~%" name))

(defmain (args)
  (if (null args)
      (begin (warn "Aufruf: greet.lisp NAME") 2)
      (begin (greet (car args)) 0)))
```

- Der Körper läuft **nach** dem Laden der ganzen Datei — Position egal.
- `args` = Skript-Argumente ohne Binary und Dateinamen
  (`./greet.lisp Anna` → `("Anna")`). Environment: `(getenv)`/`(environ)`.
- Rückgabewert = Exit-Code: ganze Zahl 0–255 → dieser Code; `nil`/Nicht-
  Zahl → 0; andere Zahl → `ERR`, Exit 1. Kein Ergebnis-Echo auf stdout.
- Fehlerort (seit 20261115): unter der `ERR:`-Zeile stehen auf stderr die fehlerhafte Form
  (`  in <datei>:<zeile>: <form>`) und die Aufrufkette von innen nach außen
  (`  aufgerufen von …`, höchstens 20, danach `… N weitere Aufrufe`). Ohne Datei (`-e`, REPL, stdin,
  eingebettete Stdlib) nur `Zeile N`, bezogen auf die jeweilige Eingabe (stdin: seit 0.40.1 die gesamte Eingabe, nicht der einzelne Block); zur Laufzeit gebaute Formen
  (Makro-Expansion) erscheinen ohne Ort. Tail-Calls hinterlassen keinen Eintrag außer dem ersten und
  letzten Aufruf eines Frames. Die Meldung selbst und die Exit-Codes sind unverändert.
  Aus Lisp: `(trap body (lambda (e ort) ...))` — ein Handler mit genau zwei Parametern bekommt
  denselben Text als `ort`. SLIME zeigt ihn im REPL vor dem Abbruch (`docs/swank.md`).
- Zweites `defmain` in der Hauptdatei → `ERR: load <pfad>: defmain: bereits definiert in <pfad>:<zeile>`, Exit 1.
- Wirkungslos (liefert `nil`, prüft nichts): in per `(load …)`
  nachgeladenen Dateien, REPL, SWANK, `-e`, stdin, `(eval …)`, Goroutinen.
- `defmain` wirkt nur auf oberster Ebene bzw. in Spezialformen/Makros der
  Hauptdatei (`when`, `dolist`, `catch`, `unwind-protect`, …) — über
  `funcall`/`apply`/`mapcar` oder andere Funktionsaufrufe aufgerufen, wird
  es beim Laden still ignoriert (`apply` startet einen frischen Kontext).
- Ohne `defmain` bleibt alles wie bisher (Wert der letzten Form wird ausgegeben).

**Hinweis zu `-e`:** Eine einzelne Form gibt ihr Ergebnis aus — außer sie hat
selbst etwas nach stdout geschrieben (`-e '(println 1)'` → einmal `1`, nicht
zweimal; `-e '(begin (println "x") 42)'` → nur `x`). stderr zählt nicht. Bei
mehreren Formen wird das letzte Ergebnis immer unterdrückt, damit rein
seiteneffektbehaftete Skripte saubere Ausgabe erzeugen.

## Exit-Codes

- **0** – Erfolg
- **1** – Fehler (Parser, Eval, unbekanntes Symbol, …)
- **Datei mit `defmain`:** Rückgabewert des Körpers (0–255), siehe oben
- **-t:** fehlgeschlagene Framework-Tests (`run-tests`) plus Fehler der Rauchtest-Zeilen und
  geladenen Testdateien (ein scheiterndes `assert=` bricht seine Datei ab und zählt als ein Fehler),
  bei 255 gedeckelt; 0 = grün
- Lisp-seitig: `(exit n)` beendet den Prozess sofort mit Code `n`

```bash
echo "(+ 1 2)" | ./build/golisp2; echo $?   # → 0
./build/golisp2 -e "(error 'x')"; echo $?   # → 1
```

## Fehlerbehandlung

- Alle Fehler → `stderr`
- Alle Ergebnisse → `stdout`
- Fehler in Pipe/Datei: weitere Expressions werden trotzdem verarbeitet,
  Exit-Code am Ende `1`

## `(read-line)` – Freitext von stdin lesen (TODO.md, 20260813)

`(read-line)` liest eine Zeile von `os.Stdin`, liefert sie als String ohne
Newline (kein Parsing — `(read (read-line))` kombinieren, wer Lisp-Daten
will).

**Nur sinnvoll im Datei-Argument-Modus** (`golisp2 skript.lisp`, auch per
Shebang direkt ausgeführt, z. B. `./skript.lisp`) — dort bleibt stdin
unberührt und mit dem Terminal verbunden.

- **NICHT** im Default-stdin-Modus (kein Datei-Argument): `runStdin` in
  `src/cli/modes.go` liest bereits vor der Auswertung das komplette stdin via
  `io.ReadAll(os.Stdin)` als Programmquelle ein — `(read-line)` trifft dort
  zur Laufzeit auf EOF.
- **NICHT** über `--swank`: kein Reverse-RPC zum Client, Emacs/SLIME leitet
  Tastatureingaben nicht an golisp2s Stdin weiter.

## Multiline-Support (stdin)

Eine Expression wird erst ausgewertet, wenn die Klammern ausgeglichen sind:

```bash
cat <<'EOF' | ./build/golisp2
(defun square (x)
  (* x x))
(square 5)
EOF
# → 25
```

---

## REPL (`golisp2 -i`, `src/lib/readline.go`)

- **Start:** `./build/golisp2 -i` — benötigt ein TTY; im Skript/CI kommt eine
  Fehlermeldung
- **Syntax-Highlighting:** Klammern nach Tiefe eingefärbt (6 Farben, fett) ·
  Strings grün · Kommentare grau · Quote-Zeichen gelb
- **Multiline:** Enter bei offenem Ausdruck → automatische Einrückung
- **History:** persistent in `~/.golisp_history` (500 Einträge)
- **Library:** `github.com/elk-language/go-prompt`

---

## `exec` – externe Programme ausführen

```lisp
(exec "programm"
      param:  "arg1"
      param:  "arg2"
      stdin:  eingabe
      stdout: ausgabe-var
      stderr: fehler-var
      exitcd: code-var)
```

- `param:` und `stdin:` werden **ausgewertet**.
- `stdout:`, `stderr:`, `exitcd:` sind **Variablennamen** (werden gesetzt, nicht ausgewertet).
- Rückgabe `t` bei erfolgreichem Start/Beenden, `nil` bei technischem Fehler
  (z. B. Programm nicht gefunden).
- Ein Exit-Code ≠ 0 ist **kein** Fehler — er landet in `exitcd:`.
- Standard-Timeout: 60 Sekunden.

Nur die Ausgabe eines Shell-Kommandos gebraucht? `(shell-output "cmd")`
(stdlib) ruft `exec "/bin/sh" param: "-c"` auf, liefert stdout ohne
abschließende Newlines und macht aus Exit ≠ 0 einen Fehler mit stderr.
