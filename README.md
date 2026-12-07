# media server

gRPC + HTTP сервер для доступа к аудиоконтенту (лекции) на сервере goswami.ru.

## Что делает

- gRPC API: поиск медиа по фильтру, подборки, медиа внутри подборки.
- HTTP-отдача аудиофайлов по ID (Range-запросы, seek).
- Конфигурация через JSON-файл и переменные окружения.

Работа с пользователями (логины, регистрация, история просмотров) пока не реализована — запланировано отдельно. Сейчас приоритет — чтобы сервер заработал и отдавал аудио.

## Быстрый старт

### Требования

- Go 1.21+
- `protoc` + `buf` (только для перегенерации proto)

### Сборка

```bash
make proto    # сгенерировать Go-код из api/proto/server.proto
make build    # собрать бинарник в ./build/media-server
```

### Запуск

```bash
./build/media-server serve --config ./build/config/server.json
```

Пример конфига — `build/config/server.json`. gRPC слушает на `:30000`, HTTP-стример на `:40000` (раздел `general` в конфиге).

## API

Описание в `api/proto/server.proto`.

- `MediaService.GetMediaListByFilter` — потоковый поиск медиа по фильтру.
- `MediaService.GetCollections` — подборки.
- `MediaService.GetCollectionMedia` — медиа в подборке.
- `UserService` — заглушки. Реализация запланирована отдельно.

Генерированный код в `api/proto/server.pb.go` и `server_grpc.pb.go`. Править его вручную не надо: правки вносятся в `.proto`, затем `make proto`.

## Команды

| Команда | Назначение |
|---------|------------|
| `make proto` | Сгенерировать Go-код из proto через buf |
| `make build` | Собрать сервер в `./build/media-server` |
| `make prepare` | Установить buf и protoc-плагины |
| `make start` | Запустить сервер в daemon-режиме |
| `make stop` | Остановить сервер |

## Разработка

Весь прикладной код в `internal/`. Вне `internal` оставлены только `build`, `app` и `api`.

Проверка перед коммитом:

```bash
go build ./...
go vet ./...
go test ./...
```

## Лицензия

BSD 3-Clause (см. LICENSE).
