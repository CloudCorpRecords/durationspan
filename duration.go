// Duration parsing, formatting, and arithmetic.
//
// Durations are exact nanosecond counts. A week is 7 days and a day is
// 24 hours, always: months and years are rejected because they have no
// fixed length, and timestamp shifting is absolute time, so a shift
// across a daylight-saving change keeps the elapsed time exact rather
// than the wall-clock reading. Range is about 292 years either way
// (int64 nanoseconds); overflow is an error, never a wrap.
package main

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const serverName = "durationspan"

const (
	nsPerUS  = 1000
	nsPerMS  = 1000 * nsPerUS
	nsPerSec = 1000 * nsPerMS
	nsPerMin = 60 * nsPerSec
	nsPerHr  = 60 * nsPerMin
	nsPerDay = 24 * nsPerHr
)

var units = map[string]int64{
	"ns": 1, "nanosecond": 1, "nanoseconds": 1,
	"us": nsPerUS, "µs": nsPerUS, "μs": nsPerUS, "microsecond": nsPerUS, "microseconds": nsPerUS,
	"ms": nsPerMS, "millisecond": nsPerMS, "milliseconds": nsPerMS,
	"s": nsPerSec, "sec": nsPerSec, "secs": nsPerSec, "second": nsPerSec, "seconds": nsPerSec,
	"m": nsPerMin, "min": nsPerMin, "mins": nsPerMin, "minute": nsPerMin, "minutes": nsPerMin,
	"h": nsPerHr, "hr": nsPerHr, "hrs": nsPerHr, "hour": nsPerHr, "hours": nsPerHr,
	"d": nsPerDay, "day": nsPerDay, "days": nsPerDay,
	"w": 7 * nsPerDay, "week": 7 * nsPerDay, "weeks": 7 * nsPerDay,
}

var (
	termRE  = regexp.MustCompile(`^(\d+(?:\.\d+)?|\.\d+)\s*([a-zµμ]+)`)
	clockRE = regexp.MustCompile(`^(\d+):([0-5]\d)(?::([0-5]\d)(?:\.(\d{1,9}))?)?$`)
	isoRE   = regexp.MustCompile(`^P(?:(\d+(?:\.\d+)?)W|(?:(\d+(?:\.\d+)?)D)?(?:T(?:(\d+(?:\.\d+)?)H)?(?:(\d+(?:\.\d+)?)M)?(?:(\d+(?:\.\d+)?)S)?)?)$`)
)

// Parse reads a duration in any of these shapes:
//
//	1h30m  2d4h  1.5h  500ms  -45s  1w2d3h4m5s
//	1 hour 30 minutes   2 days, 4 hrs
//	01:30:00  90:00 (minutes:seconds is NOT assumed; clock is H:MM[:SS])
//	P1DT4H30M  PT15M  P2W   (ISO 8601, fixed-length units only)
//	0
//
// Repeated units sum. A leading sign applies to the whole duration.
func Parse(s string) (int64, error) {
	orig := s
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty duration")
	}
	sign := int64(1)
	if s[0] == '-' || s[0] == '+' {
		if s[0] == '-' {
			sign = -1
		}
		s = strings.TrimSpace(s[1:])
	}
	if s == "0" {
		return 0, nil
	}
	var total *big.Rat
	var err error
	switch {
	case strings.HasPrefix(strings.ToUpper(s), "P"):
		total, err = parseISO(strings.ToUpper(s))
	case clockRE.MatchString(s):
		total, err = parseClock(s)
	case strings.Contains(s, ":"):
		return 0, fmt.Errorf("invalid clock duration %q (want H:MM or H:MM:SS)", orig)
	default:
		total, err = parseCompound(strings.ToLower(s))
	}
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q: %w", orig, err)
	}
	if sign < 0 {
		total.Neg(total)
	}
	return ratToNS(total, orig)
}

func ratToNS(r *big.Rat, orig string) (int64, error) {
	if !r.IsInt() {
		// Sub-nanosecond input such as 0.1ns: round half away from zero
		// is friendlier than refusing, and it is documented.
		f := new(big.Float).SetRat(r)
		neg := f.Sign() < 0
		if neg {
			f.Neg(f)
		}
		f.Add(f, big.NewFloat(0.5))
		i, _ := f.Int(nil)
		if neg {
			i.Neg(i)
		}
		r = new(big.Rat).SetInt(i)
	}
	n := r.Num()
	if !n.IsInt64() {
		return 0, fmt.Errorf("duration %q overflows int64 nanoseconds (about 292 years)", orig)
	}
	return n.Int64(), nil
}

func addTerm(total *big.Rat, number string, unitNS int64) error {
	r, ok := new(big.Rat).SetString(number)
	if !ok {
		return fmt.Errorf("bad number %q", number)
	}
	r.Mul(r, new(big.Rat).SetInt64(unitNS))
	total.Add(total, r)
	return nil
}

func parseCompound(s string) (*big.Rat, error) {
	total := new(big.Rat)
	rest := strings.TrimSpace(strings.ReplaceAll(s, ",", " "))
	rest = strings.ReplaceAll(rest, " and ", " ")
	if rest == "" {
		return nil, fmt.Errorf("nothing to parse")
	}
	for rest != "" {
		m := termRE.FindStringSubmatch(rest)
		if m == nil {
			return nil, fmt.Errorf("cannot parse %q (want terms like 1h, 30m, 500ms)", rest)
		}
		unit, ok := units[m[2]]
		if !ok {
			if m[2] == "y" || strings.HasPrefix(m[2], "year") || strings.HasPrefix(m[2], "month") || m[2] == "mo" {
				return nil, fmt.Errorf("unit %q has no fixed length; use days or weeks", m[2])
			}
			return nil, fmt.Errorf("unknown unit %q", m[2])
		}
		if err := addTerm(total, m[1], unit); err != nil {
			return nil, err
		}
		rest = strings.TrimSpace(rest[len(m[0]):])
	}
	return total, nil
}

func parseClock(s string) (*big.Rat, error) {
	m := clockRE.FindStringSubmatch(s)
	total := new(big.Rat)
	_ = addTerm(total, m[1], nsPerHr)
	_ = addTerm(total, m[2], nsPerMin)
	if m[3] != "" {
		_ = addTerm(total, m[3], nsPerSec)
	}
	if m[4] != "" {
		frac := m[4] + strings.Repeat("0", 9-len(m[4]))
		_ = addTerm(total, frac, 1)
	}
	return total, nil
}

func parseISO(s string) (*big.Rat, error) {
	m := isoRE.FindStringSubmatch(s)
	if m == nil || s == "P" || strings.HasSuffix(s, "T") {
		return nil, fmt.Errorf("bad ISO 8601 duration (fixed units only: P2W, P1DT4H30M, PT15M; years and months have no fixed length)")
	}
	total := new(big.Rat)
	parts := []struct {
		num  string
		unit int64
	}{{m[1], 7 * nsPerDay}, {m[2], nsPerDay}, {m[3], nsPerHr}, {m[4], nsPerMin}, {m[5], nsPerSec}}
	seen := false
	for _, p := range parts {
		if p.num != "" {
			seen = true
			if err := addTerm(total, p.num, p.unit); err != nil {
				return nil, err
			}
		}
	}
	if !seen {
		return nil, fmt.Errorf("ISO 8601 duration has no components")
	}
	return total, nil
}

// --- Formatting -----------------------------------------------------------

type part struct {
	n    int64
	unit string
	long string
}

func decompose(ns int64) (neg bool, parts []part) {
	if ns < 0 {
		neg = true
		ns = -ns
	}
	steps := []struct {
		size int64
		unit string
		long string
	}{
		{nsPerDay, "d", "day"}, {nsPerHr, "h", "hour"}, {nsPerMin, "m", "minute"},
		{nsPerSec, "s", "second"}, {nsPerMS, "ms", "millisecond"},
		{nsPerUS, "us", "microsecond"}, {1, "ns", "nanosecond"},
	}
	for _, st := range steps {
		if n := ns / st.size; n > 0 {
			parts = append(parts, part{n, st.unit, st.long})
			ns -= n * st.size
		}
	}
	return neg, parts
}

// Format renders ns in one style: compact (1d4h30m), long (1 day, 4 hours,
// 30 minutes), clock (28:30:00, total hours), iso (P1DT4H30M), or a plain
// number of ns, us, ms, seconds, minutes, hours, or days.
func Format(ns int64, style string) (string, error) {
	switch style {
	case "", "compact":
		neg, parts := decompose(ns)
		if len(parts) == 0 {
			return "0s", nil
		}
		var b strings.Builder
		if neg {
			b.WriteByte('-')
		}
		for _, p := range parts {
			fmt.Fprintf(&b, "%d%s", p.n, p.unit)
		}
		return b.String(), nil
	case "long":
		neg, parts := decompose(ns)
		if len(parts) == 0 {
			return "0 seconds", nil
		}
		strs := make([]string, len(parts))
		for i, p := range parts {
			word := p.long
			if p.n != 1 {
				word += "s"
			}
			strs[i] = fmt.Sprintf("%d %s", p.n, word)
		}
		s := strings.Join(strs, ", ")
		if neg {
			s = "-" + s
		}
		return s, nil
	case "clock":
		neg := ns < 0
		if neg {
			ns = -ns
		}
		h := ns / nsPerHr
		ns %= nsPerHr
		m := ns / nsPerMin
		ns %= nsPerMin
		sec := ns / nsPerSec
		frac := ns % nsPerSec
		s := fmt.Sprintf("%02d:%02d:%02d", h, m, sec)
		if frac > 0 {
			s += strings.TrimRight(fmt.Sprintf(".%09d", frac), "0")
		}
		if neg {
			s = "-" + s
		}
		return s, nil
	case "iso":
		neg, parts := decompose(ns)
		if len(parts) == 0 {
			return "PT0S", nil
		}
		var date, clock strings.Builder
		// Sub-second parts fold into a fractional seconds term.
		var subNS int64
		var secs int64
		for _, p := range parts {
			switch p.unit {
			case "d":
				fmt.Fprintf(&date, "%dD", p.n)
			case "h":
				fmt.Fprintf(&clock, "%dH", p.n)
			case "m":
				fmt.Fprintf(&clock, "%dM", p.n)
			case "s":
				secs = p.n
			case "ms":
				subNS += p.n * nsPerMS
			case "us":
				subNS += p.n * nsPerUS
			case "ns":
				subNS += p.n
			}
		}
		if secs > 0 || subNS > 0 {
			if subNS > 0 {
				frac := strings.TrimRight(fmt.Sprintf("%09d", subNS), "0")
				fmt.Fprintf(&clock, "%d.%sS", secs, frac)
			} else {
				fmt.Fprintf(&clock, "%dS", secs)
			}
		}
		s := "P" + date.String()
		if clock.Len() > 0 {
			s += "T" + clock.String()
		}
		if neg {
			s = "-" + s
		}
		return s, nil
	case "ns", "us", "ms", "seconds", "minutes", "hours", "days":
		sizes := map[string]int64{"ns": 1, "us": nsPerUS, "ms": nsPerMS,
			"seconds": nsPerSec, "minutes": nsPerMin, "hours": nsPerHr, "days": nsPerDay}
		return decimal(ns, sizes[style]), nil
	}
	return "", fmt.Errorf("unknown style %q (want compact, long, clock, iso, ns, us, ms, seconds, minutes, hours, or days)", style)
}

// decimal renders ns/size exactly, trimming trailing zeroes. Sizes all
// divide a power of ten times 6, so minutes and up can repeat; those are
// given to 9 fractional digits and trimmed, which is exact for any whole
// nanosecond input at second scale and stated in the README for larger.
func decimal(ns, size int64) string {
	if size == 1 {
		return strconv.FormatInt(ns, 10)
	}
	r := new(big.Rat).SetFrac64(ns, size)
	s := r.FloatString(12)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" {
		s = "0"
	}
	return s
}

// --- Arithmetic -----------------------------------------------------------

func Add(a, b int64) (int64, error) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, fmt.Errorf("duration overflow")
	}
	return a + b, nil
}

func Sub(a, b int64) (int64, error) {
	if (b < 0 && a > math.MaxInt64+b) || (b > 0 && a < math.MinInt64+b) {
		return 0, fmt.Errorf("duration overflow")
	}
	return a - b, nil
}

// Scale multiplies by an exact decimal factor such as "1.5" or "0.25".
func Scale(ns int64, factor string) (int64, error) {
	r, ok := new(big.Rat).SetString(strings.TrimSpace(factor))
	if !ok {
		return 0, fmt.Errorf("bad factor %q", factor)
	}
	r.Mul(r, new(big.Rat).SetInt64(ns))
	return ratToNS(r, factor)
}

// Shift adds a duration to an RFC 3339 timestamp, keeping its UTC offset.
// The shift is absolute elapsed time.
func Shift(timestamp string, ns int64) (string, error) {
	t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(timestamp))
	if err != nil {
		return "", fmt.Errorf("timestamp must be RFC 3339: %w", err)
	}
	return t.Add(time.Duration(ns)).Format(time.RFC3339Nano), nil
}

// Diff returns b minus a in nanoseconds, erroring past the int64 range
// instead of saturating the way time.Time.Sub does.
func Diff(a, b string) (int64, error) {
	ta, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(a))
	if err != nil {
		return 0, fmt.Errorf("first timestamp must be RFC 3339: %w", err)
	}
	tb, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(b))
	if err != nil {
		return 0, fmt.Errorf("second timestamp must be RFC 3339: %w", err)
	}
	// Seconds first, so the range check is honest.
	secs := tb.Unix() - ta.Unix()
	if secs > math.MaxInt64/nsPerSec || secs < math.MinInt64/nsPerSec {
		return 0, fmt.Errorf("timestamps are more than about 292 years apart")
	}
	return secs*nsPerSec + int64(tb.Nanosecond()-ta.Nanosecond()), nil
}
