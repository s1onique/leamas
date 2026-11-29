// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget_pathology_test.go contains the
// pathological-input matrix for the bounded evidence renderer
// introduced by ACT-LEAMAS-TARGETED-DIGEST-RECURSIVE-EVIDENCE-GUARD01.
//
// The companion file evidence_budget_matrix_test.go covers the
// digest-recognition, ordinary-large-file, and huge-line cases
// (G2-G7). This file covers:
//
//   - T16:  committed-range historical artifact
//   - T12:  digest-like filename
//   - T13:  digest terminology incidentally mentioned
//   - T10:  many large files exhaust total budget
//   - T7:   unrelated large file preserves identity
//   - T8:   huge line + small change in same commit
//   - Unit-level classifier tests
package digest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// T16: committed-range protection. A historical multi-MiB digest
// must NOT inject an unrestricted body even when the output path
// is outside the repo (so output self-exclusion cannot help).
// ---------------------------------------------------------------------------

func TestEvidenceBudget_CommittedLargeDigest_IsBounded(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)

	// Commit 1: small real change.
	real := filepath.Join(dir, "real-change.txt")
	writeFilePath(t, real, "real change\n")
	runGit(t, dir, "add", "real-change.txt")
	runGit(t, dir, "commit", "-m", "real change")

	// Commit 2 (HEAD): adds the historical multi-MiB digest.
	prev := filepath.Join(dir, "docs", "evidence", "committed-digest.txt")
	header := "LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 3\n" +
		"LEAMAS_VERSION: 0.1.0\n" +
		"LEAMAS_COMMIT: deadbeefdeadbeefdeadbeefdeadbeefdeadbeef\n" +
		"\n# Targeted digest\n\n"
	var pad strings.Builder
	for i := 0; i < 15_000; i++ {
		pad.WriteString("+ substantive diff line that mimics a real digest content body\n")
	}
	writeFilePath(t, prev, header+pad.String())
	runGit(t, dir, "add", "docs/evidence/committed-digest.txt")
	runGit(t, dir, "commit", "-m", "previous targeted digest committed")

	out := filepath.Join(t.TempDir(), "next-targeted-digest.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	if strings.Contains(d, pad.String()) {
		t.Fatalf("T16 violated: committed multi-megabyte digest body was embedded")
	}
	if len(d) > maxBudgetBytes {
		t.Fatalf("T16 violated: digest=%d bytes exceeds %d budget",
			len(d), maxBudgetBytes)
	}
}

// ---------------------------------------------------------------------------
// T12: filename resembles digest but content does not.
// ---------------------------------------------------------------------------

func TestEvidenceBudget_FilenameResemblesDigest_ButContentNormal(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)

	f := filepath.Join(dir, "docs", "evidence", "targeted-digest.txt")
	writeFilePath(t, f, "package targeted\n\n// ordinary source\n")
	runGit(t, dir, "add", "docs/evidence/targeted-digest.txt")
	runGit(t, dir, "commit", "-m", "ordinary source under digest-named path")

	out := filepath.Join(dir, "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "package targeted") {
		t.Fatalf("T12 violated: ordinary content under digest-like filename was suppressed")
	}
}

// ---------------------------------------------------------------------------
// T13: content mentions digest terminology incidentally.
// ---------------------------------------------------------------------------

func TestEvidenceBudget_ContentMentionsDigest_NotTreatedAsDigest(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)

	f := filepath.Join(dir, "notes.md")
	body := "# My notes\n\nI read about the Leamas Targeted digest system. " +
		"It is bounded. End of notes.\n"
	writeFilePath(t, f, body)
	runGit(t, dir, "add", "notes.md")
	runGit(t, dir, "commit", "-m", "notes")

	out := filepath.Join(dir, "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "I read about the Leamas Targeted digest") {
		t.Fatalf("T13 violated: ordinary markdown mentioning digest terminology was suppressed")
	}
}

// ---------------------------------------------------------------------------
// T10: many large changed files must exhaust an EXPLICIT total budget
// but not the per-file cap on identity.
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01: the aggregate ceiling is no
// longer the DEFAULT, so the witness now requests it EXPLICITLY. The
// behavioural obligation (the aggregate budget is enforced, and the
// identity of EVERY changed file survives) is preserved.
//
// The metadata channel is not suppressible, so the identity of every
// file is retained even under exhaustion.
// ---------------------------------------------------------------------------

func TestEvidenceBudget_ManyLargeFiles_TotalBudgetEnforced(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)

	// Each file is large enough that the EXPLICIT aggregate budget is
	// exhausted after a few of them.
	const numFiles = 60
	for i := 0; i < numFiles; i++ {
		path := filepath.Join(dir, fmt.Sprintf("file_%02d.txt", i))
		var sb strings.Builder
		for j := 0; j < 5000; j++ {
			sb.WriteString("ordinary line of plain text, " +
				"just padding for size\n")
		}
		writeFilePath(t, path, sb.String())
	}
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-m", "many large files")

	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
		Budget: EvidenceBudget{MaxTotalBytes: LegacyMaxTotalRenderBytes},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	// The EXPLICIT aggregate budget is enforced: the exhaustion is
	// disclosed and the payload is bounded.
	if !strings.Contains(d, "EVIDENCE_TRUNCATED=true") {
		t.Fatalf("T10 violated: the explicit aggregate budget did not " +
			"disclose the exhaustion")
	}
	// Identity for EVERY file must remain visible. The changed-file
	// inventory is MANDATORY metadata and is never suppressed.
	for i := 0; i < numFiles; i++ {
		name := fmt.Sprintf("file_%02d.txt", i)
		if !strings.Contains(d, name) {
			t.Fatalf("T10 violated: digest dropped "+
				"identity for %s", name)
		}
	}
}

// ---------------------------------------------------------------------------
// T7: an unrelated 2+ MiB text file (no digest markers) commits into
//     history. Under the DEFAULT policy it is published in full; under
//     an EXPLICIT finite budget the identity (path + blob OID) is
//     preserved without embedding the full body.
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01: the historical size gate is
// no longer the DEFAULT, so the witness now has two rows.
// ---------------------------------------------------------------------------

func TestEvidenceBudget_UnrelatedLargeFile_IdentityPreserved(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)

	big := filepath.Join(dir, "plain.txt")
	var sb strings.Builder
	for i := 0; i < 30_000; i++ {
		sb.WriteString("this is just plain text content, totally unrelated to any digest\n")
	}
	writeFilePath(t, big, sb.String())
	runGit(t, dir, "add", "plain.txt")
	runGit(t, dir, "commit", "-m", "plain big file")

	out := filepath.Join(t.TempDir(), "next.txt")

	// ROW 1: the DEFAULT policy publishes the ordinary file in full.
	unlimited, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(unlimited, "this is just plain text content") {
		t.Fatalf("T7 violated: the ordinary multi-MiB file was " +
			"suppressed under the DEFAULT policy")
	}

	// ROW 2: an EXPLICIT finite per-file budget bounds the body while
	// the identity is preserved.
	bounded, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
		Budget: EvidenceBudget{MaxFileBytes: LegacyMaxPerFileBytes},
	})
	if err != nil {
		t.Fatalf("generate bounded: %v", err)
	}
	if len(bounded) > maxBudgetBytes {
		t.Fatalf("T7 violated: digest=%d bytes exceeds %d budget",
			len(bounded), maxBudgetBytes)
	}
	// F13 (CORRECTION02 + CORRECTION03 + F16/F19
	// CORRECTION04): historical identity is the Git
	// blob OID at the head endpoint, not a content
	// SHA-256. Asserting the SHA-256 here is the OLD
	// contract that this ACT retired.
	headOIDRaw, err := RunGit(dir, []string{"rev-parse", "HEAD:plain.txt"})
	if err != nil {
		t.Fatalf("rev-parse HEAD:plain.txt: %v", err)
	}
	headOID := strings.TrimSpace(headOIDRaw)
	if !strings.Contains(bounded, "RangeHeadBlobOID: "+headOID) {
		t.Fatalf("F13 violated: blob OID %s not present "+
			"in bounded digest", headOID)
	}
	if !strings.Contains(bounded, "RangeHeadBlobStatus: PRESENT") {
		t.Fatalf("F16 violated: RangeHeadBlobStatus " +
			"must report PRESENT for HEAD:plain.txt")
	}
}

// ---------------------------------------------------------------------------
// T8: a huge single physical line does NOT suppress the small ordinary
//     change in the same commit, under EITHER policy.
// ---------------------------------------------------------------------------

func TestEvidenceBudget_HugeLine_WithSmallChange_SmallVisible(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)

	big := filepath.Join(dir, "huge.txt")
	writeFilePath(t, big, hugeLine(2*1024*1024)+"\n")
	small := filepath.Join(dir, "small.go")
	writeFilePath(t, small, "package s\n")
	runGit(t, dir, "add", "huge.txt")
	runGit(t, dir, "add", "small.go")
	runGit(t, dir, "commit", "-m", "huge + small")

	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "package s") {
		t.Fatalf("T8 violated: small.go content suppressed alongside huge.txt")
	}
	// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01: the physical line is
	// NOT truncated and NOT suppressed by its length.
	if !strings.Contains(d, hugeLine(512)) {
		t.Fatalf("T8 violated: the huge physical line was truncated " +
			"under the DEFAULT policy")
	}
}

// ---------------------------------------------------------------------------
// Unit-level classifier tests (small, focused, fast).
// ---------------------------------------------------------------------------

func TestClassifyFileEvidence_SelfOutput(t *testing.T) {
	dir := t.TempDir()
	writeFilePath(t, filepath.Join(dir, "out.txt"), "x")

	got := classifyFileEvidence(classifierInput{
		repoRoot:  dir,
		relPath:   "out.txt",
		fullPath:  filepath.Join(dir, "out.txt"),
		rawPrefix: "x",
		outputAbs: filepath.Join(dir, "out.txt"),
	})
	if got != ClassBoundedSelfOutput {
		t.Fatalf("got %s, want %s", got, ClassBoundedSelfOutput)
	}
}

func TestClassifyFileEvidence_RecognisedDigestHeader(t *testing.T) {
	// Body is empty: no structural recursion → BOUNDED_DERIVED_DIGEST.
	got := classifyFileEvidence(classifierInput{
		relPath:   "doc.txt",
		fullPath:  "/tmp/doc.txt",
		rawPrefix: "LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 3\n",
	})
	if got != ClassBoundedDerivedDigest {
		t.Fatalf("got %s, want %s", got, ClassBoundedDerivedDigest)
	}
}

func TestClassifyFileEvidence_LegacyTargetedDigestHeading(t *testing.T) {
	// Body is empty: no structural recursion → BOUNDED_DERIVED_DIGEST.
	got := classifyFileEvidence(classifierInput{
		relPath:   "doc.txt",
		fullPath:  "/tmp/doc.txt",
		rawPrefix: "# Targeted digest\n\nbody...\n",
	})
	if got != ClassBoundedDerivedDigest {
		t.Fatalf("got %s, want %s", got, ClassBoundedDerivedDigest)
	}
}

// TestClassifyFileEvidence_DigestWithSelfDiff_BecomesRecursive
// verifies the F7 + F9 distinction: a recognised digest whose
// body contains a self-diff signature of the SAME path is
// structural recursion, not just artifact recognition. F9
// (CORRECTION02) made the recursion check path-aware, so the
// self-diff must match `relPath` exactly.
func TestClassifyFileEvidence_DigestWithSelfDiff_BecomesRecursive(t *testing.T) {
	body := []byte("LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 3\n" +
		"\n# Targeted digest\n\n" +
		"diff --git a/prev.txt b/prev.txt\n" +
		"--- a/prev.txt\n" +
		"+++ b/prev.txt\n")
	got := classifyFileEvidence(classifierInput{
		relPath:   "prev.txt",
		fullPath:  "/tmp/prev.txt",
		rawPrefix: "LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 3\n",
		bodyBytes: body,
	})
	if got != ClassBoundedRecursive {
		t.Fatalf("got %s, want %s", got, ClassBoundedRecursive)
	}
}

// TestClassifyFileEvidence_DigestWithUnrelatedDiff_RemainsDerived
// verifies the F9 (CORRECTION02) fix: a recognised digest whose
// body contains a NON-self diff (one that does not match the
// path being classified) is NOT structural recursion. The
// previous implementation labelled every `diff --git a/`
// substring as recursion, which falsely flagged every healthy
// digest that reviewed ordinary source files.
func TestClassifyFileEvidence_DigestWithUnrelatedDiff_RemainsDerived(t *testing.T) {
	body := []byte("LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 3\n" +
		"\n# Targeted digest\n\n" +
		"diff --git a/src/foo.go b/src/foo.go\n" +
		"--- a/src/foo.go\n" +
		"+++ b/src/foo.go\n")
	got := classifyFileEvidence(classifierInput{
		relPath:   "docs/evidence/prev.txt",
		fullPath:  "/tmp/prev.txt",
		rawPrefix: "LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 3\n",
		bodyBytes: body,
	})
	if got != ClassBoundedDerivedDigest {
		t.Fatalf("got %s, want %s (unrelated diff should NOT "+
			"trigger recursion)",
			got, ClassBoundedDerivedDigest)
	}

}
