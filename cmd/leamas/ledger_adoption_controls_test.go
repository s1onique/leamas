// SPDX-License-Identifier: Apache-2.0

// ledger_adoption_controls_test.go is the executable witness set for the
// Factory Work Ledger repository-adoption invariants.
//
// Every witness drives the REAL production CLI seam against a disposable
// fixture repository. The witnesses are the adoption invariants that a
// consumer repository depends on; they are not a re-statement of the
// domain unit tests.
//
// The witness families are the NC01..NC13 adoption controls of
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01.

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestAdoptionNC01RepeatedInitializationConservesCanonicalRecords proves the
// repeated-initialization control: the SECOND initialization against an
// initialized repository is refused and no canonical record changes.
//
// This is the destructive-repetition guard. The adoption procedure may be
// re-run safely against an initialized repository.
func TestAdoptionNC01RepeatedInitializationConservesCanonicalRecords(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := filepath.Join(repoRoot, ".leamas", "ledger")

	code, _, stderr := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatalf("first init failed: %d %s", code, stderr)
	}
	code, _, _ = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First")
	if code != 0 {
		t.Fatal("create failed")
	}
	before := ledgerFileBytes(t, root)

	code, _, stderr = ledgerCLI(t, root, "init")
	if code == 0 {
		t.Fatal("expected the repeated initialization to be refused")
	}
	if !strings.Contains(stderr, "already initialized") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
	assertLedgerBytesUnchanged(t, before, ledgerFileBytes(t, root))
}

// TestAdoptionNC02ExistingNonemptyStateIsNotDestructivelyReinitialized proves
// the existing-nonempty-state control: a ledger that already holds records
// is never re-initialized, and the records survive.
func TestAdoptionNC02ExistingNonemptyStateIsNotDestructivelyReinitialized(t *testing.T) {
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
	before := ledgerFileBytes(t, root)

	code, _, stderr := ledgerCLI(t, root, "init")
	if code == 0 {
		t.Fatal("expected the re-initialization of a nonempty ledger to be refused")
	}
	if !strings.Contains(stderr, "already initialized") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
	after := ledgerFileBytes(t, root)
	assertLedgerBytesUnchanged(t, before, after)
	if _, ok := after["items/EPIC-A__ITEM-1.json"]; !ok {
		t.Fatal("the existing work item record disappeared")
	}
}

// TestAdoptionNC03MalformedAdoptionStateFailsExplicitly proves the
// malformed-state control: a ledger whose canonical record is malformed
// produces an EXPLICIT failure rather than a silent success.
//
// The control also proves the recovery path is a documented operation: the
// malformed record is restored from its own bytes and the validation
// succeeds again.
func TestAdoptionNC03MalformedAdoptionStateFailsExplicitly(t *testing.T) {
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
	itemPath := filepath.Join(root, "items", "EPIC-A__ITEM-1.json")
	good, err := os.ReadFile(itemPath)
	if err != nil {
		t.Fatalf("read item: %v", err)
	}
	if err := os.WriteFile(itemPath, []byte("{not json"), 0o644); err != nil {
		t.Fatalf("corrupt item: %v", err)
	}

	code, _, stderr := ledgerCLI(t, root, "validate")
	if code == 0 {
		t.Fatal("expected the validation of a malformed canonical record to fail")
	}
	if !strings.Contains(stderr, "ERROR") {
		t.Fatalf("unexpected error message: %q", stderr)
	}

	// The documented recovery restores the record.
	if err := os.WriteFile(itemPath, good, 0o644); err != nil {
		t.Fatalf("restore item: %v", err)
	}
	code, _, stderr = ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("expected the validation of the restored state to pass: %d %s", code, stderr)
	}
}

// TestAdoptionNC04IncompatibleExecutableRefusesUnsafeMutation proves the
// incompatible-schema control: an executable refuses a ledger whose
// persisted schema version it does not understand, and the refusal happens
// BEFORE any canonical mutation.
func TestAdoptionNC04IncompatibleExecutableRefusesUnsafeMutation(t *testing.T) {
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
	metaPath := filepath.Join(root, "meta.json")
	meta, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatalf("read meta: %v", err)
	}
	before := ledgerFileBytes(t, root)

	// Rewrite the persisted schema version to an unsupported one.
	unsupported := strings.Replace(string(meta), `"schema_version": 1`,
		`"schema_version": 99`, 1)
	if unsupported == string(meta) {
		t.Fatalf("the persisted metadata record does not carry the expected schema version: %s", meta)
	}
	if err := os.WriteFile(metaPath, []byte(unsupported), 0o644); err != nil {
		t.Fatalf("write meta: %v", err)
	}

	// The read is refused.
	code, _, stderr := ledgerCLI(t, root, "validate")
	if code == 0 {
		t.Fatal("expected the validation of an incompatible ledger to be refused")
	}
	if !strings.Contains(stderr, "schema version") {
		t.Fatalf("expected a schema-version diagnostic, got %q", stderr)
	}

	// The mutation is refused too, and no canonical record other than the
	// deliberately corrupted metadata record changes.
	code, _, stderr = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-2", "--title", "Second")
	if code == 0 {
		t.Fatal("expected the mutation of an incompatible ledger to be refused")
	}
	if !strings.Contains(stderr, "schema version") {
		t.Fatalf("expected a schema-version diagnostic, got %q", stderr)
	}
	after := ledgerFileBytes(t, root)
	for rel, data := range before {
		if rel == "meta.json" {
			continue
		}
		got, ok := after[rel]
		if !ok {
			t.Fatalf("canonical record %s disappeared", rel)
		}
		if string(got) != string(data) {
			t.Fatalf("canonical record %s was rewritten", rel)
		}
	}
	if _, ok := after["items/EPIC-A__ITEM-2.json"]; ok {
		t.Fatal("the refused mutation published a canonical record")
	}
}

// TestAdoptionNC05UnrelatedRepositoryFilesArePreserved proves the
// unrelated-files control: the adoption procedure touches no tracked or
// untracked file outside the ledger root.
func TestAdoptionNC05UnrelatedRepositoryFilesArePreserved(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := filepath.Join(repoRoot, ".leamas", "ledger")

	readmeBefore, err := os.ReadFile(filepath.Join(repoRoot, "README.md"))
	if err != nil {
		t.Fatalf("read README: %v", err)
	}
	notesBefore, err := os.ReadFile(filepath.Join(repoRoot, "notes.txt"))
	if err != nil {
		t.Fatalf("read notes: %v", err)
	}

	code, _, stderr := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatalf("init failed: %d %s", code, stderr)
	}
	code, _, _ = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First")
	if code != 0 {
		t.Fatal("create failed")
	}

	readmeAfter, err := os.ReadFile(filepath.Join(repoRoot, "README.md"))
	if err != nil {
		t.Fatalf("read README: %v", err)
	}
	if string(readmeAfter) != string(readmeBefore) {
		t.Fatal("the tracked unrelated file was modified")
	}
	notesAfter, err := os.ReadFile(filepath.Join(repoRoot, "notes.txt"))
	if err != nil {
		t.Fatalf("read notes: %v", err)
	}
	if string(notesAfter) != string(notesBefore) {
		t.Fatal("the untracked unrelated file was modified")
	}
}

// TestAdoptionNC06RuntimeFileExclusion proves the runtime-exclusion control:
// the advisory lock file is a RUNTIME artifact that never enters version
// control, while the canonical records do.
//
// The control drives the real git exclusion mechanism of the fixture
// repository, not an in-memory approximation.
func TestAdoptionNC06RuntimeFileExclusion(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := filepath.Join(repoRoot, ".leamas", "ledger")

	code, _, stderr := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatalf("init failed: %d %s", code, stderr)
	}
	code, _, _ = ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First")
	if code != 0 {
		t.Fatal("create failed")
	}

	// The runtime artifact EXISTS on disk: the exclusion is not achieved by
	// the absence of the lock file.
	lockPath := filepath.Join(root, ".lock")
	if _, err := os.Stat(lockPath); err != nil {
		t.Fatalf("expected the runtime lock file to exist: %v", err)
	}

	// The documented exclusion makes git ignore it, and the canonical
	// records are committed alongside it.
	writeFile(t, filepath.Join(repoRoot, ".gitignore"), ".leamas/ledger/.lock\n")
	gitAdd(t, repoRoot, ".gitignore", ".leamas/ledger")
	gitCommit(t, repoRoot, "adopt the ledger")

	for _, path := range gitStatusUntracked(t, repoRoot) {
		if strings.HasSuffix(path, ".leamas/ledger/.lock") {
			t.Fatalf("the runtime artifact is still untracked and would enter version control: %s", path)
		}
	}

	// The canonical record IS tracked.
	cmd := exec.Command("git", "ls-files", "--error-unmatch",
		".leamas/ledger/items/EPIC-A__ITEM-1.json")
	cmd.Dir = repoRoot
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("expected the canonical record to be tracked: %v\n%s", err, out)
	}
}

// TestAdoptionNC07MissingCanonicalRecordFailsQualification proves the
// missing-record control: a canonical record that is missing fails the
// qualification instead of being silently accepted.
func TestAdoptionNC07MissingCanonicalRecordFailsQualification(t *testing.T) {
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
	code, _, stderr := ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("expected the intact state to validate: %d %s", code, stderr)
	}

	// Remove the metadata record: the ledger is incomplete.
	if err := os.Remove(filepath.Join(root, "meta.json")); err != nil {
		t.Fatalf("remove meta: %v", err)
	}
	code, _, stderr = ledgerCLI(t, root, "validate")
	if code == 0 {
		t.Fatal("expected the validation of an incomplete ledger to fail")
	}
	if !strings.Contains(stderr, "ERROR") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
}
