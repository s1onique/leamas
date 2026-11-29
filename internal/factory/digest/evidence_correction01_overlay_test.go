// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_correction01_overlay_test.go holds the W6
// overlay resource conservation witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-01.
//
// The historical 16 KiB preview truncation is NOT restored under
// another name. The DISCLOSED overlay collector limits (the per-file
// and aggregate resource boundaries) remain in force, and they are now
// enforced during the ACTUAL ACQUISITION, not merely during
// collection.
package digest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// correction01OverlayRepo creates a repository with an IGNORED root
// that carries one ordinary overlay file.
func correction01OverlayRepo(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)
	ignored := filepath.Join(dir, "ignored-a")
	if err := os.MkdirAll(ignored, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeFilePath(t, filepath.Join(ignored, "payload.txt"), body)
	writeFilePath(t, filepath.Join(dir, ".gitignore"), "ignored-a/\n")
	runGit(t, dir, "add", ".gitignore")
	runGit(t, dir, "commit", "-m", "ignore overlay root")
	return dir
}

// TestW6_OverlayGrowthAfterCollectionIsRefused verifies that a file
// which GREW after the collector admitted it does NOT bypass the
// resource boundary merely because it retained the same inode.
//
// The refusal is explicit: the body is NOT published truncated, and the
// omission is recorded with a stable reason code.
func TestW6_OverlayGrowthAfterCollectionIsRefused(t *testing.T) {
	dir := correction01OverlayRepo(t, "small payload\n")
	roots, err := ValidateEvidenceRoots(dir, []string{"ignored-a"})
	if err != nil {
		t.Fatalf("validate roots: %v", err)
	}
	overlay, err := CollectEvidenceOverlay(dir, roots)
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	if len(overlay.Files) != 1 {
		t.Fatalf("W6 setup: %d overlay files, want 1", len(overlay.Files))
	}
	// The file grows BEYOND the per-file resource boundary AFTER the
	// collector admitted it.
	grown := strings.Repeat("G", int(MaxEvidencePerFileBytes)+4096)
	writeFilePath(t, filepath.Join(dir, "ignored-a", "payload.txt"), grown)

	rendered := RenderEvidenceOverlay(overlay)
	if strings.Contains(rendered, "GGGG") {
		t.Fatalf("W6 violated: the grown file bypassed the resource "+
			"boundary. Rendered overlay:\n%s", rendered)
	}
	if !strings.Contains(rendered, "file_too_large") {
		t.Fatalf("W6 violated: the resource refusal was not recorded "+
			"with a stable reason code. Rendered overlay:\n%s",
			rendered)
	}
	if !strings.Contains(rendered, "read_failed") {
		t.Fatalf("W6 violated: the resource refusal was not disclosed "+
			"as a failed acquisition. Rendered overlay:\n%s", rendered)
	}
}

// TestW6_OverlayAggregateAllowanceIsConservedAcrossFiles verifies that
// the aggregate acquisition allowance is conserved ACROSS the files
// actually acquired.
//
// The files are SMALL at collect time, so the collector admits them
// all. They GROW afterwards, so the ACTUAL acquisition consumes the
// aggregate allowance and the later files are refused.
//
// The refusal is a RESOURCE refusal and is distinguishable from an
// evidence-publication budget rejection.
func TestW6_OverlayAggregateAllowanceIsConservedAcrossFiles(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)
	ignored := filepath.Join(dir, "ignored-a")
	if err := os.MkdirAll(ignored, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	// Nine files, each just under the PER-FILE boundary: together they
	// exceed the AGGREGATE boundary.
	const files = 9
	perFile := int(MaxEvidencePerFileBytes) - 1
	for i := 0; i < files; i++ {
		name := filepath.Join(ignored, fmt.Sprintf("f%02d.txt", i))
		writeFilePath(t, name, "small\n")
	}
	writeFilePath(t, filepath.Join(dir, ".gitignore"), "ignored-a/\n")
	runGit(t, dir, "add", ".gitignore")
	runGit(t, dir, "commit", "-m", "ignore overlay root")

	roots, err := ValidateEvidenceRoots(dir, []string{"ignored-a"})
	if err != nil {
		t.Fatalf("validate roots: %v", err)
	}
	overlay, err := CollectEvidenceOverlay(dir, roots)
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	if len(overlay.Files) != files {
		t.Fatalf("W6 setup: %d overlay files, want %d",
			len(overlay.Files), files)
	}
	// The files GROW after the collection.
	grown := strings.Repeat("G", perFile)
	for i := 0; i < files; i++ {
		name := filepath.Join(ignored, fmt.Sprintf("f%02d.txt", i))
		writeFilePath(t, name, grown)
	}

	rendered := RenderEvidenceOverlay(overlay)
	if !strings.Contains(rendered, "aggregate_limit") {
		t.Fatalf("W6 violated: the aggregate resource boundary was not "+
			"enforced during acquisition. Rendered overlay:\n%s",
			rendered)
	}
	// The refusal must not be described as an evidence-publication
	// budget rejection.
	if strings.Contains(rendered, "PAYLOAD_BYTES_EXCEED") {
		t.Fatalf("W6 violated: a resource refusal was described as an " +
			"evidence-publication budget rejection")
	}
}

// TestW6_OverlayOrdinaryTextIsPublishedCompletely verifies that the
// removal of the historical 16 KiB preview truncation is preserved.
func TestW6_OverlayOrdinaryTextIsPublishedCompletely(t *testing.T) {
	body := witnessBody(2000)
	dir := correction01OverlayRepo(t, body)
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
		EvidencePaths: []string{"ignored-a"},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(body) <= 16*1024 {
		t.Fatalf("W6 setup: the fixture is smaller than the historical " +
			"preview cap")
	}
	overlay := overlaySection(d)
	if !strings.Contains(overlay, witnessLine(1999)) {
		t.Fatalf("W6 violated: the ordinary overlay text was truncated. "+
			"Overlay section:\n%s", overlay)
	}
	if strings.Contains(overlay, "[truncated") {
		t.Fatalf("W6 violated: the overlay reports a truncation")
	}
}
