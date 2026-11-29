// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_acquisition.go owns the ACQUISITION
// authority of file evidence.
//
// # ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W2)
//
// The predecessor acquired file evidence through ReadFileFull, which
// returned LEGACY DIAGNOSTIC STRINGS such as "(error reading file)\n"
// and "(file not present)\n" in place of the evidence. The caller could
// not distinguish a diagnostic from successfully acquired evidence, so
// an acquisition FAILURE was published as
//
//	EvidenceCompleteness: COMPLETE
//
// This file introduces a minimal, ERROR-AWARE acquisition result with
// an explicit disposition vocabulary:
//
//	TEXT_ACQUIRED       the textual content was acquired in full
//	BINARY_IDENTIFIED   the file is binary; its content is not textual
//	ARTIFACT_EXCLUDED   the file is excluded by the artifact identity
//	                    policy (see evidence_budget.go)
//	FILE_UNAVAILABLE    the file could not be opened at all
//	READ_FAILED         the file could be opened but not read
//
// A failure to acquire NEVER yields COMPLETE.
package digest

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// AcquisitionDisposition is the explicit outcome of one evidence
// acquisition attempt.
type AcquisitionDisposition string

const (
	// AcquisitionTextAcquired: the full textual content was acquired.
	AcquisitionTextAcquired AcquisitionDisposition = "TEXT_ACQUIRED"

	// AcquisitionBinaryIdentified: the file is binary. The binary
	// disposition is DISTINCT from ordinary text and from an
	// acquisition error.
	AcquisitionBinaryIdentified AcquisitionDisposition = "BINARY_IDENTIFIED"

	// AcquisitionArtifactExcluded: the file is excluded by the
	// artifact identity policy. The exclusion is not a budget
	// rejection and not an acquisition failure.
	AcquisitionArtifactExcluded AcquisitionDisposition = "ARTIFACT_EXCLUDED"

	// AcquisitionFileUnavailable: the file does not exist, is a
	// directory, or could not be opened.
	AcquisitionFileUnavailable AcquisitionDisposition = "FILE_UNAVAILABLE"

	// AcquisitionReadFailed: the file could be opened but its content
	// could not be read.
	AcquisitionReadFailed AcquisitionDisposition = "READ_FAILED"
)

// AcquisitionResult is the error-aware outcome of one acquisition.
//
// Content is populated ONLY for AcquisitionTextAcquired. A failed
// acquisition never carries evidence content, so a diagnostic string
// can never be mistaken for acquired evidence.
type AcquisitionResult struct {
	// Disposition is the explicit acquisition outcome.
	Disposition AcquisitionDisposition

	// Content is the acquired textual content (trailing newline
	// normalised). It is empty unless the disposition is
	// AcquisitionTextAcquired.
	Content string

	// Detail is a truthful, human-readable diagnostic. It never
	// contains file content.
	Detail string
}

// Acquired reports whether the result carries acquired textual
// evidence.
func (r AcquisitionResult) Acquired() bool {
	return r.Disposition == AcquisitionTextAcquired
}

// Failed reports whether the acquisition did NOT yield evidence.
func (r AcquisitionResult) Failed() bool {
	switch r.Disposition {
	case AcquisitionFileUnavailable, AcquisitionReadFailed:
		return true
	}
	return false
}

// AcquisitionIO is the injectable set of filesystem primitives used by
// the acquisition authority.
//
// It exists so that deterministic faults (a vanished file, a read
// failure) can be exercised WITHOUT relying on permission bits, which
// are unreliable under a privileged execution environment.
type AcquisitionIO struct {
	Stat func(path string) (os.FileInfo, error)
	Open func(path string) (*os.File, error)

	// ReadAll reads the WHOLE content of the OPENED DESCRIPTOR.
	//
	// CORRECTION-01 (W5): the read seam takes the descriptor, not a
	// pathname, so no implementation can silently re-open the
	// pathname and acquire a DIFFERENT filesystem object.
	ReadAll func(f *os.File) ([]byte, error)
}

// defaultAcquisitionIO returns the production filesystem primitives.
func defaultAcquisitionIO() AcquisitionIO {
	return AcquisitionIO{
		Stat: os.Stat,
		// The open is NONBLOCKING so a FIFO (or any other special
		// object) cannot hang the acquisition. The descriptor is
		// inspected and a non-regular object is refused explicitly.
		Open:    openAcquisitionDescriptor,
		ReadAll: readAllDescriptor,
	}
}

// readAllDescriptor reads the whole content of an opened descriptor.
func readAllDescriptor(f *os.File) ([]byte, error) {
	if f == nil {
		return nil, errors.New("nil descriptor")
	}
	return io.ReadAll(f)
}

// acquisitionIO is the injection seam of the acquisition authority.
//
// The production value is the real filesystem. A test may replace it
// with deterministic faults (a vanished file, a read failure) so the
// acquisition behaviour can be exercised WITHOUT relying on
// permission bits, which are unreliable under a privileged execution
// environment.
var acquisitionIO = defaultAcquisitionIO()

// setAcquisitionIO installs an injected filesystem primitive set and
// returns a function that restores the previous one.
func setAcquisitionIO(ops AcquisitionIO) func() {
	previous := acquisitionIO
	acquisitionIO = ops
	return func() { acquisitionIO = previous }
}

// AcquireFileEvidence acquires the evidence of the file at `path`.
//
// The acquisition is error-aware: a failure is reported through the
// disposition, never through a legacy diagnostic string.
func AcquireFileEvidence(path string) AcquisitionResult {
	return AcquireFileEvidenceWith(path, acquisitionIO)
}

// AcquireFileEvidenceWith acquires the evidence of the file at `path`
// using the injected filesystem primitives.
func AcquireFileEvidenceWith(path string, ops AcquisitionIO) AcquisitionResult {
	if ops.Stat == nil || ops.Open == nil || ops.ReadAll == nil {
		return AcquisitionResult{
			Disposition: AcquisitionReadFailed,
			Detail:      "acquisition IO is not fully configured",
		}
	}
	info, err := ops.Stat(path)
	if err != nil {
		return AcquisitionResult{
			Disposition: AcquisitionFileUnavailable,
			Detail:      fmt.Sprintf("file is unavailable: %v", err),
		}
	}
	if info.IsDir() {
		return AcquisitionResult{
			Disposition: AcquisitionFileUnavailable,
			Detail:      "path is a directory, not a file",
		}
	}
	// CORRECTION-01 (W5): the descriptor is opened ONCE and is the
	// acquisition authority for BOTH the classification and the
	// content. The predecessor closed this descriptor and re-opened
	// the PATHNAME to acquire the content, so a path replacement
	// between the two steps could publish a DIFFERENT object's bytes
	// under the original classification.
	file, err := ops.Open(path)
	if err != nil {
		return AcquisitionResult{
			Disposition: AcquisitionFileUnavailable,
			Detail:      fmt.Sprintf("file could not be opened: %v", err),
		}
	}
	defer func() { _ = file.Close() }()

	opened, openedErr := file.Stat()
	if openedErr != nil {
		return AcquisitionResult{
			Disposition: AcquisitionReadFailed,
			Detail: fmt.Sprintf("opened file could not be inspected: %v",
				openedErr),
		}
	}
	// An unsupported non-regular filesystem object is refused
	// EXPLICITLY. It is never classified as ordinary text.
	if !opened.Mode().IsRegular() {
		return AcquisitionResult{
			Disposition: AcquisitionFileUnavailable,
			Detail: fmt.Sprintf(
				"unsupported non-regular filesystem object: mode=%v",
				opened.Mode()),
		}
	}
	// The opened object must still be the object the path described.
	// A substitution is refused instead of being published under the
	// original classification.
	if !os.SameFile(info, opened) {
		return AcquisitionResult{
			Disposition: AcquisitionFileUnavailable,
			Detail: "the file was replaced between classification " +
				"and acquisition",
		}
	}
	content, err := ops.ReadAll(file)
	if err != nil {
		return AcquisitionResult{
			Disposition: AcquisitionReadFailed,
			Detail:      fmt.Sprintf("file could not be read: %v", err),
		}
	}
	// The SAME acquired bytes decide the binary classification and
	// are the published content.
	if isBinaryBytes(content) {
		return AcquisitionResult{
			Disposition: AcquisitionBinaryIdentified,
			Detail:      "binary content identified (NUL byte in head)",
		}
	}
	text := string(content)
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return AcquisitionResult{
		Disposition: AcquisitionTextAcquired,
		Content:     text,
	}
}
