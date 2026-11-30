// SPDX-License-Identifier: Apache-2.0

// reconciliation_attribution_test.go is the executable witness for the
// ATTRIBUTION of a reconciliation of the declared obligations.
//
// The declared obligations of a work item ARE the engineering state. A
// REMOVAL of one narrows that state, so it must carry an explicit acting
// authority. An ADDITIVE change and a REPLACEMENT at the same cardinality
// only strengthen or refine the obligation and remain ordinary
// maintenance.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02, W1.

package service

import (
	"path/filepath"
	"testing"

	"github.com/s1onique/leamas/internal/ledger/store"
)

// TestReconciliationOfDeclaredObligationsRequiresAttribution proves that a
// REMOVAL of a declared obligation is attributable.
//
// The acceptance criteria ARE the obligation. Removing one narrows the
// engineering state, so it must carry an explicit acting authority. An
// ADDITIVE change and a REPLACEMENT at the same cardinality are ordinary
// maintenance and remain permitted without one.
func TestReconciliationOfDeclaredObligationsRequiresAttribution(t *testing.T) {
	repoRoot := t.TempDir()
	svc := New(store.New(filepath.Join(repoRoot, ".leamas", "ledger"))).WithRepoRoot(repoRoot)
	if err := svc.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	item, err := svc.CreateItem("tx-create", CreateItemOptions{
		EpicID:   "EPIC-A",
		ItemID:   "ITEM-1",
		Title:    "item",
		Criteria: []string{"criterion A", "criterion B"},
	})
	if err != nil {
		t.Fatalf("create item: %v", err)
	}

	// A REMOVAL without an acting authority is REFUSED.
	_, err = svc.UpdateItem("tx-update", UpdateItemOptions{
		ScopedID:    item.Scoped(),
		ExpectedRev: item.Revision,
		Criteria:    []string{"criterion A"},
	})
	if err == nil {
		t.Fatal("expected the removal of a declared obligation to be refused " +
			"without an explicit acting authority")
	}

	// The canonical state is conserved by the refused update.
	l, err := svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	unchanged, _ := l.ItemByScoped(item.Scoped())
	if len(unchanged.AcceptanceCriteria) != 2 {
		t.Fatalf("acceptance criteria = %v, want the refused removal to change nothing",
			unchanged.AcceptanceCriteria)
	}

	// The SAME removal WITH an acting authority is permitted, and the
	// attribution is recorded durably.
	updated, err := svc.UpdateItem("tx-update", UpdateItemOptions{
		ScopedID:        item.Scoped(),
		ExpectedRev:     unchanged.Revision,
		Criteria:        []string{"criterion A"},
		CorrectionActor: "act-factory-fwl-adoption-amendment-02",
		CorrectionNote:  "the second criterion was transferred to the portability obligation",
	})
	if err != nil {
		t.Fatalf("expected the attributed reconciliation to be permitted: %v", err)
	}
	if updated.CorrectionActor != "act-factory-fwl-adoption-amendment-02" {
		t.Fatalf("correction actor = %q, want the acting authority to be recorded",
			updated.CorrectionActor)
	}
	if len(updated.AcceptanceCriteria) != 1 {
		t.Fatalf("acceptance criteria = %v, want the reconciled set", updated.AcceptanceCriteria)
	}
}

// TestAdditiveObligationChangeNeedsNoAttribution proves that an ADDITIVE
// change is ordinary maintenance and is not gated by the attribution rule.
func TestAdditiveObligationChangeNeedsNoAttribution(t *testing.T) {
	repoRoot := t.TempDir()
	svc := New(store.New(filepath.Join(repoRoot, ".leamas", "ledger"))).WithRepoRoot(repoRoot)
	if err := svc.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	item, err := svc.CreateItem("tx-create", CreateItemOptions{
		EpicID:   "EPIC-A",
		ItemID:   "ITEM-1",
		Title:    "item",
		Criteria: []string{"criterion A"},
	})
	if err != nil {
		t.Fatalf("create item: %v", err)
	}
	if _, err := svc.UpdateItem("tx-update", UpdateItemOptions{
		ScopedID:    item.Scoped(),
		ExpectedRev: item.Revision,
		Criteria:    []string{"criterion A", "criterion B"},
	}); err != nil {
		t.Fatalf("expected the additive change to be permitted: %v", err)
	}
}
