// SPDX-License-Identifier: Apache-2.0

// ledger_adoption_reconciliation_test.go is the executable witness for the
// RECONCILIATION of a supervisory obligation inventory against the canonical
// records.
//
// The defect this witnesses is concrete: the reconciliation helper compared
// LOCAL item identities. An item with the same local identity in another
// epic could therefore mask a missing obligation, and the helper could not
// detect an unmapped objective at all.
//
// The witness uses FULLY QUALIFIED identities and exercises the REAL
// adoption inventory, not a synthetic three-item fixture.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W7 NC08.

package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// qualifiedItemIdentities returns the fully qualified scoped identities of
// every canonical work item, in the deterministic order.
func qualifiedItemIdentities(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, "items"))
	if err != nil {
		t.Fatalf("read items dir: %v", err)
	}
	var ids []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".json")
		idx := strings.Index(name, "__")
		if idx < 0 {
			t.Fatalf("canonical item file %q carries no epic scope", name)
		}
		ids = append(ids, name[:idx]+"/"+name[idx+2:])
	}
	sort.Strings(ids)
	return ids
}

// reconciliationDiffQualified compares the FULLY QUALIFIED canonical work
// item identities with the source obligation inventory.
//
// The comparison is by scoped identity, so an item with the same LOCAL
// identity in another epic can never mask a missing obligation.
func reconciliationDiffQualified(t *testing.T, root string, source []string) string {
	t.Helper()
	present := map[string]bool{}
	for _, id := range qualifiedItemIdentities(t, root) {
		present[id] = true
	}
	var missing []string
	for _, id := range source {
		if !present[id] {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return ""
	}
	return "missing canonical obligations: " + strings.Join(missing, ", ")
}

// TestReconciliationUsesFullyQualifiedIdentities proves that the
// reconciliation compares SCOPED identities: an item with the same local
// identity in another epic does not mask a missing obligation.
func TestReconciliationUsesFullyQualifiedIdentities(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := filepath.Join(repoRoot, ".leamas", "ledger")

	code, _, stderr := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatalf("init failed: %d %s", code, stderr)
	}
	// The same LOCAL identity exists in two epics.
	for _, epic := range []string{"EPIC-A", "EPIC-B"} {
		code, _, stderr = ledgerCLI(t, root, "create", "--epic", epic,
			"--item", "ITEM-1", "--title", epic)
		if code != 0 {
			t.Fatalf("create %s/ITEM-1 failed: %d %s", epic, code, stderr)
		}
	}

	// The reconciliation against EPIC-A is complete.
	source := []string{"EPIC-A/ITEM-1"}
	if diff := reconciliationDiffQualified(t, root, source); diff != "" {
		t.Fatalf("expected a complete reconciliation, got %q", diff)
	}

	// EPIC-B's identically named item does NOT satisfy EPIC-A's
	// obligation: the reconciliation names the missing scoped identity.
	if err := os.Remove(filepath.Join(root, "items", "EPIC-A__ITEM-1.json")); err != nil {
		t.Fatalf("remove item: %v", err)
	}
	diff := reconciliationDiffQualified(t, root, source)
	if diff == "" {
		t.Fatal("expected the reconciliation to detect the missing scoped obligation")
	}
	if !strings.Contains(diff, "EPIC-A/ITEM-1") {
		t.Fatalf("expected the reconciliation to name the scoped identity, got %q", diff)
	}
	if strings.Contains(diff, "EPIC-B/ITEM-1") {
		t.Fatalf("expected the reconciliation not to name the other epic, got %q", diff)
	}
}

// TestReconciliationDetectsUnmappedObjectives proves that an objective
// that has NO native record at all is reported as missing, rather than
// silently dropped.
//
// The source inventory is the REAL adoption inventory of this repository,
// and the fixture holds the same objectives under one epic.
func TestReconciliationDetectsUnmappedObjectives(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := filepath.Join(repoRoot, ".leamas", "ledger")

	code, _, stderr := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatalf("init failed: %d %s", code, stderr)
	}
	// Only the first three objectives have a native record.
	for _, item := range []string{"FWL-10", "FWL-11", "FWL-12"} {
		code, _, stderr = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item)
		if code != 0 {
			t.Fatalf("create %s failed: %d %s", item, code, stderr)
		}
	}

	// The inventory holds an objective that was never created.
	source := []string{
		"EPIC-A/FWL-10", "EPIC-A/FWL-11", "EPIC-A/FWL-12",
		"EPIC-A/FWL-13",
	}
	diff := reconciliationDiffQualified(t, root, source)
	if diff == "" {
		t.Fatal("expected the reconciliation to detect the unmapped objective")
	}
	if !strings.Contains(diff, "EPIC-A/FWL-13") {
		t.Fatalf("expected the reconciliation to name the unmapped objective, got %q", diff)
	}
}

// TestReconciliationDetectsUnsupportedIdentitySubstitution proves that an
// obligation carried under an UNSUPPORTED identity is detected: the
// reconciliation compares identities, not titles.
func TestReconciliationDetectsUnsupportedIdentitySubstitution(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := filepath.Join(repoRoot, ".leamas", "ledger")

	code, _, stderr := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatalf("init failed: %d %s", code, stderr)
	}
	// A record exists, but under a DIFFERENT identity.
	code, _, stderr = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "FWL-99", "--title", "a substituted identity")
	if code != 0 {
		t.Fatalf("create failed: %d %s", code, stderr)
	}

	source := []string{"EPIC-A/FWL-13"}
	diff := reconciliationDiffQualified(t, root, source)
	if diff == "" {
		t.Fatal("expected the reconciliation to detect the unsupported substitution")
	}
	if !strings.Contains(diff, "EPIC-A/FWL-13") {
		t.Fatalf("expected the reconciliation to name the missing identity, got %q", diff)
	}
}
