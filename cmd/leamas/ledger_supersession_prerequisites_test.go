package main

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// ledgerReadyItems returns the identities of the ready work items of the
// ledger.
func ledgerReadyItems(t *testing.T, root string) []string {
	t.Helper()
	code, out, stderr := ledgerCLI(t, root, "next", "--json")
	if code != 0 {
		t.Fatalf("next failed: %d %s", code, stderr)
	}
	var ids []string
	for _, id := range []string{"EPIC-A/ITEM-A", "EPIC-A/ITEM-B", "EPIC-A/ITEM-C",
		"EPIC-A/ITEM-P"} {
		if strings.Contains(out, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

// TestLedgerCLISupersessionAcceptsConservedPrerequisite proves the positive
// control of D1: a carrier that CONSERVES the load-bearing prerequisite may
// be used, and the constraint survives on the carrier.
//
// The carrier declares the same blocking dependency, so the supersession is
// permitted and the carrier stays blocked by the pending prerequisite.
func TestLedgerCLISupersessionAcceptsConservedPrerequisite(t *testing.T) {
	root := newLedgerRoot(t)
	for _, item := range []string{"ITEM-P", "ITEM-A", "ITEM-B"} {
		code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item, "--criterion", "criterion X")
		if code != 0 {
			t.Fatalf("create failed: %d %s", code, stderr)
		}
	}
	for _, item := range []string{"ITEM-A", "ITEM-B"} {
		code, _, stderr := ledgerCLI(t, root, "link", "--from", "EPIC-A/"+item,
			"--to", "EPIC-A/ITEM-P", "--kind", "blocks",
			"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/"+item)))
		if code != 0 {
			t.Fatalf("link failed: %d %s", code, stderr)
		}
	}
	code, _, stderr := ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-A",
		"--by", "EPIC-A/ITEM-B", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-A")))
	if code != 0 {
		t.Fatalf("the supersession with a conserved prerequisite failed: %d %s", code, stderr)
	}
	// The carrier is STILL blocked by the pending prerequisite: the
	// constraint survived the supersession. Only the prerequisite itself
	// is ready.
	ready := ledgerReadyItems(t, root)
	for _, id := range ready {
		if id == "EPIC-A/ITEM-A" || id == "EPIC-A/ITEM-B" {
			t.Fatalf("the carrier became executable independently of the prerequisite: %v", ready)
		}
	}
	code, _, stderr = ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("validate failed: %d %s", code, stderr)
	}
}

// TestLedgerCLISupersessionGrantsNoImplicitDownstreamAuthority proves that an
// INCOMING prerequisite reference to the superseded item grants no downstream
// authority.
//
// The dependent item keeps its reference to the superseded record, so it
// stays blocked: the supersession never satisfies it implicitly. The operator
// reconciles the reference explicitly.
func TestLedgerCLISupersessionGrantsNoImplicitDownstreamAuthority(t *testing.T) {
	root := newLedgerRoot(t)
	for _, item := range []string{"ITEM-A", "ITEM-B", "ITEM-C"} {
		code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item, "--criterion", "criterion X")
		if code != 0 {
			t.Fatalf("create failed: %d %s", code, stderr)
		}
	}
	// C depends on A.
	code, _, stderr := ledgerCLI(t, root, "link", "--from", "EPIC-A/ITEM-C",
		"--to", "EPIC-A/ITEM-A", "--kind", "blocks",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-C")))
	if code != 0 {
		t.Fatalf("link failed: %d %s", code, stderr)
	}
	code, _, stderr = ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-A",
		"--by", "EPIC-A/ITEM-B", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-A")))
	if code != 0 {
		t.Fatalf("supersede failed: %d %s", code, stderr)
	}
	// C is NOT ready: the supersession granted it no authority.
	ready := ledgerReadyItems(t, root)
	for _, id := range ready {
		if id == "EPIC-A/ITEM-C" {
			t.Fatalf("the dependent item gained authority implicitly: %v", ready)
		}
	}
	// The operator reconciles the reference EXPLICITLY: C now depends on
	// the surviving carrier.
	code, _, stderr = ledgerCLI(t, root, "link", "--from", "EPIC-A/ITEM-C",
		"--to", "EPIC-A/ITEM-B", "--kind", "blocks",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-C")))
	if code != 0 {
		t.Fatalf("the explicit reconciliation link failed: %d %s", code, stderr)
	}
	code, _, stderr = ledgerCLI(t, root, "unlink", "--from", "EPIC-A/ITEM-C",
		"--to", "EPIC-A/ITEM-A", "--kind", "blocks", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-C")))
	if code != 0 {
		t.Fatalf("the explicit reconciliation unlink failed: %d %s", code, stderr)
	}
	// C is still blocked: its prerequisite is the pending carrier.
	ready = ledgerReadyItems(t, root)
	for _, id := range ready {
		if id == "EPIC-A/ITEM-C" {
			t.Fatalf("the dependent item is ready before its prerequisite is met: %v", ready)
		}
	}
	code, _, stderr = ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("validate failed: %d %s", code, stderr)
	}
}

// TestLedgerCLISupersededCarrierAcceptanceSucceeds proves the D2
// discriminator: the surviving carrier of an ordinary duplicate supersession
// can be accepted.
//
// The acceptance succeeds, the canonical state validates, the historical
// duplicate is preserved, and no obligation remains outstanding.
func TestLedgerCLISupersededCarrierAcceptanceSucceeds(t *testing.T) {
	root := newLedgerRoot(t)
	repoRoot := filepath.Dir(root)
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
	// Admissible evidence for EVERY required criterion of the carrier.
	relPath, digest := writeLedgerArtifact(t, repoRoot, "carrier.txt", "carrier evidence\n")
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-B")
	code, _, stderr = ledgerCLI(t, root, "evidence", "add", "--id", "EV-CARRIER",
		"--kind", "file", "--title", "carrier evidence",
		"--relative-path", relPath, "--sha256", digest,
		"--item", "EPIC-A/ITEM-B", "--quality", "verified",
		"--criterion", "criterion X",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("evidence add failed: %d %s", code, stderr)
	}
	// The carrier is accepted.
	rev = ledgerItemRevision(t, root, "EPIC-A/ITEM-B")
	code, _, stderr = ledgerCLI(t, root, "accept", "--id", "EPIC-A/ITEM-B",
		"--accepted-by", "operator-1",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("the acceptance of the carrier failed: %d %s", code, stderr)
	}
	// The canonical state is valid.
	code, _, stderr = ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("validate failed: %d %s", code, stderr)
	}
	// The historical duplicate is preserved.
	duplicate := ledgerItemJSON(t, root, "EPIC-A/ITEM-A")
	if duplicate["acceptance"] != "withdrawn" {
		t.Fatalf("the historical duplicate was not withdrawn: %v", duplicate["acceptance"])
	}
	if duplicate["superseded_by"] != "EPIC-A/ITEM-B" {
		t.Fatalf("the historical duplicate lost its carrier: %v", duplicate["superseded_by"])
	}
	if duplicate["title"] != "ITEM-A" {
		t.Fatalf("the historical duplicate lost its identity: %v", duplicate["title"])
	}
	// NO obligation remains outstanding.
	if ready := ledgerReadyItems(t, root); len(ready) != 0 {
		t.Fatalf("expected no outstanding obligation, got %v", ready)
	}
	code, out, stderr := ledgerCLI(t, root, "stats", "--json")
	if code != 0 {
		t.Fatalf("stats failed: %d %s", code, stderr)
	}
	if !strings.Contains(out, "\"unfinished\": 0") {
		t.Fatalf("expected zero unfinished obligations, got %s", out)
	}
}

// TestLedgerCLISupersessionRefusesLostPrerequisite proves the D1
// discriminator: a supersession may not silently eliminate the load-bearing
// prerequisite constraint of the superseded record.
//
// The obligation of the superseded record includes the constraint that made
// it unexecutable. A carrier that does not conserve that constraint would
// become executable independently of it.
func TestLedgerCLISupersessionRefusesLostPrerequisite(t *testing.T) {
	root := newLedgerRoot(t)
	for _, spec := range [][]string{
		{"ITEM-P", "criterion P"},
		{"ITEM-A", "criterion X"},
		{"ITEM-B", "criterion X"},
	} {
		code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", spec[0], "--title", spec[0], "--criterion", spec[1])
		if code != 0 {
			t.Fatalf("create %s failed: %d %s", spec[0], code, stderr)
		}
	}
	// A depends on the pending prerequisite P.
	code, _, stderr := ledgerCLI(t, root, "link", "--from", "EPIC-A/ITEM-A",
		"--to", "EPIC-A/ITEM-P", "--kind", "blocks",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-A")))
	if code != 0 {
		t.Fatalf("link failed: %d %s", code, stderr)
	}
	// A is blocked, B is ready.
	ready := ledgerReadyItems(t, root)
	if len(ready) != 1 || ready[0] != "EPIC-A/ITEM-B" {
		t.Fatalf("expected only ITEM-B to be ready, got %v", ready)
	}

	before := ledgerFileBytes(t, root)
	code, _, stderr = ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-A",
		"--by", "EPIC-A/ITEM-B", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-A")))
	if code == 0 {
		t.Fatal("expected the supersession that loses the prerequisite to be rejected")
	}
	if !strings.Contains(stderr, "supersession rejected") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
	after := ledgerFileBytes(t, root)
	assertLedgerBytesUnchanged(t, before, after)

	// A is still blocked and B is still ready: nothing changed.
	ready = ledgerReadyItems(t, root)
	if len(ready) != 1 || ready[0] != "EPIC-A/ITEM-B" {
		t.Fatalf("expected only ITEM-B to be ready, got %v", ready)
	}
	item := ledgerItemJSON(t, root, "EPIC-A/ITEM-A")
	if item["acceptance"] != "pending" {
		t.Fatalf("the superseded record was withdrawn: %v", item["acceptance"])
	}
	code, _, stderr = ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("validate failed: %d %s", code, stderr)
	}
}
