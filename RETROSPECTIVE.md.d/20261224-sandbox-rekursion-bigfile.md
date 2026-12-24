# Retrospektive 2026-12-24 — Sandbox, Library-Pfade, Tiefengrenze, Bigfile

**Ergebnis:** 0.44.1 → 0.47.0, alles auf main und gepusht (bis `f9ccf84`),
installiert, CI grün. 824 Go-Testfunktionen, Lisp-Suite 180 PASS, Konformität
300 PASS. Arbeitsweise: ein Teamleiter-Modell plant und prüft, kleinere Modelle
schreiben den Code in eigenen Worktrees.

- **0.44.2–0.44.4:** `return-from` ohne `block` ist ein fangbarer Fehler;
  `return-from`, `throw`, `go` und Fehlerwerte verlassen die Sandbox nicht mehr
  unkontrolliert.
- **Repo:** Historie bereinigt, GitHub-Repo neu angelegt; alle Hashes neu.
  Projekt umgezogen, der alte Pfad ist ein Symlink.
- **0.45.0:** `string-trim` mit Zeichenmenge.
- **0.46.0:** Library-Orte für `load`; `file-exists?` und Verwandte suchen dort nicht.
- **0.46.1:** `filter`, `flatten`, `zip`, `alist-set`, `set-nth` ohne Längengrenze;
  `remove-duplicates` nahezu linear (20000 Werte: 3,6 s → 3 ms).
- **0.46.2:** Endlosrekursion über `mapcar`, `funcall`, `sort` … riss den Prozess
  ab, auch aus der Sandbox; jetzt ein normaler Fehler. Letzte Form von `and`/`or`
  ist Tail-Position.
- **0.47.0:** `find-`, `sort-`, `insert-`, `delete-bigfile`, `merge-bigfiles`.

## Was gut lief
- **Messen vor Bauen.** Die Idee war „alles mit Go parallelisieren“. Gemessen:
  `rg` schlägt Go bei Regex um bis zu Faktor 26. Ergebnis: Hüllen für Suchen,
  Sortieren, Mischen; eigener Code nur, wo er 3- bis 9-mal schneller war.
- **Eine Lernfrage fand den größten Fehler.** Gerhards „Das sollte in
  Tail-Position doch nicht auftreten?“ führte von `filter` über fünf weitere
  Funktionen zu `and`/`or` und zum Prozessabsturz.
- **Nebenfunde nur melden lassen.** Der Absturz stand als Nebenfund im Bericht
  zu 0.46.1. Weil der Agent ihn nicht mitreparierte, wurde daraus ein eigener,
  gemessener Schritt.
- **Aufträge mit benannten Fallen.** Vorab live geprüftes Randverhalten im Auftrag
  (Ringlisten, `-0.0`, Locale, negative Indizes) kam ohne Nacharbeit zurück.
- **Alt gegen neu laufen lassen.** Dieselben Ausdrücke mit altem und neuem Binary
  zeigen Verhaltensänderungen schneller als jedes Lesen im Diff.
- **Zweiter Blick.** Der automatische Security-Review fand die fehlende
  Abbruchprüfung in `remove-duplicates`; ich hatte die Schleife überlesen.

## Was schwierig war / Fehler
- **Merge gescheitert, Tests trotzdem grün.** `git merge -F -` liest nicht von
  stdin; die Suite lief danach auf dem alten Stand. Aufgefallen nur, weil
  `--version` noch 0.46.0 zeigte. Seitdem: `|| exit 1` nach dem Merge und die
  Version mit prüfen.
- **Tiefengrenze war auch Schutz.** Naiv endrekursiv umgebaut, wären Ringlisten und
  `(set-nth l -1 x)` endlos gelaufen, statt an der Grenze zu scheitern.
- **Historie zweimal gefiltert.** Beim ersten Mal blieb Bekanntes drin. Erst die
  vollständige Liste entscheiden, dann einmal filtern.
- **Force-Push löscht nichts.** Alte Commits blieben auf GitHub per Hash abrufbar;
  erst Löschen und Neuanlegen half.
- **Abgebrochene Suche sah leer aus.** Pfadsuchen liefen in die Zeitgrenze, das leere
  Ergebnis hieß nicht „nichts gefunden“. Exit-Code mit ausgeben.
- **Umfang unterschätzt.** Bigfile: 542 Zeilen Go statt 250 bis 350, vor allem durch
  Fehlerfälle und Abbruch. Hüllen sind nicht dünn, wenn sie laut scheitern sollen.
- **Zwei Terminals geöffnet,** weil das erste verzögert erschien.

## Lektionen
1. Wer eine Grenze entfernt, prüft zuerst, welche Fehler sie bisher auffing.
2. Eine Rekursionsgrenze zählt nur, wenn **jeder** Rückruf den Zähler weiterreicht.
   Go kann einen Stacküberlauf nicht abfangen, `recover` hilft nicht.
3. Eine Vertrauensgrenze hat mehrere Ausgänge: Wert, Fehlerwert, Sprung, Absturz.
   Alle einzeln testen.
4. Ein Hash-Schlüssel darf gröber sein als die Gleichheit, nie feiner. Im Korb
   entscheidet der echte Vergleich.
5. Nach jedem Merge Version oder Hash des gebauten Programms ansehen, nicht nur Tests.

## Offen
- `append` mit Millionen Elementen und der Reader mit Millionen Klammern stürzen
  laut Agent weiter ab.
- `(format nil "~[~a~]|~a" 0 1 2)` → `1|1` statt `1|2`.
- `flet`, `labels`, `macrolet`, `multiple-value-bind`, `eval`: letzte Form keine
  Tail-Position.
- Bigfile: `.bigfile-*` kann liegen bleiben, wenn das Programm direkt nach einem
  `parfunc`-Zeitlimit endet; Besitzer und Gruppe des Ziels werden nicht übernommen.
- `src/lib`-Tests dauern jetzt rund 105 s statt 60 s (Unterprozess-Tests); `-short`
  lässt sie weg.
- Konventionen in KI-Prompts, json/jsonb: noch nicht begonnen.
