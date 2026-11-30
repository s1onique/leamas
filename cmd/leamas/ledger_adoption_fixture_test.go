// SPDX-License-Identifier: Apache-2.0

// ledger_adoption_fixture_test.go holds the disposable consumer-repository
// fixture used by the Factory Work Ledger adoption-invariance witnesses.
//
// The fixture is a real git repository with an unrelated tracked file and an
// unrelated untracked file, so the witnesses exercise the real git
// exclusion mechanism rather than an in-memory approximation.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01.

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// adoptionFixture creates a disposable git repository that stands in for a
// consumer repository: an unrelated tracked file, an unrelated untracked
// file, and a committed baseline.
//
// The fixture is a SEPARATE directory: nothing in the Leamas checkout is
// touched.
//
// The working directory is switched to the fixture repository root, exactly
// as an operator would run the ledger commands from the repository root.
// The evidence artifacts are resolved against it.
func adoptionFixture(t *testing.T) string {
	t.Helper()
	repoRoot := t.TempDir()
	writeFile(t, filepath.Join(repoRoot, "README.md"), "unrelated tracked content\n")
	writeFile(t, filepath.Join(repoRoot, "notes.txt"), "unrelated untracked content\n")
	gitInit(t, repoRoot)
	gitAdd(t, repoRoot, "README.md")
	gitCommit(t, repoRoot, "baseline")
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(repoRoot); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldWd) })
	return repoRoot
}

// writeFile writes a file, creating the parent directories.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// gitInit initializes a git repository in dir.
func gitInit(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
}

// gitAdd stages paths in the repository at dir.
func gitAdd(t *testing.T, dir string, paths ...string) {
	t.Helper()
	cmd := exec.Command("git", "add", "--")
	cmd.Dir = dir
	cmd.Args = append(cmd.Args, paths...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git add: %v\n%s", err, out)
	}
}

// gitCommit creates a commit in the repository at dir.
func gitCommit(t *testing.T, dir, message string) {
	t.Helper()
	cmd := exec.Command("git", "-c", "user.name=fixture",
		"-c", "user.email=fixture@local", "commit", "-q", "-m", message)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
}

// gitStatusUntracked returns the status lines of the repository at dir.
func gitStatusUntracked(t *testing.T, dir string) []string {
	t.Helper()
	cmd := exec.Command("git", "status", "--porcelain", "--untracked-files=all")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git status: %v", err)
	}
	var paths []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		paths = append(paths, strings.TrimSpace(line[3:]))
	}
	return paths
}

// sha256Hex returns the hexadecimal SHA-256 digest of data.
func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// registerEvidence registers a VERIFIED artifact as evidence for a work
// item and binds it to one acceptance criterion.
func registerEvidence(t *testing.T, repoRoot, root, evidenceID, itemID, criterion string, revision int) {
	t.Helper()
	artifact := filepath.Join(repoRoot, evidenceID+".txt")
	payload := []byte("evidence for " + evidenceID + "\n")
	if err := os.WriteFile(artifact, payload, 0o644); err != nil {
		t.Fatalf("write artifact: %v", err)
	}
	relPath, err := filepath.Rel(repoRoot, artifact)
	if err != nil {
		t.Fatalf("rel: %v", err)
	}
	digest := sha256Hex(payload)
	code, _, stderr := ledgerCLI(t, root, "evidence", "add",
		"--id", evidenceID, "--kind", "file", "--title", evidenceID,
		"--relative-path", relPath, "--sha256", digest,
		"--item", itemID, "--class", "live_qualification",
		"--criterion", criterion,
		"--expect-revision", strconv.Itoa(revision))
	if code != 0 {
		t.Fatalf("evidence add %s failed: %d %s", evidenceID, code, stderr)
	}
}

// reconciliationDiff compares the canonical work-item identities of the
// ledger root with the source obligation inventory and returns a human
// readable difference, or the empty string when they agree.
func reconciliationDiff(t *testing.T, root string, source []string) string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, "items"))
	if err != nil {
		t.Fatalf("read items dir: %v", err)
	}
	present := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".json")
		idx := strings.Index(name, "__")
		if idx < 0 {
			continue
		}
		present[name[idx+2:]] = true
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
