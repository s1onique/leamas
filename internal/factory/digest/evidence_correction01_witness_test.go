// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_correction01_witness_test.go holds the
// CORRECTION-01 witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-01.
//
// The witnesses exercise the PRODUCTION path with REAL Git
// repositories and DETERMINISTIC injected faults. They assert EXACT
// path sets and counts, not merely marker presence.
//
//	W3  acquisition versus publication authority
//	W4  terminal disposition conservation
//	W5  descriptor-bound acquisition
//	W6  overlay resource conservation
package digest

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// sortedCopy returns a sorted copy of the given paths.
func sortedCopy(paths []string) []string {
	out := append([]string{}, paths...)
	sort.Strings(out)
	return out
}

// equalStringSets reports whether two path sets are equal.
func equalStringSets(a, b []string) bool {
	as := sortedCopy(a)
	bs := sortedCopy(b)
	if len(as) != len(bs) {
		return false
	}
	for i := range as {
		if as[i] != bs[i] {
			return false
		}
	}
	return true
}

// containsPath reports whether the slice contains the path.
func containsPath(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

// correction01MixedOutcomeRepo creates a repository whose working tree
// contains files with MIXED terminal outcomes:
//
//	keep.go       complete textual evidence
//	big.go        rejected by an explicit finite per-file budget
//	artifact.txt  excluded by the artifact identity policy
//	blob.bin      a binary file
//	gone.txt      unavailable (an injected acquisition fault)
func correction01MixedOutcomeRepo(t *testing.T) string {
	t.Helper()
	dir := witnessRepo(t)
	witnessWrite(t, dir, "keep.go", witnessBody(50))
	witnessWrite(t, dir, "big.go", witnessBody(4000))
	artifact := "LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 3\n" +
		"# Targeted digest\n\n" + strings.Repeat(
		"+ artifact body line\n", 100)
	witnessWrite(t, dir, "artifact.txt", artifact)
	if err := os.WriteFile(filepath.Join(dir, "blob.bin"),
		[]byte{0x00, 0x01, 0x02, 0x00}, 0o644); err != nil {
		t.Fatalf("write binary: %v", err)
	}
	witnessWrite(t, dir, "gone.txt", "vanishing\n")
	return dir
}

// TestW4_MixedOutcomeTerminalDispositionsAreConserved verifies that
// EVERY discovered file identity carries EXACTLY ONE terminal
// disposition, and that the published path sets are EXACT.
//
// The relationship asserted is:
//
//	discovered == complete + aggregate + perFile + excluded
//	              + unavailable
//
// The binary classification is orthogonal to completeness and is
// therefore explicitly NON-ADDITIVE.
func TestW4_MixedOutcomeTerminalDispositionsAreConserved(t *testing.T) {
	dir := correction01MixedOutcomeRepo(t)
	// The acquisition of gone.txt fails deterministically.
	restore := setAcquisitionIO(AcquisitionIO{
		Stat: func(path string) (os.FileInfo, error) {
			if strings.HasSuffix(path, "gone.txt") {
				return nil, errors.New("injected: file vanished")
			}
			return os.Stat(path)
		},
		Open: os.Open,
		ReadAll: func(f *os.File) ([]byte, error) {
			return io.ReadAll(f)
		},
	})
	defer restore()

	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
		Budget: EvidenceBudget{MaxFileBytes: 16 * 1024},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	discovered := omissionPaths(t, d, "discovered_evidence_paths")
	complete := omissionPaths(t, d, "complete_evidence_paths")
	perFile := omissionPaths(t, d, "per_file_omitted_paths")
	aggregate := omissionPaths(t, d, "aggregate_omitted_paths")
	excluded := omissionPaths(t, d, "excluded_artifact_paths")
	unavailable := omissionPaths(t, d, "unavailable_evidence_paths")
	binary := omissionPaths(t, d, "binary_evidence_paths")

	if len(discovered) != 5 {
		t.Fatalf("W4 violated: %d discovered identities, want 5. "+
			"Paths: %v", len(discovered), discovered)
	}
	if !equalStringSets(complete, []string{"keep.go", "blob.bin"}) {
		t.Fatalf("W4 violated: the complete path set is %v, want "+
			"[blob.bin keep.go]", complete)
	}
	if !equalStringSets(perFile, []string{"big.go"}) {
		t.Fatalf("W4 violated: the per-file rejected path set is %v, "+
			"want [big.go]", perFile)
	}
	if len(aggregate) != 0 {
		t.Fatalf("W4 violated: %d aggregate rejections, want 0",
			len(aggregate))
	}
	if !equalStringSets(excluded, []string{"artifact.txt"}) {
		t.Fatalf("W4 violated: the excluded path set is %v, want "+
			"[artifact.txt]", excluded)
	}
	if !equalStringSets(unavailable, []string{"gone.txt"}) {
		t.Fatalf("W4 violated: the unavailable path set is %v, want "+
			"[gone.txt]", unavailable)
	}
	if !equalStringSets(binary, []string{"blob.bin"}) {
		t.Fatalf("W4 violated: the binary path set is %v, want "+
			"[blob.bin]", binary)
	}
	if !strings.Contains(d, "binary_accounting=SUBSET_OF_COMPLETE") {
		t.Fatalf("W4 violated: the non-additive binary accounting is " +
			"not disclosed")
	}
	counts := map[string]string{
		"discovered_evidence_files":  "5",
		"terminal_disposition_files": "5",
		"complete_evidence_files":    "2",
		"per_file_omitted_files":     "1",
		"aggregate_omitted_files":    "0",
		"excluded_artifact_files":    "1",
		"unavailable_evidence_files": "1",
		"binary_evidence_files":      "1",
	}
	for key, want := range counts {
		if got := omissionField(t, d, key); got != want {
			t.Fatalf("W4 violated: %s = %q, want %q", key, got, want)
		}
	}
	for _, p := range perFile {
		if containsPath(complete, p) {
			t.Fatalf("W4 violated: the budget-rejected path %q is "+
				"counted as complete", p)
		}
	}
	for _, p := range excluded {
		if containsPath(unavailable, p) {
			t.Fatalf("W4 violated: the excluded path %q is counted "+
				"as unavailable", p)
		}
	}
	for _, p := range unavailable {
		if containsPath(perFile, p) || containsPath(aggregate, p) {
			t.Fatalf("W4 violated: the unavailable path %q is counted "+
				"as a budget rejection", p)
		}
	}
}

// TestW3_AcquiredButUnpublishedComparisonIsNotClaimedComplete
// verifies that a comparison which was successfully ACQUIRED but NOT
// PUBLISHED is never described as completely published evidence.
//
// The scenario is an explicit finite per-file budget that rejects the
// payload of a file with BOTH a staged and an unstaged comparison.
func TestW3_AcquiredButUnpublishedComparisonIsNotClaimedComplete(t *testing.T) {
	dir := correction01StagedAndUnstagedRepo(t)
	out := filepath.Join(t.TempDir(), "digest.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
		Budget: EvidenceBudget{MaxFileBytes: 8},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "StagedEvidence: ACQUIRED_NOT_PUBLISHED") {
		t.Fatalf("W3 violated: the staged comparison was not reported "+
			"as acquired-but-not-published. Digest excerpt:\n%s",
			witnessExcerpt(d))
	}
	if !strings.Contains(d, "UnstagedEvidence: ACQUIRED_NOT_PUBLISHED") {
		t.Fatalf("W3 violated: the unstaged comparison was not "+
			"reported as acquired-but-not-published. Digest "+
			"excerpt:\n%s", witnessExcerpt(d))
	}
	if strings.Contains(d, "StagedEvidence: COMPLETE") ||
		strings.Contains(d, "UnstagedEvidence: COMPLETE") {
		t.Fatalf("W3 violated: an unpublished comparison was claimed "+
			"COMPLETE. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if !strings.Contains(d, "EvidenceCompleteness: INCOMPLETE") {
		t.Fatalf("W3 violated: the rejected file has no incomplete "+
			"disposition. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if !strings.Contains(d,
		"SuppressionReason: PAYLOAD_BYTES_EXCEED_PER_FILE_BUDGET") {
		t.Fatalf("W3 violated: the suppression reason is not truthful")
	}
}

// correction01StagedAndUnstagedRepo creates a repository with one
// tracked file that has BOTH a staged and an unstaged change.
func correction01StagedAndUnstagedRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)
	full := filepath.Join(dir, "tracked.txt")
	writeFilePath(t, full, "one\n")
	runGit(t, dir, "add", "tracked.txt")
	runGit(t, dir, "commit", "-m", "add tracked")
	writeFilePath(t, full, "one\ntwo\n")
	runGit(t, dir, "add", "tracked.txt")
	writeFilePath(t, full, "one\ntwo\nthree\n")
	return dir
}
