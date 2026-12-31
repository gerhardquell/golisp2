# Retrospektive 2026-12-31 — Bigfile raus, Dateifunktionen für Texte

**Ergebnis:** 0.50.0 → 0.52.0, auf main und gepusht (bis `aa4bd96`).
Go-Tests, `go vet` und Lisp-Suite (180 PASS) grün.
Arbeitsweise: ein Teamleiter-Modell schreibt Spec und Aufträge und prüft,
Haiku 5.5 (0.51.0) und Opus 5.5 (0.52.0) schreiben den Code.

- **0.51.0:** `find-`, `sort-`, `insert-`, `delete-bigfile` und `merge-bigfiles` entfernt,
  1481 Zeilen weniger. Sie waren eine Woche alt und hatten keinen Nutzer.
- **0.52.0:** `file-read` mit `:position`/`:length`, `file-write` mit `:position`, neu
  `file-readline` und `file-writeline`. Bytes und Zeilen zählen ab 0.

## Was gut lief
- **Erst reden, dann bauen.** Aus „Zeile auf alte Länge abschneiden oder auffüllen“ wurde im
  Gespräch „Zeile ganz ersetzen“. Damit entfielen Datenverlust und Sonderregeln.
- **Gerhard stellte den Bestand in Frage, nicht den Neubau.** Der Streit, ob Zeilen ab 0 oder
  ab 1 zählen, hing nur an Bigfile. Mit dem Entfernen war er erledigt.
- **Nutzer gesucht vor dem Entfernen.** Alle `.lisp`-Dateien der Projektordner durchsucht:
  kein Aufruf.
- **Modell nach Aufgabe.** Entfernen nach Liste ging mit Haiku ohne Nacharbeit.
- **Zweifel im Bericht verlangt.** Opus 5.5 nannte selbst die Stelle, die nachzubessern war.

## Was schwierig war / Fehler
- **Lücke in der Spec.** „Unbekannte Schlüsselwörter: Fehler“ und „Kein `:length`“ standen getrennt.
  Umgesetzt wurde, dass `(file-write "f" "x" :length 3)` still `x:length3` schreibt. Die Tests waren
  grün, erst der Bericht und das Lesen im Diff zeigten es.
- **Bigfile war Bau auf Vorrat.** Gemessen, spezifiziert und getestet, aber ohne einen Fall aus der
  Praxis. Die Messung beantwortete „wie schnell“, nicht „wofür“.

## Lektionen
1. Vor einer neuen Funktionsgruppe einen echten Anwendungsfall nennen. Fehlt er, bleibt sie Notiz.
2. Hat eine Funktion ein Schlüsselwort, das ihre Schwester nicht kennt, legt die Spec fest, was
   dort passiert. Bei beliebig vielen Argumenten wird es sonst still zu Daten.

## Offen
- `file-writeline` sucht nur im working-directory, `file-readline` auch im Prozess-Verzeichnis
  (wie `file-write` und `file-read`).
- Andere Schlüsselwörter schreibt `file-write` weiter als Text.
