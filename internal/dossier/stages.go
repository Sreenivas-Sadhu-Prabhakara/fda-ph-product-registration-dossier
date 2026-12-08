package dossier

import (
	"fmt"
	"strings"
)

// SetLTO records the licence-to-operate application. Moving it to the FDA
// (filed or beyond) for the first time needs every required document ready.
func (d *Dossier) SetLTO(in Application) error {
	if err := checkApplication(d.LTO, in, Outstanding(d.LTOChecklist()), "the LTO"); err != nil {
		return err
	}
	d.LTO = in
	return nil
}

// SetCPR records one product's CPR application. A CPR is filed under a valid
// LTO, so it cannot reach the FDA before the LTO is approved, nor on a day the
// LTO has already expired.
func (d *Dossier) SetCPR(productID string, in Application) error {
	p, ok := d.Product(productID)
	if !ok {
		return fmt.Errorf("no product %q", productID)
	}
	if in.Stage.Lodged() {
		if Classify(p.Answers).Tier == Outside {
			return fmt.Errorf("%s is outside FDA processed-food registration on its answers; change the answers if it is processed", p.Name)
		}
		if d.LTO.Stage != Approved {
			return fmt.Errorf("a CPR is filed under a valid LTO: record the LTO as approved first")
		}
		if !in.FiledOn.Zero() && in.FiledOn.Before(d.LTO.ApprovedOn) {
			return fmt.Errorf("the CPR filing date %s is before the LTO was approved on %s", in.FiledOn, d.LTO.ApprovedOn)
		}
		if !in.FiledOn.Zero() && !d.LTO.ExpiresOn.Zero() && in.FiledOn.After(d.LTO.ExpiresOn) {
			return fmt.Errorf("the LTO expired on %s, before the CPR filing date %s", d.LTO.ExpiresOn, in.FiledOn)
		}
	}
	if err := checkApplication(p.CPR, in, Outstanding(d.CPRChecklist(*p)), "the CPR for "+p.Name); err != nil {
		return err
	}
	p.CPR = in
	return nil
}

func checkApplication(prev, in Application, outstanding []string, what string) error {
	if !oneOf(in.Stage, stageOrder) {
		return fmt.Errorf("%q is not a stage", in.Stage)
	}
	if len(in.Number) > 100 {
		return fmt.Errorf("a reference number is limited to 100 characters")
	}
	if in.Stage.Lodged() {
		if in.FiledOn.Zero() {
			return fmt.Errorf("record the date %s was filed", what)
		}
		if !prev.Stage.Lodged() && len(outstanding) > 0 {
			return fmt.Errorf("%s still has %d required document(s) pending: %s — mark each ready, or not applicable if it truly is not",
				what, len(outstanding), strings.Join(outstanding, "; "))
		}
	}
	if !in.LastActivityOn.Zero() && !in.FiledOn.Zero() && in.LastActivityOn.Before(in.FiledOn) {
		return fmt.Errorf("the last activity on %s is before the filing date %s", in.LastActivityOn, in.FiledOn)
	}
	if in.Stage == Approved {
		if in.ApprovedOn.Zero() {
			return fmt.Errorf("record the date %s was approved", what)
		}
		if in.ApprovedOn.Before(in.FiledOn) {
			return fmt.Errorf("the approval date %s is before the filing date %s", in.ApprovedOn, in.FiledOn)
		}
		if !in.ExpiresOn.Zero() && !in.ExpiresOn.After(in.ApprovedOn) {
			return fmt.Errorf("the expiry date %s must be after the approval date %s", in.ExpiresOn, in.ApprovedOn)
		}
	}
	return nil
}
