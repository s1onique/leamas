// SPDX-License-Identifier: Apache-2.0

// ledger_adoption_authority_test.go is the executable witness for the
// CONVERGED ADOPTION AUTHORITY of the ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01
// amendment-02 correction.
//
// The defect this witnesses is concrete. The canonical obligation graph
// carried a SEMANTIC deadlock that no literal graph cycle expressed:
//
//	FWL-02 required the independent-consumer reusability evidence (K);
//	FWL-06A waited for FWL-02;
//	FWL-06B waited for FWL-06A;
//	FWL-06B produced the very evidence FWL-02 required.
//
// The witness exercises the REAL COMMITTED canonical inventory of this
// repository, not a synthetic fixture.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02, W1.

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s1onique/leamas/internal/ledger/domain"
	"github.com/s1onique/leamas/internal/ledger/service"
	"github.com/s1onique/leamas/internal/ledger/store"
)

// adoptionScope is the epic that carries the adoption obligations.
const adoptionScope = domain.EpicID("EPIC-LEAMAS-FACTORY-EVOLUTION")

// loadAdoptionLedger loads the REAL committed canonical records of this
// repository.
func loadAdoptionLedger(t *testing.T) (*service.Service, domain.Ledger) {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".leamas", "ledger"))
	if err != nil {
		t.Fatalf("resolve ledger root: %v", err)
	}
	if _, err := os.Stat(root); err != nil {
		t.Fatalf("the committed canonical ledger is missing: %v", err)
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	svc := service.New(store.New(root)).WithRepoRoot(repoRoot)
	l, err := svc.Load()
	if err != nil {
		t.Fatalf("load the committed canonical ledger: %v", err)
	}
	return svc, l
}

// adoptionItemByID returns the canonical record of the adoption item.
func adoptionItemByID(t *testing.T, l domain.Ledger, id string) domain.WorkItem {
	t.Helper()
	scoped := domain.ScopedItemID(string(adoptionScope) + "/" + id)
	it, ok := l.ItemByScoped(scoped)
	if !ok {
		t.Fatalf("the canonical record %s is missing", scoped.String())
	}
	return it
}

// blockingDependencies returns the blocking dependency references of the item.
func blockingDependencies(it domain.WorkItem) []string {
	var out []string
	for _, dep := range it.Dependencies {
		if dep.Kind.IsBlocking() {
			out = append(out, dep.Ref.String())
		}
	}
	return out
}

// containsString reports whether the slice contains the exact value.
func containsString(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

// eligibleForPilot reports whether the controlled pilot of the item is
// eligible: every blocking prerequisite must carry a current authority.
func eligibleForPilot(l domain.Ledger, it domain.WorkItem) bool {
	for _, dep := range blockingDependencies(it) {
		other, ok := l.ItemByScoped(domain.ScopedItemID(dep))
		if !ok {
			return false
		}
		if !domain.CurrentlyAuthorized(l, other) {
			return false
		}
	}
	return true
}

// TestAdoptionGraphHasNoSemanticDeadlock proves that the corrected canonical
// obligation graph expresses the mandatory eligibility relationship:
//
//	L (FWL-02) precedes K (FWL-06B);
//	K (FWL-06B) precedes P (FWL-06C and FWL-03);
//	I (FWL-06A) remains independently outstanding and is NOT a mandatory
//	prerequisite for starting a controlled K pilot.
func TestAdoptionGraphHasNoSemanticDeadlock(t *testing.T) {
	_, l := loadAdoptionLedger(t)

	lItem := adoptionItemByID(t, l, "FWL-02")
	kItem := adoptionItemByID(t, l, "FWL-06B")
	iItem := adoptionItemByID(t, l, "FWL-06A")
	pItem := adoptionItemByID(t, l, "FWL-06C")
	p2Item := adoptionItemByID(t, l, "FWL-03")

	// L precedes K.
	if !containsString(blockingDependencies(kItem), lItem.Scoped().String()) {
		t.Fatalf("FWL-06B must wait for FWL-02 (local adoption correctness); "+
			"its blocking dependencies are %v", blockingDependencies(kItem))
	}
	// K precedes P.
	if !containsString(blockingDependencies(pItem), kItem.Scoped().String()) {
		t.Fatalf("FWL-06C must wait for FWL-06B (the controlled independent-consumer "+
			"qualification); its blocking dependencies are %v", blockingDependencies(pItem))
	}
	if !containsString(blockingDependencies(p2Item), kItem.Scoped().String()) {
		t.Fatalf("FWL-03 must wait for FWL-06B; its blocking dependencies are %v",
			blockingDependencies(p2Item))
	}
	// I is NOT a mandatory prerequisite for K.
	if containsString(blockingDependencies(kItem), iItem.Scoped().String()) {
		t.Fatalf("FWL-06B must not wait for FWL-06A (independent-agent continuation); "+
			"its blocking dependencies are %v", blockingDependencies(kItem))
	}
	// I is not a mandatory prerequisite for P either.
	if containsString(blockingDependencies(pItem), iItem.Scoped().String()) {
		t.Fatalf("FWL-06C must not wait for FWL-06A; its blocking dependencies are %v",
			blockingDependencies(pItem))
	}
	// The withdrawn edges are CONSERVED: the historical relationship is not
	// erased. FWL-06C never carried the FWL-06A edge, so only the records
	// that DID carry it conserve it.
	for _, it := range []domain.WorkItem{kItem, p2Item} {
		if len(it.WithdrawnRelations) == 0 {
			t.Fatalf("%s carries no withdrawn relation: the historical dependency "+
				"was erased instead of conserved", it.Scoped().String())
		}
		found := false
		for _, rel := range it.WithdrawnRelations {
			if rel.Ref == iItem.Scoped() {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s does not conserve the withdrawn FWL-06A dependency: "+
				"the historical relationship was erased", it.Scoped().String())
		}
	}
}

// TestKEligibilityAfterLAcceptance is the MANDATORY WITNESS of the
// converged authority.
//
// After L (FWL-02) is legitimately accepted, K (FWL-06B) is eligible even
// when I (FWL-06A) remains NOT_EXECUTED and P (FWL-06C) remains pending.
//
// The witness evaluates the ELIGIBILITY relation over the ACTUAL committed
// state. It does not accept FWL-02 in this repository: the acceptance is a
// separate, explicit engineering decision that requires admissible evidence.
//
// The BEFORE-L leg of the witness is evaluated over a DERIVED state: the
// committed records with the acceptance of L withdrawn. Once L is accepted,
// the committed state can no longer show the "before" leg by itself, and a
// witness that silently stopped checking it would be vacuous. The derived
// state is the same canonical graph with exactly one field changed, so the
// "before" leg keeps testing the real dependency relation.
func TestKEligibilityAfterLAcceptance(t *testing.T) {
	_, l := loadAdoptionLedger(t)

	kItem := adoptionItemByID(t, l, "FWL-06B")
	iItem := adoptionItemByID(t, l, "FWL-06A")
	pItem := adoptionItemByID(t, l, "FWL-06C")

	// BEFORE L is accepted, K is not eligible: its blocking prerequisite
	// FWL-02 is not accepted.
	before := ledgerWithoutAcceptance(l, "FWL-02")
	beforeL := adoptionItemByID(t, before, "FWL-02")
	beforeK := adoptionItemByID(t, before, "FWL-06B")
	if beforeL.Acceptance == domain.AcceptanceAccepted {
		t.Fatal("the derived before-L state must not accept FWL-02; the " +
			"before-L eligibility witness would be vacuous")
	}
	if eligibleForPilot(before, beforeK) {
		t.Fatal("expected K to be ineligible while L (FWL-02) is not accepted")
	}

	// The ONLY thing that stands between K and eligibility is L. I is
	// still outstanding and P is still pending: neither blocks K.
	if iItem.Acceptance == domain.AcceptanceAccepted {
		t.Fatal("expected FWL-06A (independent-agent continuation) to remain " +
			"outstanding so the witness is not vacuous")
	}
	if pItem.Acceptance == domain.AcceptanceAccepted {
		t.Fatal("expected FWL-06C (portable adoption-contract acceptance) to " +
			"remain pending so the witness is not vacuous")
	}
	if containsString(blockingDependencies(kItem), iItem.Scoped().String()) {
		t.Fatal("expected FWL-06A to be independent of the K eligibility relation")
	}

	// The eligibility relation of K is EXACTLY {FWL-02}.
	deps := blockingDependencies(kItem)
	if len(deps) != 1 {
		t.Fatalf("the K eligibility relation must be exactly {FWL-02}; got %v", deps)
	}

	// AFTER L is legitimately accepted, K IS eligible: the committed state
	// carries the acceptance, and K derives its authority through it.
	lItem := adoptionItemByID(t, l, "FWL-02")
	if lItem.Acceptance != domain.AcceptanceAccepted {
		t.Fatal("FWL-02 (L) must be accepted in the committed state: the " +
			"after-L eligibility witness would be vacuous")
	}
	if !eligibleForPilot(l, kItem) {
		t.Fatal("expected K to be eligible once L (FWL-02) is accepted, even " +
			"while I (FWL-06A) is outstanding and P (FWL-06C) is pending")
	}
}

// ledgerWithoutAcceptance returns a copy of the ledger in which the named
// item's acceptance is withdrawn.
//
// It is used to evaluate a historical leg of a witness over the REAL
// canonical graph. Only the acceptance field of the named item changes; the
// dependency relation, the evidence and every other record are the committed
// ones.
func ledgerWithoutAcceptance(l domain.Ledger, id string) domain.Ledger {
	scoped := domain.ScopedItemID(string(adoptionScope) + "/" + id)
	out := l
	out.Items = make([]domain.WorkItem, len(l.Items))
	copy(out.Items, l.Items)
	for i := range out.Items {
		if out.Items[i].Scoped() == scoped {
			out.Items[i].Acceptance = domain.AcceptancePending
		}
	}
	return out
}

// TestDeferredRecordsAreActuallyDeferred proves that the native deferred
// state is REFLECTED IN THE CANONICAL STATE, not only in the title.
func TestDeferredRecordsAreActuallyDeferred(t *testing.T) {
	_, l := loadAdoptionLedger(t)
	for _, id := range []string{"FWL-11", "FWL-12"} {
		it := adoptionItemByID(t, l, id)
		if it.Acceptance != domain.AcceptanceDeferred {
			t.Fatalf("%s acceptance = %q, want %q", it.Scoped().String(),
				it.Acceptance, domain.AcceptanceDeferred)
		}
		if it.CorrectionActor == "" {
			t.Fatalf("%s carries no correction actor: the deferment is not "+
				"attributable", it.Scoped().String())
		}
	}
}

// TestDeferredRecordsAreNotReady proves that a deferred record is excluded
// from the ready-work frontier.
func TestDeferredRecordsAreNotReady(t *testing.T) {
	_, l := loadAdoptionLedger(t)
	ready := domain.SelectReady(l, domain.ReadyOptions{})
	for _, item := range ready {
		if item.ScopedID == "EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-11" ||
			item.ScopedID == "EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-12" {
			t.Fatalf("the deferred record %s must not be ready", item.ScopedID.String())
		}
	}
}
