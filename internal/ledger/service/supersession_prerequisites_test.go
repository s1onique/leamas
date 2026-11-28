package service

import (
	"errors"
	"testing"

	"github.com/s1onique/leamas/internal/ledger/domain"
)

// TestSupersedeRequiresConservedPrerequisites proves the D1 repair at the
// supersession authority: a carrier that does not conserve the load-bearing
// prerequisites of the superseded record is refused, and the canonical bytes
// are unchanged.
//
// The obligation of the superseded record includes the constraint that made
// it unexecutable. The carrier would otherwise become executable
// independently of that constraint.
func TestSupersedeRequiresConservedPrerequisites(t *testing.T) {
	svc := newTestService(t)
	prereq, err := svc.CreateItem("tx-p", CreateItemOptions{
		EpicID:   "EPIC-A",
		ItemID:   "ITEM-P",
		Title:    "Pending prerequisite",
		Criteria: []string{"the criterion of the prerequisite"},
	})
	if err != nil {
		t.Fatalf("create P: %v", err)
	}
	source, err := svc.CreateItem("tx-a", CreateItemOptions{
		EpicID:   "EPIC-A",
		ItemID:   "ITEM-A",
		Title:    "Duplicate A",
		Criteria: []string{"the criterion"},
	})
	if err != nil {
		t.Fatalf("create A: %v", err)
	}
	carrier, err := svc.CreateItem("tx-b", CreateItemOptions{
		EpicID:   "EPIC-A",
		ItemID:   "ITEM-B",
		Title:    "Carrier",
		Criteria: []string{"the criterion"},
	})
	if err != nil {
		t.Fatalf("create B: %v", err)
	}
	// A depends on the pending prerequisite P.
	linked, err := svc.Link("tx-link", LinkOptions{
		From:        source.Scoped(),
		To:          prereq.Scoped(),
		Kind:        domain.DependencyBlocks,
		ExpectedRev: source.Revision,
	})
	if err != nil {
		t.Fatalf("link A to P: %v", err)
	}

	before := ledgerBytes(t, svc.Store.Root)
	_, err = svc.Supersede("tx-sup", SupersedeOptions{
		ScopedID:     linked.Scoped(),
		SupersededBy: carrier.Scoped(),
		ExpectedRev:  linked.Revision,
		Actor:        "operator-1",
	})
	if err == nil {
		t.Fatal("expected the supersession that loses the prerequisite to be rejected")
	}
	if !errors.Is(err, ErrSupersessionRejected) {
		t.Fatalf("expected ErrSupersessionRejected, got %v", err)
	}
	after := ledgerBytes(t, svc.Store.Root)
	assertBytesUnchanged(t, before, after)

	// The carrier that CONSERVES the prerequisite is accepted.
	if _, err := svc.Link("tx-link-b", LinkOptions{
		From:        carrier.Scoped(),
		To:          prereq.Scoped(),
		Kind:        domain.DependencyBlocks,
		ExpectedRev: carrier.Revision,
	}); err != nil {
		t.Fatalf("link B to P: %v", err)
	}
	current, err := svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	live, _ := current.ItemByScoped(linked.Scoped())
	liveCarrier, _ := current.ItemByScoped(carrier.Scoped())
	if _, err := svc.Supersede("tx-sup-ok", SupersedeOptions{
		ScopedID:     live.Scoped(),
		SupersededBy: liveCarrier.Scoped(),
		ExpectedRev:  live.Revision,
		Actor:        "operator-1",
	}); err != nil {
		t.Fatalf("the supersession with a conserved prerequisite was rejected: %v", err)
	}
}
