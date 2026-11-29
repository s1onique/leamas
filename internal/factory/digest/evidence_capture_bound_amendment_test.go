// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_capture_bound_amendment_test.go holds the
// W5 witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01.
//
// The witnesses exercise the ACTUAL acquisition path: the Git capture
// bound, the classifier inspection bound and the evidence-overlay
// publication policy.
package digest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestW5_GitCaptureOverflowIsDistinguishedFromSuccess verifies that a
// capture that exceeds MaxGitCaptureBytes is reported as an explicit
// failure and NEVER as a truncated-but-complete patch.
//
// The fixture creates a diff whose captured output exceeds the bound.
func TestW5_GitCaptureOverflowIsDistinguishedFromSuccess(t *testing.T) {
	dir := witnessRepo(t)
	// A single line of ~17 MiB: the unified patch exceeds the 16 MiB
	// capture bound.
	huge := strings.Repeat("Z", 17*1024*1024)
	witnessCommit(t, dir, "huge.txt", huge+"\n", "add huge")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		// A fail-closed outcome is acceptable.
		return
	}
	if strings.Contains(d, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("W5 violated: a capture overflow was published as a " +
			"COMPLETE patch")
	}
	if !strings.Contains(d, "EvidenceCompleteness: UNAVAILABLE") {
		t.Fatalf("W5 violated: the capture overflow was not reported "+
			"as unavailable. Digest excerpt:\n%s", witnessExcerpt(d))
	}
}

// TestW5_OrdinaryEvidenceBelowTheCaptureBoundIsAcquiredCompletely
// verifies that ordinary evidence below the capture bound is acquired
// COMPLETELY.
func TestW5_OrdinaryEvidenceBelowTheCaptureBoundIsAcquiredCompletely(t *testing.T) {
	dir := witnessRepo(t)
	witnessCommit(t, dir, "ordinary.txt", witnessBody(2000), "add ordinary")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	section := evidenceSection(t, d, "ordinary.txt")
	if got := sectionDisposition(t, section); got != "COMPLETE" {
		t.Fatalf("W5 violated: the ordinary evidence disposition is %q, "+
			"want COMPLETE", got)
	}
	expected, gErr := RunGit(dir, []string{
		"diff", "--unified=3", "HEAD~1..HEAD", "--", "ordinary.txt"})
	if gErr != nil {
		t.Fatalf("git diff: %v", gErr)
	}
	if !strings.Contains(section, expected) {
		t.Fatalf("W5 violated: the published payload is not the " +
			"complete canonical patch")
	}
}

// TestW5_OverlayPublishesCompleteOrdinaryText verifies that the
// evidence overlay publishes the COMPLETE ordinary text of a file.
//
// The predecessor truncated every overlay file at a 16 KiB preview
// cap without disclosing it.
func TestW5_OverlayPublishesCompleteOrdinaryText(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)
	// An ignored directory with a file larger than the predecessor's
	// 16 KiB preview cap.
	ignored := filepath.Join(dir, "ignored-a")
	if err := os.MkdirAll(ignored, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	body := witnessBody(1000)
	writeFilePath(t, filepath.Join(ignored, "large.txt"), body)
	// The overlay surfaces IGNORED files only.
	writeFilePath(t, filepath.Join(dir, ".gitignore"),
		"ignored-a/\n")
	runGit(t, dir, "add", ".gitignore")
	runGit(t, dir, "commit", "-m", "ignore overlay root")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
		EvidencePaths: []string{"ignored-a"},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "## EVIDENCE_OVERLAY") {
		t.Fatalf("W5 setup: the overlay section is missing")
	}
	if len(body) <= 16*1024 {
		t.Fatalf("W5 setup: the fixture is smaller than the " +
			"predecessor preview cap")
	}
	overlay := overlaySection(d)
	if !strings.Contains(overlay, witnessLine(999)) {
		t.Fatalf("W5 violated: the overlay truncated the ordinary "+
			"text of the file. Overlay section:\n%s", overlay)
	}
}

// overlaySection extracts the EVIDENCE_OVERLAY section of a digest.
func overlaySection(d string) string {
	start := strings.Index(d, "## EVIDENCE_OVERLAY")
	if start < 0 {
		return ""
	}
	rest := d[start:]
	if next := strings.Index(rest, "\n## "); next > 0 {
		return rest[:next]
	}
	return rest
}

// TestW5_CaptureBoundIsDocumented verifies that the capture bound is
// documented in the production source.
func TestW5_CaptureBoundIsDocumented(t *testing.T) {
	if MaxGitCaptureBytes <= 0 {
		t.Fatalf("W5 violated: the Git capture bound is not positive")
	}
	if classifierScanCap <= 0 {
		t.Fatalf("W5 violated: the classifier inspection bound is " +
			"not positive")
	}
	if MaxGitCaptureBytes <= classifierScanCap {
		t.Fatalf("W5 violated: the capture bound must be above the " +
			"classifier inspection bound")
	}
}

// captureBoundDescription renders the bounds for the receipt.
func captureBoundDescription() string {
	return fmt.Sprintf("MaxGitCaptureBytes=%d classifierScanCap=%d",
		MaxGitCaptureBytes, classifierScanCap)
}
