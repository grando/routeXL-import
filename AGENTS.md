# AGENTS.md

## Commands
- **Test all packages:** `go test ./...`
- **Test a single named test:** `go test ./... -run ^TestName$`
- **Build:** `go build ./...`
- **Vet:** `go vet ./...`

## Architecture
- **Module:** `github.com/grando/routeXL-import`, Go 1.22
- **Single public package** `routexlimport` (root). Internal parser lives in `internal/parser`.
- **Tests** are in `routexlimport_test` (external test package), importing the root package + `internal/parser` + `testdata/golden`.

## Template syntax
- `{{field}}` — placeholder, replaced with value from row data
- `{{#field}}...{{/field}}` — optional block, rendered only when field is "present" (truthy)
- `\{{` and `\}}` — literal `{{` / `}}`, emitted as separate `TextNode`s
- **Nested optional blocks are not supported** — parser returns error

## Wrapper detection (template-context aware)
The parser runs a post-parse `detectWrappers()` pass. When a `PlaceholderNode` has adjacent `TextNode`s, the last non-whitespace char of the preceding text and first non-whitespace char of the following text are checked against known wrapper pairs:

| Wrapper | Chars | Context |
|---------|-------|---------|
| `@...@` | `@`   | Name |
| `(...)` | `()`  | ServiceTime |
| `{...}` | `{}`  | Comment |
| `^...^` | `^`   | Demand |
| `*...*` | `*`   | Heading |

The wrapper context drives basic sanitization (removes only that wrapper's delimiter) and validation.

## Sanitization
- **Basic:** removes only the delimiters relevant to the detected wrapper context, then collapses spaces.
- **Strict:** replaces ALL RouteXL delimiters (`@(){}^*<>\n\r\t`) with spaces, then collapses spaces + strips non-printable control chars. Uses `replaceDelimitersWithSpace()` (NOT `removeChars()`) — this ensures tokens separated solely by delimiters don't concatenate.
- `removeChars()` is still used for per-context basic sanitization only.

## Validation
- Coordinate pairs are detected by adjacent placeholders separated by `,` where fields contain "lat"/"lng" or "lon". Coordinates require ≥4 decimal places in strict mode.
- Time window pairs are detected by `>>` separator. Times are HH:MM; in strict mode due must be ≥ ready (unless `AllowOvernightTimeWindow`).
- Service time must be non-negative integer.
- Heading must be 0-360 (float, inclusive).

## truthiness rules (`isPresent`)
- Boolean `false` → not present
- Numeric 0 (int/float) → **present** (0 is a valid value)
- Empty string / nil → not present
- Missing field → not present

## Warning cap
- Warning slice is capped at 1000 entries (checked before each append in `addWarning` and inline in `sanitizeValue`).

## Key gotchas
- `formatDemand()` is defined in `helpers.go` but called from `render.go` — they're in the same package so this is fine.
- Helper functions (Name, ServiceTime, etc.) use `RowIndex: -1` since they don't operate on rows.
- `convertDecimal(s, from, to)` replaces one decimal separator char with another — used by both `formatDemand` and the `Demand` helper.
- `joinedError.Unwrap()` returns `[]error` (multi-error unwrap).
