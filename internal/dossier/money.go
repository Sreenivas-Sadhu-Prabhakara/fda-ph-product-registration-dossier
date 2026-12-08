package dossier

import (
	"fmt"
	"strings"
)

// Centavos is an amount of Philippine pesos in whole centavos. Every fee in
// this tool is held and added this way, never as a binary float.
type Centavos int64

// String renders ₱1,234.50.
func (c Centavos) String() string {
	sign := ""
	if c < 0 {
		sign, c = "-", -c
	}
	pesos := fmt.Sprintf("%d", int64(c)/100)
	var b strings.Builder
	for i, r := range pesos {
		if i > 0 && (len(pesos)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return fmt.Sprintf("%s₱%s.%02d", sign, b.String(), int64(c)%100)
}

// ParsePesos reads "1500", "1,500.5" or "₱1,500.50" exactly, without floats.
func ParsePesos(raw string) (Centavos, error) {
	s := strings.NewReplacer("₱", "", ",", "", " ", "").Replace(strings.TrimSpace(raw))
	if s == "" {
		return 0, nil
	}
	whole, frac, hasFrac := strings.Cut(s, ".")
	if whole == "" || !digits(whole) || (hasFrac && (frac == "" || len(frac) > 2 || !digits(frac))) || len(whole) > 12 {
		return 0, fmt.Errorf("%q is not an amount in pesos (up to two decimals)", raw)
	}
	for len(frac) < 2 {
		frac += "0"
	}
	var c int64
	for _, r := range whole + frac {
		c = c*10 + int64(r-'0')
	}
	return Centavos(c), nil
}

func digits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// PercentOf returns basisPoints/10000 of c, rounded half up to the centavo.
func PercentOf(c Centavos, basisPoints int64) Centavos {
	return Centavos((int64(c)*basisPoints + 5000) / 10000)
}
