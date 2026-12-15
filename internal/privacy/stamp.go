package privacy

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Stamp is an instant recorded to the second.
//
// The breach register turns on timestamps: when the organisation knew, when
// the seventy-two hours run out, when the record itself was written. Those are
// legally significant, so they are kept to the second with their offset, in
// RFC 3339, and compared exactly rather than through a floating-point duration.
//
// A Stamp is immutable once it is inside a register entry. Nothing in this
// package rewrites one.
type Stamp struct {
	t time.Time
}

// Now is the current instant, truncated to the second. Every RecordedAt in
// this package comes from here and never from a request body: a record of when
// something was written is worth nothing if the thing being recorded can
// choose the time.
func Now() Stamp { return Stamp{t: time.Now().Truncate(time.Second)} }

// NewStamp builds a Stamp from a time.Time, used by the tests and by the
// seventy-two hour arithmetic.
func NewStamp(t time.Time) Stamp { return Stamp{t: t.Truncate(time.Second)} }

// Zero reports whether the stamp was never set.
func (s Stamp) Zero() bool { return s.t.IsZero() }

// Time is the instant itself.
func (s Stamp) Time() time.Time { return s.t }

// String is the RFC 3339 form, which is what is stored and what is shown.
func (s Stamp) String() string {
	if s.Zero() {
		return ""
	}
	return s.t.Format(time.RFC3339)
}

// Before, After and Equal compare two instants.
func (s Stamp) Before(other Stamp) bool { return s.t.Before(other.t) }
func (s Stamp) After(other Stamp) bool  { return s.t.After(other.t) }
func (s Stamp) Equal(other Stamp) bool  { return s.t.Equal(other.t) }

// Add returns the instant d later.
func (s Stamp) Add(d time.Duration) Stamp { return Stamp{t: s.t.Add(d)} }

// AddDays returns the instant n calendar days later, keeping the time of day
// across a daylight-saving change. The Philippines does not observe one, but
// the tool must not produce an hour's error for a BPO whose registered office
// is somewhere that does.
func (s Stamp) AddDays(n int) Stamp { return Stamp{t: s.t.AddDate(0, 0, n)} }

// Sub is how long this instant is after other.
func (s Stamp) Sub(other Stamp) time.Duration { return s.t.Sub(other.t) }

// Day is the calendar date, used for grouping the annual report by year.
func (s Stamp) Day() string {
	if s.Zero() {
		return ""
	}
	return s.t.Format("2006-01-02")
}

// Year is the calendar year, for the annual security incident report.
func (s Stamp) Year() int {
	if s.Zero() {
		return 0
	}
	return s.t.Year()
}

// stampLayouts are the forms a stamp is accepted in. RFC 3339 is what the tool
// writes and what a browser sends with an offset; the two bare forms are what
// an HTML datetime-local and date input send, and they are read in the
// machine's own location, which is the one the person filling the form is in.
var stampLayouts = []string{
	time.RFC3339,
	"2006-01-02T15:04:05",
	"2006-01-02T15:04",
	"2006-01-02 15:04:05",
	"2006-01-02 15:04",
	"2006-01-02",
}

// ParseStamp reads a timestamp. An empty string is the zero Stamp and not an
// error: plenty of fields are legitimately not filled in yet.
func ParseStamp(raw string) (Stamp, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return Stamp{}, nil
	}
	for _, layout := range stampLayouts {
		parsed, err := time.ParseInLocation(layout, trimmed, time.Local)
		if err == nil {
			return Stamp{t: parsed.Truncate(time.Second)}, nil
		}
	}
	return Stamp{}, fmt.Errorf("%q is not a date and time this tool can read — use 2026-01-31T14:05 or 2026-01-31", trimmed)
}

// MustParseStamp is for the tests and for the shipped examples.
func MustParseStamp(raw string) Stamp {
	parsed, err := ParseStamp(raw)
	if err != nil {
		panic(err)
	}
	return parsed
}

// MarshalJSON writes the RFC 3339 form, or null when the stamp was never set,
// so a half-filled record round-trips through the data file unchanged.
func (s Stamp) MarshalJSON() ([]byte, error) {
	if s.Zero() {
		return []byte("null"), nil
	}
	return []byte(`"` + s.t.Format(time.RFC3339) + `"`), nil
}

// UnmarshalJSON reads any of the accepted forms, so a data file hand-edited to
// say 2026-01-31 still loads.
func (s *Stamp) UnmarshalJSON(raw []byte) error {
	text := strings.TrimSpace(string(raw))
	if text == "null" || text == `""` {
		*s = Stamp{}
		return nil
	}
	if len(text) < 2 || text[0] != '"' || text[len(text)-1] != '"' {
		return errors.New("a timestamp must be a JSON string")
	}
	parsed, err := ParseStamp(text[1 : len(text)-1])
	if err != nil {
		return err
	}
	*s = parsed
	return nil
}

// HumanDuration renders a span of time the way the runbook needs to read it:
// in hours and minutes while the seventy-two hours are running, because
// "2 days" is not a useful thing to be told about a statutory deadline.
func HumanDuration(d time.Duration) string {
	if d < 0 {
		return "-" + HumanDuration(-d)
	}
	hours := int(d / time.Hour)
	minutes := int(d/time.Minute) % 60
	if hours == 0 {
		return fmt.Sprintf("%d min", minutes)
	}
	if minutes == 0 {
		return fmt.Sprintf("%d h", hours)
	}
	return fmt.Sprintf("%d h %d min", hours, minutes)
}
