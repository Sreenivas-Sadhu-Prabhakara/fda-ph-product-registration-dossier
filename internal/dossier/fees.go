package dossier

import "fmt"

// FeeRow is one line of the estimate.
type FeeRow struct {
	Label string   `json:"label"`
	Count int      `json:"count"`
	Unit  Centavos `json:"unit"`
	Fee   Centavos `json:"fee"`
	LRF   Centavos `json:"lrf"`
	Total Centavos `json:"total"`
}

// FeeEstimate is what is still to be paid on applications not yet filed.
type FeeEstimate struct {
	Rows     []FeeRow `json:"rows"`
	Total    Centavos `json:"total"`
	Warnings []string `json:"warnings"`
}

// Estimate prices the applications not yet lodged, at the owner's fee
// schedule. The surcharge is worked per payment — each application is paid
// separately — at the rate with its floor.
func (d *Dossier) Estimate() FeeEstimate {
	f := d.Params.Fees
	est := FeeEstimate{Rows: []FeeRow{}, Warnings: []string{}}
	row := func(label string, count int, unit Centavos, surcharge bool) {
		r := FeeRow{Label: label, Count: count, Unit: unit, Fee: unit * Centavos(count)}
		if surcharge && unit > 0 {
			lrf := PercentOf(unit, f.LRFBasisPoints)
			if lrf < f.LRFMinimum {
				lrf = f.LRFMinimum
			}
			r.LRF = lrf * Centavos(count)
		}
		r.Total = r.Fee + r.LRF
		est.Total += r.Total
		est.Rows = append(est.Rows, r)
	}

	if d.LTO.Stage.Lodged() {
		est.Warnings = append(est.Warnings, "The LTO is already filed; its fee is not counted.")
	} else {
		row("LTO application ("+string(d.Business.Activity)+")", 1, f.LTO, true)
		if f.LTO == 0 {
			est.Warnings = append(est.Warnings, "LTO fee not set — enter it from the current FDA fee schedule.")
		}
	}
	variants := 0
	missing := map[Tier]bool{}
	for _, p := range d.Products {
		c := Classify(p.Answers)
		if c.Tier == Outside || p.CPR.Stage.Lodged() {
			continue
		}
		unit := f.CPR.For(c.Tier)
		row(fmt.Sprintf("CPR — %s (%s)", p.Name, TierLabel(c.Tier)), p.Variants, unit, true)
		variants += p.Variants
		if unit == 0 && !missing[c.Tier] {
			missing[c.Tier] = true
			est.Warnings = append(est.Warnings, fmt.Sprintf("CPR fee for the %s tier not set — enter it from the current FDA fee schedule.", c.Tier))
		}
	}
	for _, o := range f.Other {
		count := 1
		if o.PerVariant {
			count = variants
		}
		if count > 0 {
			row(o.Label, count, o.Amount, false)
		}
	}
	return est
}
