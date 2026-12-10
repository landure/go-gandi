# 0004. Add context support without breaking callers

- Status: accepted
- Date: 2026-12-10

## Context

The client and service methods did not accept `context.Context`.
Callers could not cancel requests
or attach deadlines beyond the configured HTTP timeout.

## Decision

Add context-aware methods at the internal client layer as an additive API:

- add `*WithContext(ctx context.Context, ...)` variants on `internal/client.Gandi`;
- keep existing client methods with the same signatures
  and make them delegate using `context.Background()`.
- keep service package methods unchanged for now;
  they use the compatible client methods.

Do not switch existing signatures to context-first form.

## Consequences

- The client core supports cancellation and deadlines.
- Existing callers continue to compile unchanged.
- Service-level `*WithContext` wrappers can be added later
  without breaking compatibility.
