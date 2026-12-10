# Gandi Go library

[![GoDoc](https://godoc.org/github.com/go-gandi/go-gandi?status.svg)](https://godoc.org/github.com/go-gandi/go-gandi)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](https://raw.githubusercontent.com/go-gandi/go-gandi/master/LICENSE)
![Go](https://github.com/go-gandi/go-gandi/workflows/Go/badge.svg)

This library interacts with [Gandi's API](https://api.gandi.net/docs/),
to manage Gandi services.
This API returns some data as HTTP headers;
those headers are ignored by this library.

A simple CLI is also shipped with this library.
It returns responses as JSON.
Build it with `go build -o gandi ./cmd`.

## Development

This repo uses [mise](https://mise.jdx.dev/) for tools/tasks
and [prek](https://github.com/j178/prek) for git hooks.

```bash
mise install      # install tools (Go, prek, staticcheck, ...)
mise run build    # build the CLI
mise run test     # run unit tests
mise run lint     # run prek hooks on all files
```

`mise install` installs the prek hooks (via `prek install`).
