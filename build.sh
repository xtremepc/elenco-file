#!/bin/bash
# Crea i programmi portatili in dist/: Mac (app universale Intel + Apple Silicon) e Windows (64 bit).
set -euo pipefail
cd "$(dirname "$0")"
NOME="Elenco File"
VER=$(grep -o 'versione = "[^"]*"' main.go | cut -d'"' -f2)
rm -rf dist && mkdir -p dist/tmp

go test ./...

# --- Windows: un solo .exe, senza finestra nera del terminale
# icona e dati del file (Proprietà > Dettagli): li legge go build dal file .syso; strumento: go install github.com/tc-hib/go-winres@latest
WINRES="$(go env GOPATH)/bin/go-winres"
"$WINRES" simply --arch amd64 --out dist/tmp/rsrc --icon risorse/icona.png --manifest gui \
  --product-name "$NOME" --file-description "$NOME - elenco di cartelle e file in TXT ed Excel" \
  --copyright "© 2026 Xtreme Pc s.a.s. Uso gratuito, modifiche non consentite." \
  --original-filename ElencoFile.exe --product-version "$VER.0.0" --file-version "$VER.0.0"
cp dist/tmp/rsrc_windows_amd64.syso ./rsrc_windows_amd64.syso
trap 'rm -f rsrc_windows_amd64.syso' EXIT
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o "dist/ElencoFile.exe" .
rm -f rsrc_windows_amd64.syso

# --- Mac: app universale
GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o dist/tmp/arm64 .
GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/tmp/amd64 .
APP="dist/$NOME.app"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
lipo -create -output "$APP/Contents/MacOS/ElencoFile" dist/tmp/arm64 dist/tmp/amd64
ICONSET=dist/tmp/icona.iconset && mkdir -p $ICONSET
for s in 16 32 128 256 512; do
  sips -z $s $s risorse/icona.png --out $ICONSET/icon_${s}x${s}.png >/dev/null
  sips -z $((s*2)) $((s*2)) risorse/icona.png --out $ICONSET/icon_${s}x${s}@2x.png >/dev/null
done
iconutil -c icns $ICONSET -o "$APP/Contents/Resources/icona.icns"
cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleName</key><string>$NOME</string>
  <key>CFBundleDisplayName</key><string>$NOME</string>
  <key>CFBundleIdentifier</key><string>it.xtremelab.elencofile</string>
  <key>CFBundleExecutable</key><string>ElencoFile</string>
  <key>CFBundleIconFile</key><string>icona</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>$VER</string>
  <key>CFBundleVersion</key><string>$VER</string>
  <key>LSMinimumSystemVersion</key><string>11.0</string>
  <key>LSUIElement</key><true/>
  <key>NSHumanReadableCopyright</key><string>© 2026 Xtreme Pc s.a.s. Uso gratuito, modifiche non consentite.</string>
</dict></plist>
PLIST
codesign --force --deep --sign - "$APP"   # firma locale: niente «app danneggiata» sui Mac Apple Silicon

# --- pacchetti da copiare su un altro computer
cp LEGGIMI.txt LICENZA.txt dist/
(cd dist && zip -qry "ElencoFile-$VER-Mac.zip" "$NOME.app" LEGGIMI.txt LICENZA.txt && zip -qj "ElencoFile-$VER-Windows.zip" ElencoFile.exe LEGGIMI.txt LICENZA.txt)
rm -rf dist/tmp
ls -la dist
