# BUILD - durationspan (Go)

Date: 2026-12-10. Lane C of the dependencies resume (Rene directives
2026-12-06, resumed 2026-12-10). Catalog spec: go-shell catalog,
durationspan. Layout modeled on the proven cronnext staged tool.

## What it does

Duration arithmetic in exact int64 nanoseconds. Compound, long-name, clock, and ISO 8601 parsing; compact, long, clock, iso, and numeric styles; add, subtract, exact decimal scale; RFC 3339 shift keeping offset; timestamp diff that errors past range instead of saturating. Months and years rejected as unfixed.

Fleet shape: one binary, CLI + MCP stdio server over the same logic
(tools: duration_parse, duration_math, duration_shift, duration_diff). Go standard library only, zero external module
dependencies, no network access, deterministic explicit inputs.

## Gates (run 2026-12-10, clean go1.23.4 at ~/workspace/tools/go-clean)

```
$ gofmt -l .        (no output)
$ go vet ./...      (clean)
$ go test ./... -v -count=1
PASS
ok  github.com/CloudCorpRecords/durationspan
```

5 test functions, all passing (about 120 asserted cases): 35 parses, 24 parse errors, 30 formats plus style round trips, arithmetic and overflow, shift/diff including leap day and offsets.

CLI and MCP smoke (verified live, initialize + tools/list + tools/call
+ unknown-tool error over stdio): parse 1d4h30m -> 102600000000000 ns, P1DT4H30M; shift -08:00 by 2d4h keeps offset; MCP duration_math 1h30m + P1DT30M -> 1d2h.

Dedupe before build: name absent from mcp-rebuild-100/NAMES.json and
from the hold list; GitHub repo existence checked through the API at
publish time and recorded in the lane ledger.

## Files

- go.mod - module github.com/CloudCorpRecords/durationspan, go 1.23
- duration.go - core logic
- main.go - CLI
- tools.go - MCP tool definitions and dispatch
- mcp.go - MCP stdio transport (JSON-RPC 2.0, stdlib only)
- duration_test.go - unit tests
- README.md, LICENSE (MIT), server.json (io.github.CloudCorpRecords/durationspan)
- BUILD.md - this record
