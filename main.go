// durationspan: duration arithmetic.
//
// Usage:
//
//	durationspan parse <duration> [--json]
//	durationspan format <duration> [--style compact|long|clock|iso|seconds|...]
//	durationspan add <a> <b> [--style ...]
//	durationspan sub <a> <b> [--style ...]
//	durationspan scale <duration> <factor> [--style ...]
//	durationspan shift <RFC3339 timestamp> <duration>
//	durationspan diff <RFC3339 a> <RFC3339 b> [--style ...]
//	durationspan mcp
//
// Durations: 1h30m, 2d4h, 1.5h, "1 hour 30 minutes", 01:30:00, P1DT4H30M.
// Timestamps are explicit inputs, so every result is deterministic.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "durationspan:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `durationspan - duration arithmetic

Commands:
  parse <duration> [--json]     Show nanoseconds and every style.
  format <duration> [--style S] One style: compact, long, clock, iso,
                                ns, us, ms, seconds, minutes, hours, days.
  add <a> <b> [--style S]       a + b.
  sub <a> <b> [--style S]       a - b (may be negative).
  scale <duration> <factor>     Multiply by an exact decimal, e.g. 1.5.
  shift <timestamp> <duration>  RFC 3339 timestamp plus a duration,
                                offset kept, elapsed time exact.
  diff <a> <b> [--style S]      b - a for two RFC 3339 timestamps.
  mcp                           Serve the same operations over MCP stdio.

Durations: 1h30m, 2d4h, 1w, 1.5h, 500ms, -45s, "1 hour 30 minutes",
01:30:00 (H:MM:SS), P1DT4H30M. A day is 24 hours and a week 7 days;
months and years are rejected because they have no fixed length.
`)
}

// splitStyle pulls --style/--json out wherever they sit, since durations
// can start with a minus sign and would confuse the flag package.
func splitStyle(args []string) (pos []string, style string, asJSON bool, err error) {
	style = "compact"
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--style" || args[i] == "-style":
			if i+1 >= len(args) {
				return nil, "", false, fmt.Errorf("--style needs a value")
			}
			i++
			style = args[i]
		case strings.HasPrefix(args[i], "--style="):
			style = strings.TrimPrefix(args[i], "--style=")
		case args[i] == "--json":
			asJSON = true
		default:
			pos = append(pos, args[i])
		}
	}
	return pos, style, asJSON, nil
}

func durationMap(ns int64) map[string]any {
	m := map[string]any{"nanoseconds": ns}
	for _, s := range []string{"compact", "long", "clock", "iso", "seconds"} {
		v, _ := Format(ns, s)
		m[s] = v
	}
	return m
}

func printNS(ns int64, style string, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(durationMap(ns))
	}
	s, err := Format(ns, style)
	if err != nil {
		return err
	}
	fmt.Println(s)
	return nil
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return fmt.Errorf("no command given")
	}
	cmd := args[0]
	if cmd == "mcp" {
		return serveMCP()
	}
	if cmd == "-h" || cmd == "--help" || cmd == "help" {
		usage()
		return nil
	}
	pos, style, asJSON, err := splitStyle(args[1:])
	if err != nil {
		return err
	}
	need := func(n int) error {
		if len(pos) != n {
			return fmt.Errorf("%s needs %d argument(s), got %d", cmd, n, len(pos))
		}
		return nil
	}
	switch cmd {
	case "parse":
		if len(pos) == 0 {
			return fmt.Errorf("parse needs a duration")
		}
		ns, err := Parse(strings.Join(pos, " "))
		if err != nil {
			return err
		}
		if asJSON {
			return printNS(ns, style, true)
		}
		m := durationMap(ns)
		fmt.Printf("nanoseconds: %d\ncompact: %s\nlong: %s\nclock: %s\niso: %s\nseconds: %s\n",
			ns, m["compact"], m["long"], m["clock"], m["iso"], m["seconds"])
		return nil
	case "format":
		if len(pos) == 0 {
			return fmt.Errorf("format needs a duration")
		}
		ns, err := Parse(strings.Join(pos, " "))
		if err != nil {
			return err
		}
		return printNS(ns, style, asJSON)
	case "add", "sub":
		if err := need(2); err != nil {
			return err
		}
		a, err := Parse(pos[0])
		if err != nil {
			return err
		}
		b, err := Parse(pos[1])
		if err != nil {
			return err
		}
		var ns int64
		if cmd == "add" {
			ns, err = Add(a, b)
		} else {
			ns, err = Sub(a, b)
		}
		if err != nil {
			return err
		}
		return printNS(ns, style, asJSON)
	case "scale":
		if err := need(2); err != nil {
			return err
		}
		ns, err := Parse(pos[0])
		if err != nil {
			return err
		}
		ns, err = Scale(ns, pos[1])
		if err != nil {
			return err
		}
		return printNS(ns, style, asJSON)
	case "shift":
		if err := need(2); err != nil {
			return err
		}
		ns, err := Parse(pos[1])
		if err != nil {
			return err
		}
		out, err := Shift(pos[0], ns)
		if err != nil {
			return err
		}
		fmt.Println(out)
		return nil
	case "diff":
		if err := need(2); err != nil {
			return err
		}
		ns, err := Diff(pos[0], pos[1])
		if err != nil {
			return err
		}
		return printNS(ns, style, asJSON)
	default:
		usage()
		return fmt.Errorf("unknown command %q", cmd)
	}
}
