// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_overlay_acquire.go holds the BOUNDED
// ACQUISITION primitives of the evidence overlay.
//
// CORRECTION-02 (W1): the acquisition is the SOLE authority of the
// overlay resource accounting. It reports the ACTUAL acquired raw
// bytes so the renderer can charge them exactly once, and it names the
// RESOURCE BOUNDARY that a refusal reached so the omission reason code
// is derived from the refusal itself.
//
// The accounting rules are:
//
//   - A textual acquisition is charged its RAW bytes. The newline
//     normalisation is a PRESENTATION artefact and is NOT charged.
//   - A binary acquisition is charged its RAW bytes, exactly like a
//     textual acquisition.
//   - The serialized framing is NOT charged: it is presentation, not
//     an acquired byte.
//   - An overflowing acquisition is charged the CONTENT bytes that
//     were really transferred. The OVERFLOW-DETECTION SENTINEL (the
//     single extra byte the bounded read fetches to PROVE that the
//     object carries more than the limit) is NOT content and is NOT
//     charged.
//   - An ordinary READ FAILURE is charged the bytes the reader had
//     already transferred.
//   - A failure BEFORE the first byte was transferred (open, stat,
//     identity mismatch) charges nothing.
//
// An ordinary read failure is therefore NEVER silently converted into
// an aggregate resource refusal: the refusal classification comes from
// the typed RESOURCE REFUSAL, not from the remaining allowance.
package digest

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// evidenceAcquisition is the result of ONE bounded overlay acquisition.
//
// CORRECTION-02 (W1): the acquisition carries its OWN raw byte
// accounting, so the caller can charge the ACTUAL acquired bytes
// exactly once and can distinguish the acquired bytes from the
// presentation-only framing.
type evidenceAcquisition struct {
	// content is the TEXTUAL body to publish. It is empty for a
	// binary acquisition and for a failed acquisition.
	content string

	// isBinary reports whether the acquired bytes were classified
	// as binary. A binary acquisition still CONSUMES its raw bytes.
	isBinary bool

	// rawBytes is the number of RAW bytes acquired from the
	// filesystem object. It counts the bytes of a textual
	// acquisition, the bytes of a binary acquisition and the
	// bytes read during a failed or overflowing acquisition.
	//
	// It NEVER counts the newline normalisation and NEVER counts
	// the serialized framing: those are presentation artefacts,
	// not acquired bytes.
	rawBytes int64
}

// evidenceBoundary names the overlay resource boundary a refusal
// reached.
type evidenceBoundary string

const (
	// boundaryPerFile is the 1 MiB per-file resource boundary.
	boundaryPerFile evidenceBoundary = "per_file"

	// boundaryAggregate is the 8 MiB aggregate resource boundary.
	boundaryAggregate evidenceBoundary = "aggregate"
)

// errEvidenceResourceLimit is returned when the acquired content
// exceeds the applicable overlay resource boundary. The refusal is
// explicit and distinguishable from an ordinary read failure.
//
// CORRECTION-02 (W1): the sentinel is wrapped by a BOUNDED error that
// names WHICH resource boundary was reached, so the renderer can
// distinguish a per-file refusal from an aggregate refusal without
// consulting the remaining allowance.
var errEvidenceResourceLimit = errors.New("evidence resource limit exceeded")

// evidenceResourceError is the typed refusal error of the overlay
// acquisition. It carries the boundary that was reached, so the
// omission reason code is derived from the REFUSAL itself.
//
// The error wraps errEvidenceResourceLimit, so errors.Is(err,
// errEvidenceResourceLimit) remains the single authority for "this
// was a resource refusal".
type evidenceResourceError struct {
	// boundary names the resource boundary that was reached.
	boundary evidenceBoundary

	// limit is the allowance that was exhausted.
	limit int64
}

// Error renders the refusal.
func (e *evidenceResourceError) Error() string {
	return fmt.Sprintf("%s: %s boundary limit=%d bytes",
		errEvidenceResourceLimit.Error(), e.boundary, e.limit)
}

// Unwrap exposes the resource sentinel to errors.Is.
func (e *evidenceResourceError) Unwrap() error { return errEvidenceResourceLimit }

// evidenceBoundaryOf reports which resource boundary a refusal
// reached. It returns the empty boundary when the error is not a
// resource refusal.
func evidenceBoundaryOf(err error) evidenceBoundary {
	var resErr *evidenceResourceError
	if errors.As(err, &resErr) {
		return resErr.boundary
	}
	return ""
}

// previewEvidenceFile returns a bounded acquisition for the rendered
// section. The function is read-only and MUST be called with an
// *os.Root obtained from openRoot so that:
//
//   - the open call cannot escape overlay.RepoRoot via a
//     concurrent ancestor or leaf symlink swap (os.Root);
//   - the open is nonblocking on Unix (safeOpenReadOnlyNonblock)
//     so a FIFO/socket substitution cannot block the render
//     thread waiting for a writer;
//   - the opened object is rejected with a visible failure
//     when its mode is not regular, before any read;
//   - the opened filesystem object is verified, via
//     os.SameFile, to be the same object that the collector
//     authorized at inspect time. A different object (regular
//     file replaced by symlink, regular file replaced by
//     different regular file) is rejected with a visible
//     failure rather than rendered.
//   - the bytes classified as binary/text are exactly the
//     bytes that are emitted (CLASSIFIED_BYTES == RENDERED_BYTES).
//
// Without a traversal-resistant root (root == nil) or a
// collected-identity handle (collected == nil) the function
// returns an explicit failure so callers can never silently
// fall back to pathname I/O.
//
// In-place content mutation of the SAME inode is explicitly
// deferred (IN_PLACE_CONTENT_MUTATION_ATOMICITY=DEFERRED); this
// mechanism guarantees pathname / object substitution cannot
// silently redirect the read, not byte-level atomicity.
// CORRECTION-01 (W6): the acquisition is BOUNDED and OVERFLOW-DETECTING.
//
// `limit` is the number of bytes the caller is still willing to
// acquire for this file. The read stops at `limit+1` bytes: if the
// object carries MORE than `limit` bytes, the acquisition is REFUSED
// with an explicit resource-limit error. A truncated body is NEVER
// published, and the refusal is never confused with an
// evidence-publication budget rejection: the overlay resource
// boundary is a collection/acquisition boundary, the publication
// budget is an evidence-budget boundary.
//
// A file that grew after the collector admitted it therefore CANNOT
// bypass the resource boundary merely because it retained the same
// inode.
//
// `boundary` names the resource boundary the allowance belongs to.
func previewEvidenceFile(root *os.Root, relPath string,
	collected os.FileInfo, limit int64,
	boundary evidenceBoundary) (evidenceAcquisition, error) {
	if relPath == "" {
		return evidenceAcquisition{}, fmt.Errorf("empty relative path")
	}
	if root == nil {
		return evidenceAcquisition{}, errRootOpenUnavailable
	}
	if collected == nil {
		return evidenceAcquisition{}, fmt.Errorf("evidence object identity missing")
	}
	rel := filepath.FromSlash(relPath)
	// C12: open with nonblocking semantics on platforms that
	// support it, so a FIFO/socket substitution cannot block
	// the render thread. The safe-open is still traversal-
	// resistant: it goes through *os.Root.
	file, err := safeOpenReadOnlyNonblock(root, rel)
	if err != nil {
		return evidenceAcquisition{}, fmt.Errorf("open %s via root: %w", rel, err)
	}
	defer file.Close()

	// C12: immediately Stat the opened file. If the object
	// is no longer a regular file (FIFO / socket / device /
	// symlink that resolved through the root) we reject it
	// before any blocking read can be attempted.
	opened, sErr := file.Stat()
	if sErr != nil {
		return evidenceAcquisition{}, fmt.Errorf("stat %s via root: %w", rel, sErr)
	}
	if !opened.Mode().IsRegular() {
		return evidenceAcquisition{}, fmt.Errorf(
			"evidence object is not a regular file: mode=%v",
			opened.Mode(),
		)
	}
	// C11: confirm the opened object is still the same
	// filesystem object that was authorized at collect time.
	// This catches:
	//   regular file -> different regular file
	//   regular file -> internal symlink (still inside root)
	if !os.SameFile(opened, collected) {
		return evidenceAcquisition{}, fmt.Errorf(
			"evidence object changed since collection: was %v, now %v",
			collected.Name(), opened.Name(),
		)
	}

	// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W5): the
	// predecessor truncated every overlay file at a 16 KiB preview
	// cap WITHOUT disclosing it. A silent truncation of ordinary text
	// contradicts the unlimited publication authority, so the overlay
	// now renders the COMPLETE content of the bytes it classified.
	//
	// The collector's per-file and aggregate caps remain in force:
	// they are an explicitly disclosed RESOURCE boundary and a file
	// refused by them is reported in the omissions section with a
	// stable reason code (never as a silent drop).
	data, rerr := readBounded(file, limit, boundary)
	if rerr != nil {
		// CORRECTION-02 (W1): the bytes the reader had already
		// transferred are charged; the overflow-detection sentinel
		// is not. The failure itself keeps its own classification
		// and is NOT turned into an aggregate refusal.
		return evidenceAcquisition{
			rawBytes: chargedOverflowBytes(rerr, data),
		}, fmt.Errorf("read %s via root: %w", rel, rerr)
	}
	if isBinaryBytes(data) {
		// A binary acquisition consumes its raw bytes too.
		return evidenceAcquisition{isBinary: true, rawBytes: int64(len(data))}, nil
	}
	out := string(data)
	if out != "" && !strings.HasSuffix(out, "\n") {
		// The newline normalisation is a PRESENTATION artefact and
		// is deliberately NOT charged as an acquired raw byte.
		out += "\n"
	}
	return evidenceAcquisition{content: out, rawBytes: int64(len(data))}, nil
}

// readBounded reads at most `limit` bytes and DETECTS an overflow.
//
// The read stops at limit+1 bytes. When more bytes are available the
// function returns errEvidenceResourceLimit and NO content, so a
// truncated body can never be published as if it were complete.
//
// CORRECTION-02 (W1): on an overflow the PAYLOAD IS STILL RETURNED
// alongside the sentinel error. The payload carries the bytes that
// were really transferred (including the final overflow-detection
// sentinel), so the caller can charge the acquired bytes exactly once
// and exclude the sentinel. The payload is NEVER published.
//
// `boundary` names the resource boundary the allowance belongs to.
func readBounded(r io.Reader, limit int64,
	boundary evidenceBoundary) ([]byte, error) {
	if limit < 0 {
		limit = 0
	}
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return data, err
	}
	if int64(len(data)) > limit {
		return data, &evidenceResourceError{boundary: boundary, limit: limit}
	}
	return data, nil
}

// chargedOverflowBytes reports how many RAW bytes are charged for a
// FAILED bounded read.
//
// The bounded read stops at `limit+1` bytes. When it overflows, the
// extra byte is the OVERFLOW-DETECTION SENTINEL: it proves the object
// carries more than `limit` bytes and is never content. The sentinel
// is therefore NOT charged, while the content bytes that were read
// before the refusal ARE charged.
//
// The helper tolerates a nil error and a nil payload so it can be
// used defensively.
func chargedOverflowBytes(err error, data []byte) int64 {
	if err == nil {
		return int64(len(data))
	}
	if !errors.Is(err, errEvidenceResourceLimit) {
		// An ordinary read failure: the payload the reader had
		// already transferred is charged, and nothing else.
		return int64(len(data))
	}
	// The overflow sentinel is the LAST byte of the payload.
	if len(data) == 0 {
		return 0
	}
	return int64(len(data) - 1)
}

// overlayOmissionReason maps an acquisition error to a STABLE
// omission reason code.
//
// A resource refusal is reported as OmitFileTooLarge (the per-file
// boundary) or OmitAggregateLimit (the aggregate boundary), which are
// DISTINCT from the evidence-publication budget rejection codes of the
// omission ledger.
//
// CORRECTION-02 (W1): the boundary is taken from the TYPED refusal, so
// an ordinary read failure is never reclassified as a resource
// refusal.
func overlayOmissionReason(err error) string {
	switch evidenceBoundaryOf(err) {
	case boundaryPerFile:
		return OmitFileTooLarge
	case boundaryAggregate:
		return OmitAggregateLimit
	}
	if errors.Is(err, errEvidenceResourceLimit) {
		return OmitFileTooLarge
	}
	return OmitInspectFailed
}

// isBinaryBytes reports whether the supplied byte slice looks
// like a binary artifact. The classifier reuses the same
// heuristic as the package's IsBinary preview helper but
// operates on already-read bytes so the caller's
// CLASSIFIED_BYTES == RENDERED_BYTES invariant holds.
func isBinaryBytes(data []byte) bool {
	const scanWindow = 8 * 1024
	end := len(data)
	if end > scanWindow {
		end = scanWindow
	}
	for _, b := range data[:end] {
		if b == 0 {
			return true
		}
	}
	return false
}
