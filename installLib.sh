#!/bin/bash
#**********************************************************************
#  installLib.sh
#  Autor    : Gerhard Quell - gquell@skequell.de
#  CoAutor  : claude-opus-5-6
#  Copyright: 2026 Gerhard Quell - SKEQuell
#  Erstellt : 20261224
#**********************************************************************
# installLib.sh – kopiert die Lisp-Bibliotheken in einen Library-Ort
#   ./installLib.sh [zielverzeichnis]   (Default: /usr/local/lib/golisp2)
#
# Danach überall: (load "test-framework.lisp"), (load "konstanten.lisp")
set -e

ziel="$(realpath -m -- "${1:-/usr/local/lib/golisp2}")"
cd "$(dirname "$0")"

install -d -m 755 -- "$ziel"
install -m 644 -- tests/test-framework.lisp examples/konstanten/konstanten.lisp "$ziel/"

echo "✓ Bibliotheken in $ziel:"
ls -1 "$ziel"
