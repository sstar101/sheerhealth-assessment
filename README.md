# Sheer Health NDJSON Assignment

Single Go CLI that decodes base64-encoded NDJSON, parses insurance benefit records, aggregates by user (first name + last name + date of birth), and prints coverage summaries.

## Requirements

- [Go 1.22+](https://go.dev/dl/)

## Run

```bash
go run ./cmd/summary -input data/sample.b64
go run ./cmd/summary -input data/sample.b64 -format json
go run ./cmd/summary -input data/sample.b64 -as-of 2026-06-12
```

Use `-input -` to read base64 from stdin.

## Approach

1. **One pipeline** — base64 decode, NDJSON parse, aggregate, and output all happen in one Go command (no shell pre-decode step).
2. **Flexible parse layer** — field names and nesting vary across records; `internal/parse` normalizes many aliases (`firstName` / `first_name`, `coPay` / `copay`, nested `member` objects, etc.) into strict domain types.
3. **Composite user key** — users are keyed by normalized `(firstName, lastName, DOB)` as specified for this synthetic dataset.
4. **Money in cents** — deductibles and co-pays stored as `int64` cents internally to avoid float rounding.
5. **Computed remaining** — `remaining = max(0, yearlyDeductible - amountSpent)` is always derived in code rather than trusting upstream values.
6. **Resilient ingestion** — blank lines are skipped; malformed JSON lines are logged to stderr and processing continues.

## Current coverage logic

A coverage record is considered current when:

- `status` is active-like (`active`, `current`, `enrolled`) and the end date (if present) is not before the reference date (`-as-of`, default today), or
- end date is on or after the reference date even without an explicit active status.

Terminated/expired statuses with past end dates are treated as not current.

## Edge cases handled (sample data)

| Edge case | Handling |
|-----------|----------|
| Mixed field naming (`firstName` vs `first_name`) | Central alias lookup in parse helpers |
| DOB format variants (`YYYY-MM-DD`, `MM/DD/YYYY`) | Normalized to `YYYY-MM-DD` for keying |
| Money as float, int, or `"$1,500.00"` strings | Parsed to cents |
| Co-insurance as `0.2`, `20`, or `"20%"` | Normalized to decimal fraction |
| Multiple NDJSON lines per user | Aggregated by `UserKey`; benefits merged by service type |
| Split coverage/benefit rows (Alice Nguyen) | Coverage from one line, benefits from another |
| Expired coverage (John Smith) | `HasCoverage: false` |
| Missing Individual or Family tier | Shown as `N/A` in text output |
| Malformed JSON line | Logged warning, other lines still processed |
| Source `remaining` field present | Ignored; remaining is always recomputed |

## Project layout

```
cmd/summary/main.go          CLI entrypoint
internal/decode/             base64 + NDJSON line extraction
internal/model/              domain types
internal/parse/              schema-adaptive JSON mapping
internal/aggregate/          merge records by user
internal/summarize/          compute remaining, sort services
internal/output/             text and JSON rendering
data/sample.b64              base64-encoded NDJSON input
```

## Tests

```bash
go test ./...
```

## Trade-offs

- **Log-and-continue vs fail-fast:** malformed lines warn and skip — realistic for production ingestion pipelines.
- **Flexible map parsing vs strict structs:** slightly more code upfront, but handles intentionally vague/messy assignment data without rewriting summary logic.
- **Merge strategy:** later non-zero spent amounts and benefit fields win when duplicate service types appear for the same user.

## Replacing sample data

When you receive the official Sheer Health sample file, replace `data/sample.b64` and run:

```bash
go run ./cmd/summary -input data/sample.b64 -format text
```

If field paths differ from the synthetic sample, update mappings in `internal/parse/parse.go` and `internal/parse/helpers.go`.
