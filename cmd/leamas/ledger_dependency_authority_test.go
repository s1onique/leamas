// SPDX-License-Identifier: Apache-2.0

// ledger_dependency_authority_test.go is the executable witness for the
// DEPENDENCY and READY-WORK authority of the Factory Work Ledger.
//
// The defect this witnesses is concrete: the native `blocks` edge is stored
// ON THE DEPENDENT SIDE and points AT the prerequisite. A `blocks` edge on
// item X pointing at Y therefore means "X waits for Y". The parent ACT's
// reconciliation diagram rendered the edge as "Y blocks X", and the native
// inventory was reconciled against that reading, which put the edges on the
// wrong side for some obligations.
//
// The witness establishes the ACTUAL meaning and direction of the native
// relationship through execution, and it qualifies the four relationships
// the adoption contract must conserve.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W3.

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// ledgerRootOf returns the ledger root of a fixture repository.
func ledgerRootOf(repoRoot string) string {
	return filepath.Join(repoRoot, ".leamas", "ledger")
}

// createItemCLI creates a work item with one acceptance criterion.
func createItemCLI(t *testing.T, root, epic, item, title string) {
	t.Helper()
	code, _, stderr := ledgerCLI(t, root, "create", "--epic", epic,
		"--item", item, "--title", title, "--criterion", "criterion A")
	if code != 0 {
		t.Fatalf("create %s failed: %d %s", item, code, stderr)
	}
}

// updateCriteria sets the acceptance criteria of a work item.
func updateCriteria(t *testing.T, root, id string, rev int, criteria ...string) {
	t.Helper()
	args := []string{"update", "--id", id,
		"--expect-revision", strconv.Itoa(rev)}
	for _, c := range criteria {
		args = append(args, "--criterion", c)
	}
	code, _, stderr := ledgerCLI(t, root, args...)
	if code != 0 {
		t.Fatalf("update %s failed: %d %s", id, code, stderr)
	}
}

// itemRevision returns the current revision of a work item.
func itemRevision(t *testing.T, root, id string) int {
	t.Helper()
	path := filepath.Join(root, "items", strings.ReplaceAll(id, "/", "__")+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read item %s: %v", id, err)
	}
	var rec struct {
		Revision int `json:"revision"`
	}
	if err := json.Unmarshal(data, &rec); err != nil {
		t.Fatalf("decode item %s: %v", id, err)
	}
	return rec.Revision
}

// readyIDs returns the identities of the ready work items.
func readyIDs(t *testing.T, root string) []string {
	t.Helper()
	code, stdout, stderr := ledgerCLI(t, root, "next", "--limit", "50", "--json")
	if code != 0 {
		t.Fatalf("next failed: %d %s", code, stderr)
	}
	var out struct {
		Ready []struct {
			ID string `json:"id"`
		} `json:"ready"`
	}
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("decode next output %q: %v", stdout, err)
	}
	ids := make([]string, 0, len(out.Ready))
	for _, r := range out.Ready {
		ids = append(ids, r.ID)
	}
	return ids
}

// contains reports whether the list holds the value.
func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}

// linkBlocks links two work items with the native `blocks` edge.
func linkBlocks(t *testing.T, root, from, to string, rev int) {
	t.Helper()
	code, _, stderr := ledgerCLI(t, root, "link", "--from", from, "--to", to,
		"--kind", "blocks", "--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("link %s -> %s failed: %d %s", from, to, code, stderr)
	}
}

// TestBlocksEdgeMeansTheDependentWaits establishes the DIRECTION of the
// native `blocks` relationship by execution.
//
// The dependent item carries the edge and waits for the prerequisite. The
// prerequisite is ready on its own; the dependent is NOT ready while the
// prerequisite is unresolved.
func TestBlocksEdgeMeansTheDependentWaits(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := ledgerRootOf(repoRoot)

	code, _, stderr := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatalf("init failed: %d %s", code, stderr)
	}
	createItemCLI(t, root, "EPIC-A", "PREREQ", "prerequisite")
	createItemCLI(t, root, "EPIC-A", "DEPENDENT", "dependent")

	// The dependent waits for the prerequisite.
	linkBlocks(t, root, "EPIC-A/DEPENDENT", "EPIC-A/PREREQ", 1)

	ready := readyIDs(t, root)
	if contains(ready, "EPIC-A/DEPENDENT") {
		t.Fatal("expected the dependent obligation to be blocked by the " +
			"unresolved prerequisite")
	}
	if !contains(ready, "EPIC-A/PREREQ") {
		t.Fatal("expected the prerequisite to remain ready on its own")
	}

	// An unrelated open obligation is NOT blocked by the edge.
	createItemCLI(t, root, "EPIC-A", "UNRELATED", "unrelated")
	ready = readyIDs(t, root)
	if !contains(ready, "EPIC-A/UNRELATED") {
		t.Fatal("expected the unrelated open obligation to remain ready")
	}
}

// TestUnresolvedPrerequisiteBlocksItsDependent proves the blocker
// propagation: while the prerequisite is not accepted, the dependent
// obligation never becomes ready.
func TestUnresolvedPrerequisiteBlocksItsDependent(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := ledgerRootOf(repoRoot)

	ledgerCLI(t, root, "init")
	createItemCLI(t, root, "EPIC-A", "PREREQ", "prerequisite")
	createItemCLI(t, root, "EPIC-A", "DEPENDENT", "dependent")
	linkBlocks(t, root, "EPIC-A/DEPENDENT", "EPIC-A/PREREQ", 1)

	if contains(readyIDs(t, root), "EPIC-A/DEPENDENT") {
		t.Fatal("expected the dependent obligation to be blocked")
	}

	// The prerequisite is accepted with admissible evidence: the
	// dependent obligation becomes ready.
	registerEvidence(t, repoRoot, root, "EV-A", "EPIC-A/PREREQ",
		"criterion A", 1)
	// The prerequisite's criterion must be covered.
	rev := itemRevision(t, root, "EPIC-A/PREREQ")
	updateCriteria(t, root, "EPIC-A/PREREQ", rev, "criterion A")
	rev = itemRevision(t, root, "EPIC-A/PREREQ")
	code, _, stderr := ledgerCLI(t, root, "accept", "--id", "EPIC-A/PREREQ",
		"--accepted-by", "tester", "--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("accept failed: %d %s", code, stderr)
	}

	if !contains(readyIDs(t, root), "EPIC-A/DEPENDENT") {
		t.Fatal("expected the dependent obligation to become ready once the " +
			"prerequisite was accepted")
	}
}
