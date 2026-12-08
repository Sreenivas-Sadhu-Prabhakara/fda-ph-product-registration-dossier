package dossier

import (
	"fmt"
	"sort"
	"strings"
)

// Every planning number in this tool lives here, is the owner's to change, and
// is labelled in the interface for what it is. None of them is an FDA
// processing time or an FDA fee: the FDA's Citizen's Charter and fee schedule
// change, and the honest default for a fee we cannot cite is nought with a
// warning, not a guess.
const (
	// DefaultPrepareDays is how long assembling a pack is assumed to take
	// while documents are still pending. A convention.
	DefaultPrepareDays = 30
	// DefaultLTOReviewDays and the CPR figures are planning assumptions for
	// the time from filing to approval, in calendar days. Conventions, set
	// longer for a higher tier because more evidence is reviewed.
	DefaultLTOReviewDays       = 60
	DefaultCPRReviewDaysLow    = 30
	DefaultCPRReviewDaysMedium = 60
	DefaultCPRReviewDaysHigh   = 120
	// DefaultFollowUpDays: a lodged application with no movement for this long
	// earns a follow-up reminder. A convention.
	DefaultFollowUpDays = 30
	// DefaultLRFBasisPoints and DefaultLRFMinimum: the Legal Research Fund
	// surcharge commonly added to government fees, 1% with a ₱10 floor.
	// Check current rules — editable.
	DefaultLRFBasisPoints          = 100
	DefaultLRFMinimum     Centavos = 1000
)

// DefaultExpiryTiers are the days before an LTO or CPR expiry at which the
// reminder escalates. This tool's convention.
func DefaultExpiryTiers() []int { return []int{120, 60, 30} }

// ReviewDays holds the filing-to-approval planning assumption per tier.
type ReviewDays struct {
	Low    int `json:"low"`
	Medium int `json:"medium"`
	High   int `json:"high"`
}

// For returns the assumption for a tier.
func (r ReviewDays) For(t Tier) int {
	switch t {
	case Low:
		return r.Low
	case High:
		return r.High
	}
	return r.Medium
}

// FeeLine is an extra amount the owner expects to pay: notarization, a
// laboratory analysis, a process-authority study.
type FeeLine struct {
	Label      string   `json:"label"`
	Amount     Centavos `json:"amount"`
	PerVariant bool     `json:"perVariant"` // once per product variant, not once in all
}

// FeeSchedule is the owner's copy of the fees they will be assessed. All FDA
// amounts start at nought: enter them from the current FDA fee schedule.
type FeeSchedule struct {
	LTO            Centavos  `json:"lto"`
	CPR            FeeByTier `json:"cpr"`
	LRFBasisPoints int64     `json:"lrfBasisPoints"`
	LRFMinimum     Centavos  `json:"lrfMinimum"`
	Other          []FeeLine `json:"other"`
}

// FeeByTier is the CPR fee per variant for each screening tier.
type FeeByTier struct {
	Low    Centavos `json:"low"`
	Medium Centavos `json:"medium"`
	High   Centavos `json:"high"`
}

// For returns the fee for a tier.
func (f FeeByTier) For(t Tier) Centavos {
	switch t {
	case Low:
		return f.Low
	case High:
		return f.High
	}
	return f.Medium
}

// Params are the owner's planning settings.
type Params struct {
	PrepareDays   int         `json:"prepareDays"`
	LTOReviewDays int         `json:"ltoReviewDays"`
	CPRReviewDays ReviewDays  `json:"cprReviewDays"`
	FollowUpDays  int         `json:"followUpDays"`
	ExpiryTiers   []int       `json:"expiryTiers"`
	Fees          FeeSchedule `json:"fees"`
}

// DefaultParams are the shipped planning settings.
func DefaultParams() Params {
	return Params{
		PrepareDays:   DefaultPrepareDays,
		LTOReviewDays: DefaultLTOReviewDays,
		CPRReviewDays: ReviewDays{DefaultCPRReviewDaysLow, DefaultCPRReviewDaysMedium, DefaultCPRReviewDaysHigh},
		FollowUpDays:  DefaultFollowUpDays,
		ExpiryTiers:   DefaultExpiryTiers(),
		Fees:          FeeSchedule{LRFBasisPoints: DefaultLRFBasisPoints, LRFMinimum: DefaultLRFMinimum, Other: []FeeLine{}},
	}
}

// Validate refuses settings that would make the plan nonsense.
func (p Params) Validate() error {
	days := map[string]int{
		"preparation days": p.PrepareDays, "LTO review days": p.LTOReviewDays,
		"low-tier CPR review days": p.CPRReviewDays.Low, "medium-tier CPR review days": p.CPRReviewDays.Medium,
		"higher-tier CPR review days": p.CPRReviewDays.High, "follow-up days": p.FollowUpDays,
	}
	for name, v := range days {
		if v < 0 || v > 730 {
			return fmt.Errorf("%s must be between 0 and 730, not %d", name, v)
		}
	}
	if p.FollowUpDays == 0 {
		return fmt.Errorf("follow-up days must be at least 1")
	}
	if len(p.ExpiryTiers) == 0 || len(p.ExpiryTiers) > 5 {
		return fmt.Errorf("give between one and five expiry reminder tiers")
	}
	for _, t := range p.ExpiryTiers {
		if t < 1 || t > 730 {
			return fmt.Errorf("an expiry reminder tier must be between 1 and 730 days, not %d", t)
		}
	}
	f := p.Fees
	for _, c := range []Centavos{f.LTO, f.CPR.Low, f.CPR.Medium, f.CPR.High, f.LRFMinimum} {
		if c < 0 {
			return fmt.Errorf("a fee cannot be negative")
		}
	}
	if f.LRFBasisPoints < 0 || f.LRFBasisPoints > 1000 {
		return fmt.Errorf("the surcharge rate must be between 0%% and 10%%, given in basis points (100 = 1%%)")
	}
	for _, o := range f.Other {
		if strings.TrimSpace(o.Label) == "" || o.Amount < 0 {
			return fmt.Errorf("every extra fee line needs a label and an amount that is not negative")
		}
	}
	return nil
}

// normalise sorts the tiers furthest first and drops duplicates. A data file
// missing a setting keeps the default, because the store decodes over New().
func (p Params) normalise() Params {
	tiers := append([]int(nil), p.ExpiryTiers...)
	sort.Sort(sort.Reverse(sort.IntSlice(tiers)))
	out := tiers[:0]
	for i, t := range tiers {
		if i == 0 || t != tiers[i-1] {
			out = append(out, t)
		}
	}
	p.ExpiryTiers = out
	if p.Fees.Other == nil {
		p.Fees.Other = []FeeLine{}
	}
	return p
}
