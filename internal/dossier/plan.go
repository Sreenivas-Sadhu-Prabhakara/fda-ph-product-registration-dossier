package dossier

import (
	"fmt"
	"sort"
)

// Level orders reminders: bad needs action now, warn soon, info is context.
type Level string

const (
	Bad  Level = "bad"
	Warn Level = "warn"
	Info Level = "info"
)

// Reminder is one thing the owner should know or do, as of a day.
type Reminder struct {
	Level Level  `json:"level"`
	Scope string `json:"scope"`
	Text  string `json:"text"`
}

// Reminders works out, as of a day, what is late, what is coming and what is
// waiting on what — worst first.
func (d *Dossier) Reminders(asOf Date) []Reminder {
	out := []Reminder{}
	add := func(l Level, scope, format string, a ...any) {
		out = append(out, Reminder{l, scope, fmt.Sprintf(format, a...)})
	}

	ltoPending := len(Outstanding(d.LTOChecklist()))
	switch d.LTO.Stage {
	case NotStarted, Preparing:
		add(Info, "LTO", "%d required document(s) still pending before the LTO can be filed.", ltoPending)
	}
	d.applicationReminders(asOf, "LTO", d.LTO, add)
	if d.LTO.Stage == Approved && !d.LTO.ExpiresOn.Zero() && d.LTO.ExpiresOn.Before(asOf) {
		for _, p := range d.Products {
			if p.CPR.Stage == Approved {
				add(Bad, p.Name, "The CPR is on record but the LTO lapsed on %s: an establishment needs a valid LTO to operate (RA 9711). Renew the LTO.", d.LTO.ExpiresOn)
			}
		}
	}

	for _, p := range d.Products {
		c := Classify(p.Answers)
		if c.Tier == Outside {
			add(Info, p.Name, "Outside FDA processed-food registration on its answers: %s", c.Reasons[0])
			continue
		}
		if !p.CPR.Stage.Lodged() {
			n := len(Outstanding(d.CPRChecklist(p)))
			if d.LTO.Stage != Approved {
				add(Info, p.Name, "The CPR waits on the LTO. %d required document(s) can be gathered meanwhile.", n)
			} else {
				add(Info, p.Name, "LTO approved: the CPR can be filed once %d required document(s) are ready.", n)
			}
		}
		d.applicationReminders(asOf, p.Name, p.CPR, add)
		if p.CPR.Stage == Approved && !p.CPR.ExpiresOn.Zero() && !d.LTO.ExpiresOn.Zero() && d.LTO.ExpiresOn.Before(p.CPR.ExpiresOn) && !d.LTO.ExpiresOn.Before(asOf) {
			add(Info, p.Name, "The LTO expires on %s, before this CPR on %s: the LTO renewal comes first.", d.LTO.ExpiresOn, p.CPR.ExpiresOn)
		}
	}

	rank := map[Level]int{Bad: 0, Warn: 1, Info: 2}
	sort.SliceStable(out, func(i, j int) bool { return rank[out[i].Level] < rank[out[j].Level] })
	return out
}

func (d *Dossier) applicationReminders(asOf Date, scope string, a Application, add func(Level, string, string, ...any)) {
	switch a.Stage {
	case Filed, UnderReview:
		since := Later(a.FiledOn, a.LastActivityOn)
		if quiet := since.DaysUntil(asOf); quiet >= d.Params.FollowUpDays {
			add(Warn, scope, "No movement for %d days since %s — follow up with the FDA.", quiet, since)
		}
	case Deficiency:
		if a.ResponseDueOn.Zero() {
			add(Warn, scope, "The FDA asked for more: record the response deadline from the notice.")
			break
		}
		left := asOf.DaysUntil(a.ResponseDueOn)
		switch {
		case left < 0:
			add(Bad, scope, "The response to the FDA's notice was due on %s, %d day(s) ago.", a.ResponseDueOn, -left)
		case left <= 7:
			add(Bad, scope, "Respond to the FDA's notice by %s — %d day(s) left.", a.ResponseDueOn, left)
		default:
			add(Warn, scope, "Respond to the FDA's notice by %s — %d days left.", a.ResponseDueOn, left)
		}
	case Approved:
		if a.ExpiresOn.Zero() {
			add(Warn, scope, "Approved, but no expiry date recorded — type it in from the certificate.")
			return
		}
		left := asOf.DaysUntil(a.ExpiresOn)
		tiers := d.Params.ExpiryTiers
		switch {
		case left < 0:
			add(Bad, scope, "Expired on %s, %d day(s) ago.", a.ExpiresOn, -left)
		case left <= tiers[len(tiers)-1]:
			add(Bad, scope, "Expires on %s — %d day(s) left. File the renewal now.", a.ExpiresOn, left)
		case left <= tiers[0]:
			add(Warn, scope, "Expires on %s — %d days left. Start the renewal pack.", a.ExpiresOn, left)
		}
	}
}

// Milestone is the projected (or recorded) filing and approval of one
// application. Actual is true once the approval date is a recorded fact.
type Milestone struct {
	Scope     string `json:"scope"`
	ProductID string `json:"productId,omitempty"`
	Tier      Tier   `json:"tier,omitempty"`
	FileBy    Date   `json:"fileBy"`
	ApproveBy Date   `json:"approveBy"`
	Actual    bool   `json:"actual"`
	Note      string `json:"note"`
}

// Timeline projects the LTO-then-CPR sequence from a day using the owner's
// planning lead times. A CPR is never projected to file before the LTO's
// projected approval.
func (d *Dossier) Timeline(asOf Date) []Milestone {
	p := d.Params
	lto := project(asOf, d.LTO, len(Outstanding(d.LTOChecklist())) > 0, Date{}, p.PrepareDays, p.LTOReviewDays)
	lto.Scope = "LTO"
	out := []Milestone{lto}
	for _, pr := range d.Products {
		c := Classify(pr.Answers)
		if c.Tier == Outside {
			out = append(out, Milestone{Scope: pr.Name, ProductID: pr.ID, Tier: Outside, Note: "Not an FDA processed-food CPR on its answers."})
			continue
		}
		m := project(asOf, pr.CPR, len(Outstanding(d.CPRChecklist(pr))) > 0, lto.ApproveBy, p.PrepareDays, p.CPRReviewDays.For(c.Tier))
		m.Scope, m.ProductID, m.Tier = pr.Name, pr.ID, c.Tier
		out = append(out, m)
	}
	return out
}

func project(asOf Date, a Application, pending bool, notBefore Date, prepare, review int) Milestone {
	switch {
	case a.Stage == Approved:
		return Milestone{FileBy: a.FiledOn, ApproveBy: a.ApprovedOn, Actual: true, Note: "Approved."}
	case a.Stage.Lodged():
		m := Milestone{FileBy: a.FiledOn, ApproveBy: a.FiledOn.AddDays(review), Note: fmt.Sprintf("Filed; approval assumed %d days after filing.", review)}
		if m.ApproveBy.Before(asOf) {
			m.ApproveBy, m.Note = asOf, fmt.Sprintf("Past the %d-day planning lead — follow up.", review)
		}
		return m
	}
	file := asOf
	note := "Pack complete: can be filed now"
	if pending {
		file, note = asOf.AddDays(prepare), fmt.Sprintf("Documents pending: %d days assumed to finish the pack", prepare)
	}
	if !notBefore.Zero() && notBefore.After(file) {
		file, note = notBefore, "Waits on the LTO"
	}
	return Milestone{FileBy: file, ApproveBy: file.AddDays(review), Note: fmt.Sprintf("%s; approval assumed %d days after filing.", note, review)}
}
