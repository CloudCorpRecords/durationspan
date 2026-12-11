package main

import "testing"

const (
	sec = int64(1000000000)
	min = 60 * sec
	hr  = 60 * min
	day = 24 * hr
)

func TestParse(t *testing.T) {
	cases := map[string]int64{
		"0": 0, "0s": 0, "1ns": 1, "1us": 1000, "1µs": 1000, "500ms": sec / 2,
		"1h30m": hr + 30*min, "2d4h": 2*day + 4*hr, "1w": 7 * day,
		"1w2d3h4m5s": 7*day + 2*day + 3*hr + 4*min + 5*sec,
		"1.5h":       hr + 30*min, ".5s": sec / 2, "0.1s": sec / 10,
		"-45s": -45 * sec, "+45s": 45 * sec, " 1h 30m ": hr + 30*min,
		"1 hour 30 minutes": hr + 30*min, "2 days, 4 hrs": 2*day + 4*hr,
		"1 hour and 30 minutes": hr + 30*min,
		"90m":                   hr + 30*min, "1h15m15m": hr + 30*min, // repeats sum
		"01:30:00": hr + 30*min, "1:30": hr + 30*min, "28:00:00": 28 * hr,
		"00:00:01.500": sec + sec/2, "-01:00:00": -hr,
		"P1DT4H30M": day + 4*hr + 30*min, "PT15M": 15 * min, "P2W": 14 * day,
		"P1D": day, "PT0.5S": sec / 2, "PT1H30M": hr + 30*min, "-P1D": -day,
		"1.5ns":     2, // rounds half away from zero
		"1000000ns": 1000000, "2min": 2 * min, "3secs": 3 * sec,
		"106751d": 106751 * day,
	}
	for in, want := range cases {
		got, err := Parse(in)
		if err != nil || got != want {
			t.Errorf("Parse(%q)=%d,%v want %d", in, got, err, want)
		}
	}
}

func TestParseErrors(t *testing.T) {
	for _, in := range []string{"", " ", "h", "1", "1x", "1h30", "h30m", "1h banana",
		"1y", "1year", "2months", "1mo", "P1Y", "P1M", "P", "PT", "P1DT",
		"1:99:00", "1:2:3", "1:30:99", "1:30:00:00", "1.2.3h", "--1h",
		"999999999d", "99999999999999999999s", "1 h x"} {
		if _, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) should fail", in)
		}
	}
}

func TestFormat(t *testing.T) {
	cases := []struct {
		ns    int64
		style string
		want  string
	}{
		{0, "compact", "0s"}, {0, "long", "0 seconds"}, {0, "clock", "00:00:00"},
		{0, "iso", "PT0S"}, {0, "seconds", "0"},
		{day + 4*hr + 30*min, "compact", "1d4h30m"},
		{day + 4*hr + 30*min, "long", "1 day, 4 hours, 30 minutes"},
		{day + 4*hr + 30*min, "clock", "28:30:00"},
		{day + 4*hr + 30*min, "iso", "P1DT4H30M"},
		{2 * day, "iso", "P2D"}, {15 * min, "iso", "PT15M"},
		{sec + sec/2, "iso", "PT1.5S"}, {sec / 2, "iso", "PT0.5S"},
		{-45 * sec, "compact", "-45s"}, {-45 * sec, "iso", "-PT45S"},
		{-hr - 30*min, "clock", "-01:30:00"},
		{hr, "long", "1 hour"}, {2 * hr, "long", "2 hours"},
		{1500, "compact", "1us500ns"}, {1000000, "compact", "1ms"},
		{sec + 250000000, "clock", "00:00:01.25"},
		{90 * min, "seconds", "5400"}, {90 * min, "minutes", "90"},
		{90 * min, "hours", "1.5"}, {36 * hr, "days", "1.5"},
		{sec / 2, "ms", "500"}, {1500, "us", "1.5"}, {42, "ns", "42"},
		{min / 3, "seconds", "20"}, {7 * day, "compact", "7d"},
		{-sec / 2, "seconds", "-0.5"},
	}
	for _, c := range cases {
		got, err := Format(c.ns, c.style)
		if err != nil || got != c.want {
			t.Errorf("Format(%d,%s)=%q,%v want %q", c.ns, c.style, got, err, c.want)
		}
	}
	if _, err := Format(1, "fancy"); err == nil {
		t.Error("unknown style should fail")
	}
	// Every style that Parse accepts round-trips.
	for _, ns := range []int64{0, 1, 1500, sec + 1, day + 4*hr + 30*min + 5*sec + 250000000, -90 * min, 106751 * day} {
		for _, style := range []string{"compact", "clock", "iso"} {
			s, _ := Format(ns, style)
			back, err := Parse(s)
			if err != nil || back != ns {
				t.Errorf("round trip %d via %s %q = %d, %v", ns, style, s, back, err)
			}
		}
	}
}

func TestArithmetic(t *testing.T) {
	if ns, _ := Add(hr, 30*min); ns != 90*min {
		t.Errorf("add %d", ns)
	}
	if ns, _ := Sub(30*min, hr); ns != -30*min {
		t.Errorf("sub %d", ns)
	}
	if ns, _ := Scale(hr, "1.5"); ns != 90*min {
		t.Errorf("scale %d", ns)
	}
	if ns, _ := Scale(day, "0.25"); ns != 6*hr {
		t.Errorf("scale quarter %d", ns)
	}
	if ns, _ := Scale(hr, "-2"); ns != -2*hr {
		t.Errorf("scale negative %d", ns)
	}
	if ns, _ := Scale(3, "0.5"); ns != 2 {
		t.Errorf("scale rounding %d", ns)
	}
	big, _ := Parse("106751d")
	if _, err := Add(big, big); err == nil {
		t.Error("add overflow should fail")
	}
	if _, err := Sub(-big, big); err == nil {
		t.Error("sub overflow should fail")
	}
	if _, err := Scale(big, "10"); err == nil {
		t.Error("scale overflow should fail")
	}
	if _, err := Scale(hr, "lots"); err == nil {
		t.Error("bad factor should fail")
	}
}

func TestShiftAndDiff(t *testing.T) {
	cases := []struct{ ts, dur, want string }{
		{"2026-12-10T17:00:00Z", "1h30m", "2026-12-10T18:30:00Z"},
		{"2026-12-10T17:00:00Z", "-2d", "2026-12-08T17:00:00Z"},
		{"2026-12-31T23:00:00Z", "2h", "2027-01-01T01:00:00Z"},
		{"2028-02-28T12:00:00Z", "1d", "2028-02-29T12:00:00Z"}, // leap day
		{"2026-12-10T17:00:00-08:00", "1h", "2026-12-10T18:00:00-08:00"},
		{"2026-12-10T17:00:00.500Z", "500ms", "2026-12-10T17:00:01Z"},
		{"2026-12-10T17:00:00Z", "0s", "2026-12-10T17:00:00Z"},
	}
	for _, c := range cases {
		ns, _ := Parse(c.dur)
		got, err := Shift(c.ts, ns)
		if err != nil || got != c.want {
			t.Errorf("Shift(%s,%s)=%s,%v want %s", c.ts, c.dur, got, err, c.want)
		}
	}
	if _, err := Shift("tomorrow", 0); err == nil {
		t.Error("bad timestamp should fail")
	}
	ns, err := Diff("2026-12-10T17:00:00Z", "2026-12-12T18:30:00Z")
	if err != nil || ns != 2*day+hr+30*min {
		t.Errorf("diff = %d, %v", ns, err)
	}
	// Same instant in two offsets is zero.
	if ns, _ := Diff("2026-12-10T17:00:00-08:00", "2026-12-11T01:00:00Z"); ns != 0 {
		t.Errorf("offset diff = %d", ns)
	}
	if ns, _ := Diff("2026-12-10T00:00:00.750Z", "2026-12-10T00:00:01.250Z"); ns != sec/2 {
		t.Errorf("sub-second diff = %d", ns)
	}
	if ns, _ := Diff("2026-12-11T00:00:00Z", "2026-12-10T00:00:00Z"); ns != -day {
		t.Errorf("negative diff = %d", ns)
	}
	if _, err := Diff("1900-01-01T00:00:00Z", "2400-01-01T00:00:00Z"); err == nil {
		t.Error("500 year diff should fail, not saturate")
	}
	if _, err := Diff("x", "2026-12-10T00:00:00Z"); err == nil {
		t.Error("bad diff input should fail")
	}
}
