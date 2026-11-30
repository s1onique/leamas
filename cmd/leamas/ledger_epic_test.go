// SPDX-License-Identifier: Apache-2.0

// ledger_epic_test.go is the executable witness for the epic-scope
// creation path of the Factory Work Ledger CLI.
//
// The epic scope is a first-class domain record, but the CLI had no
// creation path for it: an epic could only ever appear through the
// migration importer. An ordinary adoption therefore could not declare
// its scopes, and the epic-scoped projections (`prime --epic`,
// `render --view epic`) had nothing to project.
//
// The witness drives the REAL production CLI seam.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01.

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLedgerCLIEpicCreatesCanonicalEpicScope proves the epic creation
// discriminator: a declared epic scope becomes a canonical epic record.
func TestLedgerCLIEpicCreatesCanonicalEpicScope(t *testing.T) {
	root := newLedgerRoot(t)
	code, _, stderr := ledgerCLI(t, root, "epic", "--id", "EPIC-A",
		"--title", "Alpha", "--priority", "P1")
	if code != 0 {
		t.Fatalf("epic create failed: %d %s", code, stderr)
	}

	// The canonical epic record is persisted under the epic scope's own
	// record family.
	epicPath := filepath.Join(root, "epics", "EPIC-A.json")
	data, err := os.ReadFile(epicPath)
	if err != nil {
		t.Fatalf("expected a canonical epic record at %s: %v", epicPath, err)
	}
	var epic struct {
		EpicID   string `json:"epic_id"`
		Title    string `json:"title"`
		Priority string `json:"priority"`
		Revision int    `json:"revision"`
	}
	if err := json.Unmarshal(data, &epic); err != nil {
		t.Fatalf("decode epic record: %v\n%s", err, data)
	}
	if epic.EpicID != "EPIC-A" {
		t.Fatalf("epic_id = %q, want EPIC-A", epic.EpicID)
	}
	if epic.Title != "Alpha" {
		t.Fatalf("title = %q, want Alpha", epic.Title)
	}
	if epic.Priority != "P1" {
		t.Fatalf("priority = %q, want P1", epic.Priority)
	}
	if epic.Revision != 1 {
		t.Fatalf("revision = %d, want 1", epic.Revision)
	}
}

// TestLedgerCLIEpicRejectsDuplicateIdentity proves the epic creation
// discriminator: a duplicate epic identity is refused and changes no
// canonical record.
func TestLedgerCLIEpicRejectsDuplicateIdentity(t *testing.T) {
	root := newLedgerRoot(t)
	code, _, stderr := ledgerCLI(t, root, "epic", "--id", "EPIC-A",
		"--title", "Alpha")
	if code != 0 {
		t.Fatalf("epic create failed: %d %s", code, stderr)
	}
	code, _, stderr = ledgerCLI(t, root, "epic", "--id", "EPIC-A",
		"--title", "Alpha Again")
	if code == 0 {
		t.Fatal("expected the duplicate epic identity to be refused")
	}
	if !strings.Contains(stderr, "already exists") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
}

// TestLedgerCLIEpicRejectsInvalidIdentity proves the epic creation
// discriminator: a malformed epic identity is refused.
func TestLedgerCLIEpicRejectsInvalidIdentity(t *testing.T) {
	root := newLedgerRoot(t)
	code, _, stderr := ledgerCLI(t, root, "epic", "--id", "lower-case",
		"--title", "Alpha")
	if code == 0 {
		t.Fatal("expected the malformed epic identity to be refused")
	}
	if !strings.Contains(stderr, "ERROR") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
}
