# Examples

Realistic fixtures that `ctxsquat` has actually been run against while
building this package.

```sh
go build -o ctxsquat .
./ctxsquat check examples/cached_client_bug.go        # flagged
./ctxsquat check examples/request_scoped_clean.go     # clean
```

- `cached_client_bug.go` — an `APIClient` built once at process startup
  and cached in a package-level var (`apiClient`), a completely normal
  pattern for an HTTP client wrapper. The bug: it also stores the
  `context.Context` live at construction time, and a method on it derives
  a per-call context (`context.WithCancel`) from that stale field. Flagged:
  `CTX001`, with the message calling out both the package-level-singleton
  evidence and the derived-context accumulation risk.
- `request_scoped_clean.go` — a `requestHandler` built fresh inside each
  call to `HandleOrder`, used, and discarded before that call returns. It
  also has a `context.Context` field — the exact shape a plain
  "any struct field of type context.Context" lint would flag as a false
  positive — but `ctxsquat` finds no outlives-scope evidence and leaves it
  alone. Clean.
