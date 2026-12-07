# AGENTS.md — media collection server (Go)

> Items marked `TODO(owner)` are facts only I (the server owner) know. If you hit one, **ask me; do not guess**. Read `go.mod`, `buf.yaml`, `buf.gen.yaml`, and the existing code first; follow the conventions already present in the repo over anything generic here.

## Project

Go server for a media (audio/lecture) collection.

- **gRPC API** defined in `.proto` files managed with **buf**: `MediaService` (filtered media search, collections, collection media) and `UserService` (login, registration, history, user deletion).
- **HTTP file serving** of audio via `http.ServeContent` (Range requests, seeking).
- The only consumer is an **Android client in a separate repository**. It generates its code from the same protos, so every API change affects it.

Repo layout: `TODO(owner)`
Database and migrations: `TODO(owner): engine, driver/ORM, where migrations live`
Config and secrets: `TODO(owner)`
Dev OS / deploy target: `TODO(owner)` (if dev is Windows: use `path/filepath`, no bash-only scripts)

## How to work with me

I am an experienced backend engineer (Go, C/C++, assembly). Skip Go and gRPC basics.

- Reply to me in Russian. Code, identifiers, comments, and commit messages are in English.
- Be concise: what changed, why, what you verified, what you did not.
- Small, reviewable diffs. Do not refactor or reformat code you were not asked to touch.
- Do not add a dependency without saying why. Prefer the standard library.
- Do not say "done" until the build, vet, and tests pass. State explicitly what was not verified.

## Proto and buf rules

- The `.proto` files are the contract. Change the proto first, then regenerate with `buf generate`. **Never edit generated code by hand.**
- After any proto change run: `buf format -w`, `buf lint`, `buf breaking --against <TODO(owner): baseline, e.g. the main branch or last tag>`.
- Wire compatibility is mandatory because deployed clients exist: never renumber or reuse a field number, never change a field's type, use `reserved` for removed fields and names. Adding fields and RPCs is fine.
- Renaming a field or enum value does not break the wire but does break generated Go/Kotlin code in the client. Treat renames as breaking and ask me first.
- New enums must have a `*_UNSPECIFIED = 0` value. Do not change the zero value of existing enums without asking.
- Prefer small messages. Do not put large blobs (base64 images, full HTML transcripts) into list-item messages; prefer URLs or a separate RPC. The client's gRPC receive limit is 4 MiB per message by default.
- **At the end of any task that touches the proto, list every added/removed/renamed/changed RPC and field.** I will use that list to update the Android client.

## gRPC handlers

- Return proper status codes via `status.Error` (`InvalidArgument`, `NotFound`, `Unauthenticated`, `PermissionDenied`, `Internal`, ...). Never leak internal errors, SQL, or file paths to the client; log them server-side and return a generic message.
- Server-streaming RPCs: honor `stream.Context()` cancellation (the client cancels when the user leaves a screen), check `ctx.Err()` in the send loop, and never load a whole result set into memory before sending. Use rows iteration and send as you go.
- Validate every request: cap `page_size` on the server (`TODO(owner): max`), bound string lengths, reject unknown enum values, and treat zero values carefully (proto3 cannot tell "unset" from `0`).
- Cross-cutting concerns (auth, logging, panic recovery, request IDs, metrics) go in interceptors, not copy-pasted into handlers. No `panic` in handler code.
- Graceful shutdown: `GracefulStop` with a timeout, then `Stop`.
- gRPC reflection: `TODO(owner): enabled in dev only?`

## HTTP file serving

- Always `http.ServeContent` (or `ServeFile`) so Range, `If-Range`, `If-Modified-Since`, and HEAD work. Never copy the file with `io.Copy` by hand.
- Resolve the file path **only from the media ID via the database**, never from a path in the request (path traversal). Close the file handle.
- Set `Content-Type` explicitly (`.flac`, `.opus`, `.m4a` are often missing from the system MIME database) and a stable `ETag`, e.g. size + mtime.
- Long tracks: a `WriteTimeout` on `http.Server` will cut playback off. Clear the write deadline for this endpoint with `http.NewResponseController(w).SetWriteDeadline(time.Time{})`.
- Auth for file URLs: `TODO(owner): bearer header / signed URL with expiry`. Never serve files without the check that is defined here.

## Security

- Passwords: only a modern password hash (argon2id or bcrypt) in storage. Never log or return passwords, hashes, or tokens. Compare secrets in constant time.
- Auth token format, lifetime, and revocation: `TODO(owner)`. Authentication in an interceptor; authorization (who may call what, whose history) checked per RPC.
- `RegisterUser` and `DeleteUser` are sensitive: no unauthenticated deletion, no deleting another user, rate-limit login and registration, and do not reveal whether a username exists.
- SQL: parameterized queries only. For dynamic filters and sorting (`order_by`, `direction`), whitelist columns and directions in code; never interpolate request strings into SQL.
- TLS is required in production. Secrets come from environment/config, never from the repo.

## Go conventions

General Go practice (error handling, concurrency, package layout, testing style, linting) comes from the Go skills installed for this agent. Use them. If a skill disagrees with this file or with conventions already present in the repo, **this file and the existing code win**; mention the disagreement to me instead of silently following the skill.

Project-specific:

- Structured logging with the logger already used in the repo (`TODO(owner)`). No `fmt.Println` debugging left in.
- Do not change DB schema or write data migrations without asking me first.

## Verification

Before reporting a task as finished, run (and fix anything they report):

```
buf lint
buf breaking --against <baseline>
buf generate
go build ./...
go vet ./...
go test -race ./...
```

- `TODO(owner)`: golangci-lint config / extra checks, if any.
- Test gRPC handlers in-process with `bufconn`, table-driven where it fits. Test the HTTP file endpoint with `httptest`, including `Range` (partial content, 206), `If-Range`, and a missing file.
- Tests that need the database: `TODO(owner): how to run`.

## Don'ts

- Do not edit generated code or commit hand-modified generated files.
- Do not make breaking proto changes silently.
- Do not weaken auth, TLS, or input validation to make a test pass.
- Do not run destructive commands against a real database or touch production config.
- Do not commit secrets, tokens, or keys.
- Do not modify the Android client repository.