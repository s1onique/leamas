// SPDX-License-Identifier: Apache-2.0

// Package mutationmatrix: mutation_matrix_test.go applies every
// mutation of the matrix and verifies the UNMODIFIED / MUTATED /
// RESTORED triple through the STRENGTHENED harness.
//
// CORRECTION-01 (W2):
//
//   - The unmodified, mutated and restored states are evaluated
//     against the SAME isolated source copy.
//   - The ORIGINAL source bytes are restored between the mutated and
//     the restored state.
//   - The original, mutated and restored file hashes are recorded.
//   - The live worktree is NEVER modified.
//   - ONLY an expected behavioural assertion failure of the NAMED
//     witness counts as a detection.
package mutationmatrix

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
			isolated := t.TempDir()
			copyTree(t, source, isolated)

			target := filepath.Join(isolated, m.file)
			originalBytes, err := os.ReadFile(target)
			if err != nil {
				t.Fatalf("read %s: %v", m.file, err)
			}
			originalHash := hashOf(t, isolated, m.file)

			// 1. UNMODIFIED state.
			unmodified := evaluate(t, isolated, m.pkg, m.witness)
			unmodified.FileHash = originalHash
			if !unmodified.CompileOK {
				t.Fatalf("%s", describe(m.id+" unmodified", unmodified))
			}
			if !unmodified.WitnessPassed {
				t.Fatalf("%s", describe(m.id+" unmodified", unmodified))
			}

			// 2. MUTATED state: the anchor text is replaced by the
			// mutated text INSIDE the original file content.
			if strings.Count(string(originalBytes), m.old) != 1 {
				t.Fatalf("mutation %s: the anchor text occurs %d "+
					"times in %s, want exactly 1",
					m.id, strings.Count(string(originalBytes), m.old),
					m.file)
			}
			mutatedBytes := strings.Replace(string(originalBytes),
				m.old, m.replacement, 1)
			if err := os.WriteFile(target,
				[]byte(mutatedBytes), 0o644); err != nil {
				t.Fatalf("write %s: %v", m.file, err)
			}
			mutated := evaluate(t, isolated, m.pkg, m.witness)
			mutated.FileHash = hashOf(t, isolated, m.file)
			if mutated.FileHash == originalHash {
				t.Fatalf("mutation %s: the mutated file is byte-identical "+
					"to the original", m.id)
			}
			if !mutated.detected() {
				t.Fatalf("mutation %s: the MUTATED implementation must "+
					"produce an EXPECTED_BEHAVIORAL_ASSERTION failure "+
					"of the named witness %q.\n%s",
					m.id, m.witness, describe(m.id+" mutated", mutated))
			}

			// 3. RESTORED state: the ORIGINAL bytes are restored
			// between the mutated and the restored state.
			if err := os.WriteFile(target, originalBytes, 0o644); err != nil {
				t.Fatalf("restore %s: %v", m.file, err)
			}
			restored := evaluate(t, isolated, m.pkg, m.witness)
			restored.FileHash = hashOf(t, isolated, m.file)
			if restored.FileHash != originalHash {
				t.Fatalf("mutation %s: the restored file hash %s does "+
					"not match the original hash %s",
					m.id, restored.FileHash, originalHash)
			}
			if !restored.CompileOK || !restored.WitnessPassed {
				t.Fatalf("%s", describe(m.id+" restored", restored))
			}
			t.Logf("mutation %s: original=%s mutated=%s restored=%s",
				m.id, originalHash, mutated.FileHash, restored.FileHash)
		})
	}
}
