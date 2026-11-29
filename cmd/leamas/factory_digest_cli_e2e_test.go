// Package main provides the END-TO-END CLI witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W6).
//
// The witnesses run the ACTUAL SOURCE-BUILT EXECUTABLE and check the
// PUBLISHED FILE against the expected evidence content. A fake writer
// is NOT acceptable as proof of end-to-end CLI publication.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/s1onique/leamas/internal/execution/exectest"
)

var (
	cliBinaryOnce sync.Once
	cliBinaryPath string
	cliBinaryErr  error
)

// sourceBuiltBinary builds the source binary once per test run and
// returns its path.
func sourceBuiltBinary(t *testing.T) string {
	t.Helper()
	cliBinaryOnce.Do(func() {
		dir, err := os.MkdirTemp("", "leamas-cli-e2e")
		if err != nil {
			cliBinaryErr = err
			return
		}
		out := filepath.Join(dir, "leamas")
		b, err := exectest.CombinedOutput(exectest.Request{
			Dir:  repoRootForCLI(t),
			Name: "go",
			Args: []string{"build", "-o", out, "./cmd/leamas"},
			Env:  append(os.Environ(), "CGO_ENABLED=0"),
		})
		if err != nil {
			cliBinaryErr = err
			t.Logf("build output: %s", string(b))
			return
		}
		cliBinaryPath = out
	})
	if cliBinaryErr != nil {
		t.Fatalf("source build failed: %v", cliBinaryErr)
	}
	return cliBinaryPath
}

// repoRootForCLI returns the repository root of the running module.
func repoRootForCLI(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	root := filepath.Dir(filepath.Dir(wd))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("go.mod not found at %s", root)
	}
	return root
}

// cliGit runs a git command in `dir`.
func cliGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	b, err := exectest.CombinedOutput(exectest.Request{
		Dir:  dir,
		Name: "git",
		Args: args,
	})
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(b))
	}
}

// cliFixture creates a repository with one committed file and one
// uncommitted file.
func cliFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cliGit(t, dir, "init")
	cliGit(t, dir, "config", "user.email", "test@example.com")
	cliGit(t, dir, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, "committed.txt"),
		[]byte("committed line\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	cliGit(t, dir, "add", "-A")
	cliGit(t, dir, "commit", "-m", "init")
	if err := os.WriteFile(filepath.Join(dir, "second.txt"),
		[]byte("second committed line\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	cliGit(t, dir, "add", "-A")
	cliGit(t, dir, "commit", "-m", "second")
	if err := os.WriteFile(filepath.Join(dir, "untracked.txt"),
		[]byte("untracked evidence line\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return dir
}

// cliStagedFixture creates a repository with a STAGED modification of a
// tracked file.
func cliStagedFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cliGit(t, dir, "init")
	cliGit(t, dir, "config", "user.email", "test@example.com")
	cliGit(t, dir, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, "staged.txt"),
		[]byte("original line\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	cliGit(t, dir, "add", "-A")
	cliGit(t, dir, "commit", "-m", "init")
	if err := os.WriteFile(filepath.Join(dir, "staged.txt"),
		[]byte("original line\nstaged evidence line\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	cliGit(t, dir, "add", "staged.txt")
	return dir
}

// cliDirtyFixture creates a repository with BOTH a tracked unstaged
// modification and an untracked file.
func cliDirtyFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cliGit(t, dir, "init")
	cliGit(t, dir, "config", "user.email", "test@example.com")
	cliGit(t, dir, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, "dirty.txt"),
		[]byte("original line\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	cliGit(t, dir, "add", "-A")
	cliGit(t, dir, "commit", "-m", "init")
	if err := os.WriteFile(filepath.Join(dir, "dirty.txt"),
		[]byte("original line\ndirty evidence line\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "untracked.txt"),
		[]byte("untracked evidence line\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return dir
}

// cliCleanFixture creates a CLEAN repository whose HEAD carries a
// closure manifest, so the automatic mode resolves an AUTHORITATIVE
// range.
//
// The commit chain is:
//
//	F  baseline
//	S  implementation (the subject)
//	C  closure manifest (HEAD)
func cliCleanFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cliGit(t, dir, "init")
	cliGit(t, dir, "config", "user.email", "test@example.com")
	cliGit(t, dir, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, "committed.txt"),
		[]byte("committed line\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	cliGit(t, dir, "add", "-A")
	cliGit(t, dir, "commit", "-m", "baseline")
	freeze := cliGitValue(t, dir, "rev-parse", "HEAD")

	if err := os.WriteFile(filepath.Join(dir, "second.txt"),
		[]byte("second committed line\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	cliGit(t, dir, "add", "-A")
	cliGit(t, dir, "commit", "-m", "ACT-LEAMAS-CLIE2E01: subject")
	subject := cliGitValue(t, dir, "rev-parse", "HEAD")
	subjectTree := cliGitValue(t, dir, "rev-parse", "HEAD^{tree}")

	manifests := filepath.Join(dir, "docs", "closure-manifests")
	if err := os.MkdirAll(manifests, 0o755); err != nil {
		t.Fatalf("mkdir manifests: %v", err)
	}
	body := `{
  "contract_version": 1,
  "act_id": "ACT-LEAMAS-CLIE2E01",
  "plan": {"path": "docs/closure-plans/ACT-LEAMAS-CLIE2E01.json"},
  "plan_freeze": {
    "freeze_commit": "` + freeze + `",
    "plan_path": "docs/closure-plans/ACT-LEAMAS-CLIE2E01.json",
    "subject_commit": "` + subject + `"
  },
  "subject": {"commit_oid": "` + subject + `", "tree_oid": "` + subjectTree + `"},
  "verdict": "pass",
  "runner": {"binary_sha256": "deadbeef"}
}
`
	if err := os.WriteFile(
		filepath.Join(manifests, "ACT-LEAMAS-CLIE2E01.json"),
		[]byte(body), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	cliGit(t, dir, "add", "docs/closure-manifests")
	cliGit(t, dir, "commit", "-m", "docs(close): ACT-LEAMAS-CLIE2E01 manifest")
	return dir
}

// cliGitValue runs a git command and returns its trimmed stdout.
func cliGitValue(t *testing.T, dir string, args ...string) string {
	t.Helper()
	b, err := exectest.CombinedOutput(exectest.Request{
		Dir:  dir,
		Name: "git",
		Args: args,
	})
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(b))
	}
	return strings.TrimSpace(string(b))
}

// cliOverlayFixture creates a repository with an IGNORED directory that
// carries one overlay file.
func cliOverlayFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cliGit(t, dir, "init")
	cliGit(t, dir, "config", "user.email", "test@example.com")
	cliGit(t, dir, "config", "user.name", "Test")
	ignored := filepath.Join(dir, "ignored-a")
	if err := os.MkdirAll(ignored, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(ignored, "overlay.txt"),
		[]byte("ignored overlay evidence line\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"),
		[]byte("ignored-a/\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	cliGit(t, dir, "add", "-A")
	cliGit(t, dir, "commit", "-m", "init")
	return dir
}

// TestCLIEndToEnd_PublishedFileCarriesEvidence runs the actual
// source-built executable in every supported mode and checks the
// PUBLISHED FILE against the expected evidence content.
//
// CORRECTION-01 (W7): every fixture MUST contain REAL evidence. The
// assertion checks the ACTUAL evidence body and its DISPOSITION, not
// merely a heading, a filename, a file length or a policy label.
func TestCLIEndToEnd_PublishedFileCarriesEvidence(t *testing.T) {
	bin := sourceBuiltBinary(t)

	cases := []struct {
		name    string
		fixture func(t *testing.T) string
		args    func(out string) []string
		want    []string
	}{
		{
			name:    "explicit range",
			fixture: cliFixture,
			args: func(out string) []string {
				return []string{"factory", "digest", "--range",
					"HEAD~1..HEAD", "--output", out}
			},
			want: []string{
				"## Diffs",
				"=== second.txt ===",
				"second committed line",
				"EvidenceCompleteness: COMPLETE",
			},
		},
		{
			name:    "explicit staged mode with a staged modification",
			fixture: cliStagedFixture,
			args: func(out string) []string {
				return []string{"factory", "digest", "--staged",
					"--output", out}
			},
			want: []string{
				"## Diffs",
				"=== staged.txt ===",
				"staged evidence line",
				"StagedEvidence: COMPLETE",
				"EvidenceCompleteness: COMPLETE",
			},
		},
		{
			name:    "dirty mode with tracked and untracked modifications",
			fixture: cliDirtyFixture,
			args: func(out string) []string {
				return []string{"factory", "digest", "--dirty",
					"--output", out}
			},
			want: []string{
				"## Diffs",
				"=== untracked.txt ===",
				"untracked evidence line",
				"=== dirty.txt ===",
				"dirty evidence line",
				"EvidenceCompleteness: COMPLETE",
			},
		},
		{
			name:    "automatic dirty mode",
			fixture: cliDirtyFixture,
			args: func(out string) []string {
				return []string{"factory", "digest", "--output", out}
			},
			want: []string{
				"## Diffs",
				"=== untracked.txt ===",
				"untracked evidence line",
				"EvidenceCompleteness: COMPLETE",
			},
		},
		{
			name:    "automatic clean range mode",
			fixture: cliCleanFixture,
			args: func(out string) []string {
				return []string{"factory", "digest", "--output", out}
			},
			want: []string{
				"## Diffs",
				"=== second.txt ===",
				"second committed line",
				"EvidenceCompleteness: COMPLETE",
			},
		},
		{
			name:    "explicit ignored-file overlay selection",
			fixture: cliOverlayFixture,
			args: func(out string) []string {
				return []string{"factory", "digest", "--dirty",
					"--evidence-path", "ignored-a", "--output", out}
			},
			want: []string{
				"## EVIDENCE_OVERLAY",
				"ignored-a/overlay.txt",
				"ignored overlay evidence line",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := tc.fixture(t)
			out := filepath.Join(t.TempDir(), "digest.txt")
			b, err := exectest.CombinedOutput(exectest.Request{
				Dir:  dir,
				Name: bin,
				Args: tc.args(out),
			})
			if err != nil {
				t.Fatalf("the CLI failed: %v\n%s", err, string(b))
			}
			content, err := os.ReadFile(out)
			if err != nil {
				t.Fatalf("read published digest: %v", err)
			}
			published := string(content)
			if len(published) == 0 {
				t.Fatalf("the published digest is empty")
			}
			for _, want := range tc.want {
				if !strings.Contains(published, want) {
					t.Fatalf("the published digest does not carry %q. "+
						"Published digest:\n%s", want, published)
				}
			}
		})
	}
}

// TestCLIEndToEnd_SpaceSeparatedBudgetFlag exercises the corrected
// argument cursor through the REAL executable.
func TestCLIEndToEnd_SpaceSeparatedBudgetFlag(t *testing.T) {
	bin := sourceBuiltBinary(t)
	dir := cliFixture(t)
	out := filepath.Join(t.TempDir(), "digest.txt")
	b, err := exectest.CombinedOutput(exectest.Request{
		Dir:  dir,
		Name: bin,
		Args: []string{"factory", "digest", "--dirty",
			"--max-total-bytes", "4194304", "--output", out},
	})
	if err != nil {
		t.Fatalf("the CLI failed: %v\n%s", err, string(b))
	}
	content, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read published digest: %v", err)
	}
	if !strings.Contains(string(content), "MaxTotalBytes: 4194304") {
		t.Fatalf("the effective budget was not published")
	}
	if !strings.Contains(string(content), "untracked.txt") {
		t.Fatalf("the published digest lost its evidence")
	}
}
