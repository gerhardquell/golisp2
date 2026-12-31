# Lektionen golisp2
Vor Arbeit am Projekt und bei jeder Retro lesen; neue Lektionen hier eintragen.

## Go-Gotchas (erlebte Bugs, keine Theorie)
- `:=` im Loop-Body shadowed Variablen aus dem enclosing Block.
  Multi-Return-Assignments in Loops immer via Hilfsvariable + `=`.
- `strings.Builder` nie per Value kopieren — Pointer oder frische Instanz pro Sub-Kontext.
- Debug-Logs akkumulieren; nie die `err`-Variable oder ein Debug-Feld mit einem Log überschreiben.

## Protokoll-Arbeit
- Client-Source lesen statt Spec raten. Trace (`>>`/`<<`) früh und bidirektional einbauen.
- Unit-Tests gegen Protokolle asserten Struktur, nicht Substrings.
- Synthetische Tests müssen echtes Verhalten modellieren (Pipelining, Multi-Event, Stateful Conns).

## Namensgenerierung
- Namensgenerierung braucht Kollisionsregeln und eine Warnung. Eine Ausweichregel ohne Meldung tauscht einen lauten Fehler gegen einen leisen — das ist der schlechtere Handel.

## 20261229 (Retro Go 1.27.5, JSON, FORMAT, jsonb, Endrekursion)
- Nach einem Compilerwechsel die Teile messen, die an umgebauten Bibliotheken hängen,
  nicht nur den Interpreter.
- Wer Daten liest und zurückschreibt, prüft zuerst den Rundlauf mit `false`, leerer Liste,
  `null` und großen Zahlen.
- Eine Grenze in einer Suche muss die **ganze** Suche beenden, nicht nur den Zweig. Einfacher:
  erst eine Funktion laufen lassen, die alles Unendliche ablehnt.
- Eine Kopie des Zustands verliert alles, was man nicht zurückschreibt: Zähler, Fehler, Sprünge.
  Lieber denselben Zustand benutzen und nur zurücksetzen, was muss.
- Nach „bitte vereinfachen“ den Diff noch einmal ganz lesen.
- Vor dem Beheben einer alten Notiz zwei Fragen: Stimmt sie noch, und kommt der Fall in der
  Praxis vor?
- Ist eine Abweichung vom Vorbild gefunden, die ganze Direktive oder Funktion vergleichen,
  nicht nur den notierten Fall.

## 20261231 (Retro Dateifunktionen)
- Vor einer neuen Funktionsgruppe einen echten Anwendungsfall nennen. Fehlt er, bleibt sie Notiz.
- Kennt eine Funktion ein Schlüsselwort nicht, das ihre Schwester kennt, legt die Spec fest, was dort
  passiert. Bei beliebig vielen Argumenten wird es sonst still zu Daten.

## 20261231 (Retro install.sh)
- `install -d -m` setzt auch bei vorhandenen Verzeichnissen die Rechte. Nur anlegen, wenn sie fehlen.
- Skripte mit `sudo`/`systemctl` über Attrappen im `PATH` und ein Probeziel testen, dann die
  mitgeschriebenen Befehle einzeln lesen.
- Zufällige Ausgaben ausdrücklich als variabel eintragen. Mehrere gleiche Läufe beweisen nichts.
