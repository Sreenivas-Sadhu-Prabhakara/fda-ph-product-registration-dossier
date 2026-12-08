package dossier

import (
	"strings"
	"testing"
)

func ids(items []Item) map[string]Item {
	out := map[string]Item{}
	for _, it := range items {
		out[it.ID] = it
	}
	return out
}

func TestLTOPackFollowsEntityAndActivity(t *testing.T) {
	sole := ids(LTOItems(Business{Entity: SoleProprietor, Activity: Manufacturer}))
	if !strings.Contains(sole["lto-registration"].Title, "DTI") {
		t.Error("a sole proprietor proves registration with DTI")
	}
	if _, ok := sole["lto-authority"]; ok {
		t.Error("a sole proprietor needs no board resolution")
	}
	if _, ok := sole["lto-gmp"]; !ok {
		t.Error("a manufacturer needs the GMP item")
	}
	if !sole["lto-representative"].Optional {
		t.Error("the SPA is optional unless someone files on the owner's behalf")
	}

	corp := ids(LTOItems(Business{Entity: Corporation, Activity: Trader, ByRepresentative: true}))
	if !strings.Contains(corp["lto-registration"].Title, "SEC") || !corp["lto-authority"].Notarize {
		t.Error("a corporation needs SEC registration and a notarized authority")
	}
	if _, ok := corp["lto-toll"]; !ok {
		t.Error("a trader needs the toll-manufacturing agreement")
	}
	if _, ok := corp["lto-gmp"]; ok {
		t.Error("a trader does not run a plant")
	}
	if corp["lto-representative"].Optional {
		t.Error("filing by representative makes the SPA required")
	}

	coop := ids(LTOItems(Business{Entity: Cooperative, Activity: Importer}))
	if !strings.Contains(coop["lto-registration"].Title, "CDA") {
		t.Error("a cooperative proves registration with CDA")
	}
	if _, ok := coop["lto-supplier"]; !ok {
		t.Error("an importer needs supplier agreements")
	}
}

func TestCPRPackFollowsClassification(t *testing.T) {
	b := Business{Entity: SoleProprietor, Activity: Manufacturer}
	lacf := ids(CPRItems(b, Classify(Answers{Kind: Processed, Storage: ShelfStable, Hermetic: true, PH: f(6), AW: f(0.98)})))
	for _, want := range []string{"cpr-application", "cpr-label", "cpr-thermal-process", "cpr-analysis", "cpr-payment"} {
		if _, ok := lacf[want]; !ok {
			t.Errorf("LACF pack is missing %s", want)
		}
	}
	if lacf["cpr-analysis"].Optional {
		t.Error("analysis is required above the low tier")
	}
	if !strings.Contains(lacf["cpr-label"].Basis, "AO 2014-0030") {
		t.Error("the label item cites the labelling order")
	}

	low := ids(CPRItems(b, Classify(Answers{Kind: Processed, Storage: ShelfStable, AW: f(0.4), Staple: Salt})))
	if !low["cpr-analysis"].Optional {
		t.Error("analysis is optional at the low tier")
	}
	if _, ok := low["cpr-iodization"]; !ok {
		t.Error("salt needs the iodization item")
	}
	if _, ok := low["cpr-thermal-process"]; ok {
		t.Error("a dry product needs no thermal process")
	}

	trader := ids(CPRItems(Business{Entity: SoleProprietor, Activity: Trader}, Classify(Answers{Kind: Supplement, Storage: ShelfStable})))
	if _, ok := trader["cpr-toll"]; !ok {
		t.Error("a trader's CPR needs the toll agreement")
	}
	if _, ok := trader["cpr-supplement-statement"]; !ok {
		t.Error("a supplement needs its label statement")
	}
	if _, ok := trader["cpr-ph-aw"]; !ok {
		t.Error("unmeasured product asks for a measurement")
	}

	if n := len(CPRItems(b, Classify(Answers{Kind: RawAgri, Storage: Chilled}))); n != 0 {
		t.Errorf("outside product has %d CPR items", n)
	}
}

// fixture: a sole-proprietor manufacturer with one dry snack and one canned
// product, as of 1 March 2027.
func fixture(t *testing.T) *Dossier {
	t.Helper()
	d := New()
	if _, err := d.PutProduct(Product{Name: "Banana chips", Answers: Answers{Kind: Processed, Storage: ShelfStable, AW: f(0.4)}}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.PutProduct(Product{Name: "Adobo in can", Variants: 2, Answers: Answers{Kind: Processed, Storage: ShelfStable, Hermetic: true, PH: f(6), AW: f(0.98)}}); err != nil {
		t.Fatal(err)
	}
	return d
}

func readyAll(t *testing.T, d *Dossier, scope string, rows []Row) {
	t.Helper()
	for _, r := range rows {
		if err := d.SetItem(scope, r.ID, ItemState{Status: Ready}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestProductsAddUpdateRemove(t *testing.T) {
	d := fixture(t)
	if d.Products[0].ID != "p1" || d.Products[1].ID != "p2" || d.Products[0].Variants != 1 {
		t.Fatalf("ids/variants: %+v", d.Products)
	}
	if _, err := d.PutProduct(Product{Name: "  "}); err == nil {
		t.Error("accepted a nameless product")
	}
	if _, err := d.PutProduct(Product{Name: "x", Answers: Answers{Kind: "bad", Storage: Frozen}}); err == nil {
		t.Error("accepted bad answers")
	}
	readyAll(t, d, "p1", d.CPRChecklist(d.Products[0]))
	upd, err := d.PutProduct(Product{ID: "p1", Name: "Banana chips (salted)", Variants: 3, Answers: d.Products[0].Answers})
	if err != nil || upd.Name != "Banana chips (salted)" || upd.Variants != 3 || len(upd.Items) == 0 {
		t.Fatalf("update lost data: %+v %v", upd, err)
	}
	if !d.RemoveProduct("p1") || d.RemoveProduct("p1") || len(d.Products) != 1 {
		t.Error("remove")
	}
	if p, _ := d.PutProduct(Product{Name: "New"}); p.ID != "p3" {
		t.Errorf("new id collided: %s", p.ID)
	}
}

func TestSetItemValidates(t *testing.T) {
	d := fixture(t)
	if err := d.SetItem("lto", "lto-gmp", ItemState{Status: Ready, Note: "binder 2"}); err != nil {
		t.Fatal(err)
	}
	if d.LTOItems["lto-gmp"].Note != "binder 2" {
		t.Error("note not kept")
	}
	if d.SetItem("lto", "lto-toll", ItemState{Status: Ready}) == nil {
		t.Error("a manufacturer's pack has no toll item")
	}
	if d.SetItem("lto", "lto-gmp", ItemState{Status: "done"}) == nil {
		t.Error("accepted a bad status")
	}
	if d.SetItem("p9", "cpr-label", ItemState{Status: Ready}) == nil {
		t.Error("accepted an unknown product")
	}
	if d.SetItem("p1", "cpr-thermal-process", ItemState{Status: Ready}) == nil {
		t.Error("a dry snack has no thermal process item")
	}
}

func TestLTOThenCPRGate(t *testing.T) {
	d := fixture(t)
	filed := Application{Stage: Filed, FiledOn: MustDate("2027-01-10")}

	err := d.SetLTO(filed)
	if err == nil || !strings.Contains(err.Error(), "pending") {
		t.Fatalf("filed the LTO with documents pending: %v", err)
	}
	// Optional items do not hold up a filing; marking the rest ready does.
	readyAll(t, d, "lto", d.LTOChecklist())
	if err := d.SetLTO(Application{Stage: Filed}); err == nil {
		t.Error("filed without a filing date")
	}
	if err := d.SetLTO(filed); err != nil {
		t.Fatal(err)
	}

	readyAll(t, d, "p1", d.CPRChecklist(d.Products[0]))
	if err := d.SetCPR("p1", Application{Stage: Filed, FiledOn: MustDate("2027-01-12")}); err == nil || !strings.Contains(err.Error(), "LTO") {
		t.Fatalf("CPR filed before the LTO was approved: %v", err)
	}
	// Preparing is fine before the LTO.
	if err := d.SetCPR("p1", Application{Stage: Preparing}); err != nil {
		t.Fatal(err)
	}

	bad := []Application{
		{Stage: Approved, FiledOn: MustDate("2027-01-10")},
		{Stage: Approved, FiledOn: MustDate("2027-01-10"), ApprovedOn: MustDate("2027-01-01")},
		{Stage: Approved, FiledOn: MustDate("2027-01-10"), ApprovedOn: MustDate("2027-02-01"), ExpiresOn: MustDate("2027-02-01")},
		{Stage: UnderReview, FiledOn: MustDate("2027-01-10"), LastActivityOn: MustDate("2027-01-09")},
		{Stage: "lost"},
	}
	for _, a := range bad {
		if d.SetLTO(a) == nil {
			t.Errorf("accepted %+v", a)
		}
	}
	approved := Application{Stage: Approved, Number: "LTO-123", FiledOn: MustDate("2027-01-10"), ApprovedOn: MustDate("2027-02-15"), ExpiresOn: MustDate("2029-02-15")}
	if err := d.SetLTO(approved); err != nil {
		t.Fatal(err)
	}
	if err := d.SetCPR("p1", Application{Stage: Filed, FiledOn: MustDate("2027-02-01")}); err == nil {
		t.Error("CPR filed before the LTO approval date")
	}
	if err := d.SetCPR("p1", Application{Stage: Filed, FiledOn: MustDate("2029-03-01")}); err == nil {
		t.Error("CPR filed after the LTO expired")
	}
	if err := d.SetCPR("p1", Application{Stage: Filed, FiledOn: MustDate("2027-02-20")}); err != nil {
		t.Fatal(err)
	}
	// The canned product still has its pack pending.
	if err := d.SetCPR("p2", Application{Stage: Filed, FiledOn: MustDate("2027-02-20")}); err == nil || !strings.Contains(err.Error(), "thermal") {
		t.Errorf("canned CPR filed without its thermal process: %v", err)
	}
	if err := d.SetCPR("nope", Application{Stage: Preparing}); err == nil {
		t.Error("unknown product")
	}

	d.PutProduct(Product{Name: "Fresh mango", Answers: Answers{Kind: RawAgri, Storage: Chilled}})
	if err := d.SetCPR("p3", Application{Stage: Filed, FiledOn: MustDate("2027-02-20")}); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Errorf("outside product filed: %v", err)
	}
}

func TestPendingCheckOnlyOnFirstLodging(t *testing.T) {
	d := fixture(t)
	readyAll(t, d, "lto", d.LTOChecklist())
	if err := d.SetLTO(Application{Stage: Filed, FiledOn: MustDate("2027-01-10")}); err != nil {
		t.Fatal(err)
	}
	// A document later reset to pending does not block recording progress.
	d.SetItem("lto", "lto-plans", ItemState{Status: Pending})
	if err := d.SetLTO(Application{Stage: Deficiency, FiledOn: MustDate("2027-01-10"), ResponseDueOn: MustDate("2027-02-10")}); err != nil {
		t.Fatal(err)
	}
}

func TestNotApplicableCountsAsDone(t *testing.T) {
	d := fixture(t)
	for _, r := range d.LTOChecklist() {
		d.SetItem("lto", r.ID, ItemState{Status: NotApplicable})
	}
	if n := len(Outstanding(d.LTOChecklist())); n != 0 {
		t.Errorf("%d outstanding after marking all n/a", n)
	}
}

func has(rs []Reminder, level Level, scope, text string) bool {
	for _, r := range rs {
		if r.Level == level && r.Scope == scope && strings.Contains(r.Text, text) {
			return true
		}
	}
	return false
}

func TestReminders(t *testing.T) {
	d := fixture(t)
	asOf := MustDate("2027-03-01")
	rs := d.Reminders(asOf)
	if !has(rs, Info, "LTO", "pending before the LTO") || !has(rs, Info, "Adobo in can", "waits on the LTO") {
		t.Fatalf("fresh dossier reminders: %+v", rs)
	}

	d.LTO = Application{Stage: UnderReview, FiledOn: MustDate("2027-01-10"), LastActivityOn: MustDate("2027-01-20")}
	if rs := d.Reminders(asOf); !has(rs, Warn, "LTO", "No movement for 40 days") {
		t.Errorf("follow-up: %+v", rs)
	}
	if rs := d.Reminders(MustDate("2027-02-18")); has(rs, Warn, "LTO", "No movement") {
		t.Error("follow-up fired before 30 quiet days")
	}

	d.LTO = Application{Stage: Deficiency, FiledOn: MustDate("2027-01-10")}
	if rs := d.Reminders(asOf); !has(rs, Warn, "LTO", "record the response deadline") {
		t.Errorf("deficiency without date: %+v", rs)
	}
	d.LTO.ResponseDueOn = MustDate("2027-03-05")
	if rs := d.Reminders(asOf); !has(rs, Bad, "LTO", "4 day(s) left") {
		t.Errorf("deficiency due soon: %+v", rs)
	}
	d.LTO.ResponseDueOn = MustDate("2027-02-25")
	if rs := d.Reminders(asOf); !has(rs, Bad, "LTO", "4 day(s) ago") || rs[0].Level != Bad {
		t.Errorf("deficiency overdue, worst first: %+v", rs)
	}

	d.LTO = Application{Stage: Approved, FiledOn: MustDate("2025-01-10"), ApprovedOn: MustDate("2025-02-01"), ExpiresOn: MustDate("2027-05-30")}
	if rs := d.Reminders(asOf); !has(rs, Warn, "LTO", "90 days left") {
		t.Errorf("expiry inside first tier: %+v", rs)
	}
	if rs := d.Reminders(MustDate("2027-05-10")); !has(rs, Bad, "LTO", "20 day(s) left") {
		t.Errorf("expiry inside last tier: %+v", rs)
	}
	if rs := d.Reminders(MustDate("2027-01-01")); has(rs, Warn, "LTO", "Expires") {
		t.Error("expiry reminder before the first tier")
	}
	if rs := d.Reminders(asOf); !has(rs, Info, "Banana chips", "CPR can be filed once") {
		t.Errorf("CPR ready to start: %+v", rs)
	}

	d.Products[0].CPR = Application{Stage: Approved, FiledOn: MustDate("2025-03-01"), ApprovedOn: MustDate("2025-04-01"), ExpiresOn: MustDate("2030-04-01")}
	if rs := d.Reminders(asOf); !has(rs, Info, "Banana chips", "LTO renewal comes first") {
		t.Errorf("LTO before CPR: %+v", rs)
	}
	if rs := d.Reminders(MustDate("2027-06-01")); !has(rs, Bad, "Banana chips", "LTO lapsed") || !has(rs, Bad, "LTO", "Expired on 2027-05-30") {
		t.Errorf("lapsed LTO under a live CPR: %+v", rs)
	}

	d.Products[1].CPR = Application{Stage: Approved, FiledOn: MustDate("2025-03-01"), ApprovedOn: MustDate("2025-04-01")}
	if rs := d.Reminders(asOf); !has(rs, Warn, "Adobo in can", "no expiry date recorded") {
		t.Errorf("approved without expiry: %+v", rs)
	}
}

func TestTimelineLTOThenCPR(t *testing.T) {
	d := fixture(t)
	asOf := MustDate("2027-03-01")
	tl := d.Timeline(asOf)
	if len(tl) != 3 {
		t.Fatalf("milestones: %d", len(tl))
	}
	lto, chips, adobo := tl[0], tl[1], tl[2]
	// Pack pending: 30 days to finish, 60 days review.
	if lto.FileBy != MustDate("2027-03-31") || lto.ApproveBy != MustDate("2027-05-30") {
		t.Errorf("LTO projection %s -> %s", lto.FileBy, lto.ApproveBy)
	}
	// A CPR never files before the LTO is approved; low tier 30 days, high 120.
	if chips.FileBy != lto.ApproveBy || chips.ApproveBy != MustDate("2027-06-29") || chips.Tier != Low {
		t.Errorf("chips %+v", chips)
	}
	if adobo.ApproveBy != MustDate("2027-09-27") || adobo.Tier != High {
		t.Errorf("adobo %+v", adobo)
	}

	// LTO lodged long ago: approval projected no earlier than today.
	readyAll(t, d, "lto", d.LTOChecklist())
	d.SetLTO(Application{Stage: Filed, FiledOn: MustDate("2026-11-01")})
	if tl := d.Timeline(asOf); tl[0].ApproveBy != asOf || !strings.Contains(tl[0].Note, "follow up") {
		t.Errorf("overdue LTO %+v", tl[0])
	}
	d.SetLTO(Application{Stage: Approved, FiledOn: MustDate("2026-11-01"), ApprovedOn: MustDate("2027-01-15")})
	readyAll(t, d, "p1", d.CPRChecklist(d.Products[0]))
	tl = d.Timeline(asOf)
	if !tl[0].Actual || tl[1].FileBy != asOf || tl[1].ApproveBy != MustDate("2027-03-31") {
		t.Errorf("after LTO approval, complete pack files today: %+v", tl[1])
	}

	d.PutProduct(Product{Name: "Fresh mango", Answers: Answers{Kind: RawAgri, Storage: Chilled}})
	if tl := d.Timeline(asOf); tl[3].Tier != Outside || !tl[3].FileBy.Zero() {
		t.Errorf("outside product projected: %+v", tl[3])
	}
}

func TestFeeEstimate(t *testing.T) {
	d := fixture(t)
	est := d.Estimate()
	if est.Total != 0 || len(est.Warnings) != 3 {
		t.Fatalf("unset schedule should total nought with warnings: %+v", est)
	}

	// Illustrative amounts only — not FDA fees.
	d.Params.Fees = FeeSchedule{
		LTO:            mustPesos(t, "5,000"),
		CPR:            FeeByTier{Low: mustPesos(t, "500"), Medium: mustPesos(t, "1000"), High: mustPesos(t, "2,000.50")},
		LRFBasisPoints: 100, LRFMinimum: 1000,
		Other: []FeeLine{{Label: "Notarization", Amount: mustPesos(t, "200")}, {Label: "Lab analysis", Amount: mustPesos(t, "1500"), PerVariant: true}},
	}
	est = d.Estimate()
	want := []struct {
		label string
		count int
		fee   Centavos
		lrf   Centavos
	}{
		{"LTO", 1, 500000, 5000},   // 1% of ₱5,000
		{"Banana", 1, 50000, 1000}, // 1% of ₱500 = ₱5, floor ₱10
		{"Adobo", 2, 400100, 4002}, // 2 × ₱2,000.50; 1% = ₱20.005 -> ₱20.01 each
		{"Notarization", 1, 20000, 0},
		{"Lab", 3, 450000, 0}, // per variant: 1 + 2
	}
	if len(est.Rows) != len(want) {
		t.Fatalf("rows %+v", est.Rows)
	}
	var total Centavos
	for i, w := range want {
		r := est.Rows[i]
		if !strings.Contains(r.Label, w.label) || r.Count != w.count || r.Fee != w.fee || r.LRF != w.lrf || r.Total != r.Fee+r.LRF {
			t.Errorf("row %d = %+v, want %+v", i, r, w)
		}
		total += r.Total
	}
	if est.Total != total || est.Total != 1430102 || len(est.Warnings) != 0 {
		t.Errorf("total %s (%d), warnings %v", est.Total, est.Total, est.Warnings)
	}

	// Already-lodged applications are not priced again.
	readyAll(t, d, "lto", d.LTOChecklist())
	d.SetLTO(Application{Stage: Approved, FiledOn: MustDate("2027-01-01"), ApprovedOn: MustDate("2027-02-01")})
	readyAll(t, d, "p1", d.CPRChecklist(d.Products[0]))
	if err := d.SetCPR("p1", Application{Stage: Filed, FiledOn: MustDate("2027-02-02")}); err != nil {
		t.Fatal(err)
	}
	est = d.Estimate()
	for _, r := range est.Rows {
		if strings.Contains(r.Label, "LTO") || strings.Contains(r.Label, "Banana") {
			t.Errorf("lodged application priced again: %+v", r)
		}
	}
	if est.Rows[len(est.Rows)-1].Count != 2 {
		t.Errorf("per-variant line counts only unfiled variants: %+v", est.Rows)
	}
}

func mustPesos(t *testing.T, s string) Centavos {
	t.Helper()
	c, err := ParsePesos(s)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestParamsValidateAndNormalise(t *testing.T) {
	if err := DefaultParams().Validate(); err != nil {
		t.Fatal(err)
	}
	mut := []func(*Params){
		func(p *Params) { p.PrepareDays = -1 },
		func(p *Params) { p.CPRReviewDays.High = 1000 },
		func(p *Params) { p.FollowUpDays = 0 },
		func(p *Params) { p.ExpiryTiers = nil },
		func(p *Params) { p.ExpiryTiers = []int{0} },
		func(p *Params) { p.Fees.LTO = -1 },
		func(p *Params) { p.Fees.LRFBasisPoints = 2000 },
		func(p *Params) { p.Fees.Other = []FeeLine{{Label: " ", Amount: 1}} },
	}
	for i, m := range mut {
		p := DefaultParams()
		m(&p)
		if p.Validate() == nil {
			t.Errorf("mutation %d accepted", i)
		}
	}
	p := DefaultParams()
	p.ExpiryTiers = []int{30, 120, 60, 30}
	if got := p.normalise().ExpiryTiers; len(got) != 3 || got[0] != 120 || got[2] != 30 {
		t.Errorf("tiers %v", got)
	}
}
