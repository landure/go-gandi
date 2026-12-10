# 0003. Harden HTTP client and errors

- Status: accepted
- Date: 2026-12-10

## Context

The internal client created a new `http.Client` per request,
which prevented connection reuse.
`GetCollection` shadowed its response header
and reused query params while following `next` links.
Errors were mostly string-formatted and harder to inspect.

## Decision

- Reuse a single `*http.Client` per Gandi client;
  allow timeout configuration through `config.Config`.
- Fix collection pagination to follow `next` links without reapplying params
  and to return the last response header.
- Keep `*types.RequestError` and wrap underlying errors with `%w`.
- Keep `APIKey` supported for compatibility,
  but mark it deprecated;
  Personal Access Token remains preferred and takes precedence when set.

## Consequences

- HTTP behavior is more correct and efficient.
- Callers can still inspect request failures by status code.
- Existing `APIKey` users are not broken,
  but new code should use `PersonalAccessToken`.
