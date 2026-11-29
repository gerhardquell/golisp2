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
  eine Warnung und der Dialog läuft ohne.
- Leere Zeile oder `ende` beendet. Danach fragt das Skript nach den noch
  offenen Einwänden.
- Protokoll: `<spec.md>.advocatus.md` neben der Spec (bei Wiederholung
  mit Zeitstempel), mit kh-Kontext, allen Runden, offenen Einwänden und
  Kosten.
