# Usage

```sh
ctxsquat check <file-or-dir> [--json]
```

## Checking a single file

```sh
ctxsquat check internal/client/client.go
```

## Checking a whole tree

```sh
ctxsquat check .
```

`ctxsquat` walks the directory recursively, analyzing every non-test `.go`
file. It skips `_test.go`, and the directories `.git`, `node_modules`,
`vendor`, and `testdata`.

## JSON output for CI

```sh
ctxsquat check . --json
```

```json
[
  {
    "code": "CTX001",
    "severity": "blocker",
    "message": "struct \"APIClient\" stores a context.Context in field \"ctx\", and it is declared as a package-level var (a singleton by construction) — the stored context (and its Done()/deadline) will silently keep reflecting whichever operation first created it, not whatever operation is running when this struct is next used; APIClient also derives new contexts (context.With*) from this stale field, so each derived context accumulates ancestor state from an operation that may already be finished or canceled",
    "file": "examples/cached_client_bug.go",
    "line": 11,
    "object": "type APIClient struct field ctx"
  }
]
```

## Suppressing a finding

Inline, on the field's own source line:

```go
type Cache struct {
	ctx context.Context // ctxsquat:ignore
}
```

Or via a `.ctxsquatignore` file placed next to the file/directory you scan
(looked up as `<scanned-dir-or-file's-dir>/.ctxsquatignore`):

```
# .ctxsquatignore
# path:line — line is the flagged field's own line
internal/cache/cache.go:14
```

## Exit codes

| Code | Meaning |
| ---- | ------- |
| `0`  | No findings. |
| `1`  | At least one `CTX001` finding. |
| `2`  | Usage error: bad path, no recognized `.go` files found, or an I/O error. |

## Example CI step

```yaml
- name: Check for long-lived context.Context struct fields
  run: |
    go install github.com/jay-tank/ctxsquat@latest
    ctxsquat check .
```

## What's flagged and what isn't

See [`../DETAILS.md`](../DETAILS.md) for the full detection design and
its differentiation from `go vet`'s `containedctx`-style checks — most
importantly, that a short-lived struct built and used inside a single
function call is never flagged, only a struct with concrete evidence of
outliving the operation that created its stored context.
