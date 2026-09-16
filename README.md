# ctxsquat

A static, zero-config CLI that flags a `context.Context` stashed in a Go
struct field **only when that struct instance shows evidence of outliving
the request/operation that created the context** — a package-level var, a
package-level cache/registry entry, or a singleton assembled once at
process startup.

`go vet`'s `containedctx`-style analyzers (and most linters that copy that
idea) flag **any** struct field of type `context.Context`, full stop. That
has a real false-positive cost: a short-lived helper struct built inside a
single function call, used once, and discarded is completely fine to carry
a context field — it's exactly as scoped as a plain parameter would be.
`ctxsquat` narrows the check to the case that plain linters can't
distinguish from that noise: a context field on a struct that is itself
long-lived, where the stored context's `Done()`/deadline silently keeps
reflecting whichever operation first created it, and any `context.With*`
call made from that struct keeps deriving new contexts from stale ancestor
state. See [`DETAILS.md`](DETAILS.md) for the full differentiation from
`containedctx` and the exact heuristics used.

## Install

Build from source (this module has zero third-party dependencies):

```sh
CGO_ENABLED=0 go build -o ctxsquat .
```

Or:

```sh
go install github.com/jay-tank/ctxsquat@latest
```

## Usage

```sh
ctxsquat check <file-or-dir> [--json]
```

- `check <file-or-dir>` — analyze a single `.go` file, or every non-test
  `.go` file (recursively, skipping `.git/`, `node_modules/`, `vendor/`,
  `testdata/`) under a directory.
- `--json` — emit findings as a JSON array instead of human-readable text.

Exit codes: `0` clean, `1` at least one `CTX001` finding, `2` usage error.

### Suppressing a finding

Either add an inline comment on the field's own line:

```go
type Cache struct {
	ctx context.Context // ctxsquat:ignore
}
```

or list `file:line` pairs in a `.ctxsquatignore` file next to (or inside)
the path you scan:

```
# .ctxsquatignore
internal/cache/cache.go:14
```

See [`docs/USAGE.md`](docs/USAGE.md) for full examples and
[`examples/`](examples/) for runnable fixtures.

## What it flags

`CTX001` (blocker) — a struct field of type `context.Context` where the
enclosing struct type has at least one of:

- a package-level `var` declaration of that struct type (with or without
  an initializer);
- an instance assigned into a package-level identifier anywhere in the
  file (covers `var svc *Service` + `svc = &Service{...}` inside `init`
  or a startup constructor);
- an instance stored into a package-level map/slice (a cache or registry
  keyed by request/tenant/connection id).

If the struct also derives new contexts (`context.WithValue`/`WithCancel`/
`WithTimeout`/`WithDeadline`) from that same stored field, the finding
message calls that out explicitly — each derived context is quietly
carrying forward ancestor state from a context that may already be dead.

## What it does NOT flag

A struct built and used only inside a single function call — never
assigned to a package-level var, map, or registry entry — even though it
has a `context.Context` field. That's the exact shape a plain
"any struct field of type `context.Context`" lint gets wrong, and the
reason this tool exists instead of just running `containedctx`. See
[`DETAILS.md`](DETAILS.md).

## Scope (v0.1)

Real `go/ast`/`go/parser` analysis — no code is ever built or executed.
Evidence collection is single-file (no cross-package call-graph
resolution), so a constructor-return pattern where the caller in another
file assigns the result to a global is not detected (a named, honest
limitation — see `DETAILS.md`).

## License

MIT — see [`LICENSE`](LICENSE).
