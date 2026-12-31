# Retrospektive 2026-12-31 — install.sh mit Nacharbeiten

**Ergebnis:** `install.sh` ersetzt die Installation von Hand: bauen, Vorversion sichern, installieren,
Dienst neu starten, Änderungen seit der alten Version zeigen. Danach läuft am Terminal ein eigenes
`nachInstall.sh`, falls vorhanden. Es liegt nicht im Repo. golisp2 selbst bleibt bei 0.52.0.
Go-Tests und Lisp-Suite (180 PASS) grün. Code von Opus 5.5, geprüft und nachgebessert von Opus 5.6.

**Anlass:** Projekte, die auf golisp2 aufbauen, veralten still. Lernkarten waren vier Wochen lang
nicht nachgezogen, ein Buch beschrieb `macroexpand` falsch.

## Was gut lief
- **Der richtige Zeitpunkt.** Gerhards Idee war eine Rückfrage beim Build. Abhängige Projekte laufen
  aber mit dem installierten golisp2, und gebaut wird auch in der CI, wo niemand antwortet.
  Darum fragt das Skript nach der Installation.
- **Öffentlich und privat getrennt.** `install.sh` kennt nur den Haken `nachInstall.sh`, keine Projekte.
- **Installation mit Attrappen geprüft.** Ein `sudo` und ein `systemctl`, die nur mitschreiben, dazu ein
  Probeziel: Der ganze Standardablauf lief, ohne die echte Installation zu berühren.
- **Buchbeispiele als Test.** Gespeicherte Ausgaben zeigen in unter einer Sekunde, ob sich ein Beispiel
  mit einer neuen Version anders verhält.

## Was schwierig war / Fehler
- **Subagent ohne Startrecht.** Opus 5.5 durfte `install.sh` trotz Freigabe nicht starten und meldete das
  offen. Die Tests habe ich nachgeholt.
- **`install -d -m 755` ändert auch vorhandene Verzeichnisse.** Es hätte die Rechte des Zielverzeichnisses
  neu gesetzt. Kein Testfall zeigte es, erst das Lesen der Attrappen-Ausgabe.
- **Zufall lässt sich nicht durch Wiederholen erkennen.** Eine Zeile des genetischen Algorithmus war in
  fünf Läufen gleich und wich später doch ab. Sie ist jetzt ausdrücklich als variabel eingetragen.

## Grenzen
- Falsche Sätze in Texten findet kein Skript. Dafür ist die Liste der Änderungen da.
- `golisp2.old` hält nur eine Vorversion. Ein neuer Commit ohne Codeänderung zählt als neue Version.

## Lektionen
In `CLAUDE.md.d/lektionen.md` unter 20261231 (Retro install.sh).
