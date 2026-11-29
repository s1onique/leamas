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
// The mutation is a textual edit of a real production file. The file is
// restored in a deferred step, so no mutated production code is ever
// retained. The witness therefore proves that the production path, not
// an already generated output string, carries the invariant.
package mutationmatrix

import (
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

// apply mutates the production file and returns a restore function.
func apply(t *testing.T, root string, m mutation) func() {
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
	return func() {
		if err := os.WriteFile(full, original, 0o644); err != nil {
			t.Fatalf("restore %s: %v", m.file, err)
		}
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
func TestProductionMutationMatrix(t *testing.T) {
	root := repoRoot(t)
	for _, m := range mutations() {
		m := m
		t.Run(m.id, func(t *testing.T) {
			if passed := runWitness(t, root, m.pkg, m.witness); !passed {
				t.Fatalf("mutation %s: the UNMODIFIED implementation "+
					"must PASS the witness %q", m.id, m.witness)
			}
			restore := apply(t, root, m)
			mutatedPass := runWitness(t, root, m.pkg, m.witness)
			restore()
			if mutatedPass {
				t.Fatalf("mutation %s: the MUTATED implementation "+
					"must FAIL the witness %q", m.id, m.witness)
			}
			if passed := runWitness(t, root, m.pkg, m.witness); !passed {
				t.Fatalf("mutation %s: the RESTORED implementation "+
					"must PASS the witness %q", m.id, m.witness)
			}
		})
	}
}
