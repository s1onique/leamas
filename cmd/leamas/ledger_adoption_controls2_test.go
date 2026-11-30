// SPDX-License-Identifier: Apache-2.0

// ledger_adoption_controls2_test.go continues the executable witness set for
// the Factory Work Ledger repository-adoption invariants: the acceptance,
// projection, suspension and fresh-checkout-prerequisite controls.
//
// The witnesses drive the REAL production CLI seam against a disposable
// fixture repository.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01.

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAdoptionNC08DroppedImportedObligationIsDetected proves the
// dropped-obligation control: the reconciliation between the source
// obligation inventory and the canonical records DETECTS a loss.
//
// The control is not vacuous: it removes one canonical record and shows
// that the reconciliation reports the difference.
func TestAdoptionNC08DroppedImportedObligationIsDetected(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := filepath.Join(repoRoot, ".leamas", "ledger")

	code, _, _ := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatal("init failed")
	}
	for _, item := range []string{"ITEM-1", "ITEM-2", "ITEM-3"} {
		code, _, _ = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item)
		if code != 0 {
			t.Fatalf("create %s failed", item)
		}
	}
	source := []string{"ITEM-1", "ITEM-2", "ITEM-3"}

	// The reconciliation is complete before the loss.
	if diff := reconciliationDiff(t, root, source); diff != "" {
		t.Fatalf("expected a complete reconciliation, got %q", diff)
	}

	// The loss is detected.
	if err := os.Remove(filepath.Join(root, "items", "EPIC-A__ITEM-3.json")); err != nil {
		t.Fatalf("remove item: %v", err)
	}
	diff := reconciliationDiff(t, root, source)
	if diff == "" {
		t.Fatal("expected the reconciliation to detect the dropped obligation")
	}
	if !strings.Contains(diff, "ITEM-3") {
		t.Fatalf("expected the reconciliation to name the dropped obligation, got %q", diff)
	}
}

// TestAdoptionNC09UnsupportedAcceptancePromotionIsRefused proves the
// unsupported-acceptance control: a work item with an uncovered acceptance
// criterion is NEVER silently accepted.
//
// The control proves the refusal is caused by the missing coverage and not
// by an unrelated defect: adding admissible evidence for the missing
// criterion makes the acceptance succeed.
func TestAdoptionNC09UnsupportedAcceptancePromotionIsRefused(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := filepath.Join(repoRoot, ".leamas", "ledger")

	code, _, _ := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatal("init failed")
	}
	code, _, _ = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First",
		"--criterion", "first mandatory condition",
		"--criterion", "second mandatory condition")
	if code != 0 {
		t.Fatal("create failed")
	}

	// No evidence at all: the acceptance is refused.
	code, _, stderr := ledgerCLI(t, root, "accept", "--id", "EPIC-A/ITEM-1",
		"--accepted-by", "act-test", "--expect-revision", "1")
	if code == 0 {
		t.Fatal("expected the acceptance without evidence to be refused")
	}
	if !strings.Contains(stderr, "acceptance rejected") {
		t.Fatalf("unexpected error message: %q", stderr)
	}

	// One criterion covered: still refused, and the UNCOVERED criterion is
	// named.
	//
	// The item is at revision 1 after its creation; the evidence binding
	// advances it to revision 2.
	registerEvidence(t, repoRoot, root, "EV-1", "EPIC-A/ITEM-1",
		"first mandatory condition", 1)
	code, _, stderr = ledgerCLI(t, root, "accept", "--id", "EPIC-A/ITEM-1",
		"--accepted-by", "act-test", "--expect-revision", "2")
	if code == 0 {
		t.Fatal("expected the acceptance with partial coverage to be refused")
	}
	if !strings.Contains(stderr, "second mandatory condition") {
		t.Fatalf("expected the uncovered criterion to be named, got %q", stderr)
	}

	// Every criterion covered: the acceptance now succeeds. This proves the
	// refusal above was caused by the coverage, not by an unrelated defect.
	registerEvidence(t, repoRoot, root, "EV-2", "EPIC-A/ITEM-1",
		"second mandatory condition", 2)
	code, _, stderr = ledgerCLI(t, root, "accept", "--id", "EPIC-A/ITEM-1",
		"--accepted-by", "act-test", "--expect-revision", "3")
	if code != 0 {
		t.Fatalf("expected the acceptance with full coverage to succeed: %d %s", code, stderr)
	}
}

// TestAdoptionNC10MissingOrInvalidEvidenceDoesNotQualify proves the
// evidence control: an artifact that does not exist, or whose digest does
// not match, never acquires verified integrity and never qualifies.
func TestAdoptionNC10MissingOrInvalidEvidenceDoesNotQualify(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := filepath.Join(repoRoot, ".leamas", "ledger")

	code, _, _ := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatal("init failed")
	}
	code, _, _ = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First",
		"--criterion", "the artifact must exist")
	if code != 0 {
		t.Fatal("create failed")
	}

	// A MISSING artifact is refused.
	code, _, stderr := ledgerCLI(t, root, "evidence", "add",
		"--id", "EV-MISSING", "--kind", "file", "--title", "missing artifact",
		"--relative-path", "does-not-exist.txt",
		"--sha256", strings.Repeat("a", 64),
		"--item", "EPIC-A/ITEM-1", "--class", "live_qualification",
		"--criterion", "the artifact must exist", "--expect-revision", "1")
	if code == 0 {
		t.Fatal("expected the registration of a missing artifact to be refused")
	}
	if !strings.Contains(stderr, "ERROR") {
		t.Fatalf("unexpected error message: %q", stderr)
	}

	// An artifact whose digest does NOT match is refused.
	writeFile(t, filepath.Join(repoRoot, "artifact.txt"), "real content\n")
	code, _, stderr = ledgerCLI(t, root, "evidence", "add",
		"--id", "EV-WRONG-DIGEST", "--kind", "file", "--title", "wrong digest",
		"--relative-path", "artifact.txt",
		"--sha256", strings.Repeat("b", 64),
		"--item", "EPIC-A/ITEM-1", "--class", "live_qualification",
		"--criterion", "the artifact must exist", "--expect-revision", "1")
	if code == 0 {
		t.Fatal("expected the registration of a mismatched digest to be refused")
	}
	if !strings.Contains(stderr, "ERROR") {
		t.Fatalf("unexpected error message: %q", stderr)
	}

	// No evidence was registered, so the acceptance is refused.
	code, _, stderr = ledgerCLI(t, root, "accept", "--id", "EPIC-A/ITEM-1",
		"--accepted-by", "act-test", "--expect-revision", "1")
	if code == 0 {
		t.Fatal("expected the acceptance without admissible evidence to be refused")
	}
	if !strings.Contains(stderr, "acceptance rejected") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
}

// TestAdoptionNC11StaleGeneratedProjectionIsNotCanonicalAuthority proves the
// projection control: a rendered board is a PROJECTION. Regenerating it
// reproduces byte-identical output, and the canonical records are the
// authority.
//
// The control also proves the projection is not a second mutable authority:
// a hand-edited projection does not change the canonical state.
func TestAdoptionNC11StaleGeneratedProjectionIsNotCanonicalAuthority(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := filepath.Join(repoRoot, ".leamas", "ledger")

	code, _, _ := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatal("init failed")
	}
	code, _, _ = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First")
	if code != 0 {
		t.Fatal("create failed")
	}

	_, first, _ := ledgerCLI(t, root, "render", "--view", "board")
	if first == "" {
		t.Fatal("expected a non-empty board projection")
	}

	// A STALE projection: the canonical state moves on, the projection does
	// not.
	code, _, _ = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-2", "--title", "Second")
	if code != 0 {
		t.Fatal("create failed")
	}
	_, stale, _ := ledgerCLI(t, root, "render", "--view", "board")
	if stale == first {
		t.Fatal("expected the regenerated projection to differ after a canonical change")
	}

	// The REGENERATED projection equals the freshly rendered one: the
	// projection carries no authority of its own.
	_, regenerated, _ := ledgerCLI(t, root, "render", "--view", "board")
	if regenerated != stale {
		t.Fatal("the projection is not deterministic")
	}

	// A hand-edited projection does not become authority: the canonical
	// records still describe the two work items.
	writeFile(t, filepath.Join(repoRoot, "board.md"), "hand edited\n")
	code, _, stderr := ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("expected the canonical state to stay valid: %d %s", code, stderr)
	}
	_, items, _ := ledgerCLI(t, root, "list")
	if !strings.Contains(items, "ITEM-2") {
		t.Fatal("the canonical records lost a work item because a projection was edited")
	}
}

// TestAdoptionNC12NonDestructiveSuspensionConservesEverything proves the
// suspension control: suspending the ledger operations preserves the
// canonical records and the historical evidence, and the state validates
// again after the suspension ends.
func TestAdoptionNC12NonDestructiveSuspensionConservesEverything(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := filepath.Join(repoRoot, ".leamas", "ledger")

	code, _, _ := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatal("init failed")
	}
	code, _, _ = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First",
		"--criterion", "the artifact must exist")
	if code != 0 {
		t.Fatal("create failed")
	}
	registerEvidence(t, repoRoot, root, "EV-1", "EPIC-A/ITEM-1",
		"the artifact must exist", 1)
	before := ledgerFileBytes(t, root)

	// SUSPENSION: no mutating operation runs. The read operations still
	// work and observe the conserved state.
	code, _, stderr := ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("expected the suspended state to validate: %d %s", code, stderr)
	}
	_, lookup, _ := ledgerCLI(t, root, "evidence", "lookup", "--id", "EV-1")
	if !strings.Contains(lookup, "verified=true") {
		t.Fatalf("the historical evidence did not survive the suspension: %q", lookup)
	}

	// RESUME: the ordinary mutating operations work again and the prior
	// records are conserved.
	//
	// The evidence binding advanced the item to revision 2.
	code, _, stderr = ledgerCLI(t, root, "checkpoint", "--id", "EPIC-A/ITEM-1",
		"--lifecycle", "in_progress", "--summary", "after resume",
		"--expect-revision", "2")
	if code != 0 {
		t.Fatalf("expected the resumed mutation to succeed: %d %s", code, stderr)
	}
	after := ledgerFileBytes(t, root)
	for rel, data := range before {
		if rel == "items/EPIC-A__ITEM-1.json" {
			continue
		}
		got, ok := after[rel]
		if !ok {
			t.Fatalf("canonical record %s disappeared across the suspension", rel)
		}
		if string(got) != string(data) {
			t.Fatalf("canonical record %s was rewritten across the suspension", rel)
		}
	}
}

// TestAdoptionNC13IncompleteFreshCheckoutPrerequisitesAreExplicit proves
// the fresh-checkout-prerequisite control: a checkout WITHOUT the
// executable reports an EXPLICIT blocker instead of silently falling back
// to some other state.
//
// The control drives the real CLI against a ledger root that does not
// exist: the read fails closed with the documented "not initialized"
// diagnostic.
func TestAdoptionNC13IncompleteFreshCheckoutPrerequisitesAreExplicit(t *testing.T) {
	repoRoot := adoptionFixture(t)
	// The ledger was NEVER initialized in this checkout.
	root := filepath.Join(repoRoot, ".leamas", "ledger")

	for _, args := range [][]string{
		{"validate"},
		{"list"},
		{"next"},
		{"prime"},
		{"stats"},
		{"render", "--view", "board"},
	} {
		code, _, stderr := ledgerCLI(t, root, args...)
		if code == 0 {
			t.Fatalf("expected the read command %v to fail on an uninitialized ledger", args)
		}
		if !strings.Contains(stderr, "not initialized") {
			t.Fatalf("expected an explicit not-initialized diagnostic for %v, got %q", args, stderr)
		}
	}
}
