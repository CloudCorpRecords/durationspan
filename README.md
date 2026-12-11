# durationspan

Duration arithmetic with exact nanoseconds: parse compound, clock, and
ISO 8601 durations, format in any of eleven styles, add, subtract, and
scale, shift RFC 3339 timestamps, and diff two timestamps. Pure local
computation, Go standard library only, no network access.

Part of the CloudCorpRecords fleet: one binary that works as a CLI and
as an MCP server over the same logic.

## Install

```
go install github.com/CloudCorpRecords/durationspan@v0.1.0
```

## CLI

```
durationspan parse 1d4h30m
# nanoseconds: 102600000000000
# compact: 1d4h30m
# long: 1 day, 4 hours, 30 minutes
# clock: 28:30:00
# iso: P1DT4H30M
# seconds: 102600

durationspan add 1h30m 45m                        # 2h15m
durationspan sub 30m 1h                           # -30m
durationspan scale 1h30m 1.5                      # 2h15m
durationspan format 90m --style hours             # 1.5
durationspan shift 2026-12-10T17:00:00-08:00 2d4h
# 2026-12-12T21:00:00-08:00
durationspan diff 2026-12-10T17:00:00Z 2026-12-12T18:30:00Z --style long
# 2 days, 1 hour, 30 minutes
```

## What parses

`1h30m`, `2d4h`, `1w2d3h4m5s`, `1.5h`, `500ms`, `-45s`,
`1 hour 30 minutes`, `2 days, 4 hrs`, clock form `01:30:00` or `1:30`
(always hours first, never minutes:seconds), and ISO 8601 `P1DT4H30M`,
`PT15M`, `P2W`. Repeated units sum. Units run from nanoseconds to
weeks, with long names and the usual abbreviations.

## Rules, stated plainly

- A day is 24 hours and a week is 7 days, always. Months and years are
  rejected because they have no fixed length; use days or weeks.
- Timestamp shifting is absolute elapsed time and keeps the input UTC
  offset, so a shift across a daylight-saving change keeps the elapsed
  time exact rather than the wall-clock reading.
- Everything is int64 nanoseconds, about 292 years either way.
  Overflow in parsing, adding, scaling, or diffing is an error, never
  a wrap and never a silent saturation.
- Sub-nanosecond input (`1.5ns`) rounds half away from zero.
- Numeric styles (`seconds`, `minutes`, `hours`, `days`, `ms`, `us`)
  print up to 12 fractional digits, trimmed; compact, clock, and iso
  output always parses back to the exact same duration.

## MCP

`durationspan mcp` serves `duration_parse`, `duration_math`,
`duration_shift`, and `duration_diff` over stdio.

## Build and test

```
go build ./...
go test ./...
```

## License

MIT
