package dossier

import (
	"fmt"
	"strings"
)

// Entity is how the business is registered; it decides which proof of
// registration and which authority-to-sign documents the LTO pack needs.
type Entity string

const (
	SoleProprietor Entity = "sole"
	Partnership    Entity = "partnership"
	Corporation    Entity = "corporation"
	Cooperative    Entity = "cooperative"
)

// Activity is what the establishment does with the food. The LTO is issued for
// an activity, and the activity changes the document pack.
type Activity string

const (
	Manufacturer Activity = "manufacturer"
	Repacker     Activity = "repacker"
	Trader       Activity = "trader" // owns the brand, a toll manufacturer makes it
	Importer     Activity = "importer"
	Distributor  Activity = "distributor"
)

var entities = []Entity{SoleProprietor, Partnership, Corporation, Cooperative}
var activities = []Activity{Manufacturer, Repacker, Trader, Importer, Distributor}

// Business is the establishment that applies for the licence to operate.
type Business struct {
	Name     string   `json:"name"`
	Address  string   `json:"address"`
	Entity   Entity   `json:"entity"`
	Activity Activity `json:"activity"`
	// ByRepresentative is set when someone other than the owner or an officer
	// files and transacts with the FDA.
	ByRepresentative bool `json:"byRepresentative"`
}

// Validate refuses an entity or activity this tool does not know.
func (b Business) Validate() error {
	if !oneOf(b.Entity, entities) {
		return fmt.Errorf("%q is not a business entity: use sole, partnership, corporation or cooperative", b.Entity)
	}
	if !oneOf(b.Activity, activities) {
		return fmt.Errorf("%q is not an activity: use manufacturer, repacker, trader, importer or distributor", b.Activity)
	}
	return nil
}

// Stage is where an application stands. The LTO and every product's CPR each
// move through the same stages.
type Stage string

const (
	NotStarted  Stage = "not_started"
	Preparing   Stage = "preparing"
	Filed       Stage = "filed"
	UnderReview Stage = "under_review"
	Deficiency  Stage = "deficiency" // the FDA has asked for more
	Approved    Stage = "approved"
)

var stageOrder = []Stage{NotStarted, Preparing, Filed, UnderReview, Deficiency, Approved}

// Lodged reports whether the application has reached the FDA.
func (s Stage) Lodged() bool {
	return s == Filed || s == UnderReview || s == Deficiency || s == Approved
}

// Application is one LTO or CPR application and the dates from its papers.
type Application struct {
	Stage          Stage  `json:"stage"`
	Number         string `json:"number"` // reference or licence/CPR number as printed
	FiledOn        Date   `json:"filedOn"`
	LastActivityOn Date   `json:"lastActivityOn"` // last word from or to the FDA
	ResponseDueOn  Date   `json:"responseDueOn"`  // deadline on a notice of deficiency
	ApprovedOn     Date   `json:"approvedOn"`
	ExpiresOn      Date   `json:"expiresOn"` // validity as printed; this tool asserts none
}

// ItemStatus is where one document in the pack stands.
type ItemStatus string

const (
	Pending       ItemStatus = "pending"
	Ready         ItemStatus = "ready"
	NotApplicable ItemStatus = "na"
)

// ItemState is the owner's mark against one checklist item. Note is free text:
// where the paper is kept, who is getting it notarized, what the FDA said.
type ItemState struct {
	Status ItemStatus `json:"status"`
	Note   string     `json:"note"`
}

// Product is one processed-food product heading for a CPR.
type Product struct {
	ID       string               `json:"id"`
	Name     string               `json:"name"`
	Brand    string               `json:"brand"`
	Variants int                  `json:"variants"` // flavours/formulations, each commonly its own CPR
	Answers  Answers              `json:"answers"`
	CPR      Application          `json:"cpr"`
	Items    map[string]ItemState `json:"items"`
}

// Dossier is everything the tool keeps: one establishment, its LTO, its
// products, and the owner's planning parameters.
type Dossier struct {
	Business Business             `json:"business"`
	LTO      Application          `json:"lto"`
	LTOItems map[string]ItemState `json:"ltoItems"`
	Products []Product            `json:"products"`
	Params   Params               `json:"params"`
}

// New is an empty dossier with the default parameters.
func New() *Dossier {
	d := &Dossier{Business: Business{Entity: SoleProprietor, Activity: Manufacturer}, Params: DefaultParams()}
	d.Normalise()
	return d
}

// Normalise fills anything a hand-edited or older data file left out.
func (d *Dossier) Normalise() {
	if d.Business.Entity == "" {
		d.Business.Entity = SoleProprietor
	}
	if d.Business.Activity == "" {
		d.Business.Activity = Manufacturer
	}
	if d.LTO.Stage == "" {
		d.LTO.Stage = NotStarted
	}
	if d.LTOItems == nil {
		d.LTOItems = map[string]ItemState{}
	}
	if d.Products == nil {
		d.Products = []Product{}
	}
	for i := range d.Products {
		p := &d.Products[i]
		if p.Items == nil {
			p.Items = map[string]ItemState{}
		}
		if p.CPR.Stage == "" {
			p.CPR.Stage = NotStarted
		}
		if p.Variants < 1 {
			p.Variants = 1
		}
		if p.Answers.Kind == "" {
			p.Answers.Kind = Processed
		}
		if p.Answers.Storage == "" {
			p.Answers.Storage = ShelfStable
		}
	}
	d.Params = d.Params.normalise()
}

// Product finds a product by id.
func (d *Dossier) Product(id string) (*Product, bool) {
	for i := range d.Products {
		if d.Products[i].ID == id {
			return &d.Products[i], true
		}
	}
	return nil, false
}

// PutProduct adds a product, or updates the name, brand, variants and answers
// of an existing one. Its CPR stage and checklist marks are kept on update.
func (d *Dossier) PutProduct(in Product) (Product, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return Product{}, fmt.Errorf("a product needs a name")
	}
	if in.Variants < 1 {
		in.Variants = 1
	}
	if in.Variants > 500 {
		return Product{}, fmt.Errorf("%d variants is more than this tool will plan for", in.Variants)
	}
	if in.Answers.Kind == "" {
		in.Answers.Kind = Processed
	}
	if in.Answers.Storage == "" {
		in.Answers.Storage = ShelfStable
	}
	if err := in.Answers.Validate(); err != nil {
		return Product{}, err
	}
	if existing, ok := d.Product(in.ID); ok && in.ID != "" {
		existing.Name, existing.Brand, existing.Variants, existing.Answers = in.Name, strings.TrimSpace(in.Brand), in.Variants, in.Answers
		return *existing, nil
	}
	in.ID = d.nextID()
	in.Brand = strings.TrimSpace(in.Brand)
	in.CPR = Application{Stage: NotStarted}
	in.Items = map[string]ItemState{}
	d.Products = append(d.Products, in)
	return in, nil
}

// RemoveProduct deletes a product and everything recorded against it.
func (d *Dossier) RemoveProduct(id string) bool {
	for i := range d.Products {
		if d.Products[i].ID == id {
			d.Products = append(d.Products[:i], d.Products[i+1:]...)
			return true
		}
	}
	return false
}

func (d *Dossier) nextID() string {
	for n := len(d.Products) + 1; ; n++ {
		id := fmt.Sprintf("p%d", n)
		if _, taken := d.Product(id); !taken {
			return id
		}
	}
}

func oneOf[T comparable](v T, set []T) bool {
	for _, s := range set {
		if v == s {
			return true
		}
	}
	return false
}
