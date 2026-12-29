# GoLisp2 – CLAUDE.md

Lisp-Interpreter in Go mit nativer KI-Anbindung (sigoREST).
Ziel: ein selbsterweiterndes System, das Goroutinen, Channels und KI-Calls
als eingebaute Lisp-Primitiven beherrscht.

**Autor:** Gerhard Quell – gquell@skequell.de · **CoAutor:** Claude
**Modul:** `golisp2` · **Sprache (Kommentare/Doku):** deutsch

> Diese Datei ist ein **Briefing**, kein Handbuch. Hier steht nur, was du
> nicht aus dem Code ableiten kannst. Alles andere: `docs/` (siehe unten).
> Wenn hier etwas dem Code widerspricht, gewinnt der Code — und die Datei
> gehört korrigiert.

---

## Orientierung


Vollständige Datei-für-Datei-Beschreibung: `docs/struktur.md`.
Im Zweifel suchen statt raten:

- **CodeGraph** für Go-Fragen über Aufrufbeziehungen: wer ruft das auf, was bricht
  bei einer Änderung (`codegraph callers`, `codegraph impact`).
- **`rg`** für genaue Namen und für alles in `*.lisp` — Lisp kennt CodeGraph nicht.
- Meldet `codegraph status` deutlich weniger Dateien, als `src/` enthält, ist der
  Index unvollständig: dann `rg`.

---

## Konventionen

- **Codierung:** nur auf Gerhards Rechner, falls vorhanden lesen — die
  projektrelevanten Regeln stehen ohnehin in dieser Datei:
```
  ~/.claude/zutaten/sprachen/lisp.md
  ~/.claude/zutaten/sprachen/golisp2.md
```

- **Sprache:** Go für den Kern, Lisp für Erweiterungen
- **Einrückung:** 2 Spaces, keine Tabs
- **Dateinamen:** camelCase bzw. `snake_case` für Domänen-Suffixe (außer `main.go`)
- **Kommentare:** sparsam — sprechende Namen bevorzugt
- **Datei-Header:** Autor, CoAutor, Copyright, Erstellt (YYYYMMDD)
- **Fehler:** `fmt.Errorf("funktionsname: beschreibung")`
- **Build:** immer `./build.sh` (baut `golisp2` nach `./build/`)
- **tmp:** `./tmp/` verwenden — **nicht** `/tmp` !
- **Dateigröße:** Richtwert 800, hart bei 1000 Zeilen.
  Kohäsion schlägt Zeilenzahl. Zusammenhängender Code (z. B. die FORMAT-Engine) wird nicht
  auseinandergerissen, nur um eine Zahl zu treffen. Erst splitten, wenn ein
  echter Schnitt existiert.

### Attribution

Mehrere Modelle arbeiten an diesem Projekt (siehe `AUTHORS.md`).
Falsche Zuschreibung ist ein Bug wie jeder andere.

- **Datei-Header:** nennt nur, wer die Datei *angelegt* hat. Nie nachträglich
  ändern — alte Einträge (`claude 3.7 sonnet` u. ä.) bleiben stehen.
- **Commits:** das schreibende Modell trägt sich **selbst** ein, mit exakter
  Bezeichnung. Nicht raten, nicht das vorige Modell abschreiben:
  `Co-Authored-By: <exakte Modell-ID des schreibenden Modells> <noreply@anthropic.com>`

### Bevor du neuen Code schreibst

**Erst suchen, dann schreiben.** `rg` vor jeder neuen Funktion — gibt es das
schon? Suchen kostet Tokens, Neuschreiben fühlt sich produktiv an. Der Anreiz
zeigt in die falsche Richtung. Widerstehe.

Eine zweite Implementierung von etwas Vorhandenem ist **immer** eine
Design-Entscheidung — auch wenn sie nichts bricht. **Additive Duplikate sind
still:** kein Compilerfehler, kein failing Test, kein Absturz. Sie fallen erst
bei der nächsten Änderung auf, wenn niemand mehr weiß, welche Hälfte läuft.
Ein Absturz wäre ein Geschenk. **Fragen, nicht anbauen.**

**Die Spec ist bindend.** Kommt dir eine Vorgabe falsch vor: sagen, nicht
umgehen.

### Chokepoints — genau eine Quelle, nie zwei

| Aufgabe | Einzige Quelle |
|---------|----------------|
| HTTP gegen sigoREST | `src/lib/sigorest.go` |
| Stdlib laden | `LoadStdlib` (`src/lib/stdlib.go`) |
| Truthiness | `IsTruthy` (`src/lib/types_helpers.go`) |
| Primitiven registrieren | `BaseEnv()` (`src/lib/primitives.go`) |
| Parsen, Vollständigkeit | `src/lib/reader.go` (`Read` / `ReadAll` / `KlammerTiefe`) |
| SWANK-Framing | `src/lib/swank/framing.go` |
| Eval-Schleife | `src/lib/eval_core.go` |
| Variablen lesen/zuweisen | `lookupSym` / `assignLexOrDyn` (`src/lib/dynvar.go`) |

Wer anderswo einen HTTP-Client gegen `:9080` aufmacht, einen zweiten Parser
baut oder eine eigene Truthiness-Prüfung schreibt, macht es falsch — auch wenn
es funktioniert.

### Homoikonizität — Duplikate verstecken sich auch im Lisp

Das gefährlichste Duplikat ist keine Go-Datei. Es ist ein `define` in
`stdlib.lisp`, `swank.lisp` oder in zur Laufzeit evaluiertem Code.

- **Der letzte Schreiber gewinnt.** Das Root-Env
  bewacht Redefinitionen per `(redefine-policy 'allow|'warn|'error)` (Default
  `warn`): Go-Primitiven (FUNC) immer, Lisp-Definitionen (LAMBDA/MACRO) bei
  fremder Quelle — Reload derselben Datei bleibt still. Alle Redefinitionen
  landen im Ringpuffer, abfragbar via `(redef-log)`. `(makunbound 'sym)`
  entfernt eine Root-Bindung. Details: `docs/lisp-semantik.md`.
- **Deshalb: `rg` muss `*.lisp` einschließen.** Eine Suche nur über `*.go`
  findet die halbe Wahrheit.
- **Spezialformen werden vor Makros geprüft** (siehe Eval-Reihenfolge). Ein
  `defmacro` mit dem Namen einer Spezialform wird von `eval` nie erreicht —
  bleibt aber im Root-Env und ist über `macroexpand` sichtbar. Zwei
  Implementierungen derselben Form, die still auseinanderlaufen. Der
  Redefine-Guard fängt das *nicht*: er warnt nur bei bestehenden
  FUNC-Bindungen, und Spezialformen sind gar keine Env-Bindungen.
  Bewacht von `TestNoLispDefineShadowsSpecialForm` (`src/lib/specialform_shadow_test.go`),
  der die Namen aus `eval_core.go` liest — Liste pflegen ist nicht nötig.
- **`(eval (read (sigo …)))` schreibt zur Laufzeit ins globale Env.** Das ist
  das selbsterweiternde Muster und ausdrücklich gewollt — aber es ist auch der
  direkteste Weg, eine Definition still zu überschreiben. Bei Arbeit an diesem
  Pfad: doppelt hinschauen. Alternative ohne volle Rechte:
  `(sandbox-eval (make-sandbox) (sigo …))` — Definitionen bleiben in der Sandbox.

### Sandbox (`src/lib/sandbox.go`)

- Die Sandbox-Root registriert ihre Primitiven **selbst** (`BaseEnv` +
  `LoadStdlib`, dann Gesperrtes entfernen). Nie Cells aus einer vollen
  Umgebung kopieren: `withFnDesignator`, `seqSearchFn`, `resolveFn` und
  `format` fangen das `env` ihrer Registrierung — `(funcall 'system …)` käme
  über das gefangene Env an die volle Umgebung.
- Darum auch kein globaler Zustand in `RegisterXxx` (nur das zuletzt gebaute
  Env gewönne, siehe `docs/golisp2-fehler.md` I1/I2).
- **Neue Primitive → in `sandbox.go` einordnen.** Ohne Eintrag ist sie in der
  Sandbox gesperrt — außer ihre `RegisterXxx` steht in `sandboxGruppen`, dann
  ist sie erlaubt. `TestSandboxSperrliste` bzw. `TestSandboxErlaubtListe`
  schlagen in beiden Fällen an und verlangen die bewusste Entscheidung.

### Wo kommt neuer Code hin?

- Braucht die Funktion `env`? → **Spezialform** in der passenden `eval_*.go`
  (`eval_specialforms.go`, `eval_control.go`, `eval_quasiquote.go`, …)
  Ausnahme: Reicht das Env der Registrierung (`funcall`, `sandbox-eval`), bleibt es
  ein Primitiv aus `RegisterXxx(env *Env)`; braucht es nur die dynamischen
  Bindungen des Aufrufers, `defCtxPrim`.
- Reine Berechnung ohne `env`? → **Primitiv** in `primitives.go`
- Gruppe verwandter Primitiven? → eigene Datei mit `RegisterXxx(env *Env)`
- **Neue Primitiven immer in `BaseEnv()` registrieren** — sonst existieren sie nicht.
  Registrieren nur mit `defPrim(env, name, min, max, f)` bzw. `defCtxPrim`
  (`src/lib/stellenzahl.go`, `max -1` = variadisch): die Hülle prüft die
  Argumentanzahl, `TestPrimitivenStellenzahl` schlägt bei fehlender Angabe an.
  `anonFn`/`anonCtxFn` nur für Funktionen, die zur Laufzeit entstehen.

---

## Invarianten — nicht versehentlich kaputtmachen

**TCO-Trampolin in `Eval()`**
Lambda-Calls und alle Tail-Spezialformen (`if`, `begin`, `and`, `or`, `let`, `cond`, `case`,
Rumpf von `flet`, `labels`, `macrolet`, `symbol-macrolet`, `multiple-value-bind`) setzen
`expr`/`env` und machen `continue` im `for {}`-Loop. Kein neuer Stack-Frame,
O(1) Stack bei beliebig tiefer Tail-Rekursion. Wer hier einen rekursiven
`Eval()`-Aufruf einbaut, zerstört das lautlos.
Dynamisches `let` setzt nur `ectx.dyn` (unveränderliche Kette) und macht
`continue` — beim Verlassen wird nichts zurückgesetzt. Wer Bindungen per
`defer`/Restore baut, zerstört TCO.

**Tiefe zählt durch jeden Rückruf**
Primitiven mit Rückruf (`defCtxPrim`) reichen ihren `ectx` an `applyWithCtx`
weiter, nie `evalCtx{}` oder `apply`: sonst beginnt die Tiefe neu, und
Endlosrekursion darüber endet als Go-Stacküberlauf, den kein `recover` fängt.
Bei 0 beginnen nur Einstiege von außen und Goroutinen, auf die niemand wartet
(`spawn`, `sandbox-eval`). Wächter: `rueckruf_tiefe_test.go` — neue Wege dort eintragen.

**`(eval form)` läuft im globalen Environment (`Env.Root()`)**
Nicht im dynamischen Lambda-Scope — Common-Lisp-Semantik. Notwendig, damit
Definitionen aus `(eval (read ...))` (REPL, `swank-repl:listener-eval`,
selbsterweiterndes Muster) global sichtbar bleiben und nicht im Child-Env der
aufrufenden Lambda-Kette verschwinden. Dynamische Bindungen (`ectx.dyn`) des
Aufrufers sieht `eval` trotzdem.

**Singleton-Nil + Symbol-Interning**
Genau **eine** NIL-Cell (`MakeNil()`), und genau **eine** Cell pro
Symbolname (`MakeAtom`, `internTable` in `types.go`). Es darf keine zweite
geben — ein zweites NIL oder ein nicht-interniertes `t` bricht `eq` still.
Nur lesen, nie modifizieren: eine Mutation trifft `parfunc` *und* jedes
andere Vorkommen desselben Symbols. Quellpositionen werden deshalb
ausschließlich auf `LIST`-Cells gestempelt (`reader.go`, `eval_load.go`).
Mutation ändert das nicht: `rplaca`/`rplacd`/`nconc` verändern ausschließlich
Cells mit `Type == LIST` — NIL, Symbole und Zahlen nie.
Konsequenz: `eq` ist Pointer-Identität und für Symbole CL-korrekt —
`(eq 'foo 'foo)` → `t`. `equal?` bleibt struktureller Vergleich.
Das Env baut darauf: `GetSym`/`SetSym` schlagen Bindungen per
Pointer-Vergleich nach (`src/lib/env.go`). Eine nicht-internierte Symbol-Cell
würde dort still nicht gefunden — deshalb ist `MakeAtom` die **einzige**
erlaubte Quelle für ATOM-Cells, nie `&Cell{Type: ATOM, …}`.
Zwei bewusste Ausnahmen: Zahlen sind ausgenommen (`(eq 5 5)` → `()`,
damit der Small-Int-Cache `eq` nicht durch die Hintertür verändert; CL
lässt das unspezifiziert), Strings werden nicht interniert
(`(eq "a" "a")` → `()`, wie CL).

**Dynamische Variablen**
Die Special-Menge (`specialSyms`, `dynvar.go`) ist prozessweit und
Pointer-geschlüsselt; Symbol-Cells werden dafür nicht verändert. Tests
mit `defvar` brauchen eigene Namen (oder `vergissSpecial`). Primitiven
mit Rückruf tragen ihre ctx-Fassung im `Env`-Feld der FUNC-Cell
(`defCtxPrim`/`anonCtxFn`) — `Cell`/`Cell.Fn` bleiben unverändert (`gogui`).

**Multi-Body via `wrapBegin`**
`defun`/`lambda`/`defmacro` wrappen mehrere Body-Ausdrücke zur *Definitionszeit*
in `(begin ...)`. Einzelausdruck bleibt unverpackt (kein Overhead).

**Eval-Reihenfolge in `evalList`**
1. Spezialformen · 2. Makro-Expansion · 3. Normale Anwendung (Funktion → Args → apply)

---

## Build & Test

```bash
./build.sh                                 # alle Binaries → ./build/
go build ./...                             # Ground Truth für "kompiliert es?"
go test ./... -count=1                     # bei überraschenden Ergebnissen (Cache!)

./build/golisp2 -t                         # Lisp-Testsuite
./build/golisp2 -i                         # REPL (braucht TTY)
```

Weitere Flags, stdin, SWANK, Exit-Codes: `docs/cli.md`.

---

## Engineering-Prinzipien

**Wahrheitsquellen**
- `go build ./...` schlägt Language-Server-Diagnostiken (cross-file false positives).
- Tests sind die objektive Wahrheit: neues Verhalten → failing test zuerst;
  existierender Code → Charakterisierungstest, der das IST festhält.
- Test-Netz **vor** riskanten Refactorings. Tests ermöglichen mutige Änderungen,
  weil sie exakt zeigen, was bricht.
- Common-Lisp-Semantik ist der Kompass, wenn GoLisp-Verhalten unklar ist.

**Arbeitsweise**
- Minimal Changes: kleine, gezielte Änderungen sind robuster als Big-Bang.
- Erkundung vor Read-Loop; Blast-Radius prüfen vor Signaturänderungen.
- Eine Quelle schlägt Synchronisation: eine `LoadStdlib`, ein `IsTruthy`, keine Duplikate.
- **Breaking Changes und Design-Ausweitungen sind Gerhards Entscheidung** —
  fragen, mit Optionen und Preview.
- Diese CLAUDE.md schlägt Standard-Tools: nicht blind `gofmt`/LSP-Warnungen folgen.
- **Subagenten:** für große, voneinander unabhängige Teile der Umsetzung frische
  Agenten einsetzen, jeweils mit vollständigem Auftrag. Was mit wenigen
  Tool-Aufrufen erledigt ist, direkt machen. Vorgaben von Gerhard zur
  Arbeitsteilung in der Session gehen vor.

**Performance**
- Benchmark-driven: messen, revertieren wenn keine Verbesserung. Nicht spekulieren.
- Nicht jede Allokation ist heap-allokiert. Pooling nur, wenn der Profiler Heap-Druck zeigt.
- Cons-Zellen sind veränderbar (`rplaca`/`rplacd`/`nconc`, `setf`
  auf Listen-Places, CL). Geteilte Struktur ist damit sichtbar: wer eine Liste
  weitergibt und ändert, ändert sie für alle. Go-Code, der eine Liste
  aufbewahrt (Cache, Registry), kopiert sie oder dokumentiert das Teilen.

**Go-Gotchas (erlebte Bugs, keine Theorie)**
- `:=` im Loop-Body shadowed Variablen aus dem enclosing Block.
  Multi-Return-Assignments in Loops immer via Hilfsvariable + `=`.
- `strings.Builder` nie per Value kopieren — Pointer oder frische Instanz pro Sub-Kontext.
- Debug-Logs akkumulieren; nie die `err`-Variable oder ein Debug-Feld mit einem Log überschreiben.

**Protokoll-Arbeit**
- Client-Source lesen statt Spec raten. Trace (`>>`/`<<`) früh und bidirektional einbauen.
- Unit-Tests gegen Protokolle asserten Struktur, nicht Substrings.
- Synthetische Tests müssen echtes Verhalten modellieren (Pipelining, Multi-Event, Stateful Conns).

**Namensgenerierung**
- Namensgenerierung braucht Kollisionsregeln und eine Warnung. Eine Ausweichregel ohne Meldung tauscht einen lauten Fehler gegen einen leisen — das ist der schlechtere Handel.
---

## Weiterführende Doku — bei Bedarf lesen, nicht vorsorglich

| Datei | Inhalt | Lies das, wenn … |
|-------|--------|------------------|
| `docs/struktur.md` | Datei-für-Datei-Beschreibung von `src/lib/` | du dich neu orientierst |
| `docs/cli.md` | Flags, Exit-Codes, Multiline-stdin, `exec`-Syntax | du an `src/main.go` arbeitest |
| `docs/swank.md` | SWANK-Protokoll, Framing, Op-Tabelle, SLIME-Details | du an `src/lib/swank/` arbeitest |
| `docs/emacs-golisp2web.md` | golisp2web aus dem SLIME-REPL starten/steuern, `parfunc`+`system`-Muster, Beispiele | du golisp2web aus Emacs heraus benutzen willst |
| `docs/sigo.md` | sigoREST: Env-Vars, Rate-Limiting, Multi-Host, Muster | du an `src/lib/sigorest.go` arbeitest |
| `docs/lisp-semantik.md` | `eq`/`equal?`, `let`/`let*`, dynamische Variablen, Sandbox, `setq*`, `case`, FORMAT | Semantik unklar ist |
| `docs/memory.md` | GC-Verhalten, `(memstats)`, Best Practices | du Speicher untersuchst |
| `docs/referenz-generiert.md` | Vollständige Funktionsreferenz, generiert aus `(env-symbols)` | du eine konkrete Funktion nachschlägst |
| `docs/golisp2-cheatsheet.md` | Cheatsheet + Semantik-Überblick (Mensch-Referenz); KI-Version: `src/embed/ki-referenz.md` | du Sprachsemantik kompakt nachschlägst |
| `docs/golisp2-fehler.md` | Fehler- und Fallstrick-Archiv mit Status | du nach bekannten Stolperfallen suchst |

### Was es bewusst *nicht* gibt

- **Keine Primitivenliste in der Doku.** Sie wäre ab dem nächsten
  `RegisterXxx()` falsch. Wahrheit ist der Code:
  `rg 'def(Ctx)?Prim\(env, "' src/lib/` bzw. `(env-symbols)` zur Laufzeit.
- **Keine Modell-/Shortcode-Tabelle für `sigo`.** Provider deployen laufend
  neu. Wahrheit ist `(sigo-models)`.

---

## Philosophie

GoLisp2 reifte als **U-Boot-Projekt** in Ruhe, bevor es der Welt gezeigt
wurde — seit November 2026 ist das Repository öffentlich.

- **Nexialistisch:** Go-Effizienz + Lisp-Eleganz + KI-Power
- **Selbsterweiternd:** GoLisp2 vervollständigt sich durch KI-Calls selbst
- **Ensemble-fähig:** mehrere KIs parallel → Synthese
- **Centaur:** Mensch als Meta-Entscheider, KIs als Spezialisten

> „Code = Daten + KI = sich selbst erweiterndes System"
> – Gerhard & Claude, Juli 2026

