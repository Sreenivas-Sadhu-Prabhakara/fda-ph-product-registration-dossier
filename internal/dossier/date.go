package dossier

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Date is a calendar day printed on a piece of paper — a filing receipt, a
// licence, an FDA notice. It carries no clock and no zone; the zero value means
// "not recorded". It travels as YYYY-MM-DD, which is what <input type="date">
// sends.
type Date struct{ t time.Time }

const iso = "2006-01-02"

// NewDate builds a day; out-of-range parts normalise the way time.Date does.
func NewDate(year int, month time.Month, day int) Date {
	return Date{time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

// Today is the local calendar day of the machine the tool runs on.
func Today() Date {
	now := time.Now()
	return NewDate(now.Year(), now.Month(), now.Day())
}

// ParseDate reads YYYY-MM-DD. An empty string is the zero date, not an error.
func ParseDate(raw string) (Date, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Date{}, nil
	}
	t, err := time.Parse(iso, raw)
	if err != nil {
		return Date{}, fmt.Errorf("%q is not a date in the form YYYY-MM-DD", raw)
	}
	return Date{t}, nil
}

// MustDate is for tests and fixed tables only.
func MustDate(raw string) Date {
	d, err := ParseDate(raw)
	if err != nil {
		panic(err)
	}
	return d
}

func (d Date) Zero() bool           { return d.t.IsZero() }
func (d Date) AddDays(n int) Date   { return Date{d.t.AddDate(0, 0, n)} }
func (d Date) Before(o Date) bool   { return d.t.Before(o.t) }
func (d Date) After(o Date) bool    { return d.t.After(o.t) }
func (d Date) DaysUntil(o Date) int { return int(o.t.Sub(d.t).Hours() / 24) }
func (d Date) String() string {
	if d.Zero() {
		return ""
	}
	return d.t.Format(iso)
}

// Later returns whichever of the two days is later; a zero date never wins.
func Later(a, b Date) Date {
	if a.Zero() || b.After(a) {
		return b
	}
	return a
}

func (d Date) MarshalJSON() ([]byte, error) { return json.Marshal(d.String()) }

func (d *Date) UnmarshalJSON(raw []byte) error {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return fmt.Errorf("a date must be a string in the form YYYY-MM-DD")
	}
	parsed, err := ParseDate(s)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}
