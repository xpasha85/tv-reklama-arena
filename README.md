# Arena Video Converter

Локальный конвертер видео под LED-экран арены (**8.32 × 2.72 м**, `2704 × 884 px`, пропорции **`3.06 : 1`**).
Убирает искажения обычных `16:9` роликов при анаморфном выводе `1920 × 1080` (`1.7206×`), оформляет боковые поля (`Цвет + Feather` или `Ambient`) и устраняет «блыкание» на стыках (`Fade In/Out` или склейка через `xfade`).

## Статус

- **Этап 1 (MVP):** реализован и проверен на `examples/` (Go + встроенный веб-UI + FFmpeg, без внешних Go-зависимостей).
- **Этап 2 (бэклог):** в [PLAN.md](PLAN.md#6-бэклог-этап-2--после-обкатки-mvp) (картинка/QR на полях, скорость воспроизведения, перенос тем из `zapret-theme-kit`).

## Быстрый запуск (macOS / разработка)

Требуются `go` (1.22+) и `ffmpeg` / `ffprobe` в `PATH` (или в папке `bin/` рядом с бинарником).

```bash
# Запуск сервера и авто-открытие браузера на http://127.0.0.1:17842
go run ./cmd/arena-converter

# Запуск без авто-открытия вкладки (для отладки/автотестов)
ARENA_NO_BROWSER=1 go run ./cmd/arena-converter
# или: go run ./cmd/arena-converter --no-browser
```

Полезные переменные окружения:
- `ARENA_ADDR` — адрес и порт сервера (по умолчанию `127.0.0.1:17842`).
- `ARENA_NO_BROWSER=1` — не открывать браузер при старте.

Single-instance: если сервер уже запущен на порту, повторный запуск просто открывает `http://127.0.0.1:17842` и завершается.

## Сборка портативной версии для Windows

```bash
./scripts/build-windows.sh
```

Скрипт соберёт `dist/ArenaConverter/ArenaConverter.exe` (без консольного окна `cmd`, `-H=windowsgui`).
Для работы на Windows-ПК положите статические `ffmpeg.exe` и `ffprobe.exe` в `dist/ArenaConverter/bin/`:

```text
ArenaConverter/
├── ArenaConverter.exe
├── config.json          # создаётся автоматически рядом с .exe
└── bin/
    ├── ffmpeg.exe
    └── ffprobe.exe
```

## Тесты

```bash
go vet ./...
go test -v ./...
```

## Структура проекта

- `cmd/arena-converter/` — точка входа, single-instance, открытие браузера.
- `internal/config/` — портативный `config.json`, встроенные и пользовательские пресеты.
- `internal/dialog/` — нативные диалоги выбора папки/файла (macOS `osascript`, Windows PowerShell без окна `cmd`).
- `internal/media/` — поиск FFmpeg, `ffprobe`-сканирование, геометрия `3.06:1`, PNG-маска feather, `batch` и двухпроходный `concat` (`xfade` + `acrossfade`).
- `internal/server/` — REST API, SSE `/api/events`, раздача встроенного UI.
- `web/` — `index.html`, `styles.css`, `app.js`, `embed.go` (`//go:embed`).
- `scripts/build-windows.sh` — кросс-компиляция под Windows amd64.

## Документация

- [ARENA_SCREEN_SPEC.md](ARENA_SCREEN_SPEC.md) — физика экрана, математика анаморфа и профиль кодирования.
- [PLAN.md](PLAN.md) — архитектура, API-контракт, статус Этапа 1 и бэклог Этапа 2.
- [PROJECT_CONTEXT.md](PROJECT_CONTEXT.md) — бизнес-контекст и исходные требования.
- [AGENTS.md](AGENTS.md) — правила и команды проекта для AI-агентов.
