// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget_c2_test.go contains the
// CORRECTION02 regression tests (F10/F11/F12: terminal
// truncation record, per-file marker reservation, mid-token
// termination).
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01: the writer now separates
// MANDATORY METADATA from evidence PAYLOAD. The metadata channel is
// never suppressed and never counted against the budget; the payload
// channel is. The witnesses below therefore exercise the payload
// channel for exhaustion and the metadata channel for conservation.
package digest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// TestEvidenceBudget_NoMidTokenTruncation verifies that a payload
// block that does not fit the total budget is DROPPED rather than
// truncated mid-token.
//
// A partial patch presented next to a completeness claim would be
// misleading, so the payload is written in full or not at all.
func TestEvidenceBudget_NoMidTokenTruncation(t *testing.T) {
	// A writer with a 50-byte total budget forces the drop.
	w := newBudgetWriter(EvidenceBudget{MaxTotalBytes: 50})
	w.beginFile()
	w.metaBlock("prefix-1")
	// A 1000-byte payload cannot fit the remaining budget: it MUST be
	// dropped entirely.
	if w.payload(strings.Repeat("x", 1000)) {
		t.Fatalf("F12 setup: the oversized payload must not be published")
	}
	// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W4): the
	// refusal of an oversized payload is a REJECTION, not an
	// exhaustion. The aggregate capacity is still 50 bytes, so the
	// writer is NOT exhausted and a smaller payload would still be
	// admitted. The predecessor asserted the contradictory state.
	if w.Exhausted() {
		t.Fatalf("F12 setup: a refused payload must not be reported "+
			"as an exhaustion; used=%d remaining=%d",
			w.Used(), w.RemainingCapacity())
	}
	if w.RejectedTotal() != 1 {
		t.Fatalf("F12 setup: the refusal must be counted; got %d",
			w.RejectedTotal())
	}
	if w.RemainingCapacity() != 50 {
		t.Fatalf("F12 setup: the remaining capacity must be preserved; "+
			"got %d", w.RemainingCapacity())
	}
	out := w.String()
	// A truncated block would contain a run of "x" characters; a
	// dropped block contains none.
	if strings.Contains(out, strings.Repeat("x", 20)) {
		t.Fatalf("F12 violated: partial payload in output: %q", out)
	}
}

// TestEvidenceBudget_MetadataSurvivesPayloadExhaustion verifies that
// MANDATORY metadata is published even after the payload budget is
// exhausted.
//
// This is the successor of the F10 (CORRECTION02) terminal truncation
// record: the omission disclosure is metadata, so it survives the
// exhaustion that caused it.
func TestEvidenceBudget_MetadataSurvivesPayloadExhaustion(t *testing.T) {
	w := newBudgetWriter(EvidenceBudget{MaxTotalBytes: 64})
	w.beginFile()
	w.meta("## Diffs\n")
	if w.payload(strings.Repeat("x", 1024)) {
		t.Fatalf("fixture setup: the oversized payload must be refused")
	}
	w.meta("EvidenceCompleteness: INCOMPLETE\n")
	w.meta("SuppressionReason: PAYLOAD_BYTES_EXCEED_TOTAL_BUDGET\n")

	out := w.String()
	if !strings.Contains(out, "EvidenceCompleteness: INCOMPLETE") {
		t.Fatalf("metadata conservation violated: the completeness " +
			"disposition was DROPPED after the payload budget was " +
			"exhausted")
	}
	if !strings.Contains(out, "PAYLOAD_BYTES_EXCEED_TOTAL_BUDGET") {
		t.Fatalf("metadata conservation violated: the suppression " +
			"reason was dropped together with the disposition")
	}
}

// TestEvidenceBudget_TotalExhaustion_EmitsOmissionRecord verifies that
// the renderer emits ONE terminal record listing omitted paths when an
// EXPLICIT total budget is exhausted.
func TestEvidenceBudget_TotalExhaustion_EmitsOmissionRecord(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)

	// Enough files to exhaust the EXPLICIT 64 KiB budget.
	for i := 0; i < 200; i++ {
		path := filepath.Join(dir, fmt.Sprintf("file_%05d.txt", i))
		var sb strings.Builder
		for j := 0; j < 500; j++ {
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
		Budget: EvidenceBudget{MaxTotalBytes: LegacyMaxPerFileBytes},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	if !strings.Contains(d, "EVIDENCE_TRUNCATED=true") {
		t.Fatalf("F10 violated: digest did not emit " +
			"terminal truncation record")
	}
	if !strings.Contains(d, "omitted_files=") {
		t.Fatalf("F10 violated: missing omitted_files count")
	}
	if !strings.Contains(d, "reason=TOTAL_RENDER_BUDGET") {
		t.Fatalf("F10 violated: missing reason field")
	}
}

// TestEvidenceBudget_PerFileMarker_EmittedEvenAtCap verifies that the
// per-file budget is enforced independently of the total budget.
func TestEvidenceBudget_PerFileMarker_EmittedEvenAtCap(t *testing.T) {
	w := newBudgetWriter(EvidenceBudget{
		MaxFileBytes:  LegacyMaxPerFileBytes,
		MaxTotalBytes: LegacyMaxTotalRenderBytes,
	})
	w.beginFile()
	body := strings.Repeat("y", 100*1024)
	if w.payload(body) {
		t.Fatalf("F11 setup: the oversized per-file payload must be refused")
	}
	reason := w.payloadSuppressionReason(len(body))
	if reason != "PAYLOAD_BYTES_EXCEED_PER_FILE_BUDGET" {
		t.Fatalf("F11 violated: expected the per-file budget to be "+
			"named, got %q", reason)
	}
}

// TestEvidenceBudget_F13_DemotedPath_EmitsHistoricalBlobOID
// verifies the F13 (CORRECTION02 + CORRECTION03) fix: when a
// range-mode file is demoted because its patch exceeds the EXPLICIT
// per-file budget, the rendered stub records the actual Git blob OID
// for the historical endpoint, NOT the working-tree file's identity.
//
// F13 also requires CORRECTION03's colon-key fix in
// rangeBlobOIDsBatch retrieval.
func TestEvidenceBudget_F13_DemotedPath_EmitsHistoricalBlobOID(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)

	// Build a large file, commit, then modify it slightly so the
	// historical blob is huge (> the explicit per-file budget).
	big := filepath.Join(dir, "big.txt")
	var sb strings.Builder
	for i := 0; i < 20_000; i++ {
		sb.WriteString("big content padding line for size\n")
	}
	writeFilePath(t, big, sb.String())
	runGit(t, dir, "add", "big.txt")
	runGit(t, dir, "commit", "-m", "add big")

	// Move to next commit so the blob is "historical".
	runGit(t, dir, "commit", "--allow-empty", "-m", "move along")

	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~2..HEAD~1", Output: out,
		Budget: EvidenceBudget{MaxFileBytes: LegacyMaxPerFileBytes},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	expectedHeadOID, err := RunGit(dir, []string{
		"rev-parse", "HEAD~1:big.txt"})
	if err != nil {
		t.Fatalf("rev-parse: %v", err)
	}
	expectedHeadOID = strings.TrimSpace(expectedHeadOID)

	wantSub := "RangeHeadBlobOID: " + expectedHeadOID
	if !strings.Contains(d, wantSub) {
		t.Fatalf("F13 violated: digest does not contain "+
			"the historical blob OID for HEAD~1:big.txt. "+
			"Expected substring %q in digest.", wantSub)
	}
}

// TestEvidenceBudget_F14_ThreeDotResolvesToMergeBase
// verifies the F14 (CORRECTION03) semantic fix: a `A...B`
// range classifies against the merge-base of A and B, not
// against A and B themselves. The previous implementation
// classified against A and B only.
//
// The fixture builds a divergent history with a large common ancestor
// and small divergent branches.
func TestEvidenceBudget_F14_ThreeDotResolvesToMergeBase(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)

	// Base commit with a large blob.
	big := filepath.Join(dir, "shared.txt")
	var sb strings.Builder
	for i := 0; i < 20_000; i++ {
		sb.WriteString("shared divergent history content\n")
	}
	writeFilePath(t, big, sb.String())
	runGit(t, dir, "add", "shared.txt")
	runGit(t, dir, "commit", "-m", "base")

	// Branch A: divergent but small blob.
	runGit(t, dir, "checkout", "-b", "branchA")
	writeFilePath(t, big, "a\n")
	runGit(t, dir, "add", "shared.txt")
	runGit(t, dir, "commit", "-m", "A: tiny")

	// Branch B: divergent but small blob.
	runGit(t, dir, "checkout", "-b", "branchB", "master")
	writeFilePath(t, big, "b\n")
	runGit(t, dir, "add", "shared.txt")
	runGit(t, dir, "commit", "-m", "B: tiny")

	// Three-dot range: A...B. The merge-base is `base` with the huge
	// blob. The endpoints A and B are tiny.
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "branchA...branchB", Output: out,
		Budget: EvidenceBudget{MaxFileBytes: LegacyMaxPerFileBytes},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "=== shared.txt ===") {
		t.Fatalf("F14 setup: shared.txt missing from diff")
	}
	if !strings.Contains(d, "RangeBaseBlobOID:") {
		t.Fatalf("F14 violated: three-dot range did not " +
			"publish the base blob identity.")
	}
}
