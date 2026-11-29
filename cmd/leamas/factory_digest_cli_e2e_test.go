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

// TestCLIEndToEnd_PublishedFileCarriesEvidence runs the actual
// source-built executable in every supported mode and checks the
// PUBLISHED FILE against the expected evidence content.
func TestCLIEndToEnd_PublishedFileCarriesEvidence(t *testing.T) {
	bin := sourceBuiltBinary(t)
	dir := cliFixture(t)
	out := filepath.Join(t.TempDir(), "digest.txt")

	cases := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "range mode",
			args: []string{"factory", "digest", "--range",
				"HEAD~1..HEAD", "--output", out},
			want: []string{"## Diffs", "second.txt"},
		},
		{
			name: "dirty mode",
			args: []string{"factory", "digest", "--dirty",
				"--output", out},
			want: []string{"## Diffs", "untracked.txt",
				"untracked evidence line"},
		},
		{
			name: "staged mode",
			args: []string{"factory", "digest", "--staged",
				"--output", out},
			want: []string{"## Diffs"},
		},
		{
			name: "automatic dirty mode",
			args: []string{"factory", "digest", "--output", out},
			want: []string{"## Diffs", "untracked.txt"},
		},
		{
			name: "explicit evidence path selection",
			args: []string{"factory", "digest", "--dirty",
				"--evidence-path", ".", "--output", out},
			want: []string{"## Diffs"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, err := exectest.CombinedOutput(exectest.Request{
				Dir:  dir,
				Name: bin,
				Args: tc.args,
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
