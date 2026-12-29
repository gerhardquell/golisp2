# Retrospektive 2026-12-29 — Go 1.27.5, JSON, FORMAT, jsonb, Endrekursion

**Ergebnis:** 0.47.0 → 0.49.1, alles auf main und gepusht (bis `292fb0e`),
installiert, CI grün. 842 Go-Testfunktionen, Konformität 300 PASS.
Arbeitsweise: ein Teamleiter-Modell prüft und schreibt Aufträge, Opus 5.5
schreibt den Code.

- **Go 1.27.5:** gegen 1.26.0 geprüft, 16 Benchmarks im Mittel 4,2 % schneller.
- **0.47.1:** `json-parse` liest über `dec.Token()`: 0,66 s → 0,34 s (Go 1.26: 0,40 s).
- **0.48.0:** `format ~[ ~]` wie Common Lisp; bisher stille Fehler sind laut.
- **0.49.0:** `json`/`jsonb`-Spalten als Hash-Tabelle lesen und schreiben;
  `json-encode` einer Ringliste ist ein Fehler statt einer Endlosschleife.
- **0.49.1:** Rumpf von `flet`, `labels`, `macrolet`, `symbol-macrolet`,
  `multiple-value-bind` ist Tail-Position; Benchmarks unverändert.

## Was gut lief
- **Versprechen nachgemessen.** Die Release Notes nennen JSON-Lesen „deutlich
  schneller“. Unser Weg (`Decode` in `interface{}`) war 2,3-mal so langsam,
  `Token()` dafür viermal so schnell. Tests und Benchmarks der Suite zeigten nichts,
  weil keiner davon JSON maß.
- **Alte Fassung als Referenz im Test.** Der Vergleich mit Zufallseingaben fand in
  Sekunden den einen echten Unterschied (doppelte Schlüssel), den kein Handtest hatte.
- **Fremder Maßstab.** clisp entschied bei FORMAT jeden Zweifel; 29 Formen
  nebeneinander zeigten drei Lücken mehr, als notiert waren.
- **Rundlauf vor der Spec probiert.** `false` lesen und zurückschreiben ergab `[]`.
  Ohne den Versuch wäre jsonb mit stiller Datenverfälschung ausgeliefert worden.
- **Nebenfund ernst genommen.** Die Ringliste stand als letzte Zeile im Bericht und
  konnte den Prozess aus der Sandbox heraus beenden.

## Was schwierig war / Fehler
- **Zu früh „alles grün“ notiert.** Der JSON-Rückschritt fiel erst auf, nachdem das
  Ergebnis schon in TODO und Memory stand. Erst fertig messen, dann schreiben.
- **Eigener Auftrag zu streng.** „Alles Bisherige muss weiter gehen“ führte zu zwei
  Fehlerkanälen und einer Merkliste für einen Fall, den niemand braucht. Eine
  Rückfrage-Runde kostete weniger als dieser Code.
- **Anweisung mit Folgefehler.** „An der Tiefengrenze abbrechen“ wurde als „nichts
  gefunden, beim Nachbarn weiter“ umgesetzt: 2^64 Wege bei Selbstverweisen. Danach
  entfernte „Sonderfälle streichen“ auch einen nötigen nil-Schutz. Beides fand erst
  das Lesen im Diff, die Tests waren grün.
- **Modellwahl.** Der Alias `opus` legt die Fassung nicht fest. Wer eine bestimmte
  will, nennt die volle Modell-ID.
- **Eine Spec angekündigt, die es nicht brauchte.** `case` hatte das Muster schon.

## Lektionen
1. Nach einem Compilerwechsel die Teile messen, die an umgebauten Bibliotheken
   hängen, nicht nur den Interpreter.
2. Wer Daten liest und zurückschreibt, prüft zuerst den Rundlauf mit `false`,
   leerer Liste, `null` und großen Zahlen.
3. Eine Grenze in einer Suche muss die **ganze** Suche beenden, nicht nur den Zweig.
   Einfacher: erst eine Funktion laufen lassen, die alles Unendliche ablehnt.
4. Eine Kopie des Zustands verliert alles, was man nicht zurückschreibt: Zähler,
   Fehler, Sprünge. Lieber denselben Zustand benutzen und nur zurücksetzen, was muss.
5. Nach „bitte vereinfachen“ den Diff noch einmal ganz lesen.

## Offen
- `funcall`/`apply`, `block`/`return-from`, Ergebnisform von `do`/`dolist`/`dotimes`
  sind nicht endrekursiv; `funcall`/`apply` liegt auf einem heißen Pfad, erst messen.
- FORMAT: `~&` ganz am Anfang, `~0&`, `~^` in `~:{`.
- `json-encode` rund 10 % langsamer als mit Go 1.26.
- `append` mit Millionen Elementen, Reader mit Millionen Klammern (nicht neu geprüft).
- Die Tests von `src/lib` dauern am Stück rund 150 s; in vier Teilen parallel unter 60 s.
- Datenbanktests laufen nur mit `GOLISP2_PG_TEST`, also nicht in der CI.
