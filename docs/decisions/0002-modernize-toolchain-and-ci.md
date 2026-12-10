# 0002. Modernize toolchain and CI

- Status: accepted
- Date: 2026-12-10

## Context

The module declared Go 1.17 and depended on old toolchain/CI choices.
GitHub Actions used outdated action versions,
ran `pre-commit`,
and built the repository root instead of the CLI.

## Decision

- Target Go 1.24 (`go.mod` and CI).
- Pin Go to `1.24` in `mise.toml` for reproducible local tooling.
- Update GitHub Actions to current `actions/checkout` and `actions/setup-go`.
- Run `prek run --all-files`, `go test ./...`,
  and build the CLI with `go build -o gandi ./cmd`.
- Refresh Go dependencies as needed for Go 1.24 compatibility.

## Consequences

- Local and CI environments use a supported Go version.
- CI matches the repository's mise/prek workflow.
- Dependency updates may require small compatibility fixes.
