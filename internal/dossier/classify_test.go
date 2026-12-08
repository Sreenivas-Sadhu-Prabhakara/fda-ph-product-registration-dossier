package dossier

import "testing"

func f(v float64) *float64 { return &v }

func TestClassifyTiers(t *testing.T) {
	cases := []struct {
		name  string
		a     Answers
		tier  Tier
		flags []Flag
	}{
		{"canned corned beef style, measured", Answers{Kind: Processed, Storage: ShelfStable, Hermetic: true, PH: f(6.2), AW: f(0.97), MeatBased: true}, High, []Flag{FlagLACF, FlagMeat}},
		{"sealed jar, nothing measured", Answers{Kind: Processed, Storage: ShelfStable, Hermetic: true}, High, []Flag{FlagLACF, FlagUnmeasured}},
		{"bottled pickled vegetables", Answers{Kind: Processed, Storage: ShelfStable, Hermetic: true, Acidified: true, PH: f(4.2)}, High, []Flag{FlagAcidified}},
		{"sealed tomato sauce, naturally acid", Answers{Kind: Processed, Storage: ShelfStable, Hermetic: true, PH: f(4.2), AW: f(0.97)}, Low, nil},
		{"banana chips, dry", Answers{Kind: Processed, Storage: ShelfStable, AW: f(0.45)}, Low, nil},
		{"dried mango, sealed pouch but dry", Answers{Kind: Processed, Storage: ShelfStable, Hermetic: true, PH: f(5.0), AW: f(0.65)}, Low, nil},
		{"calamansi concentrate", Answers{Kind: Processed, Storage: ShelfStable, PH: f(2.8)}, Low, nil},
		{"frozen siomai", Answers{Kind: Processed, Storage: Frozen, ReadyToEat: true}, Medium, nil},
		{"shelf-stable, not measured", Answers{Kind: Processed, Storage: ShelfStable}, Medium, []Flag{FlagUnmeasured}},
		{"chilled raw marinated, not RTE", Answers{Kind: Processed, Storage: Chilled}, Medium, nil},
		{"infant cereal, dry", Answers{Kind: InfantFood, Storage: ShelfStable, AW: f(0.3)}, High, []Flag{FlagInfant}},
		{"supplement capsules, dry", Answers{Kind: Supplement, Storage: ShelfStable, AW: f(0.3), Claims: true}, Low, []Flag{FlagSupplement, FlagClaims}},
		{"bottled water", Answers{Kind: BottledWater, Storage: ShelfStable, Hermetic: true}, Medium, []Flag{FlagWater}},
		{"fortified flour", Answers{Kind: Processed, Storage: ShelfStable, AW: f(0.6), Staple: Flour}, Low, []Flag{FlagFortify}},
		{"iodized salt, organic", Answers{Kind: Processed, Storage: ShelfStable, AW: f(0.75), Staple: Salt, Organic: true}, Low, []Flag{FlagIodize, FlagOrganic}},
		{"fresh mangoes", Answers{Kind: RawAgri, Storage: Chilled}, Outside, nil},
		{"fresh pork", Answers{Kind: RawMeat, Storage: Chilled}, Outside, nil},
	}
	for _, c := range cases {
		got := Classify(c.a)
		if got.Tier != c.tier {
			t.Errorf("%s: tier %s, want %s (%v)", c.name, got.Tier, c.tier, got.Reasons)
		}
		if len(got.Flags) != len(c.flags) {
			t.Errorf("%s: flags %v, want %v", c.name, got.Flags, c.flags)
			continue
		}
		for _, fl := range c.flags {
			if !got.Has(fl) {
				t.Errorf("%s: missing flag %s in %v", c.name, fl, got.Flags)
			}
		}
		if len(got.Reasons) == 0 && got.Tier != Medium {
			t.Errorf("%s: a %s tier must say why", c.name, got.Tier)
		}
		if got.Label != TierLabel(got.Tier) {
			t.Errorf("%s: label %q", c.name, got.Label)
		}
	}
}

func TestClassifyBoundariesAreInclusive(t *testing.T) {
	// pH exactly 4.6 or aw exactly 0.85 is on the safe side of the hurdle.
	at := Classify(Answers{Kind: Processed, Storage: ShelfStable, Hermetic: true, PH: f(4.6), AW: f(0.99)})
	if at.Tier != Low || at.Has(FlagLACF) {
		t.Errorf("pH 4.6 sealed: %s %v", at.Tier, at.Flags)
	}
	over := Classify(Answers{Kind: Processed, Storage: ShelfStable, Hermetic: true, PH: f(4.61), AW: f(0.851)})
	if over.Tier != High || !over.Has(FlagLACF) {
		t.Errorf("pH 4.61 aw 0.851 sealed: %s %v", over.Tier, over.Flags)
	}
}

func TestInfantStaysHighEvenWhenDry(t *testing.T) {
	if got := Classify(Answers{Kind: InfantFood, Storage: ShelfStable, AW: f(0.2)}); got.Tier != High {
		t.Errorf("dry infant food lowered to %s", got.Tier)
	}
}

func TestAnswersValidate(t *testing.T) {
	ok := Answers{Kind: Processed, Storage: Frozen}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := []Answers{
		{Kind: "candy", Storage: Frozen},
		{Kind: Processed, Storage: "warm"},
		{Kind: Processed, Storage: Frozen, Staple: "corn"},
		{Kind: Processed, Storage: Frozen, PH: f(15)},
		{Kind: Processed, Storage: Frozen, AW: f(1.2)},
	}
	for _, a := range bad {
		if a.Validate() == nil {
			t.Errorf("accepted %+v", a)
		}
	}
}
