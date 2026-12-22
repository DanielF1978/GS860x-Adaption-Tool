#!/usr/bin/env bash
# Baut die Windows-EXEs (DE + EN) mit Icon und Dateiobjekt. Braucht: Go >= 1.24, optional Python 3 + Pillow (fuer Icon).
# Builds the Windows EXEs (DE + EN) incl. icon and file properties. Needs: Go >= 1.24, optional Python 3 + Pillow (icon).
set -euo pipefail
VER=1.5
cd "$(dirname "$0")"
mkdir -p dist
for L in de en; do
  U=$(echo "$L" | tr a-z A-Z)
  rm -f src/rsrc_windows_amd64.syso
  if python3 -c "import PIL" 2>/dev/null; then
    python3 -I tools/mkrsrc.py "$L" src/rsrc_windows_amd64.syso
  else
    echo "Pillow fehlt - Build ohne Icon/Dateiobjekt / Pillow missing - building without icon/file properties"
  fi
  (cd src && GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.forcedLang=$L" -o "../dist/GS860x_Adaption_Tool_v${VER}_${U}.exe" .)
  rm -f src/rsrc_windows_amd64.syso
done
cp src/viewer.html "dist/GS860x_Adaptions_Viewer_v1.7.html"
(cd dist && sha256sum *.exe *.html > SHA256SUMS.txt)
echo "Fertig / Done: dist/"
