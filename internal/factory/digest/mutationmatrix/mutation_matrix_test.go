// SPDX-License-Identifier: Apache-2.0

// Package mutationmatrix holds the GENUINE NON-VACUITY witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W7).
//
// Every witness applies a TEMPORARY, CONTROLLED mutation to the
// PRODUCTION source, runs the ORIGINAL strengthened witness against
// the mutated implementation, and asserts:
//
//	UNMODIFIED = PASS
//	MUTATED    = FAIL
//	RESTORED   = PASS
//
// The mutation is a textual edit of a real production file. The
// mutation is applied inside an ISOLATED COPY of the repository, so
// the live tree is never mutated and a parallel `go test ./...` run
// can never observe a mutated file. The copy is discarded after the
// mutation.
//
// The witness therefore proves that the PRODUCTION PATH, not an
// already generated output string, carries the invariant.
package mutationmatrix

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s1onique/leamas/internal/execution/exectest"
)

// repoRoot returns the repository root of the running module.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(wd))))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("go.mod not found at %s: %v", root, err)
	}
	return root
}

// copyTree copies the repository into `dst`, excluding the Git
// metadata and the local factory cache.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, rErr := filepath.Rel(src, path)
		if rErr != nil {
			return rErr
		}
		if rel == ".git" || strings.HasPrefix(rel, ".git"+string(os.PathSeparator)) {
			return filepath.SkipDir
		}
		if strings.HasPrefix(rel, ".factory") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		return copyFile(path, target)
	})
	if err != nil {
		t.Fatalf("copy tree: %v", err)
	}
}

// copyFile copies one regular file.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// mutation is one controlled production mutation.
type mutation struct {
	// id identifies the mutation in the qualification receipt.
	id string

	// file is the production file, relative to the repository root.
	file string

	// old is the exact production text that is replaced.
	old string

	// replacement is the mutated production text.
	replacement string

	// pkg is the package whose witness must detect the mutation.
	pkg string

	// witness is the test-name pattern of the detecting witness.
	witness string
}

// apply mutates the production file inside the isolated copy.
func apply(t *testing.T, root string, m mutation) {
	t.Helper()
	full := filepath.Join(root, m.file)
	original, err := os.ReadFile(full)
	if err != nil {
		t.Fatalf("read %s: %v", m.file, err)
	}
	content := string(original)
	if strings.Count(content, m.old) != 1 {
		t.Fatalf("mutation %s: the anchor text occurs %d times in %s, "+
			"want exactly 1", m.id, strings.Count(content, m.old),
			m.file)
	}
	mutated := strings.Replace(content, m.old, m.replacement, 1)
	if err := os.WriteFile(full, []byte(mutated), 0o644); err != nil {
		t.Fatalf("write %s: %v", m.file, err)
	}
}

// runWitness runs the witness and reports whether it PASSED.
func runWitness(t *testing.T, root, pkg, witness string) bool {
	t.Helper()
	out, err := exectest.CombinedOutput(exectest.Request{
		Dir:  root,
		Name: "go",
		Args: []string{"test", "./" + pkg + "/",
			"-run", witness, "-count=1", "-timeout", "20m"},
		Env: append(os.Environ(), "CGO_ENABLED=0"),
	})
	if err == nil {
		return true
	}
	t.Logf("witness output for %s:\n%s", witness,
		truncateOutput(string(out)))
	return false
}

// truncateOutput bounds the logged witness output.
func truncateOutput(s string) string {
	if len(s) <= 4000 {
		return s
	}
	return s[:4000] + "\n...[truncated]"
}

// TestProductionMutationMatrix applies every mutation of the matrix and
// verifies the UNMODIFIED / MUTATED / RESTORED triple.
//
// The mutated implementation lives in an isolated copy of the
// repository, so the live tree is never mutated.
func TestProductionMutationMatrix(t *testing.T) {
	source := repoRoot(t)
	for _, m := range mutations() {
		m := m
		t.Run(m.id, func(t *testing.T) {
			if passed := runWitness(t, source, m.pkg, m.witness); !passed {
				t.Fatalf("mutation %s: the UNMODIFIED implementation "+
					"must PASS the witness %q", m.id, m.witness)
			}
			isolated := t.TempDir()
			copyTree(t, source, isolated)
			apply(t, isolated, m)
			if passed := runWitness(t, isolated, m.pkg, m.witness); passed {
				t.Fatalf("mutation %s: the MUTATED implementation "+
					"must FAIL the witness %q", m.id, m.witness)
			}
			// The RESTORED implementation is the live tree: it was
			// never mutated.
			if passed := runWitness(t, source, m.pkg, m.witness); !passed {
				t.Fatalf("mutation %s: the RESTORED implementation "+
					"must PASS the witness %q", m.id, m.witness)
			}
		})
	}
}
