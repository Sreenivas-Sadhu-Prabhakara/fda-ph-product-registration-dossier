package dossier

import "testing"

func TestParsePesos(t *testing.T) {
	good := map[string]Centavos{"": 0, "0": 0, "1500": 150000, "1,500.5": 150050, "₱1,500.50": 150050, " 7.05 ": 705, "0.01": 1}
	for in, want := range good {
		got, err := ParsePesos(in)
		if err != nil || got != want {
			t.Errorf("ParsePesos(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"1.234", "abc", "-5", "1.", ".5", "1e3", "1.2.3", "9999999999999"} {
		if _, err := ParsePesos(in); err == nil {
			t.Errorf("ParsePesos(%q) accepted a bad amount", in)
		}
	}
}

func TestCentavosString(t *testing.T) {
	cases := map[Centavos]string{0: "₱0.00", 5: "₱0.05", 150050: "₱1,500.50", 123456789: "₱1,234,567.89", -1050: "-₱10.50", 100000: "₱1,000.00"}
	for in, want := range cases {
		if got := in.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", in, got, want)
		}
	}
}

func TestPercentOfRoundsHalfUp(t *testing.T) {
	cases := []struct {
		c    Centavos
		bp   int64
		want Centavos
	}{
		{100000, 100, 1000}, // 1% of ₱1,000 = ₱10
		{50, 100, 1},        // 0.5 centavo rounds up
		{49, 100, 0},
		{123456, 250, 3086}, // 2.5% of 1234.56 = 30.864 -> 30.86
		{0, 100, 0},
	}
	for _, c := range cases {
		if got := PercentOf(c.c, c.bp); got != c.want {
			t.Errorf("PercentOf(%d, %d) = %d, want %d", c.c, c.bp, got, c.want)
		}
	}
}

func TestDateParsingAndArithmetic(t *testing.T) {
	if d, err := ParseDate(""); err != nil || !d.Zero() {
		t.Fatal("empty date should be zero, not an error")
	}
	for _, bad := range []string{"2026-02-30", "26-1-1", "tomorrow"} {
		if _, err := ParseDate(bad); err == nil {
			t.Errorf("ParseDate(%q) accepted a bad date", bad)
		}
	}
	a := MustDate("2026-12-20")
	if got := a.AddDays(15).String(); got != "2027-01-04" {
		t.Errorf("AddDays across the year = %s", got)
	}
	if n := a.DaysUntil(MustDate("2027-01-20")); n != 31 {
		t.Errorf("DaysUntil = %d, want 31", n)
	}
	if Later(Date{}, a) != a || Later(a, Date{}) != a || Later(a, a.AddDays(1)) != a.AddDays(1) {
		t.Error("Later picked the wrong day")
	}
	raw, _ := a.MarshalJSON()
	var back Date
	if err := back.UnmarshalJSON(raw); err != nil || back != a {
		t.Errorf("JSON round trip: %s -> %v, %v", raw, back, err)
	}
}
