// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_acquisition_amendment_test.go holds the
// W2 witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01.
//
// The witnesses exercise the PRODUCTION acquisition path with REAL Git
// repositories and DETERMINISTIC injected faults. Permission-based
// fixtures are not used: they are unreliable under a privileged
// execution environment.
package digest

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// amendmentUntrackedRepo creates a repository with one untracked file.
func amendmentUntrackedRepo(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)
	writeFilePath(t, filepath.Join(dir, name), content)
	return dir
}

// amendmentStagedAndUnstagedRepo creates a repository with one tracked
// file that has BOTH a staged and an unstaged change.
func amendmentStagedAndUnstagedRepo(t *testing.T) string {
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

// TestW2_UntrackedFileDisappearsBetweenEnumerationAndAcquisition
// verifies that an untracked file that vanishes between the Git
// enumeration and the acquisition is reported as UNAVAILABLE, never as
// COMPLETE.
func TestW2_UntrackedFileDisappearsBetweenEnumerationAndAcquisition(t *testing.T) {
	dir := amendmentUntrackedRepo(t, "vanishing.txt", "hello\n")
	restore := setAcquisitionIO(AcquisitionIO{
		Stat: func(path string) (os.FileInfo, error) {
			if strings.HasSuffix(path, "vanishing.txt") {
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

	out := filepath.Join(t.TempDir(), "digest.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "EvidenceCompleteness: UNAVAILABLE") {
		t.Fatalf("W2 violated: the acquisition failure was not "+
			"reported as UNAVAILABLE. Digest excerpt:\n%s",
			witnessExcerpt(d))
	}
	if strings.Contains(d, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("W2 violated: an acquisition failure was published "+
			"as COMPLETE. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if !strings.Contains(d, "AcquisitionDisposition: FILE_UNAVAILABLE") {
		t.Fatalf("W2 violated: the unavailable disposition is missing")
	}
}

// TestW2_UntrackedReadFailureIsUnavailable verifies that a READ
// failure is reported as an explicit unavailable disposition.
func TestW2_UntrackedReadFailureIsUnavailable(t *testing.T) {
	dir := amendmentUntrackedRepo(t, "unreadable.txt", "hello\n")
	restore := setAcquisitionIO(AcquisitionIO{
		Stat: os.Stat,
		Open: os.Open,
		ReadAll: func(f *os.File) ([]byte, error) {
			if strings.HasSuffix(f.Name(), "unreadable.txt") {
				return nil, errors.New("injected: read failure")
			}
			return io.ReadAll(f)
		},
	})
	defer restore()

	out := filepath.Join(t.TempDir(), "digest.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "EvidenceCompleteness: UNAVAILABLE") {
		t.Fatalf("W2 violated: the read failure was not reported as "+
			"UNAVAILABLE. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if !strings.Contains(d, "AcquisitionDisposition: READ_FAILED") {
		t.Fatalf("W2 violated: the read-failed disposition is missing")
	}
	if strings.Contains(d, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("W2 violated: a read failure was published as COMPLETE")
	}
}

// TestW2_EmptyTextFileIsAcquired verifies that a successful EMPTY text
// file is acquired truthfully and is not confused with a failure.
func TestW2_EmptyTextFileIsAcquired(t *testing.T) {
	dir := amendmentUntrackedRepo(t, "empty.txt", "")
	out := filepath.Join(t.TempDir(), "digest.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if strings.Contains(d, "EvidenceCompleteness: UNAVAILABLE") {
		t.Fatalf("W2 violated: an empty text file was reported as "+
			"unavailable. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if !strings.Contains(d, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("W2 violated: an empty text file was not reported as "+
			"complete. Digest excerpt:\n%s", witnessExcerpt(d))
	}
}

// TestW2_BinaryFileIsDistinguishable verifies that a binary file is
// distinguishable from ordinary text AND from an acquisition error.
func TestW2_BinaryFileIsDistinguishable(t *testing.T) {
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)
	full := filepath.Join(dir, "blob.bin")
	if err := os.WriteFile(full,
		[]byte{0x00, 0x01, 0x02, 0x00, 0x03}, 0o644); err != nil {
		t.Fatalf("write binary: %v", err)
	}
	out := filepath.Join(t.TempDir(), "digest.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "BINARY_IDENTIFIED") {
		t.Fatalf("W2 violated: the binary disposition is missing. "+
			"Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if strings.Contains(d, "EvidenceCompleteness: UNAVAILABLE") {
		t.Fatalf("W2 violated: a binary file was reported as an " +
			"acquisition error")
	}
}

// TestW2_StagedAndUnstagedComparisonsAreAccountedSeparately verifies
// that a tracked file with BOTH a staged and an unstaged change
// publishes BOTH comparisons and reports exactly one disposition per
// comparison.
func TestW2_StagedAndUnstagedComparisonsAreAccountedSeparately(t *testing.T) {
	dir := amendmentStagedAndUnstagedRepo(t)
	out := filepath.Join(t.TempDir(), "digest.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "StagedEvidence: COMPLETE") {
		t.Fatalf("W2 violated: the staged comparison was not "+
			"reported. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if !strings.Contains(d, "UnstagedEvidence: COMPLETE") {
		t.Fatalf("W2 violated: the unstaged comparison was not "+
			"reported. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if strings.Count(d, "StagedEvidence: ") != 1 {
		t.Fatalf("W2 violated: the staged comparison must have " +
			"exactly one disposition")
	}
	if strings.Count(d, "UnstagedEvidence: ") != 1 {
		t.Fatalf("W2 violated: the unstaged comparison must have " +
			"exactly one disposition")
	}
	if !strings.Contains(d, "--- staged diff ---") {
		t.Fatalf("W2 violated: the staged diff was not published")
	}
	if !strings.Contains(d, "--- unstaged diff ---") {
		t.Fatalf("W2 violated: the unstaged diff was not published")
	}
	if strings.Contains(d, "EvidenceCompleteness: UNAVAILABLE") {
		t.Fatalf("W2 violated: a healthy comparison was reported as " +
			"unavailable")
	}
}

// TestW2_AcquisitionFailureNeverPublishesLegacyDiagnostics verifies
// that the legacy diagnostic strings are never published as acquired
// evidence.
func TestW2_AcquisitionFailureNeverPublishesLegacyDiagnostics(t *testing.T) {
	dir := amendmentUntrackedRepo(t, "gone.txt", "hello\n")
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

	out := filepath.Join(t.TempDir(), "digest.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	for _, legacy := range []string{
		"(error reading file)",
		"(file not present)",
	} {
		if strings.Contains(d, legacy) {
			t.Fatalf("W2 violated: the legacy diagnostic %q was "+
				"published as evidence. Digest excerpt:\n%s",
				legacy, witnessExcerpt(d))
		}
	}
}
