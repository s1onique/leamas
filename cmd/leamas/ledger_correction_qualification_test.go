package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// writeLedgerArtifact writes a verifiable evidence artifact and returns its
// repository-relative path and SHA-256 digest.
func writeLedgerArtifact(t *testing.T, repoRoot, name, payload string) (string, string) {
	t.Helper()
	artifact := filepath.Join(repoRoot, name)
	if err := os.WriteFile(artifact, []byte(payload), 0o644); err != nil {
		t.Fatalf("write artifact: %v", err)
	}
	relPath, err := filepath.Rel(repoRoot, artifact)
	if err != nil {
		t.Fatalf("rel: %v", err)
	}
	sum := sha256.Sum256([]byte(payload))
	return relPath, hex.EncodeToString(sum[:])
}

// TestLedgerCLIWithdrawEvidenceThenAcceptReplacement proves the W4
// invariant: the withdrawal of an incorrect association blocks the
// acceptance, and valid replacement evidence restores it.
//
// The withdrawn evidence and its artifact remain historically discoverable.
func TestLedgerCLIWithdrawEvidenceThenAcceptReplacement(t *testing.T) {
	root := newLedgerRoot(t)
	repoRoot := filepath.Dir(root)
	code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First", "--criterion", "the criterion")
	if code != 0 {
		t.Fatalf("create failed: %d %s", code, stderr)
	}

	// 1. Register criterion-associated evidence.
	relPath, digest := writeLedgerArtifact(t, repoRoot, "wrong.txt", "wrong evidence\n")
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "evidence", "add", "--id", "EV-WRONG",
		"--kind", "file", "--title", "wrong evidence",
		"--relative-path", relPath, "--sha256", digest,
		"--item", "EPIC-A/ITEM-1", "--quality", "verified",
		"--criterion", "the criterion",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("evidence add failed: %d %s", code, stderr)
	}

	// 2. Withdraw the incorrect association.
	rev = ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "evidence", "withdraw", "--id", "EV-WRONG",
		"--item", "EPIC-A/ITEM-1", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("evidence withdraw failed: %d %s", code, stderr)
	}

	// 3. The acceptance is rejected: the criterion is uncovered.
	rev = ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "accept", "--id", "EPIC-A/ITEM-1",
		"--accepted-by", "cli-test-acceptor",
		"--expect-revision", strconv.Itoa(rev))
	if code == 0 {
		t.Fatal("expected the acceptance to be rejected: the criterion is uncovered")
	}
	if !strings.Contains(stderr, "acceptance rejected") {
		t.Fatalf("unexpected error message: %q", stderr)
	}

	// 4. Register valid replacement evidence.
	relPath, digest = writeLedgerArtifact(t, repoRoot, "replacement.txt", "replacement evidence\n")
	rev = ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "evidence", "add", "--id", "EV-RIGHT",
		"--kind", "file", "--title", "replacement evidence",
		"--relative-path", relPath, "--sha256", digest,
		"--item", "EPIC-A/ITEM-1", "--quality", "verified",
		"--criterion", "the criterion",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("replacement evidence add failed: %d %s", code, stderr)
	}

	// 5. The acceptance succeeds.
	rev = ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "accept", "--id", "EPIC-A/ITEM-1",
		"--accepted-by", "cli-test-acceptor",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("accept failed: %d %s", code, stderr)
	}

	// 6. The withdrawn evidence and its artifact remain discoverable.
	code, out, stderr := ledgerCLI(t, root, "evidence", "lookup", "--id", "EV-WRONG", "--json")
	if code != 0 {
		t.Fatalf("the withdrawn evidence record was deleted: %d %s", code, stderr)
	}
	if !strings.Contains(out, "the criterion") {
		t.Fatalf("the withdrawn criterion was not conserved: %s", out)
	}
	artifact, err := os.ReadFile(filepath.Join(repoRoot, "wrong.txt"))
	if err != nil || string(artifact) != "wrong evidence\n" {
		t.Fatalf("the withdrawn evidence artifact was modified: %v", err)
	}
}

// TestLedgerCLIWithdrawLoadBearingEvidenceInvalidatesPrerequisite proves
// that the withdrawal of LOAD-BEARING evidence from an ACCEPTED item keeps
// the historical acceptance decision but invalidates the current acceptance
// authority.
//
// The accepted item must no longer satisfy a downstream prerequisite.
func TestLedgerCLIWithdrawLoadBearingEvidenceInvalidatesPrerequisite(t *testing.T) {
	root := newLedgerRoot(t)
	repoRoot := filepath.Dir(root)
	for _, item := range []string{"ITEM-1", "ITEM-2"} {
		code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item, "--criterion", "the criterion")
		if code != 0 {
			t.Fatalf("create failed: %d %s", code, stderr)
		}
	}
	relPath, digest := writeLedgerArtifact(t, repoRoot, "load-bearing.txt", "load bearing evidence\n")
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr := ledgerCLI(t, root, "evidence", "add", "--id", "EV-LB",
		"--kind", "file", "--title", "load bearing evidence",
		"--relative-path", relPath, "--sha256", digest,
		"--item", "EPIC-A/ITEM-1", "--quality", "verified",
		"--criterion", "the criterion",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("evidence add failed: %d %s", code, stderr)
	}
	rev = ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "accept", "--id", "EPIC-A/ITEM-1",
		"--accepted-by", "cli-test-acceptor",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("accept failed: %d %s", code, stderr)
	}
	// ITEM-2 depends on the accepted ITEM-1.
	rev = ledgerItemRevision(t, root, "EPIC-A/ITEM-2")
	code, _, stderr = ledgerCLI(t, root, "link", "--from", "EPIC-A/ITEM-2",
		"--to", "EPIC-A/ITEM-1", "--kind", "blocks",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("link failed: %d %s", code, stderr)
	}

	// BEFORE the withdrawal the accepted ITEM-1 satisfies the downstream
	// prerequisite, so ITEM-2 IS ready. The witness proves a TRANSITION,
	// not a permanent absence.
	code, before, stderr := ledgerCLI(t, root, "next", "--json")
	if code != 0 {
		t.Fatalf("next failed before the withdrawal: %d %s", code, stderr)
	}
	if !strings.Contains(before, "EPIC-A/ITEM-2") {
		t.Fatalf("the downstream item was not ready before the withdrawal: %s", before)
	}

	// The load-bearing evidence is withdrawn.
	rev = ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "evidence", "withdraw", "--id", "EV-LB",
		"--item", "EPIC-A/ITEM-1", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("evidence withdraw failed: %d %s", code, stderr)
	}

	// The historical acceptance decision SURVIVES.
	item := ledgerItemJSON(t, root, "EPIC-A/ITEM-1")
	if item["acceptance"] != "accepted" {
		t.Fatalf("the historical acceptance decision was lost: %v", item["acceptance"])
	}
	if item["accepted_by"] != "cli-test-acceptor" {
		t.Fatalf("the accepting actor was lost: %v", item["accepted_by"])
	}
	// The invalidated current authority does NOT satisfy the downstream
	// prerequisite: ITEM-2 is no longer ready.
	code, after, stderr := ledgerCLI(t, root, "next", "--json")
	if code != 0 {
		t.Fatalf("next failed after the withdrawal: %d %s", code, stderr)
	}
	if strings.Contains(after, "EPIC-A/ITEM-2") {
		t.Fatalf("the downstream item is still ready: %s", after)
	}
}
