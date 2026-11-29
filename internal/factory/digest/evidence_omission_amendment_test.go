// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_omission_amendment_test.go holds the W3
// and W4 witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01.
//
// The witnesses exercise the PRODUCTION path with REAL Git
// repositories. They compare NORMALIZED evidence sections, not merely
// the length of the digest.
package digest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// omissionField returns the value of a `key=value` line in the
// omission section of the digest.
func omissionField(t *testing.T, d, key string) string {
	t.Helper()
	for _, line := range strings.Split(d, "\n") {
		if strings.HasPrefix(line, key+"=") {
			return strings.TrimPrefix(line, key+"=")
		}
	}
	return ""
}

// omissionPaths returns the paths listed under a named list of the
// omission section.
func omissionPaths(t *testing.T, d, listName string) []string {
	t.Helper()
	var out []string
	inList := false
	for _, line := range strings.Split(d, "\n") {
		if line == listName+":" {
			inList = true
			continue
		}
		if inList {
			if !strings.HasPrefix(line, "  - ") {
				break
			}
			out = append(out, strings.TrimPrefix(line, "  - "))
		}
	}
	return out
}

// TestW3_TwelveFilesRejectedByPerFileBudgetAreReported verifies that
// the omission summary reports EVERY file rejected by the PER-FILE
// budget. The predecessor reported zero omitted evidence files in this
// situation.
func TestW3_TwelveFilesRejectedByPerFileBudgetAreReported(t *testing.T) {
	dir := witnessRepo(t)
	const files = 12
	for i := 0; i < files; i++ {
		witnessWrite(t, dir, fmt.Sprintf("p_%02d.go", i), witnessBody(1200))
	}
	witnessCommitAll(t, dir, "add p sources")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
		Budget: EvidenceBudget{MaxFileBytes: 1024},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if got := omissionField(t, d, "omitted_files"); got != "12" {
		t.Fatalf("W3 violated: the omission summary reports %q "+
			"omitted evidence files, want 12. Digest excerpt:\n%s",
			got, witnessExcerpt(d))
	}
	if got := omissionField(t, d, "per_file_omitted_files"); got != "12" {
		t.Fatalf("W3 violated: the per-file omission count is %q, "+
			"want 12", got)
	}
	if got := omissionField(t, d, "aggregate_omitted_files"); got != "0" {
		t.Fatalf("W3 violated: the aggregate omission count is %q, "+
			"want 0: no aggregate budget was configured", got)
	}
	paths := omissionPaths(t, d, "omitted_paths")
	if len(paths) != files {
		t.Fatalf("W3 violated: %d omitted paths were named, want %d",
			len(paths), files)
	}
	for i := 0; i < files; i++ {
		want := fmt.Sprintf("p_%02d.go", i)
		found := false
		for _, p := range paths {
			if p == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("W3 violated: the omitted path %q was not "+
				"named. Paths: %v", want, paths)
		}
	}
}

// TestW3_DirtyModeReportsOmissions verifies that the dirty/staged mode
// publishes an omission summary. The predecessor published none.
func TestW3_DirtyModeReportsOmissions(t *testing.T) {
	dir := witnessRepo(t)
	writeFilePath(t, filepath.Join(dir, "big.txt"), witnessBody(2000))
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
		Budget: EvidenceBudget{MaxFileBytes: 512},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "## File Evidence Omission") {
		t.Fatalf("W3 violated: the dirty mode published no omission "+
			"summary. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if got := omissionField(t, d, "omitted_files"); got != "1" {
		t.Fatalf("W3 violated: the dirty omission count is %q, want 1",
			got)
	}
}

// TestW3_OmissionSectionFramingIsCorrect verifies the omission-section
// framing, including the newline between `---` and the heading.
func TestW3_OmissionSectionFramingIsCorrect(t *testing.T) {
	dir := witnessRepo(t)
	writeFilePath(t, filepath.Join(dir, "big.txt"), witnessBody(2000))
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
		Budget: EvidenceBudget{MaxFileBytes: 512},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "---\n## File Evidence Omission\n") {
		t.Fatalf("W3 violated: the omission section is not framed "+
			"correctly. Digest excerpt:\n%s", witnessExcerpt(d))
	}
}

// TestW3_ArtifactExclusionIsNotABudgetRejection verifies that an
// artifact exclusion is NOT counted as a budget rejection.
func TestW3_ArtifactExclusionIsNotABudgetRejection(t *testing.T) {
	dir := witnessRepo(t)
	// A previous generation of the digest artifact.
	artifact := "LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 3\n" +
		"# Targeted digest\n\nbody\n"
	writeFilePath(t, filepath.Join(dir, "digest.txt"), artifact)
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if got := omissionField(t, d, "omitted_files"); got != "0" {
		t.Fatalf("W3 violated: an artifact exclusion was counted as "+
			"a budget rejection (omitted_files=%q)", got)
	}
	if got := omissionField(t, d, "excluded_artifact_files"); got != "1" {
		t.Fatalf("W3 violated: the artifact exclusion was not counted "+
			"as an exclusion (got %q)", got)
	}
}
