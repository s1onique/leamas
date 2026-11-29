// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_correction01_acquisition_test.go holds the
// W3 comparison-fault witnesses and the W5 descriptor-bound
// acquisition witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-01.
//
// The witnesses exercise the PRODUCTION path with REAL Git
// repositories and DETERMINISTIC injected faults. Permission-based
// fixtures are not used: they are unreliable under a privileged
// execution environment.
package digest

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestW3_StagedAcquisitionFailureMakesTheFileUnavailable verifies that
// a FAILED staged comparison makes the FILE unavailable, and that no
// comparison is claimed as published.
func TestW3_StagedAcquisitionFailureMakesTheFileUnavailable(t *testing.T) {
	dir := correction01StagedAndUnstagedRepo(t)
	restore := setComparisonGitRunner(func(repoRoot string,
		args []string) (string, error) {
		if len(args) > 1 && args[0] == "diff" && args[1] == "--cached" {
			return "", fmt.Errorf("injected staged comparison failure")
		}
		return RunGit(repoRoot, args)
	})
	defer restore()

	out := filepath.Join(t.TempDir(), "digest.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "StagedEvidence: UNAVAILABLE") {
		t.Fatalf("W3 violated: the failed staged comparison was not "+
			"reported as UNAVAILABLE. Digest excerpt:\n%s",
			witnessExcerpt(d))
	}
	if !strings.Contains(d, "EvidenceCompleteness: UNAVAILABLE") {
		t.Fatalf("W3 violated: the file was not reported as "+
			"UNAVAILABLE. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if strings.Contains(d, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("W3 violated: a file with a failed comparison was "+
			"published as COMPLETE. Digest excerpt:\n%s",
			witnessExcerpt(d))
	}
}

// TestW5_DescriptorBoundAcquisitionWitnesses exercises the descriptor
// bound acquisition authority through its PRODUCTION entry point.
//
// The scenarios are:
//
//	empty file       acquired as empty TEXT
//	ordinary text    acquired in full
//	binary content   classified as BINARY_IDENTIFIED
//	special file     refused as an unsupported non-regular object
func TestW5_DescriptorBoundAcquisitionWitnesses(t *testing.T) {
	dir := t.TempDir()

	writeFilePath(t, filepath.Join(dir, "text.txt"), "ordinary\n")
	writeFilePath(t, filepath.Join(dir, "empty.txt"), "")
	if err := os.WriteFile(filepath.Join(dir, "blob.bin"),
		[]byte{0x00, 0x01, 0x02}, 0o644); err != nil {
		t.Fatalf("write binary: %v", err)
	}
	fifo := filepath.Join(dir, "pipe.fifo")
	if err := makeFIFO(fifo); err != nil {
		t.Skipf("the platform does not support FIFOs: %v", err)
	}

	text := AcquireFileEvidence(filepath.Join(dir, "text.txt"))
	if text.Disposition != AcquisitionTextAcquired {
		t.Fatalf("W5 violated: ordinary text disposition = %q, want "+
			"TEXT_ACQUIRED", text.Disposition)
	}
	if text.Content != "ordinary\n" {
		t.Fatalf("W5 violated: ordinary text content = %q", text.Content)
	}

	empty := AcquireFileEvidence(filepath.Join(dir, "empty.txt"))
	if empty.Disposition != AcquisitionTextAcquired {
		t.Fatalf("W5 violated: the empty file disposition = %q, want "+
			"TEXT_ACQUIRED", empty.Disposition)
	}

	binary := AcquireFileEvidence(filepath.Join(dir, "blob.bin"))
	if binary.Disposition != AcquisitionBinaryIdentified {
		t.Fatalf("W5 violated: the binary disposition = %q, want "+
			"BINARY_IDENTIFIED", binary.Disposition)
	}

	special := AcquireFileEvidence(fifo)
	if special.Disposition != AcquisitionFileUnavailable {
		t.Fatalf("W5 violated: the special file disposition = %q, want "+
			"FILE_UNAVAILABLE", special.Disposition)
	}
	if !strings.Contains(special.Detail, "non-regular") {
		t.Fatalf("W5 violated: the special file refusal does not name "+
			"the non-regular object. Detail: %s", special.Detail)
	}
}

// TestW5_DisappearingFileIsUnavailable verifies that a file that
// vanishes before the acquisition is FILE_UNAVAILABLE.
func TestW5_DisappearingFileIsUnavailable(t *testing.T) {
	dir := t.TempDir()
	restore := setAcquisitionIO(AcquisitionIO{
		Stat: func(path string) (os.FileInfo, error) {
			return nil, errors.New("injected: file vanished")
		},
		Open: os.Open,
		ReadAll: func(f *os.File) ([]byte, error) {
			return io.ReadAll(f)
		},
	})
	defer restore()
	res := AcquireFileEvidence(filepath.Join(dir, "gone.txt"))
	if res.Disposition != AcquisitionFileUnavailable {
		t.Fatalf("W5 violated: the disposition = %q, want "+
			"FILE_UNAVAILABLE", res.Disposition)
	}
}

// TestW5_DescriptorReadFailureIsReadFailed verifies that a descriptor
// read failure is READ_FAILED and never a silent success.
func TestW5_DescriptorReadFailureIsReadFailed(t *testing.T) {
	dir := t.TempDir()
	full := filepath.Join(dir, "unreadable.txt")
	writeFilePath(t, full, "content\n")
	restore := setAcquisitionIO(AcquisitionIO{
		Stat: os.Stat,
		Open: os.Open,
		ReadAll: func(f *os.File) ([]byte, error) {
			return nil, errors.New("injected: read failure")
		},
	})
	defer restore()
	res := AcquireFileEvidence(full)
	if res.Disposition != AcquisitionReadFailed {
		t.Fatalf("W5 violated: the disposition = %q, want READ_FAILED",
			res.Disposition)
	}
	if res.Content != "" {
		t.Fatalf("W5 violated: a failed read carried content")
	}
}

// TestW5_PathReplacementIsNotSilentlyAcquired verifies that a path
// replacement between the classification and the acquisition is
// REFUSED, and that the replacement object's content is never
// published under the original classification.
func TestW5_PathReplacementIsNotSilentlyAcquired(t *testing.T) {
	dir := t.TempDir()
	full := filepath.Join(dir, "target.txt")
	writeFilePath(t, full, "original content\n")
	replacement := filepath.Join(dir, "replacement.txt")
	writeFilePath(t, replacement, "replacement content\n")

	restore := setAcquisitionIO(AcquisitionIO{
		Stat: os.Stat,
		Open: func(path string) (*os.File, error) {
			// Replace the path BEFORE the open, so the descriptor
			// refers to the REPLACEMENT object while the
			// classification described the ORIGINAL object.
			if err := os.Rename(replacement, path); err != nil {
				return nil, err
			}
			return os.Open(path)
		},
		ReadAll: func(f *os.File) ([]byte, error) {
			return io.ReadAll(f)
		},
	})
	defer restore()

	res := AcquireFileEvidence(full)
	if res.Disposition == AcquisitionTextAcquired {
		t.Fatalf("W5 violated: the replacement object's content was "+
			"acquired under the original classification. Content: %q",
			res.Content)
	}
	if res.Disposition != AcquisitionFileUnavailable {
		t.Fatalf("W5 violated: the disposition = %q, want "+
			"FILE_UNAVAILABLE", res.Disposition)
	}
	if strings.Contains(res.Content, "replacement content") {
		t.Fatalf("W5 violated: the replacement content was published")
	}
}

// TestW3_UnstagedAcquisitionFailureMakesTheFileUnavailable verifies
// that a FAILED unstaged comparison makes the FILE unavailable.
func TestW3_UnstagedAcquisitionFailureMakesTheFileUnavailable(t *testing.T) {
	dir := correction01StagedAndUnstagedRepo(t)
	restore := setComparisonGitRunner(func(repoRoot string,
		args []string) (string, error) {
		if len(args) > 1 && args[0] == "diff" && args[1] == "--" {
			return "", fmt.Errorf("injected unstaged comparison failure")
		}
		return RunGit(repoRoot, args)
	})
	defer restore()

	out := filepath.Join(t.TempDir(), "digest.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeDirty, Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "UnstagedEvidence: UNAVAILABLE") {
		t.Fatalf("W3 violated: the failed unstaged comparison was not "+
			"reported as UNAVAILABLE. Digest excerpt:\n%s",
			witnessExcerpt(d))
	}
	if !strings.Contains(d, "EvidenceCompleteness: UNAVAILABLE") {
		t.Fatalf("W3 violated: the file was not reported as "+
			"UNAVAILABLE. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if strings.Contains(d, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("W3 violated: a file with a failed comparison was "+
			"published as COMPLETE. Digest excerpt:\n%s",
			witnessExcerpt(d))
	}
}
