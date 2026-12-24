# Mathematische Konstanten

`konstanten.lisp` macht aus der Notizliste `docs/const.lisp` ladbares Lisp:
41 Konstanten als `defparameter` (`*pi*`, `*goldener-schnitt*`, `*catalan*`,
`*feigenbaum-delta*` …) und die Funktion `konstante` für beliebig viele
Stellen über Maxima.

## Laden

```lisp
(load "examples/konstanten/konstanten.lisp")   ; aus dem Repo-Wurzelverzeichnis

(load "konstanten.lisp")                       ; von überall, nach ./installLib.sh

*catalan*                     ; → 0.915965594177219
(konstante '*catalan*)        ; → "0.915965594177219015054603514932" (30 Stellen)
(konstante '*pi* 50)          ; → 50 gültige Stellen als String
(konstante '*feigenbaum-delta*) ; → Fehler: keine Maxima-Formel
```

## Genauigkeit

- Die Variablen sind **Float64**: rund 16 gültige Stellen, egal wie viele
  Ziffern in der Quelle stehen. Mit „Näherung“ markierte Werte sind schon in
  der Notiz ungenau (≈).
- `konstante` rechnet in Maxima mit `bfloat` und liefert einen **String** mit
  genau `stellen` gültigen Ziffern (10 Schutzstellen, dann abgeschnitten, nicht
  gerundet). Welche Konstanten das können, steht in `*konstanten-formeln*`;
  für alle anderen schlägt `konstante` mit Fehler fehl, es gibt keinen
  stillen Rückfall auf den Float.
- Braucht ein installiertes `maxima`. Die Session wird beim ersten Aufruf
  geöffnet und in `*konstanten-maxima*` wiederverwendet.

## Test

```bash
golisp2 examples/konstanten/konstantenTest.lisp   # Maxima-Tests: SKIP ohne maxima
```
