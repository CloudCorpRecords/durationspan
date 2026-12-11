package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

var errUnknownTool = errors.New("unknown tool")

func strProp(d string) map[string]any { return map[string]any{"type": "string", "description": d} }

var styleProp = strProp("compact, long, clock, iso, ns, us, ms, seconds, minutes, hours, or days.")

var toolDefs = []map[string]any{
	{"name": "duration_parse", "description": "Parse a duration (1h30m, 2d4h, 01:30:00, P1DT4H30M) into nanoseconds and every format style.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{"duration": strProp("Duration text."), "style": styleProp}, "required": []string{"duration"}}},
	{"name": "duration_math", "description": "Add, subtract, or scale durations exactly; overflow is an error.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"operation": strProp("add, sub, or scale."), "a": strProp("First duration."),
			"b": strProp("Second duration, or the decimal factor for scale."), "style": styleProp,
		}, "required": []string{"operation", "a", "b"}}},
	{"name": "duration_shift", "description": "Add a duration to an RFC 3339 timestamp, keeping its UTC offset.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"timestamp": strProp("RFC 3339 timestamp."), "duration": strProp("Duration, may be negative."),
		}, "required": []string{"timestamp", "duration"}}},
	{"name": "duration_diff", "description": "Elapsed time from one RFC 3339 timestamp to another.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"a": strProp("Start timestamp."), "b": strProp("End timestamp."), "style": styleProp,
		}, "required": []string{"a", "b"}}},
}

func callTool(name string, raw json.RawMessage) (string, error) {
	var args struct {
		Duration  string `json:"duration"`
		Operation string `json:"operation"`
		A         string `json:"a"`
		B         string `json:"b"`
		Timestamp string `json:"timestamp"`
		Style     string `json:"style"`
	}
	_ = json.Unmarshal(raw, &args)
	render := func(ns int64) (string, error) {
		m := durationMap(ns)
		if args.Style != "" {
			v, err := Format(ns, args.Style)
			if err != nil {
				return "", err
			}
			m["formatted"] = v
		}
		b, _ := json.Marshal(m)
		return string(b), nil
	}
	switch name {
	case "duration_parse":
		ns, err := Parse(args.Duration)
		if err != nil {
			return "", err
		}
		return render(ns)
	case "duration_math":
		a, err := Parse(args.A)
		if err != nil {
			return "", err
		}
		var ns int64
		switch args.Operation {
		case "add", "sub":
			b, err := Parse(args.B)
			if err != nil {
				return "", err
			}
			if args.Operation == "add" {
				ns, err = Add(a, b)
			} else {
				ns, err = Sub(a, b)
			}
			if err != nil {
				return "", err
			}
		case "scale":
			ns, err = Scale(a, args.B)
			if err != nil {
				return "", err
			}
		default:
			return "", fmt.Errorf("unknown operation %q (want add, sub, or scale)", args.Operation)
		}
		return render(ns)
	case "duration_shift":
		ns, err := Parse(args.Duration)
		if err != nil {
			return "", err
		}
		out, err := Shift(args.Timestamp, ns)
		if err != nil {
			return "", err
		}
		b, _ := json.Marshal(map[string]any{"timestamp": out})
		return string(b), nil
	case "duration_diff":
		ns, err := Diff(args.A, args.B)
		if err != nil {
			return "", err
		}
		return render(ns)
	}
	return "", errUnknownTool
}
