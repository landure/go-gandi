# AGENTS.md

## Project

`github.com/go-gandi/go-gandi` is a Go client library
for the [Gandi API](https://api.gandi.net/docs/)
(LiveDNS, domain, email, certificate, simplehosting),
plus a small JSON CLI in `cmd/`.
This is a fork of an unmaintained upstream library;
keep changes small and compatible.

## Layout

- `gandi.go` — top-level constructors (`NewLiveDNSClient`, etc.).
- `config/` — shared `Config`
  (Personal Access Token preferred over deprecated `APIKey`, `SharingID`,
  `Debug`, `DryRun`, `APIURL`, `Timeout`).
- `internal/client/gandi.go` — shared HTTP client/wire logic.
- `livedns/`, `domain/`, `email/`, `certificate/`, `simplehosting/` —
  per-service clients and types.
- `types/` — shared types.
- `cmd/` — CLI (`kong`), reads `GANDI_PERSONAL_ACCESS_TOKEN` / `GANDI_KEY` /
  `GANDI_SHARING_ID`.

## Dev environment

Tools and tasks are managed with `mise` (`mise.toml`); git hooks with `prek`
(`prek.toml`).

```bash
mise install      # install tools and prek hooks
mise run build    # go build -o gandi ./cmd
mise run test     # go test ./...
mise run vet      # go vet ./...
mise run format   # gofmt
mise run lint     # prek run --all-files
```

## Conventions

- Go module declares `go 1.17`; avoid gratuitous version/churn bumps.
- Match existing package structure and API style;
  no breaking signature changes unless requested.
- HTTP/API behavior lives in service packages; keep `cmd/` thin.
- Prefer table-driven tests (`*_test.go`) with `net/http`/`gock` fixtures,
  like existing tests.

## Task tracking

`br` (beads_rust) is available for micro-task tracking.
