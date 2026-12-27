# Star Typing — веб-издание на Go

Это **Stage 10b**: самостоятельный веб-сервер Star Typing. Оболочка не копирует ядро, а импортирует его как обычный Go-модуль:

```text
github.com/Teslyar75/Go_Web_Star_Typing/pkg/startyping
```

Ядро открывает `star_typing.db`, применяет аддитивные миграции и раздаёт полный чисто-Go API Stage 1–9 (`/api/*`), статику SPA и мобильный модуль MyLingoStar по адресу `/mobile-module/`. Сборка идёт с `CGO_ENABLED=0`.

Связанные репозитории:

- ядро: [Go_Web_Star_Typing](https://github.com/Teslyar75/Go_Web_Star_Typing);
- эталонный фронт: [Wed_Star_Typing_Version](https://github.com/Teslyar75/Wed_Star_Typing_Version);
- десктоп: [Star_Typing_GO_Version](https://github.com/Teslyar75/Star_Typing_GO_Version);
- MyLingoStar: [GO_New_MyLingoStar-](https://github.com/Teslyar75/GO_New_MyLingoStar-).

Версия ядра закреплена в `go.mod`. Чтобы править ядро рядом, создайте `go.work` с папками проекта и `../Go_Web_Star_Typing`.

## Архитектура

```text
браузер / MyLingoStar
        │
        ▼
cmd/startyping-web     флаги, окружение, graceful shutdown
        │
        ▼
pkg/startyping         Open / ServeWeb / Handler
        │
        ├── SQLite star_typing.db
        ├── /api/*          пилоты, языки, документы, TTS, Орион, учитель…
        ├── /               встроенный интерфейс или DIST_DIR
        ├── /mobile-module/ сборка MyLingoStar
        └── /healthz        ok / problem
```

`cmd/startyping-web` читает флаги и переменные окружения, передаёт их в `startyping.Options` и вызывает `startyping.ServeWeb`. SIGINT и SIGTERM останавливают HTTP-сервер и закрывают базу.

## Быстрый старт

Нужен Go 1.27.5.

```bash
git clone https://github.com/Teslyar75/Web_Star_Typing_GO_Version.git
cd Web_Star_Typing_GO_Version
cp .env.example .env
# при необходимости поправьте пути в .env
set -a && source .env && set +a
CGO_ENABLED=0 go run ./cmd/startyping-web
```

Сайт откроется на http://127.0.0.1:8090. Проверка живости: http://127.0.0.1:8090/healthz (`ok`).

Сборка бинарника:

```bash
CGO_ENABLED=0 go build -trimpath -o dist/startyping-web ./cmd/startyping-web
./dist/startyping-web -listen 127.0.0.1:8090 -database data/star_typing.db
```

Windows:

```powershell
$env:CGO_ENABLED=0
go build -trimpath -o dist/startyping-web.exe ./cmd/startyping-web
```

## Интерфейс

Сайт и мобильный модуль MyLingoStar встроены в ядро: отдельно собирать и подключать их не нужно. Обновляет их `scripts/update-site.sh` в репозитории ядра.

Чтобы проверить свою сборку, укажите её папку: `DIST_DIR` (или `WEB_DIR` — корень Wed_Star_Typing_Version) и `MOBILE_MODULE_DIR`.

## Озвучка

Голоса даёт компонент `edge-tts` — тот же, что в версиях на Python: `pip install edge-tts`. Программа ищет его в `EDGE_TTS`, в папке `tools` рядом с собой, в `.venv` папки `DESKTOP_DATA_DIR` и в `PATH`. Без него говорит голос браузера.

## Переменные окружения

Полный список с комментариями — в [`.env.example`](.env.example). Флаги (`-listen`, `-database`, `-web-dir`, …) перекрывают окружение.

| Переменная | Назначение |
|---|---|
| `LISTEN` | адрес HTTP, по умолчанию `127.0.0.1:8090` |
| `DATABASE` | файл SQLite, по умолчанию `data/star_typing.db` |
| `DATA_DIR` | папка данных |
| `WEB_DIR` | корень с `frontend/dist` |
| `DIST_DIR` | явная папка собранного SPA |
| `MOBILE_MODULE_DIR` | сборка MyLingoStar для `/mobile-module/` |
| `TTS_CACHE_DIR` | кэш озвучки |
| `DESKTOP_DATA_DIR` | профили рабочего стола |
| `ORION_OPENCODE_URL` | локальный OpenCode для Ориона |
| `WEB_UPDATE_URL` | мост обновлений веба |
| `TRANSLATE_OFFLINE` | `1` — без сетевого перевода |
| `SECRET_KEY` | ключ JWT, не меньше 32 знаков |

## Docker

Интерфейс уже внутри образа:

```bash
docker compose up --build
```

`docker-compose.yml` публикует порт 8090 и монтирует `./data` для `star_typing.db`. Интерфейс встроен в программу; чтобы подставить свою сборку, положите её в `./frontend/dist`.

Образ собирается в два этапа: `golang:1.27.5` с `CGO_ENABLED=0`, затем тонкий runtime без компилятора.

## Проверка

```bash
gofmt -l .
go vet ./...
go test ./...
CGO_ENABLED=0 go build -o dist/startyping-web ./cmd/startyping-web
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o dist/startyping-web.exe ./cmd/startyping-web
```

Интеграционные тесты поднимают сервер на временной SQLite и проверяют `/healthz`, `/api/pilots`, `/api/languages`, `/api/docs`, `/api/tts/voices` и `/mobile-module/`.
