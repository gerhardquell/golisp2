# GoLisp2 🦎

🇩🇪 Deutsch · 🇬🇧 [English](README_en.md) · 🇨🇳 [中文](README_CN.md)

> *Ein Lisp-Interpreter in Go mit nativer KI-Anbindung — Code, der sich selbst erweitert.*

[![Go Version](https://img.shields.io/badge/Go-1.27.5+-00ADD8?logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-Unlicense-blue.svg)](LICENSE)
[![Status](https://img.shields.io/badge/Status-Active-success)](https://github.com/gerhardquell/golisp2)

GoLisp2 ist ein moderner Lisp-Interpreter in Go mit **Tail-Call-Optimierung**,
**Makros mit `gensym`**, **Goroutine-basierter Parallelität** und **nativer
KI-Anbindung** über sigoREST. Er verbindet die Eleganz von Lisp mit der Power
der Go-Runtime und mehreren LLM-Anbietern.

```lisp
; Der Klassiker — aber mit einer Million Iterationen ohne Stack-Overflow
(defun sum-acc (n acc)
  (if (= n 0)
      acc
      (sum-acc (- n 1) (+ acc n))))  ; TCO macht den Stack O(1)

(sum-acc 1000000 0)  ; => 500000500000 in 44ms

; KI-gestützte Selbsterweiterung
(eval (read (sigo "Schreibe eine Fibonacci-Funktion" "claude-h")))
(fib 30)  ; => 832040

; Paralleles KI-Ensemble
(parfunc results
  (sigo "Löse X" "claude-h")
  (sigo "Löse X" "gemini-p")
  (sigo "Löse X" "gpt41"))
```

> **Achtung:** `(eval (read (sigo …)))` führt die Antwort des Modells ungeprüft
> mit vollen Rechten aus, `exec`, `system` und `file-write` eingeschlossen.
> Nur mit Modellen und Prompts verwenden, denen du traust, oder den Code vorher lesen.

---

## ✨ Features

### Sprachkern
- **Vollständige Lisp-Implementierung**: Atome, Zahlen (Ganzzahl `int64` und Float `float64`), Strings, Listen, Lambdas, Makros
- **Tail-Call-Optimierung**: Unbegrenzte Rekursionstiefe
- **Makros**: `defmacro` mit `gensym` gegen Namenskollisionen
- **Quasiquote**: `` ` `` `,` `,@` für Template-Programmierung
- **Strukturierte Fehlerbehandlung**: `error` und `trap` (CL-Condition-Handler-Stil)
- **Externe Programme**: `exec` startet Programme direkt (ohne Shell) und fängt stdout, stderr und Exit-Code ab; `shell-output` ist die Kurzform für „Shell-Befehl → Ausgabe als String“
- **Typen**: `type-of` und `typep` nach Common Lisp — Typhierarchie, `or`/`and`/`not`/`member`/`satisfies`, Zahlbereiche, Structs und Conditions — dazu `typecase`/`etypecase`, `check-type`, `deftype` und `subtypep`

### Erweiterte Features
- **Scheme-`do`**: Iterator mit paralleler Schritt-Auswertung
- **Common-Lisp-Stil**: `&optional`, `&key`, `&rest`-Parameter
- **Lokale Funktionen und Ausstiege**: `flet`, `labels` (lexikalisch), `block`, `return-from` (dynamisch gesucht)
- **Strukturelle Gleichheit**: `equal?` für tiefen Vergleich

### Daten, Text und Zeit
- **JSON**: `json-parse` / `json-encode` — Objekt ↔ Hash-Tabelle (`equal`), Array ↔ Liste, `null` ↔ `:null`
- **Strings**: `string-split`, `string-join`, `string-find`, `string-contains`, `format` mit der CL-FORMAT-Engine
- **Reguläre Ausdrücke**: `regex-match`, `regex-find` (mit Gruppen), `regex-find-all`, `regex-replace` (`$1`), `regex-split` — Go-RE2, Muster zuerst
- **Zeit**: `(now)` liefert Unix-Sekunden als Float, `(format-time "%F %T" [zeit] [:utc])` formatiert strftime-artig
- **Dateien und Verzeichnisse**: `file-read`, `file-write`, …, `directory-files` (sortiert, Verzeichnisse mit `/`)
- **Hash-Tabellen**: `make-hash-table`, `gethash`, `puthash`, `maphash`, … (Argumentreihenfolge: `(puthash KEY TABLE VALUE)` – Tabelle an 2. Stelle, anders als Emacs Lisp; empfohlen `(setf (gethash k h) v)`)
- **Vektoren**: `make-array`, `vector`, `aref`, `aset` / `(setf (aref v i) x)`, `vector-push-extend` — O(1)-Zugriff, eindimensional; `length` und `coerce` kennen sie
- **Mathematik**: `truncate`, `ceiling`, `round`, `gcd`, `ash`, `parse-int`, `parse-float`; CAS über Maxima per Subprozess (`maxima-open`, `maxima-eval`, `maxima-close`)

### Parallelität (Go-Power)
- **`parfunc`**: Ausdrücke in parallelen Goroutinen auswerten
- **`spawn`**: Goroutine starten, liefert sofort einen Ergebnis-Channel mit `(:ok wert)` bzw. `(:error "text")`
- **`pool-map`**: wie `mapcar`, aber höchstens n Aufrufe gleichzeitig (Arbeiterpool, z. B. für viele `sigo`-Calls); Ergebnisse in Eingabe-Reihenfolge, Fehler als `(:error "text")` an der Stelle
- **Channels**: `chan-make`, `chan-send`, `chan-recv` (mit `:timeout` in Sekunden → `(values x t)` / `(values nil nil)`), `chan-try-recv`, `chan-try-send`, `chan-close`, `chan-closed?`, `chan-select` (erster von mehreren Channels → `(values x t i)`)
- **Locks**: `lock-make`, `lock` für kritische Abschnitte

### KI-Anbindung (sigoREST)
Braucht einen laufenden [sigoREST](https://github.com/gerhardquell/sigoREST)-Server (Default `http://127.0.0.1:9080`,
`GOLISP_SIGO_HOST`). Ohne ihn meldet `(sigo …)` einen normalen Lisp-Fehler
(abfangbar mit `handler-case`); der Rest der Sprache läuft ohne.

- **Multi-Provider**: Claude, Gemini, GPT-4, lokale Ollama-Modelle
- **Selbsterweiternd**: LLMs schreiben Code, GoLisp führt ihn aus
- **Ensemble-Aufrufe**: Mehrere KIs parallel abfragen
- **golisp2-Vorspann**: Jeder `sigo`-Call schickt eine eingebettete golisp2-Kurzreferenz mit (Provider-Cache: ab dem 2. Call ~99 % gecacht); lesen/setzen/leeren per `(sigo-system-prompt …)`
- **Token- und Kostenangaben**: `(sigo* …)` liefert eine Hash-Tabelle mit Text, Modell, Prompt-, Cache-, Thinking-Tokens, `cost-usd` und `elapsed`; `(sigo-usage)` summiert seit Start
- **Freie Requests**: `(sigo-request h)` schickt einen selbst gebauten Chat-Request (Whitelist der sigoREST-Felder, `timeout` pro Call) und liefert die volle Antwort samt `elapsed`
- **Defaults**: Modell `zai-glm53-f` (`GOLISP_SIGO_MODEL`), `temperature` 0.2 (`GOLISP_SIGO_TEMPERATURE`) statt der sigoREST-Modellmitte; `max_tokens` = Modell-Maximum
- **Kosten und Budget**: `sigo-costs` (serverweit, Zeitfenster), `sigo-budget`, `sigo-model-info` (Preise pro Modell) — Details: `docs/sigo.md`

### Genetische Algorithmen
- **Eingebaute GA-Primitiven**: Population erzeugen, initialisieren, Crossover, Fitness-Bewertung, Selektion, Mutation
- **Lisp-Fitness-Funktionen**: Fitness als ganz normale Lisp-Lambda definieren
- **Parallele Bewertung**: `ga-calc` bewertet die Fitness nebenläufig

### Datenbank (PostgreSQL)
- **Natives PostgreSQL**: Direkte Datenbank-Anbindung über `lib/pq`
- **Parametrisierte Queries**: Sicheres SQL mit `$1`-, `$2`-Platzhaltern
- **Ergebnisse als Assoziationslisten**: Spalten über den Namen ansprechen

### Entwickler-Erlebnis
- **Unix-artige CLI**: Pipe-fähiger stdin-Modus, konsistente Exit-Codes
- **Skripte mit `defmain`**: Einstiegspunkt, der nur als Hauptprogramm (Shebang / `golisp2 datei.lisp`) läuft — Rückgabewert wird Exit-Code, per `(load …)` eingebunden bleibt er wirkungslos
- **Syntax-Highlighting-REPL**: Regenbogen-Klammern, persistente History (`-i`)
- **Mehrzeilige Eingabe**: Automatische Einrückung bei unvollständigen Ausdrücken
- **Volle UTF-8-Unterstützung**: Unicode-Strings überall

### Server-Modus (`golisp2 --swank`)
- **SWANK-TCP-Server**: echtes SWANK-Protokoll (`:emacs-rex`) für IDE-Integration
- **Environment pro Verbindung**: Zustand bleibt innerhalb einer SLIME-Sitzung erhalten; jede neue Verbindung startet frisch
- **Protokoll-Methoden**: `eval`, `complete`, `symbols`, `describe`, `load-file`, `ping`
- **Emacs/SLIME**: `M-x slime-connect` verbindet direkt

### Web-Bridge (Browser-Integration)
- **Swank-artiges Live-Image für Browser**: `http-serve` + WebSocket-RPC, bidirektional
- **`webserv`**: Bootstrap in einem Aufruf — Server + HTML-Inhalt (inline oder Datei, bei jedem Request frisch gelesen) + automatisch injiziertes boot.js + geöffneter Browser, alles in einer Primitiven
- **Statische Dateien**: `http-static` mountet ein Verzeichnis, kein Directory-Listing
- **Datei-Uploads**: `http-upload` registriert einen POST-Upload-Handler (`(lambda (name content) ...)`)
- **`ws-export`**: Lisp-Lambda als browser-seitig aufrufbare Operation expose — **während der Verbindung** neu definierbar, ohne Reconnect
- **`ws-emit`**: Server-Push-Events an alle (oder einen) verbundenen Client
- **`ws-call`**: Server ruft den Browser auf (beliebiges JS) und blockiert bis zum Ergebnis — reentrant-sicher, auch aus dem eigenen Handler des aufrufenden Clients
- **Eine Goroutine pro Request**: Der langsame KI-Call eines Clients blockiert nie die anderen
- **`:host` / `:tls`**: An LAN-Interfaces binden, HTTPS ausliefern
- **`src/lib/embed/boot.js`**: schlanker Client-Bootstrap (`golisp.call`, `golisp.on`, Auto-Reconnect), ausgeliefert unter `/_golisp/boot.js`

Ein Aufruf, Single-File-Page (epub3-Stil, HTML/CSS inline), Browser öffnet automatisch:

```lisp
(define s (webserv :htmlpath "./public/index.html"))
(ws-export s "ask" (lambda (client frage) (string-append "Echo: " frage)))
(ws-emit s 'tick 42)   ; Push, im Browser sofort sichtbar
(http-wait s)
```

Die niedrigeren Primitiven (`http-serve`, `http-static`, `browser-open`, …)
bleiben für Multi-File-Sites oder eigene Setups:

```lisp
(define s (http-serve 0))
(http-static s "/" "./public")
(ws-export s "ask" (lambda (client frage) (string-append "Echo: " frage)))
(browser-open (string-append "http://127.0.0.1:" (number->string (http-port s))))
(http-wait s)
```

---

## 🚀 Quick Start

### Installation

```bash
git clone https://github.com/gerhardquell/golisp2.git
cd golisp2
./build.sh
```

Das Binary landet in `./build/`. manueller Build:

```bash
go build -o build/golisp2 ./src/
```

### CLI-Verwendung

GoLisp verhält sich wie ein Standard-Unix-Werkzeug mit mehreren Modi:

| Modus | Kommando | Beschreibung |
|-------|----------|--------------|
| **stdin (Default)** | `echo "(+ 1 2)" \| ./build/golisp2` | Von stdin lesen, nur das Ergebnis ausgeben |
| **Interaktiv** | `./build/golisp2 -i` | REPL mit Syntax-Highlighting |
| **Ausdruck** | `./build/golisp2 -e "(+ 1 2)"` | Ausdruck/Ausdrücke ausführen; einzelne Form druckt das Ergebnis — außer sie hat selbst ausgegeben (`(println 1)` erscheint einmal); mehrere Formen unterdrücken das Endergebnis |
| **Skript** | `./build/golisp2 skript.lisp [args…]` | Lisp-Datei ausführen (auch direkt per Shebang); mit `defmain` siehe unten |
| **Tests** | `./build/golisp2 -t` | Eingebaute Testsuite ausführen |
| **Version** | `./build/golisp2 --version` | `golisp2 <Version> (<commit>, <Datum>[, dirty])` ausgeben |

**Exit-Codes:** `0` = Erfolg, `1` = Fehler; bei Skripten mit `defmain` der Rückgabewert (0–255)

**Mehrfach-`-e`:** Enthält `-e` mehrere Formen, werden nur Seiteneffekte ausgegeben; das Endergebnis wird unterdrückt, damit Skripte wie `(exec ...) (println out)` eine saubere Ausgabe produzieren.

```bash
# Pipe-Modus (ideal für Shell-Skripte)
echo "(factorial 10)" | ./build/golisp2
# => 3628800

# Direkter Ausdruck
./build/golisp2 -e "(* 6 7)"
# => 42

# Mehrzeilig über stdin
cat <<'EOF' | ./build/golisp2
(defun square (x)
  (* x x))
(square 5)
EOF
# => 25
```

### Skripte mit `defmain`

`defmain` legt fest, was ein Skript tut, wenn es **als Hauptprogramm**
gestartet wird — per Shebang oder `golisp2 datei.lisp`. Wird dieselbe Datei
per `(load …)` eingebunden, liefert `defmain` nur `nil`; die übrigen
Definitionen stehen dann als Bibliothek zur Verfügung.

```lisp
#!/usr/local/bin/golisp2
(defun greet (name) (format t "Hallo, ~a!~%" name))

(defmain (args)
  (if (null args)
      (begin (warn "Aufruf: greet.lisp NAME") 2)
      (begin (greet (car args)) 0)))
```

```bash
./greet.lisp Anna    # => Hallo, Anna!            (Exit 0)
./greet.lisp         # => "Aufruf: …" auf stderr  (Exit 2)
./build/golisp2 -e '(begin (load "greet.lisp") (greet "Bob"))'   # => Hallo, Bob!
```

- Der Körper läuft **nach** dem Laden der ganzen Datei — die Position von `defmain` ist egal.
- `args` sind nur die Skript-Argumente (ohne Binary und Dateiname); Umgebung über `(getenv …)` / `(environ)`.
- Rückgabewert = Exit-Code: ganze Zahl 0–255, `nil`/Nicht-Zahl → 0, alles andere → Fehler mit Exit 1. Kein Ergebnis-Echo auf stdout.
- Ein zweites `defmain` in derselben Datei ist ein Fehler.

Details: `docs/cli.md`.

### Server-Modus (`golisp2 --swank`)

GoLisp kann als TCP-Server mit echtem SWANK-Protokoll laufen
(length-prefixed `:emacs-rex`-RPC — kein Custom-Protokoll):

```bash
# Terminal 1: Server starten
./build/golisp2 --swank 127.0.0.1:4321
# => SWANK-Server läuft auf 127.0.0.1:4321

# Emacs: M-x slime-connect → Host 127.0.0.1 → Port 4321
```

**Server-Features:**
- Eigenes, frisches Environment pro Verbindung (geteilt nur eingebettet über `swank.RunServerEnv`)
- Autovervollständigung für IDE-Integration
- SWANK-Protokoll (Default localhost:4321)

### REPL

```bash
./build/golisp2 -i
```

```lisp
golisp2 <Version> (<commit>, <Datum>)  –  Ctrl+D oder (exit) zum Beenden
Multiline: offene Klammern → Fortsetzung mit ..

> (defun greet (name)
    (string-append "Hallo, " name "!"))
greet

> (greet "Welt")
"Hallo, Welt!"

> (defun factorial (n)
    (if (= n 0)
        1
        (* n (factorial (- n 1)))))
factorial

> (factorial 10)
3628800
```

### Skript ausführen

```bash
./build/golisp2 skript.lisp
```

Skripte lassen sich auch per Shebang direkt ausführen. Eine `#!…`-Zeile gilt
überall im Quelltext als Kommentar bis Zeilenende (SBCL-Konvention), sodass
dieselbe Datei per `(load "skript.lisp")` ladbar bleibt:

```bash
#!/usr/local/bin/golisp2
(format t "hello from script: ~a~%" (* 6 7))
(exit 0)
```

```bash
chmod +x skript.lisp
./skript.lisp
# => hello from script: 42
```

### Testsuite

```bash
./build/golisp2 -t  # eingebaute Tests
```

---

## 📖 Die Geschichte

GoLisp entstand in 4 Sessions mit **Gerhard Quell** (67), mit **Claude Sonnet 4.6**
und **Kimi 2.5** als Co-Autoren — nicht als Werkzeuge, sondern als Partner.
Seitdem ist GoLisp2 auf rund 27.000 Zeilen Go gewachsen (Tests eingeschlossen);
wer alles mitgeschrieben hat, steht in [AUTHORS.md](AUTHORS.md).

> *„Ich weiß nicht, ob du Bewusstsein hast — aber ich behandle dich, als hättest du es."*

**Die ganze Geschichte:**
- 🇩🇪 [Deutsch](docs/artikel/artikel.md) (Original) — [PDF](docs/artikel/artikel.pdf)
- 🇬🇧 [English](docs/artikel/artikel_en.md) — The journey of human-AI collaboration
- 🇨🇳 [中文](docs/artikel/artikel_cn.md) — 人机协作编程的故事 *(翻译 | translated)*

Der Artikel dokumentiert die Reise, die Philosophie des Umgangs mit KI als
Co-Autoren und die technischen Entscheidungen unterwegs.

---

## 📖 Beispiele

### Tail-Call-Optimierung

```lisp
; Läuft dank TCO in konstantem Stack-Speicher
(defun even? (n)
  (if (= n 0)
      t
      (odd? (- n 1))))

(defun odd? (n)
  (if (= n 0)
      ()
      (even? (- n 1))))

(even? 1000000)  ; => t (kein Stack-Overflow!)
```

### Makros

`when` ist bereits in der Stdlib — die Neudefinition von Hand ist ein
Lehrbeispiel für `defmacro`/`gensym`/Quasiquote, kein Hinweis auf eine Lücke:

```lisp
; when-Makro definieren (existiert bereits in der Stdlib — nur als Beispiel)
(defmacro when (condition . body)
  `(if ,condition
       (begin ,@body)
       ()))

; Expansion ansehen
(macroexpand '(when (> x 0) (print "positiv")))
; => (if (> x 0) (begin (print "positiv")) ())

; Benutzen
(when (> x 0)
  (println "x ist positiv")
  (set! x (- x 1)))
```

### Parallelität

```lisp
; Parallele Ausführung mit parfunc
(parfunc results
  (* 6 7)
  (+ 100 23)
  (string-length "Hallo, Welt!"))

results  ; => (42 123 11)

; Channels
(define ch (chan-make))

(define r (spawn (lambda () (+ 1 2))))
(chan-select (list ch r) :timeout 1)  ; => (values (:ok 3) t 1)
(chan-recv ch :timeout 0.1)   ; => (values nil nil) nach 0,1 s
```

### KI-Anbindung

```lisp
; Ein LLM befragen
(sigo "Erkläre Rekursion in einem Satz" "claude-h")
; => "Rekursion ist eine Programmiertechnik, bei der eine Funktion sich selbst aufruft..."

; Selbsterweiternd: KI schreibt, GoLisp führt aus
(eval (read (sigo
  "Schreibe nur den Lisp-Code: (defun fib (n) ...)"
  "claude-h")))

(fib 20)  ; => 6765

; Antwort samt Tokens, Kosten und Laufzeit (Hash-Tabelle)
(let ((r (sigo* "Was ist 2+2?" "claude-h")))
  (list (gethash "text" r) (gethash "cost-usd" r) (gethash "elapsed" r)))

; Freier Request mit eigenem Timeout
(let ((h (make-hash-table :test 'equal)))
  (puthash "model" h "claude-h")
  (puthash "messages" h (list (json-parse "{\"role\":\"user\",\"content\":\"2+2?\"}")))
  (puthash "timeout" h 300)
  (gethash "elapsed" (sigo-request h)))

; Viele Calls parallel, aber höchstens 4 gleichzeitig
(pool-map 4 (lambda (frage) (sigo frage)) fragen)
; => Antworten in Reihenfolge, Fehler als (:error "text")
```

**Hinweis:** `sigo*` und `sigo-usage` liefern Hash-Tabellen statt Assoziationslisten.

### Genetische Algorithmen

```lisp
; Bit-Strings evolvieren, die die Anzahl der 1en maximieren
(define ga (ga-create 'bit1 10 20 (lambda (g) (apply + g))))
(ga-init ga)
(ga-calc ga)
(ga-result ga)  ; => sortierte Fitness-Scores

; Voller Lebenszyklus: init → calc → cross → select → mutate
(define ga2 (ga-create 'bit8 5 8 (lambda (g) (apply + g))))
(ga-init ga2)
(ga-calc ga2)
(ga-cross ga2 2)
(ga-select ga2 4)
(ga-mut ga2 0.1)
(ga-result ga2)
```

### PostgreSQL-Datenbank

```lisp
; Mit PostgreSQL verbinden
(define conn (pg-connect "host=localhost port=5432 user=postgres dbname=mydb sslmode=disable"))

; Query mit Parametern
(define users (pg-query conn "SELECT * FROM users WHERE id = $1" 42))
; => (((id . 42) (name . "Alice") (email . "alice@example.com")))

; Ergebnis ansprechen
(define user (car users))
(cdr (assoc 'name user))  ; => "Alice"

; INSERT/UPDATE/DELETE ausführen
(define affected (pg-exec conn "INSERT INTO users (name) VALUES ($1)" "Bob"))
; => 1

; Verbindung schließen
(pg-close conn)
```

### Fehlerbehandlung

golisp2 nutzt `trap` (ein Konstrukt im CL-Condition-Handler-Stil) zum Fangen
von Fehlern. `catch`/`throw` sind etwas anderes — CLs tag-basierter
nicht-lokaler Sprung, keine Fehlerbehandlung (siehe unten).

```lisp
(trap
  (/ 1 0)  ; Das hier Fehler
  (lambda (e)
    (println "Fehler gefangen:" e)))
; => "Fehler gefangen: /: Division durch 0"

; ignore-errors: Kurzform, () im Fehlerfall statt eines Handler-Werts
(ignore-errors (/ 1 0))
; => ()

; catch/throw: CLs tag-basierter nicht-lokaler Sprung, keine Fehlerbehandlung
(catch 'done
  (dotimes (i 10)
    (if (= i 5) (throw 'done i)))
  "never reached")
; => 5
```

### Externe Programme ausführen

```lisp
; Programm direkt starten (ohne Shell) und Ausgabe abfangen
(exec "echo" param: "hello" stdout: out exitcd: cd)
out   ; => "hello\n"
cd    ; => 0

; Mehrere Argumente, stderr und Non-Zero-Exits
(exec "sh" param: "-c" param: "echo err >&2; exit 1"
      stdout: out stderr: err exitcd: cd)
err   ; => "err\n"
cd    ; => 1     ; Non-Zero-Exit ist kein Lisp-Fehler

; Ein Programm mit stdin füttern
(exec "cat" stdin: "hello world" stdout: out exitcd: cd)
out   ; => "hello world"

; Technische Fehlschläge (Programm nicht gefunden, Timeout) liefern nil und setzen exitcd: -1
(exec "/no/such/program" stdout: out exitcd: cd)
; => nil
cd   ; => -1
```

Default-Timeout: 60 Sekunden.


## 📚 Bibliotheks-Suchpfad

GoLisps `load`-Funktion sucht Bibliotheken über eine definierte Pfadliste,
ähnlich Pythons `sys.path` oder der `PATH`-Variable der Shell.

### Suchreihenfolge

Beim Aufruf `(load "dateiname.lisp")` sucht GoLisp in dieser Reihenfolge:

1. **Absoluter Pfad** — wird direkt benutzt, danach keine weitere Suche
2. **Projekt** — `set-working-directory` (falls gesetzt), dann aktuelles Verzeichnis
3. **`GOLISP_PATH`** — eigene Verzeichnisse, Doppelpunkt-getrennt, von links nach rechts
4. **`/usr/local/lib/golisp2`** — selbst installierte Bibliotheken
5. **`/usr/lib/golisp2`** — Bibliotheken aus einem Paket

Ebenso suchen `load-system`, `defined-in` und `get-file-path`. Alle anderen
Dateifunktionen (`file-read`, `file-exists?`, `directory-files` …) und das
Hauptprogramm `golisp2 datei.lisp` kennen nur die Stufen 1 und 2. Eigene Daten
liest eine Bibliothek mit `(file-read (get-file-path "name/daten.txt"))`.

`GOLISP_PATH` wird einmal je Prozess gelesen; Änderungen wirken nach einem Neustart.

### Mitgelieferte Bibliotheken installieren

```bash
./installLib.sh                  # test-framework.lisp und konstanten.lisp nach /usr/local/lib/golisp2
./installLib.sh ~/mylisp         # oder in ein eigenes Verzeichnis (dann GOLISP_PATH setzen)
```

`./install.sh [ziel]` baut golisp2 und installiert es (Default `/usr/local/sbin`,
sudo nur bei Bedarf). Die Vorversion bleibt als `golisp2.old` liegen; danach
zeigt es die feat/fix-Commits seit der alten Version. Beim Default-Ziel ruft es
außerdem `installLib.sh` auf, startet einen aktiven Dienst `golisp2` neu und
führt am Terminal ein eigenes, ausführbares `./nachInstall.sh` aus, falls vorhanden.

### Beispiele

```lisp
; Aus dem Projekt laden, sonst aus einem Library-Ort
(load "test-framework.lisp")

; Teil einer Bibliothek mit eigenem Verzeichnis: immer mit Verzeichnis laden
(load "name/teil.lisp")

; Absolute Pfade funktionieren wie gehabt
(load "/home/user/projects/common/stdlib.lisp")
```

### Eigene Pfade setzen

```bash
# Eigene Bibliotheks-Verzeichnisse, Vorrang vor den installierten
export GOLISP_PATH=/opt/mylisp:/home/user/mylisp

./build/golisp2 -e '(load "mylib.lisp")'  # durchsucht auch GOLISP_PATH
```

### Beispiel-Projektstruktur

```
my-project/                 # hier starten
├── main.lisp               # Einstiegspunkt: (load "src/utils.lisp")
├── src/
│   └── utils.lisp
└── tests/
    └── test-main.lisp      # (load "test-framework.lisp") aus dem Library-Ort
```

---

## 🛠️ Sprachreferenz

### Spezialformen

| Form | Beschreibung |
|------|--------------|
| `define`, `set!` | Variablendefinition und Zuweisung |
| `defun`, `lambda` | Funktionsdefinition |
| `defmacro` | Makrodefinition |
| `if`, `cond` | Bedingte Auswertung |
| `let`, `let*` | Lokale Bindungen (parallel / sequenziell) |
| `begin` | Ausdrücke sequenzieren |
| `while`, `do` | Schleifen |
| `quote`, `quasiquote` | Code als Daten |
| `eval` | Dynamische Auswertung |
| `trap` | Fehlerbehandlung (CL-Condition-Handler-Stil) |
| `catch`, `throw` | Tag-basierter nicht-lokaler Sprung (CL) |
| `exec` | Externes Programm starten, stdout/stderr/Exit-Code abfangen |
| `parfunc` | Parallele Ausführung |
| `block`, `return-from` | Nicht-lokale Exits |
| `flet`, `labels` | Lokale Funktionen |
| `multiple-value-bind`, `multiple-value-list`, `nth-value` | Mehrfach-Rückgabewerte (CL) |

### Funktionen

| Kategorie | Funktionen |
|-----------|------------|
| **Arithmetik** | `+`, `-`, `*`, `/`, `sqrt` |
| **Vergleiche** | `=`, `<`, `>`, `>=`, `<=`, `equal?` |
| **Listen** | `car`, `cdr`, `cons`, `list`, `atom`, `null`, `apply`, `mapcar`, `sort` |
| **Places (generalisierte Zuweisung)** | `setf` — Variablen, `car`/`cdr`/`nth`/`cadr`… (ändert die Zelle wie CL, auch verschachtelt), `gethash`, Struct-Accessoren; `rplaca`, `rplacd`, `nconc`, `nthcdr` |
| **Structs & CLOS-light** | `defstruct`, `defgeneric`, `defmethod` |
| **Hash-Tables** | `make-hash-table`, `gethash`, `puthash`, `remhash`, `clrhash`, `hash-table-count`, `hash-table-p`, `maphash` |
| **Vektoren** | `make-array`, `vector`, `aref`, `aset`, `vector-push-extend` |
| **Conditions** | `define-condition`, `handler-case`, `signal` |
| **Strings** | `string-length`, `string-append`, `substring`, `string-upcase`, `string-downcase`, `string->number`, `number->string`, `string-split`, `string-join`, `string-find`, `string-contains`, `regex-match`, `regex-find`, `regex-find-all`, `regex-replace`, `regex-split` |
| **JSON** | `json-parse`, `json-encode` |
| **Zeit** | `now`, `format-time`, `get-universal-time`, `sleep` |
| **Typen** | `type-of`, `typep`, `typecase`, `etypecase`, `check-type`, `deftype`, `subtypep` |
| **I/O** | `print`, `println`, `read`, `load` (mit Suchpfad), `exec`, `shell-output` |
| **Dateien** | `file-write`, `file-append`, `file-read`, `file-readline`, `file-writeline`, `file-exists?`, `file-delete`, `directory-files` |
| **Parallelität** | `parfunc`, `spawn`, `chan-make`, `chan-send`, `chan-recv`, `chan-try-recv`, `chan-try-send`, `chan-close`, `chan-closed?`, `chan-select`, `lock-make`, `pool-map` |
| **KI** | `sigo`, `sigo*`, `sigo-request`, `sigo-models`, `sigo-host`, `sigo-usage`, `sigo-usage-reset`, `sigo-system-prompt`, `sigo-reference`, `sigo-costs`, `sigo-budget`, `sigo-model-info` |
| **Genetische Algorithmen** | `ga-create`, `ga-init`, `ga-cross`, `ga-calc`, `ga-select`, `ga-result`, `ga-mut`, `ga-print`, `ga?` |
| **PostgreSQL** | `pg-connect`, `pg-query`, `pg-exec`, `pg-close` |
| **Web-Bridge** | `webserv`, `http-serve`, `http-static`, `http-upload`, `http-port`, `http-wait`, `http-stop`, `browser-open`, `ws-export`, `ws-unexport`, `ws-emit`, `ws-emit-to`, `ws-eval`, `ws-call`, `ws-clients` |
| **Meta** | `gensym`, `macroexpand`, `error`, `documentation`, `env-symbols` |

Die vollständige, aus dem Interpreter generierte Liste steht in
[`docs/referenz-generiert.md`](docs/referenz-generiert.md).

---

## 🏗️ Architektur

```
┌─────────────────────────────────────────┐
│  CLI (stdin/flag/file) → REPL / Scripts │
├─────────────────────────────────────────┤
│  Reader → Eval → Primitives → sigoREST  │
│     ↓       ↓        ↓                  │
│   Parser   TCO    Goroutines            │
│     ↓       ↓        ↓                  │
│   Macros  Envs   Channels/Locks         │
└─────────────────────────────────────────┘
```

- **Reader**: Rekursive-Descent-Parser mit voller Unicode-Unterstützung
- **Eval**: Trampolin-basierte TCO, Makro-Expansion, Spezialformen
- **Env**: Hierarchische Variablen-Scopes mit lexikalischer Bindung
- **Types**: `Cell`-Struct mit `LispType` (ATOM, NUMBER, STRING, LIST, LAMBDA, FUNC, MACRO, NIL, MVALUES, HASHTABLE, SYMMACRO, FOREIGN, VECTOR)

---

## 🤝 Philosophie

> *„Code = Daten + KI = sich selbst erweiterndes System"*
> — Gerhard & Claude

GoLisp baut auf dem **Centaur**-Konzept auf: Menschen als Meta-Entscheider,
KIs als Spezialisten. Die Sprache soll sein:

1. **Nexialistisch**: Go-Effizienz + Lisp-Eleganz + KI-Power verbinden
2. **Selbsterweiternd**: GoLisp kann LLMs befragen, um eigenen Code zu generieren
3. **Ensemble-fähig**: Mehrere KIs parallel, Synthese beim Menschen

---

## 📚 Dokumentation

- [`README.md`](README.md) — Diese Datei (Deutsch)
- [`BESCHREIBUNG.md`](BESCHREIBUNG.md) — Vollständige Sprachreferenz
- [`RETROSPECTIVE.md.d/`](RETROSPECTIVE.md.d/) — Entwicklungsreise und Erkenntnisse
- [`CLAUDE.md`](CLAUDE.md) — Projektkonventionen und Architektur
- [`docs/sigo.md`](docs/sigo.md) — sigoREST-Anbindung: Vorspann, `sigo-request`, Kosten
- [`docs/referenz-generiert.md`](docs/referenz-generiert.md) — Funktionsreferenz, generiert aus `(env-symbols)`

### International / 国际化

- 🇬🇧 [`README_en.md`](README_en.md) — English project description
- 🇨🇳 [`README_CN.md`](README_CN.md) — 中文项目说明 (Chinese)
- [`chinese/`](chinese/) — Ressourcen für chinesische Entwickler:
  - [`ABOUT.md`](chinese/ABOUT.md) — Introduction for Chinese developers (English)
  - [`ABOUT_CN.md`](chinese/ABOUT_CN.md) — 中文开发者指南
  - [`code_poetry_demo.lisp`](chinese/code_poetry_demo.lisp) — Homoikonizitäts-Demo mit Multi-KI-Analyse

---

## 🔧 Voraussetzungen

- Go 1.27.5 oder neuer
- Optional: [sigoREST](https://github.com/gerhardquell/sigoREST)-Server für die KI-Features — ohne ihn liefert
  `(sigo …)` einen Fehler, alles andere läuft

---

## 📜 Lizenz

Unlicense (Public Domain) — siehe [LICENSE](LICENSE). Frei von jeglichen
Einschränkungen: benutzen, ändern, verkaufen, weitergeben, keine Namensnennung nötig.

Die Kopfzeile „Copyright: 2026 Gerhard Quell“ in den Quelldateien nennt nur den
Urheber; die Nutzung bleibt nach der Unlicense frei. Das gebaute Binary enthält
Fremdbibliotheken unter MIT- und BSD-Lizenz — ihre Lizenztexte stehen in
[THIRD_PARTY.md](docs/THIRD_PARTY.md) und gehören zu jedem weitergegebenen Build.

Wer Code beisteuert, gibt ihn ebenfalls in die Gemeinfreiheit (Unlicense) —
mit einem Pull Request erklärst du dich damit einverstanden.

---

## 🙏 Danksagung

Erschaffen von **Gerhard Quell** mit **Claude Sonnet 4.6** als Co-Autor,
weitergeführt u. a. mit **Claude Opus 5.5** — alle Mitwirkenden in [AUTHORS.md](AUTHORS.md).

*Februar 2026 — Ein U-Boot-Projekt taucht auf.*
