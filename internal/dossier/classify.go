package dossier

import "fmt"

// Kind is what the product broadly is.
type Kind string

const (
	Processed    Kind = "processed"  // processed or prepackaged food
	Supplement   Kind = "supplement" // food supplement
	InfantFood   Kind = "infant"     // food for infants and young children, incl. formula
	BottledWater Kind = "water"      // packaged drinking water
	RawAgri      Kind = "raw_agri"   // fresh, unprocessed plant produce
	RawMeat      Kind = "raw_meat"   // fresh meat, poultry or fish, not processed
)

// Storage is how the product is kept once packed.
type Storage string

const (
	ShelfStable Storage = "shelf_stable"
	Chilled     Storage = "chilled"
	Frozen      Storage = "frozen"
)

// Staple names a product that a Philippine fortification or iodization law
// covers by name.
type Staple string

const (
	NoStaple Staple = ""
	Rice     Staple = "rice"
	Flour    Staple = "flour" // wheat flour
	Sugar    Staple = "sugar" // refined sugar
	Oil      Staple = "oil"   // cooking oil
	Salt     Staple = "salt"
)

var kinds = []Kind{Processed, Supplement, InfantFood, BottledWater, RawAgri, RawMeat}
var storages = []Storage{ShelfStable, Chilled, Frozen}
var staples = []Staple{NoStaple, Rice, Flour, Sugar, Oil, Salt}

// Answers is the classifier questionnaire for one product.
type Answers struct {
	Kind       Kind     `json:"kind"`
	Storage    Storage  `json:"storage"`
	Hermetic   bool     `json:"hermetic"`   // sealed can, glass jar or retort pouch
	Acidified  bool     `json:"acidified"`  // low-acid ingredients brought to safe pH by adding acid
	ReadyToEat bool     `json:"readyToEat"` // eaten without further cooking
	PH         *float64 `json:"ph"`         // measured equilibrium pH, nil if not measured
	AW         *float64 `json:"aw"`         // measured water activity, nil if not measured
	Staple     Staple   `json:"staple"`
	Organic    bool     `json:"organic"`   // "organic" appears on the label
	Claims     bool     `json:"claims"`    // nutrient-content or health claims on the label
	MeatBased  bool     `json:"meatBased"` // processed product made mainly of meat
}

// Validate refuses answers outside their ranges.
func (a Answers) Validate() error {
	if !oneOf(a.Kind, kinds) {
		return fmt.Errorf("%q is not a product kind", a.Kind)
	}
	if !oneOf(a.Storage, storages) {
		return fmt.Errorf("%q is not a storage condition: use shelf_stable, chilled or frozen", a.Storage)
	}
	if !oneOf(a.Staple, staples) {
		return fmt.Errorf("%q is not a staple this tool knows", a.Staple)
	}
	if a.PH != nil && (*a.PH < 0 || *a.PH > 14) {
		return fmt.Errorf("pH %.2f is outside 0 to 14", *a.PH)
	}
	if a.AW != nil && (*a.AW < 0 || *a.AW > 1) {
		return fmt.Errorf("water activity %.3f is outside 0 to 1", *a.AW)
	}
	return nil
}

// Tier is this tool's screening of how much a product's safety rests on
// process control. The FDA assigns the official category; the tier only
// decides which documents and how much lead time the plan assumes.
type Tier string

const (
	Low     Tier = "low"
	Medium  Tier = "medium"
	High    Tier = "high"
	Outside Tier = "outside" // not a processed-food CPR on these answers
)

// Flag switches on extra documents in the CPR pack.
type Flag string

const (
	FlagLACF       Flag = "lacf"
	FlagAcidified  Flag = "acidified"
	FlagFortify    Flag = "fortify"
	FlagIodize     Flag = "iodize"
	FlagSupplement Flag = "supplement"
	FlagInfant     Flag = "infant"
	FlagOrganic    Flag = "organic"
	FlagClaims     Flag = "claims"
	FlagWater      Flag = "water"
	FlagMeat       Flag = "meat"
	FlagUnmeasured Flag = "unmeasured" // pH or aw needed but not given
)

// Classification is the classifier's answer and its reasons, in words.
type Classification struct {
	Tier    Tier     `json:"tier"`
	Label   string   `json:"label"`
	Reasons []string `json:"reasons"`
	Flags   []Flag   `json:"flags"`
}

// Has reports whether a flag is set.
func (c Classification) Has(f Flag) bool { return oneOf(f, c.Flags) }

// The two hurdles below are the internationally used boundaries for low-acid
// and acidified foods: pH above 4.6 with water activity above 0.85 is where
// Clostridium botulinum can grow in a sealed container.
const (
	LowAcidPH = 4.6
	LowAcidAW = 0.85
)

// Classify screens one product. It never returns an FDA category number; it
// returns a tier with the reasons it was given, and the flags that add
// documents to the pack.
func Classify(a Answers) Classification {
	c := Classification{Reasons: []string{}, Flags: []Flag{}}
	flag := func(f Flag, reason string) {
		c.Flags = append(c.Flags, f)
		if reason != "" {
			c.Reasons = append(c.Reasons, reason)
		}
	}

	switch a.Kind {
	case RawAgri:
		c.Tier = Outside
		c.Reasons = append(c.Reasons, "Fresh, unprocessed plant produce: under the Food Safety Act of 2013 (RA 10611) primary and postharvest fresh food sits with Department of Agriculture agencies, not FDA processed-food registration. Once you process or prepack it, answer again as processed food.")
		return c.finish()
	case RawMeat:
		c.Tier = Outside
		c.Reasons = append(c.Reasons, "Fresh meat, poultry or fish: under RA 10611 fresh food of animal origin sits with Department of Agriculture agencies (meat with the National Meat Inspection Service). Processed products made from it are a different question — answer again as processed food.")
		return c.finish()
	}

	c.Tier = Medium
	raise := func(t Tier, reason string) {
		if c.Tier != High { // nothing lowers a product once something has raised it
			c.Tier = t
		}
		c.Reasons = append(c.Reasons, reason)
	}

	switch a.Kind {
	case InfantFood:
		flag(FlagInfant, "")
		raise(High, "Food for infants and young children: treated as the highest tier; breastmilk substitutes also fall under the Milk Code (Executive Order No. 51).")
	case Supplement:
		flag(FlagSupplement, "Food supplement: registered as food, with its own label statement and no therapeutic claims.")
	case BottledWater:
		flag(FlagWater, "Packaged drinking water: potability against the Philippine National Standards for Drinking Water is part of the pack.")
	}

	lowAcid := (a.PH == nil || *a.PH > LowAcidPH) && (a.AW == nil || *a.AW > LowAcidAW)
	sealedStable := a.Hermetic && a.Storage == ShelfStable && a.Kind != BottledWater
	switch {
	case sealedStable && a.Acidified:
		flag(FlagAcidified, "")
		raise(High, "Acidified food in a sealed, shelf-stable pack: safety rests on holding pH at or below 4.6, so pH control records are part of the pack.")
	case sealedStable && lowAcid:
		flag(FlagLACF, "")
		if a.PH == nil || a.AW == nil {
			flag(FlagUnmeasured, "")
			raise(High, "Sealed and shelf-stable with pH or water activity not measured: treated as a low-acid canned food until a measurement says otherwise.")
		} else {
			raise(High, fmt.Sprintf("Low-acid canned food: sealed, shelf-stable, pH %.2f above 4.6 and water activity %.3f above 0.85 — needs a validated thermal process.", *a.PH, *a.AW))
		}
	case a.Storage != ShelfStable && a.ReadyToEat:
		raise(Medium, "Ready-to-eat and kept chilled or frozen: depends on cold-chain control.")
	case a.Storage == ShelfStable && a.AW != nil && *a.AW <= LowAcidAW:
		raise(Low, fmt.Sprintf("Shelf-stable with water activity %.3f at or below 0.85: dry enough that pathogens do not grow.", *a.AW))
	case a.Storage == ShelfStable && a.PH != nil && *a.PH <= LowAcidPH:
		raise(Low, fmt.Sprintf("Shelf-stable and naturally acid, pH %.2f at or below 4.6.", *a.PH))
	case a.Storage == ShelfStable && a.PH == nil && a.AW == nil && a.Kind != BottledWater:
		flag(FlagUnmeasured, "")
		c.Reasons = append(c.Reasons, "Shelf-stable but neither pH nor water activity measured: held at medium until a measurement places it lower.")
	}

	switch a.Staple {
	case Rice, Flour, Sugar, Oil:
		flag(FlagFortify, fmt.Sprintf("%s is a staple covered by the Philippine Food Fortification Act of 2000 (RA 8976).", stapleName(a.Staple)))
	case Salt:
		flag(FlagIodize, "Salt for human consumption must be iodized under the ASIN Law (RA 8172).")
	}
	if a.Organic {
		flag(FlagOrganic, "An organic claim needs certification under the Organic Agriculture Act of 2010 (RA 10068).")
	}
	if a.Claims {
		flag(FlagClaims, "Nutrient-content or health claims need substantiation on file.")
	}
	if a.MeatBased {
		flag(FlagMeat, "Mainly meat: confirm with both the FDA and the National Meat Inspection Service which of them registers this product and licenses the plant.")
	}
	return c.finish()
}

func (c Classification) finish() Classification {
	c.Label = TierLabel(c.Tier)
	return c
}

// TierLabel is the words shown for a tier.
func TierLabel(t Tier) string {
	switch t {
	case Low:
		return "Lower risk (screening)"
	case Medium:
		return "Medium risk (screening)"
	case High:
		return "Higher risk (screening)"
	}
	return "Outside FDA processed-food registration"
}

func stapleName(s Staple) string {
	return map[Staple]string{Rice: "Rice", Flour: "Wheat flour", Sugar: "Refined sugar", Oil: "Cooking oil", Salt: "Salt"}[s]
}
