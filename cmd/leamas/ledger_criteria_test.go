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

	"github.com/s1onique/leamas/internal/ledger/domain"
	"github.com/s1onique/leamas/internal/ledger/store"
)

// ledgerItemCriteria reads the acceptance criteria of a work item through the
// CLI.
func ledgerItemCriteria(t *testing.T, root, id string) []string {
	t.Helper()
	code, out, stderr := ledgerCLI(t, root, "show", "--json", id)
	if code != 0 {
		t.Fatalf("show failed: %d %s", code, stderr)
	}
	var payload struct {
		Item struct {
			AcceptanceCriteria []string `json:"acceptance_criteria"`
		} `json:"item"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("decode show output: %v\n%s", err, out)
	}
	return payload.Item.AcceptanceCriteria
}

// TestLedgerCLIRecordsEveryRepeatedCriterion proves the criterion
// discriminator: a work item created with three DISTINCT criteria carries
// all three.
//
// The repeated flag must not discard the earlier values.
func TestLedgerCLIRecordsEveryRepeatedCriterion(t *testing.T) {
	root := newLedgerRoot(t)
	code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First",
		"--criterion", "first criterion",
		"--criterion", "second criterion",
		"--criterion", "third criterion")
	if code != 0 {
		t.Fatalf("create failed: %d %s", code, stderr)
	}
	criteria := ledgerItemCriteria(t, root, "EPIC-A/ITEM-1")
	want := []string{"first criterion", "second criterion", "third criterion"}
	if len(criteria) != len(want) {
		t.Fatalf("expected %d criteria, got %d: %v", len(want), len(criteria), criteria)
	}
	for i := range want {
		if criteria[i] != want[i] {
			t.Fatalf("expected criterion %q, got %q", want[i], criteria[i])
		}
	}
}

// TestLedgerCLIUpdateReplacesCriteriaUnderRevisionGuard proves the
// criterion discriminator: the criteria can be updated through the supported
// revision-guarded mutation and a stale revision is rejected.
func TestLedgerCLIUpdateReplacesCriteriaUnderRevisionGuard(t *testing.T) {
	root := newLedgerRoot(t)
	code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First",
		"--criterion", "first criterion")
	if code != 0 {
		t.Fatalf("create failed: %d %s", code, stderr)
	}
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "update", "--id", "EPIC-A/ITEM-1",
		"--expect-revision", strconv.Itoa(rev),
		"--criterion", "updated first",
		"--criterion", "updated second")
	if code != 0 {
		t.Fatalf("update failed: %d %s", code, stderr)
	}
	criteria := ledgerItemCriteria(t, root, "EPIC-A/ITEM-1")
	if len(criteria) != 2 ||
		criteria[0] != "updated first" || criteria[1] != "updated second" {
		t.Fatalf("expected the updated criteria, got %v", criteria)
	}

	// A stale revision is rejected.
	code, _, stderr = ledgerCLI(t, root, "update", "--id", "EPIC-A/ITEM-1",
		"--expect-revision", strconv.Itoa(rev),
		"--criterion", "stale write")
	if code == 0 {
		t.Fatal("expected the stale revision to be rejected")
	}
	if !strings.Contains(stderr, "stale revision") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
}

// TestLedgerCLIRecordsEveryRepeatedAlsoItem proves that the other flags
// documented as repeatable behave the same way.
//
// A repeatable flag that discards the earlier values silently loses
// addressed work items.
func TestLedgerCLIRecordsEveryRepeatedAlsoItem(t *testing.T) {
	root := newLedgerRoot(t)
	for _, item := range []string{"ITEM-1", "ITEM-2", "ITEM-3"} {
		code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item)
		if code != 0 {
			t.Fatalf("create failed: %d %s", code, stderr)
		}
	}
	code, _, stderr := ledgerCLI(t, root, "close", "--act", "ACT-1",
		"--item", "EPIC-A/ITEM-1",
		"--also-item", "EPIC-A/ITEM-2",
		"--also-item", "EPIC-A/ITEM-3")
	if code != 0 {
		t.Fatalf("close failed: %d %s", code, stderr)
	}
	// The canonical ACT record carries every addressed work item.
	l, err := store.New(root).Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	act, ok := l.ActByID(domain.ActID("ACT-1"))
	if !ok {
		t.Fatal("the ACT record was not published")
	}
	if len(act.ItemIDs) != 3 {
		t.Fatalf("expected every addressed work item to be recorded, got %v", act.ItemIDs)
	}
}

// TestLedgerCLIMissingCriterionEvidencePreventsAcceptance proves that the
// acceptance predicate is NOT weakened by the repeatable criterion flag:
// every declared criterion must be covered by admissible evidence.
func TestLedgerCLIMissingCriterionEvidencePreventsAcceptance(t *testing.T) {
	root := newLedgerRoot(t)
	code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First",
		"--criterion", "first criterion",
		"--criterion", "second criterion")
	if code != 0 {
		t.Fatalf("create failed: %d %s", code, stderr)
	}
	repoRoot := filepath.Dir(root)
	artifact := filepath.Join(repoRoot, "one-criterion.txt")
	payload := []byte("one criterion evidence\n")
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
	code, _, stderr = ledgerCLI(t, root, "evidence", "add", "--id", "EV-ONE",
		"--kind", "file", "--title", "one criterion evidence",
		"--relative-path", relPath, "--sha256", digest,
		"--item", "EPIC-A/ITEM-1", "--quality", "verified",
		"--criterion", "first criterion",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("evidence add failed: %d %s", code, stderr)
	}

	rev = ledgerItemRevision(t, root, "EPIC-A/ITEM-1")
	code, _, stderr = ledgerCLI(t, root, "accept", "--id", "EPIC-A/ITEM-1",
		"--accepted-by", "cli-test-acceptor",
		"--expect-revision", strconv.Itoa(rev))
	if code == 0 {
		t.Fatal("expected the acceptance to be rejected: the second criterion is uncovered")
	}
	if !strings.Contains(stderr, "acceptance rejected") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
}
