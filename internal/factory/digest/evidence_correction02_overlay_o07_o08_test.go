// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_correction02_overlay_o07_o08_test.go holds
// the O07-O08 OVERLAY ACQUISITION witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-02.
package digest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestW1_O07_ReadFailureWhileAggregateLimitedIsNotAResourceRefusal
// verifies that an ORDINARY filesystem read failure is NOT classified
// as an aggregate resource refusal merely because the remaining
// aggregate capacity is smaller than the per-file limit.
//
// The fixture consumes the aggregate allowance with EIGHT files at the
// per-file boundary, so the remaining capacity for a ninth file is
// ZERO and the per-file limit does not bind. The ninth file is then
// replaced by a DIFFERENT object, so the descriptor-bound identity
// check refuses it with an ordinary read failure rather than a
// resource refusal.
func TestW1_O07_ReadFailureWhileAggregateLimitedIsNotAResourceRefusal(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)
	ignored := filepath.Join(dir, "ignored-a")
	if err := os.MkdirAll(ignored, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	// SEVEN files at the per-file boundary and one file just below it
	// consume 8 MiB MINUS 1024 bytes, so the collector still admits
	// the ninth file.
	for i := 0; i < 7; i++ {
		writeFilePath(t, filepath.Join(ignored,
			fmt.Sprintf("a%02d.txt", i)),
			correction02Body(int(MaxEvidencePerFileBytes), false))
	}
	writeFilePath(t, filepath.Join(ignored, "a07.txt"),
		correction02Body(int(MaxEvidencePerFileBytes)-1024, false))
	// The ninth file is collected small, so the collector admits it
	// and the remaining capacity for it at RENDER time is 960 bytes,
	// which is SMALLER than the 1 MiB per-file limit.
	writeFilePath(t, filepath.Join(ignored, "z08.txt"),
		correction02Body(64, false))
	writeFilePath(t, filepath.Join(dir, ".gitignore"), "ignored-a/\n")
	runGit(t, dir, "add", ".gitignore")
	runGit(t, dir, "commit", "-m", "ignore overlay root")

	overlay := correction02Collect(t, dir)
	if len(overlay.Files) != 9 {
		t.Fatalf("O07 setup: %d overlay files, want 9", len(overlay.Files))
	}
	// The remaining aggregate capacity at render time is smaller than
	// the per-file limit, so the per-file limit does NOT bind.
	remaining := MaxEvidenceAggregateBytes - overlay.Aggregated
	if remaining >= MaxEvidencePerFileBytes {
		t.Fatalf("O07 setup: the remaining capacity %d is not smaller "+
			"than the per-file limit %d", remaining,
			MaxEvidencePerFileBytes)
	}
	// Replace the ninth file with a DIFFERENT object, so the
	// descriptor-bound identity check refuses it with an ordinary
	// read failure rather than a resource refusal.
	replacement := filepath.Join(dir, "replacement.bin")
	writeFilePath(t, replacement, "replacement\n")
	if err := os.Rename(replacement,
		filepath.Join(ignored, "z08.txt")); err != nil {
		t.Fatalf("rename replacement: %v", err)
	}

	rendered := RenderEvidenceOverlay(overlay)
	omitted := correction02OmittedPaths(rendered)
	reason, found := omitted["ignored-a/z08.txt"]
	if !found {
		t.Fatalf("O07 violated: the failed acquisition was not recorded. "+
			"Omitted: %v", omitted)
	}
	if reason == OmitAggregateLimit {
		t.Fatalf("O07 violated: an ordinary read failure was classified "+
			"as an aggregate resource refusal. Rendered overlay:\n%s",
			rendered)
	}
	if reason != OmitInspectFailed {
		t.Fatalf("O07 violated: the refusal reason is %q, want %q",
			reason, OmitInspectFailed)
	}
}

// TestW1_O08_FileWithoutTrailingNewlineAtTheBoundaryConservesBytes
// verifies that a file WITHOUT a trailing newline at the exact
// resource boundary conserves the raw byte accounting.
//
// The fixture carries EIGHT files at the EXACT per-file resource
// boundary, none of which has a trailing newline. The raw byte
// accounting is conserved: the newline normalisation is a PRESENTATION
// artefact and MUST NOT be charged as an acquired raw byte, so the
// whole aggregate allowance is still available for the eighth file.
func TestW1_O08_FileWithoutTrailingNewlineAtTheBoundaryConservesBytes(t *testing.T) {
	const files = 8
	size := int(MaxEvidencePerFileBytes)
	dir := correction02OverlayRepo(t,
		correction02OneMiBFiles(files), true)
	_, rendered := correction02Overlay(t, dir)

	published := correction02RenderedPaths(rendered)
	want := correction02NamedPaths(files)
	if !equalStringSets(published, want) {
		t.Fatalf("O08 violated: the published path set is %v, want %v",
			published, want)
	}
	omitted := correction02OmittedPaths(rendered)
	if len(omitted) != 0 {
		t.Fatalf("O08 violated: %d spurious omissions: %v", len(omitted),
			omitted)
	}
	// The raw byte accounting is conserved: every file is acquired
	// whole and no normalisation byte is charged.
	wantBytes := int64(files) * int64(size)
	gotBytes := correction02PublishedBodyBytes(t, dir, published)
	if gotBytes != wantBytes {
		t.Fatalf("O08 violated: the acquired byte count is %d, want %d",
			gotBytes, wantBytes)
	}
	if !strings.Contains(rendered, strings.Repeat("A", 64)) {
		t.Fatalf("O08 violated: the ordinary text was not published")
	}
}
