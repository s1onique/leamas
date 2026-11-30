// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_correction02_overlay_o05_o06_test.go holds
// the O05-O06 OVERLAY ACQUISITION witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-02.
package digest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestW1_O05_FileGrowingBeyondThePerFileAllowanceIsRefused verifies
// that a file which grows beyond the PER-FILE allowance is refused
// with the EXPLICIT per-file reason code.
//
// The file is COLLECTED while it is small and grows afterwards, so the
// refusal is produced by the ACQUISITION and not by the collector.
func TestW1_O05_FileGrowingBeyondThePerFileAllowanceIsRefused(t *testing.T) {
	dir := correction02OverlayRepo(t, []int{16}, false)
	overlay := correction02Collect(t, dir)
	if len(overlay.Files) != 1 {
		t.Fatalf("O05 setup: %d overlay files, want 1", len(overlay.Files))
	}
	// The file grows beyond the per-file boundary AFTER the
	// collector admitted it.
	grown := correction02Body(int(MaxEvidencePerFileBytes)+4096, false)
	writeFilePath(t, filepath.Join(dir, "ignored-a", "f00.txt"), grown)
	rendered := RenderEvidenceOverlay(overlay)

	published := correction02RenderedPaths(rendered)
	if len(published) != 0 {
		t.Fatalf("O05 violated: %d files were published, want 0: %v",
			len(published), published)
	}
	omitted := correction02OmittedPaths(rendered)
	if reason := omitted["ignored-a/f00.txt"]; reason != OmitFileTooLarge {
		t.Fatalf("O05 violated: the refusal reason is %q, want %q. "+
			"Omitted: %v", reason, OmitFileTooLarge, omitted)
	}
	if !strings.Contains(rendered, "read_failed") {
		t.Fatalf("O05 violated: the refusal was not disclosed as a "+
			"failed acquisition. Rendered overlay:\n%s", rendered)
	}
}

// TestW1_O06_MixedBinaryAndTextualAcquisitionsConserveTheAllowance
// verifies that a BINARY acquisition consumes its raw bytes exactly
// once, exactly like a textual acquisition.
//
// The fixture mixes one binary file and seven textual files. Every
// file is at the per-file resource boundary, so the collector admits
// all eight of them and they consume the WHOLE aggregate allowance.
// The binary acquisition is charged, so the textual file that follows
// it is refused with the AGGREGATE reason code.
func TestW1_O06_MixedBinaryAndTextualAcquisitionsConserveTheAllowance(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)
	ignored := filepath.Join(dir, "ignored-a")
	if err := os.MkdirAll(ignored, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	// The binary file is at the per-file resource boundary.
	binary := make([]byte, MaxEvidencePerFileBytes)
	for i := range binary {
		binary[i] = byte(i % 251)
	}
	binary[0] = 0x00
	if err := os.WriteFile(filepath.Join(ignored, "a00.bin"),
		binary, 0o644); err != nil {
		t.Fatalf("write binary: %v", err)
	}
	// SIX textual files at the per-file resource boundary and one just
	// below it follow the binary file. Together they consume 8 MiB
	// MINUS 1024 bytes, so the collector still admits the ninth file.
	for i := 0; i < 6; i++ {
		writeFilePath(t, filepath.Join(ignored,
			fmt.Sprintf("b%02d.txt", i+1)),
			correction02Body(int(MaxEvidencePerFileBytes), false))
	}
	writeFilePath(t, filepath.Join(ignored, "b07.txt"),
		correction02Body(int(MaxEvidencePerFileBytes)-1024, false))
	// The ninth file is collected small and grows afterwards, so the
	// collector admits it and the acquisition refuses it.
	writeFilePath(t, filepath.Join(ignored, "z08.txt"),
		correction02Body(16, false))
	writeFilePath(t, filepath.Join(dir, ".gitignore"), "ignored-a/\n")
	runGit(t, dir, "add", ".gitignore")
	runGit(t, dir, "commit", "-m", "ignore overlay root")

	overlay := correction02Collect(t, dir)
	if len(overlay.Files) != 9 {
		t.Fatalf("O06 setup: %d overlay files, want 9", len(overlay.Files))
	}
	// The ninth file grows to the per-file boundary, so the
	// acquisition exceeds the exhausted aggregate allowance.
	writeFilePath(t, filepath.Join(ignored, "z08.txt"),
		correction02Body(int(MaxEvidencePerFileBytes), false))
	rendered := RenderEvidenceOverlay(overlay)

	omitted := correction02OmittedPaths(rendered)
	// The eight admitted files consume the WHOLE 8 MiB aggregate
	// allowance, so the ninth file is refused with the AGGREGATE
	// reason code.
	if reason := omitted["ignored-a/z08.txt"]; reason != OmitAggregateLimit {
		t.Fatalf("O06 violated: the textual refusal reason is %q, want %q. "+
			"Omitted: %v", reason, OmitAggregateLimit, omitted)
	}
	if len(omitted) != 1 {
		t.Fatalf("O06 violated: %d omissions, want 1: %v",
			len(omitted), omitted)
	}
	if !strings.Contains(rendered, "(binary file)") {
		t.Fatalf("O06 violated: the binary acquisition was not "+
			"classified as binary. Rendered overlay:\n%s", rendered)
	}
	// The binary acquisition is charged, so the seven textual files
	// that follow it are admitted EXCEPT the last one.
	published := correction02RenderedPaths(rendered)
	if len(published) != 8 {
		t.Fatalf("O06 violated: %d published files, want 8: %v",
			len(published), published)
	}
}
