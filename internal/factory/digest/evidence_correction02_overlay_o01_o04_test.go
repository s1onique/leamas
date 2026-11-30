// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_correction02_overlay_o01_o04_test.go holds
// the O01-O04 OVERLAY ACQUISITION witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-02.
//
// Each witness asserts the EXACT accepted path set, the EXACT rejected
// path set and the EXACT acquired byte count. The presence of an
// `aggregate_limit` marker alone is NOT sufficient.
package digest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestW1_O01_SixUnchangedOneMiBFilesAreAllPublished verifies that SIX
// unchanged 1 MiB text files are ALL published.
//
// The predecessor refused five of them with a spurious
// `aggregate_limit` marker even though every file was published.
func TestW1_O01_SixUnchangedOneMiBFilesAreAllPublished(t *testing.T) {
	const files = 6
	dir := correction02OverlayRepo(t, correction02OneMiBFiles(files), false)
	overlay, rendered := correction02Overlay(t, dir)

	published := correction02RenderedPaths(rendered)
	want := correction02NamedPaths(files)
	if !equalStringSets(published, want) {
		t.Fatalf("O01 violated: the published path set is %v, want %v",
			published, want)
	}
	omitted := correction02OmittedPaths(rendered)
	if len(omitted) != 0 {
		t.Fatalf("O01 violated: %d spurious omissions: %v", len(omitted),
			omitted)
	}
	// The EXACT acquired byte count: every file is acquired whole.
	wantBytes := int64(files) * MaxEvidencePerFileBytes
	gotBytes := correction02PublishedBodyBytes(t, dir, published)
	if gotBytes != wantBytes {
		t.Fatalf("O01 violated: the acquired byte count is %d, want %d",
			gotBytes, wantBytes)
	}
	if overlay.Aggregated != wantBytes {
		t.Fatalf("O01 violated: the collector aggregate is %d, want %d",
			overlay.Aggregated, wantBytes)
	}
}

// TestW1_O02_EightUnchangedOneMiBFilesAreAllPublished verifies that
// EIGHT unchanged 1 MiB text files are ALL published.
//
// Eight 1 MiB files total EXACTLY the 8 MiB aggregate boundary.
func TestW1_O02_EightUnchangedOneMiBFilesAreAllPublished(t *testing.T) {
	const files = 8
	dir := correction02OverlayRepo(t, correction02OneMiBFiles(files), false)
	_, rendered := correction02Overlay(t, dir)

	published := correction02RenderedPaths(rendered)
	want := correction02NamedPaths(files)
	if !equalStringSets(published, want) {
		t.Fatalf("O02 violated: the published path set is %v, want %v",
			published, want)
	}
	omitted := correction02OmittedPaths(rendered)
	if len(omitted) != 0 {
		t.Fatalf("O02 violated: %d spurious omissions: %v", len(omitted),
			omitted)
	}
	wantBytes := int64(files) * MaxEvidencePerFileBytes
	gotBytes := correction02PublishedBodyBytes(t, dir, published)
	if gotBytes != wantBytes {
		t.Fatalf("O02 violated: the acquired byte count is %d, want %d",
			gotBytes, wantBytes)
	}
}

// TestW1_O03_EightFilesTotallingExactly8MiBAreNotRefused verifies that
// EIGHT files totalling EXACTLY the 8 MiB aggregate boundary produce
// NO false resource refusal.
//
// The fixture is built from 512 KiB files so the total is exactly the
// boundary and no file is at the per-file boundary.
func TestW1_O03_EightFilesTotallingExactly8MiBAreNotRefused(t *testing.T) {
	const files = 8
	perFile := int(MaxEvidenceAggregateBytes / files)
	sizes := make([]int, files)
	for i := range sizes {
		sizes[i] = perFile
	}
	dir := correction02OverlayRepo(t, sizes, false)
	_, rendered := correction02Overlay(t, dir)

	published := correction02RenderedPaths(rendered)
	want := correction02NamedPaths(files)
	if !equalStringSets(published, want) {
		t.Fatalf("O03 violated: the published path set is %v, want %v",
			published, want)
	}
	omitted := correction02OmittedPaths(rendered)
	if len(omitted) != 0 {
		t.Fatalf("O03 violated: %d false resource refusals: %v",
			len(omitted), omitted)
	}
	wantBytes := int64(files) * int64(perFile)
	gotBytes := correction02PublishedBodyBytes(t, dir, published)
	if gotBytes != wantBytes {
		t.Fatalf("O03 violated: the acquired byte count is %d, want %d",
			gotBytes, wantBytes)
	}
}

// TestW1_O04_FilesGrowingAfterCollectionConserveTheAllowance verifies
// that files which GROW after the collection are charged against the
// acquisition allowance EXACTLY ONCE.
//
// The files are SMALL at collect time, so the collector admits them
// all. They GROW afterwards, so the ACTUAL acquisition consumes the
// aggregate allowance and the later files are refused. The refusal
// accounting must be EXACT.
func TestW1_O04_FilesGrowingAfterCollectionConserveTheAllowance(t *testing.T) {
	const files = 9
	dir := correction02OverlayRepo(t, make([]int, files), false)
	overlay, _ := correction02Overlay(t, dir)
	if len(overlay.Files) != files {
		t.Fatalf("O04 setup: %d overlay files, want %d",
			len(overlay.Files), files)
	}
	// Every file grows to the per-file boundary AFTER the collection.
	grown := correction02Body(int(MaxEvidencePerFileBytes), false)
	for i := 0; i < files; i++ {
		writeFilePath(t, filepath.Join(dir, "ignored-a",
			fmt.Sprintf("f%02d.txt", i)), grown)
	}
	_, rendered := correction02Overlay(t, dir)

	published := correction02RenderedPaths(rendered)
	omitted := correction02OmittedPaths(rendered)

	// The aggregate allowance is 8 MiB and every file is 1 MiB, so
	// EXACTLY eight files fit and the ninth is refused.
	if len(published) != 8 {
		t.Fatalf("O04 violated: %d published files, want 8. Published: %v",
			len(published), published)
	}
	if len(omitted) != 1 {
		t.Fatalf("O04 violated: %d omitted files, want 1. Omitted: %v",
			len(omitted), omitted)
	}
	if reason := omitted["ignored-a/f08.txt"]; reason != OmitAggregateLimit {
		t.Fatalf("O04 violated: the refusal reason is %q, want %q",
			reason, OmitAggregateLimit)
	}
	// The acquired byte count is EXACTLY the eight admitted files.
	wantBytes := int64(8) * MaxEvidencePerFileBytes
	gotBytes := correction02PublishedBodyBytes(t, dir, published)
	if gotBytes != wantBytes {
		t.Fatalf("O04 violated: the acquired byte count is %d, want %d",
			gotBytes, wantBytes)
	}
	_ = os.Getenv("HOME")
}
