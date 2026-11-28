package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// ledgerItemJSON reads one work item through the CLI as a raw JSON map.
func ledgerItemJSON(t *testing.T, root, id string) map[string]any {
	t.Helper()
	code, out, stderr := ledgerCLI(t, root, "show", "--json", id)
	if code != 0 {
		t.Fatalf("show failed: %d %s", code, stderr)
	}
	var payload struct {
		Item map[string]any `json:"item"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("decode show output: %v\n%s", err, out)
	}
	return payload.Item
}

// TestLedgerCLIUnlinkCorrectsErroneousDirection proves the correction
// discriminator 1: an erroneous relationship can be corrected without
// duplicating an engineering obligation.
//
// The removed edge is conserved in the withdrawn-relations history, and no
// compensating obligation is created.
func TestLedgerCLIUnlinkCorrectsErroneousDirection(t *testing.T) {
	root := newLedgerRoot(t)
	for _, item := range []string{"ITEM-1", "ITEM-2"} {
		code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item)
		if code != 0 {
			t.Fatalf("create failed: %d %s", code, stderr)
		}
	}
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr := ledgerCLI(t, root, "link", "--from", "EPIC-A/ITEM-1",
		"--to", "EPIC-A/ITEM-2", "--kind", "blocks",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("link failed: %d %s", code, stderr)
	}

	rev = ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "unlink", "--from", "EPIC-A/ITEM-1",
		"--to", "EPIC-A/ITEM-2", "--kind", "blocks",
		"--actor", "operator-1", "--note", "direction was wrong",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("unlink failed: %d %s", code, stderr)
	}

	item := ledgerItemJSON(t, root, "EPIC-A/ITEM-1")
	deps, _ := item["dependencies"].([]any)
	if len(deps) != 0 {
		t.Fatalf("expected the erroneous edge to be removed, got %v", deps)
	}
	withdrawn, _ := item["withdrawn_relations"].([]any)
	if len(withdrawn) != 1 {
		t.Fatalf("expected the removed edge to be conserved, got %v", withdrawn)
	}
	edge, _ := withdrawn[0].(map[string]any)
	if edge["ref"] != "EPIC-A/ITEM-2" || edge["kind"] != "blocks" {
		t.Fatalf("unexpected conserved edge: %v", edge)
	}
	// No compensating obligation was created: the target keeps its identity.
	second := ledgerItemJSON(t, root, "EPIC-A/ITEM-2")
	if second["item_id"] != "ITEM-2" {
		t.Fatalf("the corrected target lost its identity: %v", second)
	}
}

// TestLedgerCLIUnlinkRequiresAuthority proves that a correction requires an
// explicit acting authority.
func TestLedgerCLIUnlinkRequiresAuthority(t *testing.T) {
	root := newLedgerRoot(t)
	code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First")
	if code != 0 {
		t.Fatalf("create failed: %d %s", code, stderr)
	}
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "unlink", "--from", "EPIC-A/ITEM-1",
		"--to", "EPIC-A/ITEM-1", "--kind", "blocks",
		"--expect-revision", strconv.Itoa(rev))
	if code == 0 {
		t.Fatal("expected the correction without an authority to be rejected")
	}
	if !strings.Contains(stderr, "actor") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
}

// TestLedgerCLISupersedeCycleIsRejected proves the P0 invariant through the
// real CLI: a supersession cycle is rejected and the canonical bytes are
// unchanged.
//
// The unacceptable outcome is both records withdrawn with no surviving
// carrier.
func TestLedgerCLISupersedeCycleIsRejected(t *testing.T) {
	root := newLedgerRoot(t)
	for _, item := range []string{"ITEM-A", "ITEM-B"} {
		code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item, "--criterion", "the criterion")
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
	code, _, stderr = ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-B",
		"--by", "EPIC-A/ITEM-A", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-B")))
	if code == 0 {
		t.Fatal("expected the supersession cycle to be rejected")
	}
	if !strings.Contains(stderr, "supersession rejected") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
	after := ledgerFileBytes(t, root)
	assertLedgerBytesUnchanged(t, before, after)

	// Exactly one outstanding representative survives.
	_, out, _ := ledgerCLI(t, root, "next", "--json")
	if !strings.Contains(out, "EPIC-A/ITEM-B") {
		t.Fatalf("the surviving carrier is not the outstanding representative: %s", out)
	}
	if strings.Contains(out, "EPIC-A/ITEM-A") {
		t.Fatalf("the superseded duplicate is still selectable: %s", out)
	}
	// The canonical state remains valid.
	code, _, stderr = ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("validate failed: %d %s", code, stderr)
	}
}

// TestLedgerCLISupersedeRequiresAuthorityAndRevision proves the W6
// qualification: the supersession requires an explicit acting authority and
// the revision the caller observed.
//
// A rejected operation changes no canonical byte.
func TestLedgerCLISupersedeRequiresAuthorityAndRevision(t *testing.T) {
	root := newLedgerRoot(t)
	for _, item := range []string{"ITEM-A", "ITEM-B"} {
		code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item, "--criterion", "the criterion")
		if code != 0 {
			t.Fatalf("create failed: %d %s", code, stderr)
		}
	}
	before := ledgerFileBytes(t, root)

	// The missing acting authority is rejected.
	code, _, stderr := ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-A",
		"--by", "EPIC-A/ITEM-B",
		"--expect-revision", strconv.Itoa(ledgerItemRevision(t, root, "EPIC-A/ITEM-A")))
	if code == 0 {
		t.Fatal("expected the supersession without an authority to be rejected")
	}
	if !strings.Contains(stderr, "actor") {
		t.Fatalf("unexpected error message: %q", stderr)
	}

	// The stale revision is rejected.
	code, _, stderr = ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-A",
		"--by", "EPIC-A/ITEM-B", "--actor", "operator-1", "--expect-revision", "99")
	if code == 0 {
		t.Fatal("expected the stale revision to be rejected")
	}
	if !strings.Contains(stderr, "stale revision") {
		t.Fatalf("unexpected error message: %q", stderr)
	}

	after := ledgerFileBytes(t, root)
	assertLedgerBytesUnchanged(t, before, after)
}

// TestLedgerCLIWithdrawEvidenceConservesHistoricalEvidence proves the
// correction discriminator 2: an incorrect evidence-to-criterion association
// is withdrawn WITHOUT deleting the immutable historical evidence.
//
// The evidence record survives with its artifact identity and with the
// withdrawn criterion visible, and the association no longer supports the
// criterion.
func TestLedgerCLIWithdrawEvidenceConservesHistoricalEvidence(t *testing.T) {
	root := newLedgerRoot(t)
	code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First",
		"--criterion", "the criterion")
	if code != 0 {
		t.Fatalf("create failed: %d %s", code, stderr)
	}
	repoRoot := filepath.Dir(root)
	artifact := filepath.Join(repoRoot, "withdraw.txt")
	payload := []byte("withdrawable evidence\n")
	if err := os.WriteFile(artifact, payload, 0o644); err != nil {
		t.Fatalf("write artifact: %v", err)
	}
	relPath, err := filepath.Rel(repoRoot, artifact)
	if err != nil {
		t.Fatalf("rel: %v", err)
	}
	sum := sha256.Sum256(payload)
	digest := hex.EncodeToString(sum[:])
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "evidence", "add", "--id", "EV-W",
		"--kind", "file", "--title", "withdrawable evidence",
		"--relative-path", relPath, "--sha256", digest,
		"--item", "EPIC-A/ITEM-1", "--quality", "verified",
		"--criterion", "the criterion",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("evidence add failed: %d %s", code, stderr)
	}

	rev = ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "evidence", "withdraw", "--id", "EV-W",
		"--item", "EPIC-A/ITEM-1", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("evidence withdraw failed: %d %s", code, stderr)
	}

	// The historical evidence record is conserved.
	code, out, stderr := ledgerCLI(t, root, "evidence", "lookup", "--id", "EV-W", "--json")
	if code != 0 {
		t.Fatalf("the historical evidence record was deleted: %d %s", code, stderr)
	}
	if !strings.Contains(out, "the criterion") {
		t.Fatalf("the withdrawn criterion was not conserved: %s", out)
	}
	if strings.Contains(out, "\"criterion\": \"the criterion\"") {
		t.Fatalf("the effective criterion association was not withdrawn: %s", out)
	}
	// The artifact itself is untouched.
	after, err := os.ReadFile(artifact)
	if err != nil || string(after) != string(payload) {
		t.Fatalf("the evidence artifact was modified: %v", err)
	}
}

// TestLedgerCLIDeferDoesNotGrantAcceptance proves the correction
// discriminator 3: work can be explicitly deferred WITHOUT granting
// acceptance.
func TestLedgerCLIDeferDoesNotGrantAcceptance(t *testing.T) {
	root := newLedgerRoot(t)
	code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First", "--criterion", "the criterion")
	if code != 0 {
		t.Fatalf("create failed: %d %s", code, stderr)
	}
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "defer", "--id", "EPIC-A/ITEM-1",
		"--actor", "operator-1", "--note", "not now",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("defer failed: %d %s", code, stderr)
	}
	item := ledgerItemJSON(t, root, "EPIC-A/ITEM-1")
	if item["acceptance"] != "deferred" {
		t.Fatalf("expected the acceptance state to be deferred, got %v", item["acceptance"])
	}
	// The deferral never grants acceptance and never makes the work
	// executable.
	_, out, _ := ledgerCLI(t, root, "next", "--json")
	if strings.Contains(out, "EPIC-A/ITEM-1") {
		t.Fatalf("the deferred item is still selectable: %s", out)
	}
}

// TestLedgerCLISupersedeConservesHistoricalIdentity proves the correction
// discriminator 4: an erroneous duplicate obligation is superseded while its
// historical identity is conserved.
//
// The superseded record keeps its identity and never becomes a second
// lifecycle-bearing obligation.
func TestLedgerCLISupersedeConservesHistoricalIdentity(t *testing.T) {
	root := newLedgerRoot(t)
	for _, item := range []string{"ITEM-1", "ITEM-2"} {
		code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item, "--criterion", "the criterion")
		if code != 0 {
			t.Fatalf("create failed: %d %s", code, stderr)
		}
	}
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-2")
	code, _, stderr := ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-2",
		"--by", "EPIC-A/ITEM-1", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("supersede failed: %d %s", code, stderr)
	}

	// The superseded record keeps its identity and its history.
	superseded := ledgerItemJSON(t, root, "EPIC-A/ITEM-2")
	if superseded["item_id"] != "ITEM-2" {
		t.Fatalf("the superseded record lost its identity: %v", superseded)
	}
	if superseded["superseded_by"] != "EPIC-A/ITEM-1" {
		t.Fatalf("expected the superseding identity, got %v", superseded["superseded_by"])
	}
	// The duplicate never stands as a second lifecycle-bearing obligation.
	if superseded["acceptance"] != "withdrawn" {
		t.Fatalf("expected the duplicate obligation to be withdrawn, got %v", superseded["acceptance"])
	}
	_, out, _ := ledgerCLI(t, root, "next", "--json")
	if strings.Contains(out, "EPIC-A/ITEM-2") {
		t.Fatalf("the superseded duplicate is still executable: %s", out)
	}
	if !strings.Contains(out, "EPIC-A/ITEM-1") {
		t.Fatalf("the superseding item is not executable: %s", out)
	}
}
