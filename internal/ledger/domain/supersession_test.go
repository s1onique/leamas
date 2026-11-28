package domain

import "testing"

// supersededLedger builds a canonical ledger with one superseded record and
// its carrier.
func supersededLedger(source, carrier WorkItem) Ledger {
	return Ledger{
		SchemaVersion: LedgerSchemaVersion,
		Items:         []WorkItem{source, carrier},
	}
}

// TestValidateSupersessionRejectsCarrierCriteriaLoss proves that the
// canonical validator enforces the criteria conservation of the surviving
// carrier.
//
// The carrier carries the obligation of the superseded record. A carrier that
// does not declare the conserved criterion would silently lose it.
func TestValidateSupersessionRejectsCarrierCriteriaLoss(t *testing.T) {
	l := supersededLedger(
		WorkItem{
			SchemaVersion:      LedgerSchemaVersion,
			EpicID:             "EPIC-A",
			ItemID:             "ITEM-A",
			Title:              "A",
			Kind:               ItemKindTask,
			Lifecycle:          LifecycleOpen,
			Acceptance:         AcceptanceWithdrawn,
			Revision:           1,
			AcceptanceCriteria: []string{"criterion X"},
			SupersededBy:       "EPIC-A/ITEM-B",
		},
		WorkItem{
			SchemaVersion:      LedgerSchemaVersion,
			EpicID:             "EPIC-A",
			ItemID:             "ITEM-B",
			Title:              "B",
			Kind:               ItemKindTask,
			Lifecycle:          LifecycleOpen,
			Acceptance:         AcceptancePending,
			Revision:           1,
			AcceptanceCriteria: []string{"criterion Y"},
		},
	)
	res := ValidateLedger(l)
	if res.OK() {
		t.Fatal("expected the lost criterion of the carrier to be rejected")
	}
	found := false
	for _, f := range res.Findings {
		if f.Code == CodeSupersessionNotConserved {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected the conservation finding, got %v", res.Findings)
	}
}

// TestValidateSupersessionRejectsWithdrawnCarrier proves that the surviving
// carrier must be able to carry the obligation.
func TestValidateSupersessionRejectsWithdrawnCarrier(t *testing.T) {
	l := supersededLedger(
		WorkItem{
			SchemaVersion:      LedgerSchemaVersion,
			EpicID:             "EPIC-A",
			ItemID:             "ITEM-A",
			Title:              "A",
			Kind:               ItemKindTask,
			Lifecycle:          LifecycleOpen,
			Acceptance:         AcceptanceWithdrawn,
			Revision:           1,
			AcceptanceCriteria: []string{"criterion X"},
			SupersededBy:       "EPIC-A/ITEM-B",
		},
		WorkItem{
			SchemaVersion:      LedgerSchemaVersion,
			EpicID:             "EPIC-A",
			ItemID:             "ITEM-B",
			Title:              "B",
			Kind:               ItemKindTask,
			Lifecycle:          LifecycleOpen,
			Acceptance:         AcceptanceWithdrawn,
			Revision:           1,
			AcceptanceCriteria: []string{"criterion X"},
		},
	)
	res := ValidateLedger(l)
	if res.OK() {
		t.Fatal("expected the withdrawn carrier to be rejected")
	}
	found := false
	for _, f := range res.Findings {
		if f.Code == CodeSupersessionCarrierInvalid {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected the carrier finding, got %v", res.Findings)
	}
}

// TestValidateSupersessionRejectsLostLiveQualification proves that the live
// qualification requirement of the superseded record must survive on the
// surviving carrier.
func TestValidateSupersessionRejectsLostLiveQualification(t *testing.T) {
	l := supersededLedger(
		WorkItem{
			SchemaVersion:      LedgerSchemaVersion,
			EpicID:             "EPIC-A",
			ItemID:             "ITEM-A",
			Title:              "A",
			Kind:               ItemKindTask,
			Lifecycle:          LifecycleOpen,
			Acceptance:         AcceptanceWithdrawn,
			Revision:           1,
			AcceptanceCriteria: []string{"live qualification must pass"},
			RequiresLiveGate:   true,
			SupersededBy:       "EPIC-A/ITEM-B",
		},
		WorkItem{
			SchemaVersion:      LedgerSchemaVersion,
			EpicID:             "EPIC-A",
			ItemID:             "ITEM-B",
			Title:              "B",
			Kind:               ItemKindTask,
			Lifecycle:          LifecycleOpen,
			Acceptance:         AcceptancePending,
			Revision:           1,
			AcceptanceCriteria: []string{"live qualification must pass"},
		},
	)
	res := ValidateLedger(l)
	if res.OK() {
		t.Fatal("expected the lost live qualification to be rejected")
	}
	found := false
	for _, f := range res.Findings {
		if f.Code == CodeSupersessionNotConserved {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected the conservation finding, got %v", res.Findings)
	}
}

// TestValidateSupersessionConservesCriteriaAcrossChain proves that the
// conservation invariant holds across a CHAIN of carriers.
//
// A is superseded by B, and B is superseded by C. C is the surviving carrier
// of the whole chain and must declare the criteria of A as well.
func TestValidateSupersessionConservesCriteriaAcrossChain(t *testing.T) {
	l := Ledger{
		SchemaVersion: LedgerSchemaVersion,
		Items: []WorkItem{
			{
				SchemaVersion:      LedgerSchemaVersion,
				EpicID:             "EPIC-A",
				ItemID:             "ITEM-A",
				Title:              "A",
				Kind:               ItemKindTask,
				Lifecycle:          LifecycleOpen,
				Acceptance:         AcceptanceWithdrawn,
				Revision:           1,
				AcceptanceCriteria: []string{"criterion X"},
				SupersededBy:       "EPIC-A/ITEM-B",
			},
			{
				SchemaVersion:      LedgerSchemaVersion,
				EpicID:             "EPIC-A",
				ItemID:             "ITEM-B",
				Title:              "B",
				Kind:               ItemKindTask,
				Lifecycle:          LifecycleOpen,
				Acceptance:         AcceptanceWithdrawn,
				Revision:           1,
				AcceptanceCriteria: []string{"criterion X", "criterion Y"},
				SupersededBy:       "EPIC-A/ITEM-C",
			},
			{
				SchemaVersion:      LedgerSchemaVersion,
				EpicID:             "EPIC-A",
				ItemID:             "ITEM-C",
				Title:              "C",
				Kind:               ItemKindTask,
				Lifecycle:          LifecycleOpen,
				Acceptance:         AcceptancePending,
				Revision:           1,
				AcceptanceCriteria: []string{"criterion Y"},
			},
		},
	}
	res := ValidateLedger(l)
	if res.OK() {
		t.Fatal("expected the lost criterion across the carrier chain to be rejected")
	}
	found := false
	for _, f := range res.Findings {
		if f.Code == CodeSupersessionNotConserved {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected the conservation finding, got %v", res.Findings)
	}
}

// TestValidateSupersessionRejectsCycle proves that the canonical validator
// enforces the supersession invariants.
//
// The validator is the SINGLE authority of the canonical state: a state that
// carries a supersession cycle or an outstanding obligation on a superseded
// record is NOT an acceptable canonical state.
func TestValidateSupersessionRejectsCycle(t *testing.T) {
	l := Ledger{
		SchemaVersion: LedgerSchemaVersion,
		Items: []WorkItem{
			{
				SchemaVersion: LedgerSchemaVersion,
				EpicID:        "EPIC-A",
				ItemID:        "ITEM-A",
				Title:         "A",
				Kind:          ItemKindTask,
				Lifecycle:     LifecycleOpen,
				Acceptance:    AcceptanceWithdrawn,
				Revision:      1,
				SupersededBy:  "EPIC-A/ITEM-B",
			},
			{
				SchemaVersion: LedgerSchemaVersion,
				EpicID:        "EPIC-A",
				ItemID:        "ITEM-B",
				Title:         "B",
				Kind:          ItemKindTask,
				Lifecycle:     LifecycleOpen,
				Acceptance:    AcceptanceWithdrawn,
				Revision:      1,
				SupersededBy:  "EPIC-A/ITEM-A",
			},
		},
	}
	res := ValidateLedger(l)
	if res.OK() {
		t.Fatal("expected the supersession cycle to be rejected")
	}
	found := false
	for _, f := range res.Findings {
		if f.Code == CodeSupersessionCycle {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected the supersession cycle finding, got %v", res.Findings)
	}
}

// TestValidateSupersessionRejectsOutstandingObligation proves that a
// superseded record may not carry an outstanding obligation.
//
// It must not stand as a second live obligation next to its carrier.
func TestValidateSupersessionRejectsOutstandingObligation(t *testing.T) {
	l := Ledger{
		SchemaVersion: LedgerSchemaVersion,
		Items: []WorkItem{
			{
				SchemaVersion: LedgerSchemaVersion,
				EpicID:        "EPIC-A",
				ItemID:        "ITEM-A",
				Title:         "A",
				Kind:          ItemKindTask,
				Lifecycle:     LifecycleOpen,
				Acceptance:    AcceptancePending,
				Revision:      1,
				SupersededBy:  "EPIC-A/ITEM-B",
			},
			{
				SchemaVersion: LedgerSchemaVersion,
				EpicID:        "EPIC-A",
				ItemID:        "ITEM-B",
				Title:         "B",
				Kind:          ItemKindTask,
				Lifecycle:     LifecycleOpen,
				Acceptance:    AcceptancePending,
				Revision:      1,
			},
		},
	}
	res := ValidateLedger(l)
	if res.OK() {
		t.Fatal("expected the outstanding obligation on a superseded record to be rejected")
	}
	found := false
	for _, f := range res.Findings {
		if f.Code == CodeSupersessionNotConserved {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected the supersession conservation finding, got %v", res.Findings)
	}
}

// TestValidateSupersessionAcceptsConservedState proves that a valid
// supersession is an acceptable canonical state.
func TestValidateSupersessionAcceptsConservedState(t *testing.T) {
	l := Ledger{
		SchemaVersion: LedgerSchemaVersion,
		Items: []WorkItem{
			{
				SchemaVersion: LedgerSchemaVersion,
				EpicID:        "EPIC-A",
				ItemID:        "ITEM-A",
				Title:         "A",
				Kind:          ItemKindTask,
				Lifecycle:     LifecycleOpen,
				Acceptance:    AcceptanceWithdrawn,
				Revision:      1,
				SupersededBy:  "EPIC-A/ITEM-B",
			},
			{
				SchemaVersion: LedgerSchemaVersion,
				EpicID:        "EPIC-A",
				ItemID:        "ITEM-B",
				Title:         "B",
				Kind:          ItemKindTask,
				Lifecycle:     LifecycleOpen,
				Acceptance:    AcceptancePending,
				Revision:      1,
			},
		},
	}
	res := ValidateLedger(l)
	if !res.OK() {
		t.Fatalf("expected the conserved supersession to be accepted, got %v", res.Errors())
	}
}
