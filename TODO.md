# 20261129 - Anpassungen und Aufgaben

## Advocatus diabolo
Ich möchte allgemein die Funktion eines Advocatus diabolo für die Planungsphasen einführen. Einen Skill, der die Notwendigkeit der Entscheidungen in Frage stellt und mit mir direkt diskutiert. Am liebsten wäre mir ein alternativer, cleaner Agent, der von dir unabhängig ist!

**Erledigt 29.11.:** Skill `advocatus` (`~/.claude/skills/advocatus/`), Nicht-Claude-Modell über sigoREST (Default `zai-glm53`, Kimi geht auch), Protokoll `<datei>.advocatus.md`. Erster Einsatz: WASM-Spec.

## WASM
Überprüfen ob WASM zu golisp2 passt. WASM unterstützt unsere golisp2-Basis go.

**Erledigt 29.11.:** machbar (einzige Blockade `isTerminal`), aber kein Anwendungsfall – abgelegt. Befund: `docs/superpowers/specs/2026-11-29-wasm-design.md`.
