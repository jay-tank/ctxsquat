# ctxsquat — Design Details

## Why this exists

Go's own idiom is unambiguous: `context.Context` is passed explicitly, as
the first parameter of every function that needs it. `go vet` (via the
`containedctx` analyzer some lint configs wire in) already flags the
obvious violation — a struct with a `context.Context` field, full stop.
That check is well known, cheap to run, and cited constantly. It is also
noisy in a specific, common way that gets it disabled or ignored: a
short-lived helper struct — built inside one function call, used, and
discarded before that call returns — is not actually a bug just because it
happens to carry a context in a field instead of threading it through
every method signature. Teams that hit enough of these false positives
turn the check off, or suppress it broadly enough that it stops catching
the case that actually matters.

The case that actually matters, and that `containedctx`-style tools cannot
distinguish from the harmless case, is a context stored on a struct
**whose instance itself outlives the operation that created the
context** — a package-level singleton, a struct cached in a registry keyed
by connection/tenant/request id, or an object assembled once at process
startup (`main`/`init`/a constructor called exactly once) and reused for
the rest of the process's life. In that shape:

- the stored context's `Done()` channel and deadline stop meaning "this
  operation was canceled/timed out" and start meaning "whatever operation
  first constructed this singleton was canceled/timed out" — which may
  have already happened, silently, long before the struct is used again;
- any `context.WithValue`/`WithCancel`/`WithTimeout`/`WithDeadline` call
  made using that stored field as the parent derives a **new** context
  that still carries forward all of that stale ancestor state — the bug
  doesn't stay contained to the original field, it propagates forward into
  every context derived from it, for as long as the singleton lives.

This is a genuinely subtle failure mode: the code compiles, `go vet`'s
existing `containedctx` check either doesn't fire (if it's scoped to avoid
the false-positive-heavy general case) or fires indiscriminately on every
short-lived helper struct in the codebase too, and the bug only shows up
at runtime as requests inheriting a canceled/expired context, or as
`context.Value` lookups silently returning stale data from a request that
finished hours or days ago.

## Differentiation from `go vet`'s `containedctx`-style checks

This is the core design decision, stated plainly:

| | `containedctx` (any-struct-field lint) | `ctxsquat` (this tool) |
| --- | --- | --- |
| Trigger | Any struct field of type `context.Context`, anywhere | A struct field of type `context.Context` **only when the enclosing struct type has concrete evidence of outliving a single operation** |
| False positives | High — flags every short-lived, per-request helper struct that stashes a context for convenience within one call | Deliberately zero for that exact shape — see `examples/request_scoped_clean.go` and `testdata/clean-*.go` |
| What "long-lived" evidence looks like | Not evaluated at all | Package-level `var` of the struct type; an instance assigned into a package-level identifier anywhere in the file (covers `init`/startup-constructor assignment); an instance stored into a package-level map/slice (a cache/registry) |
| Derived-context accumulation | Not called out | Explicitly detected and named in the finding message when a method on the struct calls `context.With*` using the stored field as the parent |

`ctxsquat` is not a replacement for `containedctx` as a blanket style
rule — it is a narrower, evidence-based subset of the same idea, tuned to
catch the one shape of "struct holds a context" that is an actual
correctness bug (stale cancellation/deadline/values silently persisting
across operations) rather than a style preference.

## Prior-art check

Two searches were run before building this package:

1. "golang context stored in struct field long-lived singleton detector" —
   surfaced `containedctx` itself (staticcheck/golangci-lint's
   any-struct-field check, the exact tool this package differentiates from
   above), general "don't store context in structs" blog posts and Go
   idiom guides, and generic `go vet`/staticcheck documentation. None of
   these evaluate whether the struct instance itself is long-lived —
   `containedctx` and every blog post repeating its advice treat the mere
   presence of the field as the violation.
2. "static analysis stale context cancellation cached struct golang" —
   surfaced runtime-only advice (context leak detection via pprof/trace,
   goroutine-leak detectors like `goleak` that catch a leaked goroutine
   *after* it happens, not a static source scan) and general context
   package documentation. Nothing static and source-level that
   distinguishes a long-lived struct's context field from a short-lived
   one's.

No existing static tool narrows the "context in a struct field" check by
struct lifetime. This is a genuine, confirmed gap — the closest existing
tool (`containedctx`) answers a related but coarser question ("is there a
context field here at all") where `ctxsquat` answers "is there a context
field here that will actually go stale because the struct holding it
sticks around."

## v0.1 detection design

Real `go/ast`/`go/parser` analysis — the file is parsed, never built or
executed.

1. **Locate context fields.** Every top-level `type X struct { ... }`
   declaration is inspected for a field (named or embedded) whose type is
   exactly `<import-name-for-"context">.Context`, resolving import aliases
   (`import ctxpkg "context"` is honored, not just the literal identifier
   `context`).
2. **Collect package-level `var` names** declared anywhere in the file —
   this is the "could this identifier plausibly be a long-lived global"
   set that later evidence checks test against.
3. **Look for outlives-scope evidence**, per struct type with a context
   field:
   - a package-level `var` declared with that struct's type (pointer or
     value), with or without an initializer — `var svc *Service` and
     `var svc = &Service{}` both count;
   - any assignment statement anywhere in the file whose right-hand side
     constructs an instance of the struct (a composite literal, optionally
     address-of) and whose left-hand side resolves to a package-level
     identifier — directly (`svc = &Service{...}`), through an index into
     a package-level map/slice (`sessions[id] = &Session{...}`, the
     cache/registry pattern), or onto a package-level singleton's field
     (`app.client = &Client{...}`).
4. **Look for derived-context calls.** For every method whose receiver is
   a struct type carrying a flagged context field, its body is scanned for
   `context.WithValue`/`WithCancel`/`WithTimeout`/`WithDeadline` calls
   whose first argument is `<receiver>.<contextField>`. When found, the
   finding message explicitly names the accumulation risk.
5. A struct with a context field but **no** outlives-scope evidence is
   never flagged — it's the short-lived, per-call helper shape this tool
   is specifically designed to leave alone.

## Named limitations (v0.1)

- **Single-file evidence collection.** If a constructor function returns
  `*Service` and a caller in a *different file* assigns that return value
  to a package-level var, this tool does not currently connect the two —
  it looks for the assignment and the composite literal within the same
  file's AST. Cross-file/cross-package call-graph resolution (via
  `go/packages` + `go/types`) would close this gap but adds a build-graph
  dependency this v0.1 intentionally avoids to stay a fast, zero-config,
  single-binary AST scan.
- **Composite-literal-only construction is recognized.** A struct
  instance built via a helper that isn't a literal composite expression
  (e.g. `reflect`-based construction, or `json.Unmarshal` into a
  pre-existing pointer) is not tracked.
- **No cross-function global escape analysis beyond direct assignment.**
  If a struct instance is passed into a third-party function that itself
  stores it somewhere long-lived (e.g. registered with an external
  scheduler library), that escape is invisible to a source-only, no-type-
  information scan.

These are the same category of honest, stated scope limits as this
workspace's other single-file AST scanners (see `spanvet`'s DETAILS.md for
its equivalent "thin wrapper handler" limitation) — a fast, dependency-free
CI gate, not a full whole-program analysis.
