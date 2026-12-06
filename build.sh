#!/bin/sh
# Сборка всего: приставка (linux/arm64), Windows-программа, архивы и установщик.
# Нужно: Go 1.22+, python3; для установщика — makensis (NSIS 3);
# для пересборки иконки/манифеста — x86_64-w64-mingw32-windres (необязательно, готовый .syso лежит в репозитории).
set -e
cd "$(dirname "$0")"
VER=1.3.2
rm -rf build dist && mkdir -p build dist

if command -v x86_64-w64-mingw32-windres >/dev/null; then
  (cd installer && x86_64-w64-mingw32-windres --preprocessor=cat -c 65001 -O coff -i brickpad.rc -o ../cmd/pc/rsrc_windows_amd64.syso)
fi

echo "→ приставка"
PAK="build/console/Tools/tg5040/Геймпад для ПК.pak"
mkdir -p "$PAK/bin"
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$PAK/bin/brickpad" ./cmd/console
cp packaging/pak/launch.sh packaging/pak/pak.json "$PAK/"
chmod +x "$PAK/launch.sh" "$PAK/bin/brickpad"

echo "→ Windows"
WIN=build/windows/BrickPad
mkdir -p "$WIN"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H windowsgui" -o "$WIN/BrickPad.exe" ./cmd/pc
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags console -trimpath -ldflags="-s -w" -o "$WIN/BrickPad-консоль.exe" ./cmd/pc
cp -r packaging/windows/. "$WIN/"

echo "→ архивы"
python3 - "$VER" <<'PY'
import os, sys, zipfile
ver = sys.argv[1]
def pack(out, root, top):
    with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
        for d, _, fs in os.walk(os.path.join(root, top)):
            for f in sorted(fs):
                full = os.path.join(d, f)
                zi = zipfile.ZipInfo(os.path.relpath(full, root), (2026, 1, 1, 0, 0, 0))
                zi.flag_bits |= 0x800  # имена в UTF-8
                zi.compress_type = zipfile.ZIP_DEFLATED
                zi.external_attr = ((0o755 if os.access(full, os.X_OK) else 0o644) | 0o100000) << 16
                z.writestr(zi, open(full, "rb").read())
pack(f"dist/BrickPad-console-{ver}.zip", "build/console", "Tools")
pack(f"dist/BrickPad-Windows-portable-{ver}.zip", "build/windows", "BrickPad")
PY

if command -v makensis >/dev/null; then
  echo "→ установщик"
  (cd installer && LANG=C.UTF-8 LC_ALL=C.UTF-8 makensis -V2 -INPUTCHARSET UTF8 brickpad.nsi)
  python3 -c "import zipfile; z=zipfile.ZipFile('dist/BrickPad-Setup-$VER.zip','w',zipfile.ZIP_DEFLATED); z.write('dist/BrickPad-Setup-$VER.exe','BrickPad-Setup-$VER.exe')"
else
  echo "makensis не найден — установщик пропущен"
fi
ls -la dist
