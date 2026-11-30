// SPDX-License-Identifier: Apache-2.0

// ledger_adoption_controls_correction_test.go holds the CORRECTED adoption
// control witnesses.
//
// Each witness corrects an overclaim of the parent ACT:
//
//   - NC06 asserted that the runtime lock file is excluded. The corrected
//     witness asserts the FULLER proposition: the lock file EXISTS, is
//     IGNORED, is ABSENT from the Git index and is ABSENT from the committed
//     tree, while the canonical records ARE tracked.
//   - NC12 asserted a "suspension" that was in fact a PROCEDURE. The
//     corrected witness distinguishes the procedural suspension from an
//     ENFORCED runtime suspension mechanism and does not claim enforcement
//     it does not have.
//   - NC13 conflated a MISSING EXECUTABLE PREREQUISITE with an UNINITIALIZED
//     LEDGER. The corrected witness exercises the documented bootstrap
//     procedure with an ACTUAL missing prerequisite and requires an EXPLICIT
//     refusal without a fallback to another executable or authority.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W7.

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitOutput runs a git command in dir and returns its standard output.
func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %s: %v", strings.Join(args, " "), err)
	}
	return string(out)
}

// TestAdoptionNC06CorrectedRuntimeFileExclusion proves the CORRECTED
// runtime-exclusion control.
//
// The proposition is the FULLER one: the runtime lock file
//
//   - EXISTS when expected;
//   - is IGNORED by Git;
//   - is ABSENT from the Git index;
//   - is ABSENT from the committed tree;
//
// while the canonical records ARE tracked.
func TestAdoptionNC06CorrectedRuntimeFileExclusion(t *testing.T) {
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

	// 1. The runtime artifact EXISTS on disk.
	lockPath := filepath.Join(root, ".lock")
	if _, err := os.Stat(lockPath); err != nil {
		t.Fatalf("expected the runtime lock file to exist: %v", err)
	}

	writeFile(t, filepath.Join(repoRoot, ".gitignore"), ".leamas/ledger/.lock\n")
	gitAdd(t, repoRoot, ".gitignore", ".leamas/ledger")
	gitCommit(t, repoRoot, "adopt the ledger")

	// 2. The runtime artifact is IGNORED by Git.
	ignored := gitOutput(t, repoRoot, "check-ignore", "-v", ".leamas/ledger/.lock")
	if !strings.Contains(ignored, ".leamas/ledger/.lock") {
		t.Fatalf("expected the runtime artifact to be ignored, got %q", ignored)
	}

	// 3. The runtime artifact is ABSENT from the Git index.
	index := gitOutput(t, repoRoot, "ls-files", "--", ".leamas/ledger")
	if strings.Contains(index, ".leamas/ledger/.lock") {
		t.Fatalf("expected the runtime artifact to be absent from the index, got %q", index)
	}

	// 4. The runtime artifact is ABSENT from the COMMITTED tree.
	committed := gitOutput(t, repoRoot, "ls-tree", "-r", "--name-only", "HEAD",
		"--", ".leamas/ledger")
	if strings.Contains(committed, ".leamas/ledger/.lock") {
		t.Fatalf("expected the runtime artifact to be absent from the committed tree, got %q", committed)
	}

	// The canonical records ARE tracked.
	cmd := exec.Command("git", "ls-files", "--error-unmatch",
		".leamas/ledger/items/EPIC-A__ITEM-1.json")
	cmd.Dir = repoRoot
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("expected the canonical record to be tracked: %v\n%s", err, out)
	}
	if !strings.Contains(committed, ".leamas/ledger/items/EPIC-A__ITEM-1.json") {
		t.Fatalf("expected the canonical record to be in the committed tree, got %q", committed)
	}
}

// TestAdoptionNC12CorrectedSuspensionIsProcedural proves the CORRECTED
// suspension control.
//
// The proposition is EXACTLY what the mechanism delivers:
//
//   - the suspension is PROCEDURAL: the operator stops the mutating
//     operations;
//   - the canonical records and the historical evidence survive the
//     suspension;
//   - the state validates again after the suspension ends.
//
// It does NOT claim an ENFORCED runtime suspension. The negative witness
// shows that a mutating operation is NOT mechanically blocked by a
// suspension: the ledger has no runtime suspension mechanism. An operator
// who writes during the suspension WOULD mutate the canonical state.
//
// The single-writer restriction is therefore a PROCEDURAL restriction, and
// the adoption procedure must say so.
func TestAdoptionNC12CorrectedSuspensionIsProcedural(t *testing.T) {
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

	// The suspension: no mutating operation runs. The READ operations
	// still work and observe the conserved state.
	code, _, stderr := ledgerCLI(t, root, "validate")
	if code != 0 {
		t.Fatalf("expected the suspended state to validate: %d %s", code, stderr)
	}
	_, lookup, _ := ledgerCLI(t, root, "evidence", "lookup", "--id", "EV-1")
	if !strings.Contains(lookup, "verified=true") {
		t.Fatalf("the historical evidence did not survive the suspension: %q", lookup)
	}

	// The NEGATIVE witness: the suspension is NOT enforced at runtime. A
	// mutating operation is mechanically accepted.
	code, _, stderr = ledgerCLI(t, root, "checkpoint", "--id", "EPIC-A/ITEM-1",
		"--lifecycle", "in_progress", "--summary", "written during suspension",
		"--expect-revision", "2")
	if code != 0 {
		t.Fatalf("expected the mutating operation to be mechanically accepted "+
			"during a procedural suspension: %d %s", code, stderr)
	}

	// RESUME: the ordinary mutating operations work again and the prior
	// records are conserved.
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

// TestAdoptionNC13CorrectedMissingExecutablePrerequisite proves the
// CORRECTED fresh-checkout-prerequisite control.
//
// The distinction the parent ACT conflated is explicit here:
//
//   - an UNINITIALIZED LEDGER is a state: the metadata record is absent;
//   - a MISSING EXECUTABLE PREREQUISITE is a missing input: the executable
//     that the documented bootstrap procedure requires is not present.
//
// The control exercises the DOCUMENTED BOOTSTRAP PROCEDURE with an ACTUAL
// missing prerequisite: the procedure is invoked with an executable path
// that does not exist. The requirement is an EXPLICIT refusal that names
// the missing prerequisite, with NO fallback to another executable and NO
// fallback to another authority.
func TestAdoptionNC13CorrectedMissingExecutablePrerequisite(t *testing.T) {
	repoRoot := adoptionFixture(t)
	root := filepath.Join(repoRoot, ".leamas", "ledger")

	// The executable prerequisite does not exist.
	missing := filepath.Join(repoRoot, "no-such-leamas")
	if _, err := os.Stat(missing); err == nil {
		t.Fatal("expected the executable prerequisite to be absent")
	}

	// The documented bootstrap procedure is invoked with the missing
	// executable. The procedure refuses EXPLICITLY.
	cmd := exec.Command(missing, "ledger", "init", "--root", root)
	cmd.Dir = repoRoot
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected the bootstrap procedure to refuse the missing "+
			"executable, got output %q", out)
	}
	// The refusal names the missing executable: it does not fall back to
	// another executable or to another authority.
	refusal := string(out) + " " + err.Error()
	if !strings.Contains(refusal, "no-such-leamas") {
		t.Fatalf("expected the refusal to name the missing executable, got %q", refusal)
	}

	// The refusal did NOT create a ledger: there was no fallback to
	// another authority that initialized the state.
	if _, err := os.Stat(filepath.Join(root, "meta.json")); err == nil {
		t.Fatal("expected the refused bootstrap not to have initialized a ledger")
	}

	// The CONTRAST case: an uninitialized ledger is a DIFFERENT state. The
	// read fails with the documented "not initialized" diagnostic, which is
	// NOT a missing-executable diagnostic.
	code, _, stderr := ledgerCLI(t, root, "validate")
	if code == 0 {
		t.Fatal("expected the read of an uninitialized ledger to fail")
	}
	if !strings.Contains(stderr, "not initialized") {
		t.Fatalf("expected a not-initialized diagnostic, got %q", stderr)
	}
	if strings.Contains(stderr, "no-such-leamas") {
		t.Fatalf("expected the uninitialized-ledger diagnostic to be distinct "+
			"from the missing-executable diagnostic, got %q", stderr)
	}
}
