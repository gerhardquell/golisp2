# advocatus – Gegenrede zu einer Spec

Ein Nicht-Claude-Modell (über sigoREST) stellt die Entscheidungen einer
Spec oder eines Plans in Frage – ein Einwand pro Runde, im Dialog im
Terminal.

```bash
golisp2 advocatus.lisp <spec.md> [modell]
```

- `modell`: sigo-Shortcode, Default `zai-glm53`.
- Braucht einen laufenden sigoREST (`sigo-request`).
- `kh` (Wissensdatenbank-CLI) ist optional: ist es im `PATH`, gehen
  passende Retros, Zettel und Specs als Kontext mit; fehlt es, gibt es
  eine Warnung und der Dialog läuft ohne. Gesucht wird mit 3 Phrasen, die
  ein vorgeschalteter Aufruf an dasselbe Modell liefert (Rückfall mit
  Warnung: erste Überschrift); Retros und Specs nur aus dem Projekt der
  Datei (Git-Wurzel), Zettel projektübergreifend; höchstens 8 Treffer,
  die Kopfzeilen erscheinen beim Start im Terminal.
- Leere Zeile oder `ende` beendet. Danach fragt das Skript nach den noch
  offenen Einwänden.
- Protokoll: `<spec.md>.advocatus.md` neben der Spec (bei Wiederholung
  mit Zeitstempel), mit Suchphrasen, kh-Kontext, allen Runden, offenen
  Einwänden und Kosten. Liefert das Modell keine Liste offener Einwände,
  warnt das Skript und das Protokoll nennt den `finish_reason`.
- `max_tokens` ist fest 12000: sigoREST kennt für glm-5.3 nur 4096, die
  die Denkphase sonst ganz verbraucht.
