#!/bin/bash
#**********************************************************************
#  install.sh
#  Autor    : Gerhard Quell - gquell@skequell.de
#  CoAutor  : claude-opus-5-5
#  Copyright: 2026 Gerhard Quell - SKEQuell
#  Erstellt : 20261231
#**********************************************************************
# install.sh – baut golisp2 und installiert es
#   ./install.sh [zielverzeichnis]   (Default: /usr/local/sbin)
#
# Läuft als normaler Benutzer, sudo nur, wo das Ziel nicht beschreibbar ist.
# Die Vorversion bleibt als golisp2.old liegen. Nur beim Default-Ziel:
# installLib.sh, Neustart des Dienstes golisp2 (falls aktiv), ./nachInstall.sh.
set -e

standard="$(realpath -m /usr/local/sbin)"
ziel="$(realpath -m -- "${1:-$standard}")"
cd "$(dirname "$0")"

# gibt "sudo" aus, wenn der nächste existierende Ort von $1 nicht beschreibbar ist
sudoFuer() {
  local d="$1"
  while [ ! -e "$d" ]; do d="$(dirname "$d")"; done
  [ -w "$d" ] || echo sudo
}

# Terminals ohne Login-Shell haben /usr/local/go/bin nicht im PATH
command -v go >/dev/null || PATH="$PATH:/usr/local/go/bin"
./build.sh
neu="$(./build/golisp2 --version)"
alt=""
[ -x "$ziel/golisp2" ] && alt="$("$ziel/golisp2" --version 2>/dev/null || true)"
echo "alt: ${alt:-(keine)}"
echo "neu: $neu"

s="$(sudoFuer "$ziel")"
[ -d "$ziel" ] || $s install -d -m 755 -- "$ziel"  # vorhandenes Ziel: Rechte nicht anfassen
if [ -e "$ziel/golisp2" ] && [ "$alt" != "$neu" ]; then
  $s cp -p -- "$ziel/golisp2" "$ziel/golisp2.old"
elif [ -e "$ziel/golisp2" ]; then
  echo "gleiche Version schon installiert – golisp2.old bleibt unverändert"
fi
# erst als temporäre Datei, dann mv: ein laufendes Binary lässt sich nicht überschreiben
$s install -m 755 -- build/golisp2 "$ziel/.golisp2.neu"
$s mv -f -- "$ziel/.golisp2.neu" "$ziel/golisp2"

ist="$("$ziel/golisp2" --version || true)"
if [ "$ist" != "$neu" ]; then
  echo "✗ installiert ist '$ist', erwartet '$neu' – Vorversion: $ziel/golisp2.old" >&2
  exit 1
fi
echo "✓ $ist in $ziel"

if [ "$ziel" = "$standard" ]; then
  $(sudoFuer /usr/local/lib/golisp2) ./installLib.sh
  if systemctl is-active --quiet golisp2; then
    sudo systemctl restart golisp2
    systemctl is-active --quiet golisp2 || { echo "✗ Dienst golisp2 läuft nach dem Neustart nicht" >&2; exit 1; }
    echo "✓ Dienst golisp2 neu gestartet"
  fi
fi

altCommit="$(sed -n 's/.*(\([0-9a-f]\{7,\}\).*/\1/p' <<< "$alt")"
if [ -n "$altCommit" ] && git cat-file -e "$altCommit^{commit}" 2>/dev/null; then
  echo "Änderungen seit $altCommit:"
  git log --oneline "$altCommit..HEAD" | grep -E '^[0-9a-f]+ (feat|fix)' || echo "  (keine feat/fix)"
else
  echo "Änderungsliste entfällt (keine Vorversion oder Commit unbekannt)"
fi

if [ "$ziel" = "$standard" ] && [ -x ./nachInstall.sh ] && [ -t 0 ] && [ -t 1 ]; then
  ./nachInstall.sh || echo "⚠ nachInstall.sh fehlgeschlagen – golisp2 bleibt installiert" >&2
fi
