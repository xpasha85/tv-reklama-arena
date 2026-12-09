#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="$ROOT_DIR/dist/ArenaConverter"

mkdir -p "$OUT_DIR/bin"

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  go build -trimpath -ldflags="-s -w -H=windowsgui" \
  -o "$OUT_DIR/ArenaConverter.exe" \
  "$ROOT_DIR/cmd/arena-converter"

cat > "$OUT_DIR/README.txt" <<'EOF'
Arena Video Converter (Windows Portable)
========================================

1. Скачайте статическую сборку FFmpeg для Windows (например, gyan.dev essentials).
2. Положите файлы ffmpeg.exe и ffprobe.exe в папку bin\ рядом с программой:
     ArenaConverter\
       ArenaConverter.exe
       bin\
         ffmpeg.exe
         ffprobe.exe
3. Запустите ArenaConverter.exe — интерфейс автоматически откроется в браузере
   по адресу http://127.0.0.1:17842 (без консольного окна).
4. Настройки и пользовательские пресеты сохраняются в config.json рядом с .exe.
EOF

echo "Built $OUT_DIR/ArenaConverter.exe"
