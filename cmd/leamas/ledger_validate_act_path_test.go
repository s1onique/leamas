package main

// The CLI-level witnesses of the canonical ACT path invariant.
//
// ACT-CLINEMM-FWL-CANONICAL-ACT-PATH-01, W2 (V09) and the GREEN control.
//
// These witnesses exercise the REAL `leamas ledger validate` boundary: the
// invariant must hold when the command is invoked from a repository
// subdirectory, so the repository-relative path resolution is qualified and
// not only the domain predicate.

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runLedgerCaptured runs the ledger dispatcher and returns the exit code and
// the combined output.
func runLedgerCaptured(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	oldStdout, oldStderr := os.Stdout, os.Stderr
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	rErr, wErr, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout, os.Stderr = wOut, wErr

	code := runLedger(args)

	_ = wOut.Close()
	_ = wErr.Close()
	os.Stdout, os.Stderr = oldStdout, oldStderr
	_, _ = stdout.ReadFrom(rOut)
	_, _ = stderr.ReadFrom(rErr)
	return code, stdout.String() + stderr.String()
}

// canonicalLedgerRepo creates a repository whose ledger follows the canonical
// `.leamas/ledger` layout and returns the repository root.
func canonicalLedgerRepo(t *testing.T) string {
	t.Helper()
	repoRoot := t.TempDir()
	root := filepath.Join(repoRoot, ".leamas", "ledger")
	code, _, stderr := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatalf("init failed: %d %s", code, stderr)
	}
	return repoRoot
}

// chdirSubdirectory switches the working directory to a repository
// subdirectory for the duration of the test.
func chdirSubdirectory(t *testing.T, repoRoot, rel string) {
	t.Helper()
	sub := filepath.Join(repoRoot, filepath.FromSlash(rel))
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(sub); err != nil {
		t.Fatalf("chdir %s: %v", rel, err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldWd) })
}

// mkdirRepoDir creates a directory below the repository root.
func mkdirRepoDir(t *testing.T, repoRoot, rel string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(repoRoot, filepath.FromSlash(rel)), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
}

// V09 — validation invoked from a repository subdirectory with the forbidden
// path present → REJECT.
func TestV09ForbiddenActPathRejectedFromSubdirectory(t *testing.T) {
	repoRoot := canonicalLedgerRepo(t)
	mkdirRepoDir(t, repoRoot, "factory/acts")
	mkdirRepoDir(t, repoRoot, ".factory/acts")

	chdirSubdirectory(t, repoRoot, "apps/vscode")

	code, out := runLedgerCaptured(t, "validate")
	if code == 0 {
		t.Fatalf("expected the forbidden ACT path to be rejected from a subdirectory: %s", out)
	}
	if !strings.Contains(out, "non_canonical_act_directory") {
		t.Fatalf("expected the canonical ACT path diagnostic, got: %s", out)
	}
	if !strings.Contains(out, "factory/acts") {
		t.Fatalf("expected the diagnostic to name the forbidden path, got: %s", out)
	}
}

// V09 control — the same repository WITHOUT the forbidden path is accepted
// from the same subdirectory: the rejection is caused by the forbidden path,
// not by the invocation directory.
func TestValidateFromSubdirectoryAcceptsCanonicalRepository(t *testing.T) {
	repoRoot := canonicalLedgerRepo(t)
	mkdirRepoDir(t, repoRoot, ".factory/acts")

	chdirSubdirectory(t, repoRoot, "apps/vscode")

	code, out := runLedgerCaptured(t, "validate")
	if code != 0 {
		t.Fatalf("expected acceptance from a subdirectory, got %d: %s", code, out)
	}
}

// The invariant also holds when the command is invoked from the repository
// root with the default relative ledger root.
func TestValidateFromRepositoryRootRejectsForbiddenActPath(t *testing.T) {
	repoRoot := canonicalLedgerRepo(t)
	mkdirRepoDir(t, repoRoot, "factory/acts")

	chdirSubdirectory(t, repoRoot, ".")

	code, out := runLedgerCaptured(t, "validate")
	if code == 0 {
		t.Fatalf("expected the forbidden ACT path to be rejected: %s", out)
	}
	if !strings.Contains(out, "non_canonical_act_directory") {
		t.Fatalf("expected the canonical ACT path diagnostic, got: %s", out)
	}
}

// An EMPTY forbidden directory is rejected too: it is the seed of the next
// duplicate ACT root.
func TestValidateRejectsEmptyForbiddenActPath(t *testing.T) {
	repoRoot := canonicalLedgerRepo(t)
	mkdirRepoDir(t, repoRoot, "factory/acts")

	chdirSubdirectory(t, repoRoot, ".")

	code, out := runLedgerCaptured(t, "validate")
	if code == 0 {
		t.Fatalf("expected the empty forbidden directory to be rejected: %s", out)
	}
}
