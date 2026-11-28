package main

import (
	"strconv"
	"strings"
	"testing"
)

// TestLedgerCLISupersessionConservesCriteriaOfSurvivingCarrier proves the
// conservation discriminator through the real CLI.
//
// A duplicate obligation is superseded by a carrier that declares the
// criteria of the superseded record. The obligation therefore LIVES on the
// carrier. A later revision-guarded update of the carrier that drops the
// conserved criterion would silently lose the obligation.
//
// The mutation must be rejected and the canonical bytes must be unchanged.
func TestLedgerCLISupersessionConservesCriteriaOfSurvivingCarrier(t *testing.T) {
	root := newLedgerRoot(t)
	code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-A", "--title", "duplicate", "--criterion", "criterion X")
	if code != 0 {
		t.Fatalf("create A failed: %d %s", code, stderr)
	}
	code, _, stderr = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-B", "--title", "carrier",
		"--criterion", "criterion X", "--criterion", "criterion Y")
	if code != 0 {
		t.Fatalf("create B failed: %d %s", code, stderr)
	}
	code, _, stderr = ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-A",
		"--by", "EPIC-A/ITEM-B", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-A")))
	if code != 0 {
		t.Fatalf("supersede failed: %d %s", code, stderr)
	}

	before := ledgerFileBytes(t, root)
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-B")
	code, _, stderr = ledgerCLI(t, root, "update", "--id", "EPIC-A/ITEM-B",
		"--expect-revision", strconv.Itoa(rev),
		"--criterion", "criterion Y")
	if code == 0 {
		t.Fatal("expected the removal of the conserved criterion to be rejected")
	}
	after := ledgerFileBytes(t, root)
	assertLedgerBytesUnchanged(t, before, after)

	// The carrier still carries BOTH obligations.
	criteria := ledgerItemCriteria(t, root, "EPIC-A/ITEM-B")
	if len(criteria) != 2 ||
		criteria[0] != "criterion X" || criteria[1] != "criterion Y" {
		t.Fatalf("expected the conserved criteria to survive, got %v", criteria)
	}
	// The reloaded ledger remains canonically valid.
	code, _, stderr = ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("validate failed: %d %s", code, stderr)
	}
}

// TestLedgerCLISupersessionConservesCriteriaAcrossCarrierChain proves that
// the conservation invariant holds across a CHAIN of carriers.
//
// A is superseded by B, and B is superseded by C. The obligation of A lives
// on C through the chain, so C must carry the criteria of A as well.
func TestLedgerCLISupersessionConservesCriteriaAcrossCarrierChain(t *testing.T) {
	root := newLedgerRoot(t)
	for _, spec := range [][]string{
		{"ITEM-A", "criterion X"},
		{"ITEM-B", "criterion X", "criterion Y"},
		{"ITEM-C", "criterion X", "criterion Y"},
	} {
		args := []string{"create", "--epic", "EPIC-A", "--item", spec[0],
			"--title", spec[0]}
		for _, c := range spec[1:] {
			args = append(args, "--criterion", c)
		}
		code, _, stderr := ledgerCLI(t, root, args...)
		if code != 0 {
			t.Fatalf("create %s failed: %d %s", spec[0], code, stderr)
		}
	}
	code, _, stderr := ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-A",
		"--by", "EPIC-A/ITEM-B", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-A")))
	if code != 0 {
		t.Fatalf("supersede A by B failed: %d %s", code, stderr)
	}
	code, _, stderr = ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-B",
		"--by", "EPIC-A/ITEM-C", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-B")))
	if code != 0 {
		t.Fatalf("supersede B by C failed: %d %s", code, stderr)
	}

	before := ledgerFileBytes(t, root)
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-C")
	code, _, stderr = ledgerCLI(t, root, "update", "--id", "EPIC-A/ITEM-C",
		"--expect-revision", strconv.Itoa(rev),
		"--criterion", "criterion Y")
	if code == 0 {
		t.Fatal("expected the removal of the conserved criterion to be rejected")
	}
	after := ledgerFileBytes(t, root)
	assertLedgerBytesUnchanged(t, before, after)
	code, _, stderr = ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("validate failed: %d %s", code, stderr)
	}
}

// TestLedgerCLISupersessionPreservesSupersededCriteriaHistory proves that
// the criteria of a SUPERSEDED record are HISTORY and are not editable.
//
// The criteria of the superseded record are the obligations the carrier
// conserves. Editing them would erase the very obligation the supersession
// transferred.
func TestLedgerCLISupersessionPreservesSupersededCriteriaHistory(t *testing.T) {
	root := newLedgerRoot(t)
	for _, item := range []string{"ITEM-A", "ITEM-B"} {
		code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item, "--criterion", "criterion X")
		if code != 0 {
			t.Fatalf("create failed: %d %s", code, stderr)
		}
	}
	code, _, stderr := ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-A",
		"--by", "EPIC-A/ITEM-B", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-A")))
	if code != 0 {
		t.Fatalf("supersede failed: %d %s", code, stderr)
	}
	before := ledgerFileBytes(t, root)
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-A")
	code, _, stderr = ledgerCLI(t, root, "update", "--id", "EPIC-A/ITEM-A",
		"--expect-revision", strconv.Itoa(rev),
		"--criterion", "a rewritten criterion")
	if code == 0 {
		t.Fatal("expected the rewriting of the superseded criteria to be rejected")
	}
	after := ledgerFileBytes(t, root)
	assertLedgerBytesUnchanged(t, before, after)
	criteria := ledgerItemCriteria(t, root, "EPIC-A/ITEM-A")
	if len(criteria) != 1 || criteria[0] != "criterion X" {
		t.Fatalf("expected the historical criteria to survive, got %v", criteria)
	}
	code, _, stderr = ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("validate failed: %d %s", code, stderr)
	}
}

// TestLedgerCLISupersessionPreservesLiveQualification proves that the live
// qualification requirement of the superseded record must survive on the
// carrier.
func TestLedgerCLISupersessionPreservesLiveQualification(t *testing.T) {
	root := newLedgerRoot(t)
	code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-A", "--title", "A", "--criterion", "live qualification must pass",
		"--requires-live-gate")
	if code != 0 {
		t.Fatalf("create A failed: %d %s", code, stderr)
	}
	code, _, stderr = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-B", "--title", "B", "--criterion", "live qualification must pass")
	if code != 0 {
		t.Fatalf("create B failed: %d %s", code, stderr)
	}
	// The carrier does not require the live qualification: the
	// qualification obligation would be lost.
	code, _, stderr = ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-A",
		"--by", "EPIC-A/ITEM-B", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-A")))
	if code == 0 {
		t.Fatal("expected the supersession without the live qualification to be rejected")
	}
	// The carrier that DOES require the live qualification is accepted.
	code, _, stderr = ledgerCLI(t, root, "update", "--id", "EPIC-A/ITEM-B",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-B")),
		"--requires-live-gate")
	if code != 0 {
		t.Fatalf("the addition of the live qualification failed: %d %s", code, stderr)
	}
	code, _, stderr = ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-A",
		"--by", "EPIC-A/ITEM-B", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-A")))
	if code != 0 {
		t.Fatalf("the supersession with the live qualification failed: %d %s", code, stderr)
	}
	code, _, stderr = ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("validate failed: %d %s", code, stderr)
	}
}

// TestLedgerCLISupersessionPositiveControls proves that the conservation
// invariant does not block the legitimate operations.
//
// An ordinary duplicate supersession succeeds, criteria may be ADDED to the
// carrier, benign updates remain possible and the canonical state stays
// valid.
func TestLedgerCLISupersessionPositiveControls(t *testing.T) {
	root := newLedgerRoot(t)
	for _, item := range []string{"ITEM-A", "ITEM-B"} {
		code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item, "--criterion", "criterion X")
		if code != 0 {
			t.Fatalf("create failed: %d %s", code, stderr)
		}
	}
	// The ordinary duplicate supersession succeeds.
	code, _, stderr := ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-A",
		"--by", "EPIC-A/ITEM-B", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-A")))
	if code != 0 {
		t.Fatalf("supersede failed: %d %s", code, stderr)
	}
	// An EXACT replay of the same supersession is a no-op and succeeds.
	code, _, stderr = ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-A",
		"--by", "EPIC-A/ITEM-B", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-A")))
	if code != 0 {
		t.Fatalf("the exact replay of the supersession failed: %d %s", code, stderr)
	}
	// ADDING a criterion to the carrier remains possible.
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-B")
	code, _, stderr = ledgerCLI(t, root, "update", "--id", "EPIC-A/ITEM-B",
		"--expect-revision", strconv.Itoa(rev),
		"--criterion", "criterion X", "--criterion", "criterion Y")
	if code != 0 {
		t.Fatalf("the addition of a criterion to the carrier failed: %d %s", code, stderr)
	}
	// A benign update remains possible.
	rev = ledgerItemRevision(t, root, "EPIC-A/ITEM-B")
	code, _, stderr = ledgerCLI(t, root, "update", "--id", "EPIC-A/ITEM-B",
		"--expect-revision", strconv.Itoa(rev), "--summary", "a benign summary")
	if code != 0 {
		t.Fatalf("the benign update failed: %d %s", code, stderr)
	}
	// The canonical state remains valid.
	code, _, stderr = ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("validate failed: %d %s", code, stderr)
	}
}

// TestLedgerCLISupersessionCarrierMayNotLoseTheObligationToWithdrawal
// proves that the surviving carrier may not become an invalid carrier.
//
// A carrier that carries the obligation of a superseded record may not be
// turned into a withdrawn or rejected target: the obligation would have no
// live representative.
func TestLedgerCLISupersessionCarrierMayNotLoseTheObligationToWithdrawal(t *testing.T) {
	root := newLedgerRoot(t)
	for _, item := range []string{"ITEM-A", "ITEM-B"} {
		code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item, "--criterion", "criterion X")
		if code != 0 {
			t.Fatalf("create failed: %d %s", code, stderr)
		}
	}
	code, _, stderr := ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-A",
		"--by", "EPIC-A/ITEM-B", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-A")))
	if code != 0 {
		t.Fatalf("supersede failed: %d %s", code, stderr)
	}
	before := ledgerFileBytes(t, root)
	// A generic update may not turn the carrier into a withdrawn or a
	// rejected target.
	for _, state := range []string{"withdrawn", "rejected"} {
		rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-B")
		code, _, stderr = ledgerCLI(t, root, "update", "--id", "EPIC-A/ITEM-B",
			"--expect-revision", strconv.Itoa(rev), "--acceptance", state)
		if code == 0 {
			t.Fatalf("expected the carrier to be refused the acceptance state %q", state)
		}
		if !strings.Contains(stderr, "acceptance") {
			t.Fatalf("unexpected error message: %q", stderr)
		}
	}
	after := ledgerFileBytes(t, root)
	assertLedgerBytesUnchanged(t, before, after)
	code, _, stderr = ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("validate failed: %d %s", code, stderr)
	}
}
