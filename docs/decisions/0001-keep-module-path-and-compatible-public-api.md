# 0001. Keep module path and compatible public API

- Status: accepted
- Date: 2026-12-10

## Context

`github.com/go-gandi/go-gandi` is a fork of an unmaintained Gandi API client.
Existing consumers may import the module path
and depend on the current constructors and method signatures.

## Decision

Keep the module path as `github.com/go-gandi/go-gandi`.
Keep the existing public API compatible:

- keep `gandi.New*Client` constructors and `config.Config` fields;
- keep existing service method signatures working;
- prefer additive changes (new methods/options) over breaking changes.

## Consequences

- No v2 module path bump.
- Modernization work must preserve existing callers.
- Any future breaking change requires a new ADR and an explicit versioning plan.
