package dossier

import "fmt"

// Item is one document or piece of evidence in the dossier. Basis says where
// the requirement comes from; where it is common practice rather than a rule
// we can name, Basis says so and asks the owner to check the current list.
type Item struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	Basis    string `json:"basis"`
	Notarize bool   `json:"notarize"` // usually signed before a notary public
	Optional bool   `json:"optional"` // needed only in the case Detail describes
}

const (
	basisLTO     = "AO 2014-0029 (food establishment licensing) — confirm the current list on the FDA eServices portal"
	basisCPR     = "AO 2014-0029 (processed food registration) — confirm the current list on the FDA eServices portal"
	basisLabel   = "AO 2014-0030 (labelling of prepackaged food)"
	basisGMP     = "AO No. 153 s. 2004 (current good manufacturing practice for food)"
	basisCommon  = "Commonly asked — check current rules"
	basisProcess = "Commonly asked for this product type — check current rules"
)

// LTOItems is the licence-to-operate pack for an establishment.
func LTOItems(b Business) []Item {
	items := []Item{
		{ID: "lto-application", Title: "LTO application filed through the FDA eServices portal",
			Detail: "The online application for a food establishment, with the activity (" + string(b.Activity) + ") and the products or product lines it covers.", Basis: basisLTO},
		{ID: "lto-undertaking", Title: "Declaration and undertaking signed by the owner or an authorised officer",
			Detail: "Confirm whether the current form must be notarized or is accepted as an electronic undertaking.", Basis: basisCommon, Notarize: true},
	}
	switch b.Entity {
	case SoleProprietor:
		items = append(items, Item{ID: "lto-registration", Title: "DTI business name registration certificate", Detail: "Proof that the business exists under the name on the application.", Basis: basisCommon})
	case Cooperative:
		items = append(items, Item{ID: "lto-registration", Title: "CDA certificate of registration", Detail: "Proof that the cooperative exists under the name on the application.", Basis: basisCommon})
	default:
		items = append(items, Item{ID: "lto-registration", Title: "SEC certificate of registration with articles", Detail: "Proof that the " + string(b.Entity) + " exists under the name on the application, with its primary purpose covering food.", Basis: basisCommon})
	}
	if b.Entity != SoleProprietor {
		items = append(items, Item{ID: "lto-authority", Title: "Board resolution or secretary's certificate naming who signs for the business",
			Detail: "Authorises the officer who signs the application and the undertaking.", Basis: basisCommon, Notarize: true})
	}
	items = append(items,
		Item{ID: "lto-representative", Title: "Special power of attorney for the person who files", Detail: "Only if someone other than the owner or an authorised officer transacts with the FDA.",
			Basis: basisCommon, Notarize: true, Optional: !b.ByRepresentative},
		Item{ID: "lto-permit", Title: "Mayor's or business permit for the address on the application", Detail: "The local permit for the plant or office being licensed.", Basis: basisCommon},
		Item{ID: "lto-fsco", Title: "Designated food safety compliance officer, with proof of training",
			Detail: "Name and qualification of the person answerable for food safety, and the certificate of the FDA-recognised training they completed.", Basis: basisCommon},
	)
	switch b.Activity {
	case Manufacturer, Repacker:
		items = append(items,
			Item{ID: "lto-plans", Title: "Location map and floor plan of the plant", Detail: "Production areas, storage, washing and changing areas, and the flow of materials and people.", Basis: basisCommon},
			Item{ID: "lto-gmp", Title: "GMP self-assessment and evidence the plant is ready for inspection",
				Detail: "Sanitation, pest control, water supply, personnel hygiene, cleaning and production records kept to the cGMP guidelines. The plant may be inspected before or after the licence is issued.", Basis: basisGMP},
		)
	case Trader:
		items = append(items, Item{ID: "lto-toll", Title: "Toll-manufacturing agreement and the toll manufacturer's valid LTO",
			Detail: "A trader owns the brand but does not make the food; the agreement names who makes which product.", Basis: basisCommon, Notarize: true})
	case Importer, Distributor:
		items = append(items,
			Item{ID: "lto-supplier", Title: "Agreement or appointment letter from each supplier or foreign manufacturer", Detail: "Shows the establishment is authorised to bring in and sell the products; foreign documents may need authentication.", Basis: basisCommon},
			Item{ID: "lto-warehouse", Title: "Address and description of the warehouse", Detail: "Where the food is stored, and how temperature and pests are controlled.", Basis: basisCommon},
		)
	}
	items = append(items, Item{ID: "lto-payment", Title: "Proof of payment of the LTO fee", Detail: "The order of payment and the receipt.", Basis: basisLTO})
	return items
}

// CPRItems is the certificate-of-product-registration pack for one product.
func CPRItems(b Business, c Classification) []Item {
	if c.Tier == Outside {
		return []Item{}
	}
	items := []Item{
		{ID: "cpr-application", Title: "CPR application filed through the FDA eServices portal",
			Detail: "Filed under a valid LTO. Each formulation or variant is commonly its own application.", Basis: basisCPR},
		{ID: "cpr-label", Title: "Label artwork, actual or proposed, checked against the labelling rules",
			Detail: "Product name, brand, net content in metric units, ingredients in descending order of proportion, name and address of the manufacturer, packer or distributor, lot identification, date marking, storage instructions, and nutrition information where required.", Basis: basisLabel},
		{ID: "cpr-photos", Title: "Photographs of the packed product from every side", Detail: "So the label can be read on the real pack.", Basis: basisCommon},
		{ID: "cpr-spec", Title: "Finished product specification", Detail: "Physical, chemical and microbiological limits the product is released against.", Basis: basisCommon},
		{ID: "cpr-process", Title: "Description of the manufacturing process with a flow chart", Detail: "From raw materials to the packed product, marking the steps that control safety.", Basis: basisCommon},
		{ID: "cpr-shelf-life", Title: "Shelf-life study supporting the date on the label", Detail: "Real-time or accelerated data showing the product stays within specification until its expiry or best-before date.", Basis: basisCommon},
	}
	if c.Tier != Low {
		items = append(items, Item{ID: "cpr-analysis", Title: "Certificate of analysis from a recognised laboratory",
			Detail: "Microbiological and physico-chemical results for the finished product.", Basis: basisProcess})
	} else {
		items = append(items, Item{ID: "cpr-analysis", Title: "Certificate of analysis from a recognised laboratory",
			Detail: "Lower-risk products may not be asked for it; keep it ready if the evaluator does.", Basis: basisProcess, Optional: true})
	}
	if c.Has(FlagUnmeasured) {
		items = append(items, Item{ID: "cpr-ph-aw", Title: "Laboratory measurement of pH and water activity", Detail: "Without it the screening treats the product as the riskier case. Measure, then answer the classifier again.", Basis: basisProcess})
	}
	extra := map[Flag]Item{
		FlagLACF: {ID: "cpr-thermal-process", Title: "Validated scheduled thermal process from a process authority",
			Detail: "Heat-penetration and lethality study for the container and product, with retort and seam inspection records.", Basis: basisProcess},
		FlagAcidified: {ID: "cpr-acidification", Title: "Acidification process and pH control records",
			Detail: "How every batch is brought to pH 4.6 or below, and the records proving it.", Basis: basisProcess},
		FlagFortify: {ID: "cpr-fortification", Title: "Fortificant, level and fortification logo on the label",
			Detail: "The fortificant used and the level added, as the Food Fortification Act and its rules require for this staple.", Basis: "Philippine Food Fortification Act of 2000 (RA 8976) — check current levels"},
		FlagIodize: {ID: "cpr-iodization", Title: "Iodine content of the salt", Detail: "Test results for iodine content at the level the ASIN Law rules set.", Basis: "ASIN Law (RA 8172) — check current levels"},
		FlagSupplement: {ID: "cpr-supplement-statement", Title: "Food supplement label statement: \"No approved therapeutic claims\"",
			Detail: "A food supplement may make no therapeutic claim. Check the current wording and any Filipino-language advisory the FDA requires.", Basis: basisLabel + " — check current rules"},
		FlagInfant: {ID: "cpr-milk-code", Title: "Label and promotion reviewed against the Milk Code",
			Detail: "For breastmilk substitutes and related products: what the label may and may not show.", Basis: "Executive Order No. 51 (Milk Code)"},
		FlagOrganic: {ID: "cpr-organic", Title: "Organic certificate from an accredited certifying body", Detail: "Needed before the word organic goes on the label.", Basis: "Organic Agriculture Act of 2010 (RA 10068)"},
		FlagClaims:  {ID: "cpr-claims", Title: "Substantiation for every nutrient-content or health claim", Detail: "Analysis or literature supporting each claim exactly as worded on the label.", Basis: basisLabel + " — check current rules"},
		FlagWater:   {ID: "cpr-water", Title: "Source water and finished-water test results", Detail: "Bacteriological and physico-chemical results against the Philippine National Standards for Drinking Water.", Basis: "Philippine National Standards for Drinking Water — check current rules"},
		FlagMeat:    {ID: "cpr-meat-jurisdiction", Title: "Written confirmation of which agency registers the product", Detail: "FDA or the National Meat Inspection Service; keep the answer with the dossier.", Basis: basisCommon},
	}
	for _, f := range c.Flags {
		if item, ok := extra[f]; ok {
			items = append(items, item)
		}
	}
	if b.Activity == Trader {
		items = append(items, Item{ID: "cpr-toll", Title: "Toll manufacturer's LTO and agreement covering this product", Detail: "The agreement must name this product.", Basis: basisCommon, Notarize: true})
	}
	if b.Activity == Importer {
		items = append(items, Item{ID: "cpr-free-sale", Title: "Certificate of free sale or equivalent from the country of origin", Detail: "Shows the product is lawfully sold where it is made; foreign documents may need authentication.", Basis: basisCommon})
	}
	items = append(items, Item{ID: "cpr-payment", Title: "Proof of payment of the CPR fee", Detail: "One per application.", Basis: basisCPR})
	return items
}

// Row is a checklist item with the owner's mark against it.
type Row struct {
	Item
	Status ItemStatus `json:"status"`
	Note   string     `json:"note"`
}

// Checklist joins items to their marks. An item without a mark is pending.
func Checklist(items []Item, marks map[string]ItemState) []Row {
	rows := make([]Row, 0, len(items))
	for _, it := range items {
		m := marks[it.ID]
		if m.Status == "" {
			m.Status = Pending
		}
		rows = append(rows, Row{Item: it, Status: m.Status, Note: m.Note})
	}
	return rows
}

// Outstanding lists the titles of required items still pending. Optional
// items never hold up a filing.
func Outstanding(rows []Row) []string {
	out := []string{}
	for _, r := range rows {
		if r.Status == Pending && !r.Optional {
			out = append(out, r.Title)
		}
	}
	return out
}

// LTOChecklist is the establishment pack with its marks.
func (d *Dossier) LTOChecklist() []Row { return Checklist(LTOItems(d.Business), d.LTOItems) }

// CPRChecklist is one product's pack with its marks.
func (d *Dossier) CPRChecklist(p Product) []Row {
	return Checklist(CPRItems(d.Business, Classify(p.Answers)), p.Items)
}

// SetItem marks one item. Scope is "lto" or a product id.
func (d *Dossier) SetItem(scope, id string, mark ItemState) error {
	if !oneOf(mark.Status, []ItemStatus{Pending, Ready, NotApplicable}) {
		return fmt.Errorf("%q is not a status: use pending, ready or na", mark.Status)
	}
	if len(mark.Note) > 2000 {
		return fmt.Errorf("a note is limited to 2000 characters")
	}
	if scope == "lto" {
		if !hasItem(LTOItems(d.Business), id) {
			return fmt.Errorf("%q is not in the LTO pack for this business", id)
		}
		d.LTOItems[id] = mark
		return nil
	}
	p, ok := d.Product(scope)
	if !ok {
		return fmt.Errorf("no product %q", scope)
	}
	if !hasItem(CPRItems(d.Business, Classify(p.Answers)), id) {
		return fmt.Errorf("%q is not in the CPR pack for %s", id, p.Name)
	}
	p.Items[id] = mark
	return nil
}

func hasItem(items []Item, id string) bool {
	for _, it := range items {
		if it.ID == id {
			return true
		}
	}
	return false
}
