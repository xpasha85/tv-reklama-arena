# Arena Video Converter

Локальный конвертер видео под LED-экран арены (**8.32 × 2.72 м**, `2704 × 884 px`, пропорции **`3.06 : 1`**).
Убирает искажения обычных `16:9` роликов при анаморфном выводе `1920 × 1080` (`1.7206×`), оформляет боковые поля (`Цвет + Feather` или `Ambient`) и устраняет «блыкание» на стыках (`Fade In/Out` или склейка через `xfade`).

## Статус (актуальный релиз: `v0.2.0`)

- **Готово:**
  - Конвертация `1920 × 1080 @ 30 fps` (`Цвет + Feather`, `Ambient`, горизонтальное смещение `-100%..+100%`, `Fade In/Out`, склейка `xfade` + `acrossfade`, защита `arena_anamorphic_3.06`).
  - **Вкладка «Слои»:** наложение картинок/логотипов/QR-кодов и многострочного текста (со встроенными оффлайн кириллическими шрифтами Montserrat, Oswald, Russo One, Rubik и подложкой), авто-компенсация анаморфа `1.7206×`, сохранение слоёв в пресеты.
  - **GPU-ускорение:** автодетект `NVIDIA NVENC` / `Intel QuickSync` / `AMD AMF` / `Apple VideoToolbox` с автоматическим откатом на `CPU (x264)`.
  - **Windows UX:** нативный системный трей, вшитая иконка, авто-докачка FFmpeg при первом запуске (если запущен голый `.exe`), автообновление `ArenaConverter.exe` с GitHub Releases и автосборка релизов через GitHub Actions.
- **Осталось в бэклоге ([PLAN.md](PLAN.md#6-бэклог-этап-2--после-обкатки-mvp)):** скорость воспроизведения (`0.5× … 2.0×`).

## Установка на Windows

1. Скачайте **`ArenaConverter-windows-full.zip`** со страницы [Releases](https://github.com/xpasha85/tv-reklama-arena/releases) и распакуйте в любую папку.
2. Запустите `ArenaConverter.exe` — интерфейс откроется в браузере, значок появится в системном трее.
3. Обновления устанавливаются прямо из интерфейса (бейдж версии справа сверху) или через меню трея — скачивается только `ArenaConverter.exe` (~8 МБ) без перекачки FFmpeg.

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

- `cmd/arena-converter/` — точка входа, single-instance, открытие браузера, вшитая иконка `rsrc_windows_amd64.syso`.
- `internal/config/` — портативный `config.json`, встроенные и пользовательские пресеты (включая слои и GPU-настройку).
- `internal/dialog/` — нативные диалоги выбора папки/видео/картинки и «Показать в папке» (`RevealPath`).
- `internal/media/` — поиск FFmpeg, автодетект GPU-кодеков, `ffprobe`-сканирование, геометрия `3.06:1`, PNG-маска feather, композиция слоёв, `batch` и двухпроходный `concat` (`xfade` + `acrossfade`).
- `internal/tray/` — нативный системный трей Windows на WinAPI (без CGO).
- `internal/updater/` — проверка и самообновление с GitHub Releases + автозагрузка FFmpeg на Windows.
- `internal/server/` — REST API, SSE `/api/events`, раздача встроенного UI.
- `web/` — `index.html`, `styles.css`, `app.js`, `favicon.svg`, `fonts/*.woff2`, `embed.go` (`//go:embed`).
- `scripts/` — `build-windows.sh` (кросс-компиляция Windows amd64) и `gen-icon/` (генератор `.ico`/`.syso`/`favicon.svg`).
- `.github/workflows/release.yml` — автосборка Windows-релизов с FFmpeg по тегу `v*`.

## Документация

- [ARENA_SCREEN_SPEC.md](ARENA_SCREEN_SPEC.md) — физика экрана, математика анаморфа и профиль кодирования.
- [PLAN.md](PLAN.md) — архитектура, API-контракт, статус Этапа 1 и бэклог Этапа 2.
- [PROJECT_CONTEXT.md](PROJECT_CONTEXT.md) — бизнес-контекст и исходные требования.
- [AGENTS.md](AGENTS.md) — правила и команды проекта для AI-агентов.
