# media server

gRPC + HTTP server for serving audio content (lectures) from goswami.ru.

## What it does

- gRPC API: search media by filter, collections, and media inside collections.
- HTTP audio file serving by ID (Range requests, seeking).
- Configuration via a JSON file and environment variables.

User features (login, registration, listening history) are not implemented yet — planned separately. The current priority is a working server that serves audio.

## Quick start

### Requirements

- Go 1.27+
- `protoc` + `buf` (only needed to regenerate proto code)

### Build

```bash
make proto    # generate Go code from api/proto/server.proto
make build    # build the binary to ./build/media-server
```

### Run

```bash
./build/media-server serve --config ./build/config/server.json
```

See `build/config/server.json` for a config example. gRPC listens on `:30000`, the HTTP streamer listens on `:40000` (the `general` section in config).

## API

Defined in `api/proto/server.proto`.

- `MediaService.GetMediaListByFilter` — streaming media search by filter.
- `MediaService.GetCollections` — collections.
- `MediaService.GetCollectionMedia` — media in a collection.
- `MediaService.GetTags` — tag search with offset pagination.
- `ConfigService.GetConfig` — server settings for client bootstrap.
- `UserService` — stubs. Implementation is planned separately.

Generated code lives in `api/proto/server.pb.go` and `server_grpc.pb.go`. Do not edit it manually: change the `.proto` file, then run `make proto`.

## Commands

| Command | Purpose |
|---------|---------|
| `make proto` | Generate Go code from proto via buf |
| `make build` | Build the server to `./build/media-server` |
| `make prepare` | Install buf and protoc plugins |
| `make start` | Start the server in daemon mode |
| `make stop` | Stop the server |

## Development

All application code is in `internal/`. Only `build`, `app`, and `api` are outside `internal`.

Check before committing:

```bash
go build ./...
go vet ./...
go test ./...
```

## License

BSD 3-Clause (see LICENSE).
