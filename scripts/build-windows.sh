#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="$ROOT_DIR/dist/ArenaConverter"
VERSION="${1:-dev}"

mkdir -p "$OUT_DIR/bin"

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags="-s -w -H=windowsgui -X main.appVersion=${VERSION}" \
  -o "$OUT_DIR/ArenaConverter.exe" \
  "$ROOT_DIR/cmd/arena-converter"

cat > "$OUT_DIR/README.txt" <<'EOF'
Arena Video Converter (Windows Portable)
========================================

1. Запустите ArenaConverter.exe — интерфейс автоматически откроется в браузере
   по адресу http://127.0.0.1:17842 (значок появится в системном трее).
2. Если рядом с программой нет bin\ffmpeg.exe и bin\ffprobe.exe, программа
   предложит скачать их автоматически при первом запуске.
3. Настройки и пользовательские пресеты сохраняются в config.json рядом с .exe.
4. Обновления проверяются через значок версии в шапке или меню иконки в трее.
EOF

echo "Built $OUT_DIR/ArenaConverter.exe (version: $VERSION)"
