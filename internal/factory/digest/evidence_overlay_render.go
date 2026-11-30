// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_overlay_render.go holds the rendering
// half of the evidence overlay MVP. Splitting it from the
// collector keeps each file LLM-friendly at <= 400 lines.
//
// The renderer is read-only and re-uses the existing PathEscape
// form so evidence rendering is consistent with ordinary digest
// sections.
//
// Security model (accurate, not aspirational):
//
//   - os.Root prevents the read from escaping overlay.RepoRoot
//     but does not by itself prevent symlink substitution that
//     stays inside the root.
//   - the collector rejects symlink evidence at collection time
//     so a leaf that was inspected as a regular file and later
//     becomes a symlink is detected by os.SameFile on the
//     opened file's Stat, not by os.Root itself.
//   - opening one *os.Root does NOT freeze the filesystem
//     contents beneath it; race-window substitutions of the
//     same pathname to a different inode are detected because
//     the safely opened object must still match the os.FileInfo
//     captured at inspect time.
//   - safeOpenReadOnlyNonblock opens the file with nonblocking
//     semantics on Unix so a FIFO/socket substitution cannot
//     block the render thread waiting for a writer. The open
//     remains traversal-resistant (it goes through *os.Root).
//     The post-open Stat then rejects any non-regular object
//     before any blocking content read is attempted.
//
// The bytes classified as binary/text are exactly the bytes
// that are emitted (C5/C6 invariant:
// CLASSIFIED_BYTES == RENDERED_BYTES).
package digest

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// rootOpenUnavailable is returned by previewEvidenceFile when
// the runtime does not provide os.Root (the project would need
// to be on a Go baseline older than 1.24 to hit this). The
// caller MUST surface the failure rather than fall back to
// unsafe openat-style pathname I/O.
var errRootOpenUnavailable = errors.New("evidence: traversal-resistant open unavailable")

// openRoot returns the *os.Root anchored at repoRoot when the
// runtime supports os.OpenRoot. The package keeps the result
// caller-owned so every read is a single safe-open.
func openRoot(repoRoot string) (*os.Root, error) {
	if repoRoot == "" {
		return nil, fmt.Errorf("evidence: empty repoRoot")
	}
	return os.OpenRoot(repoRoot)
}

// RenderEvidenceOverlay renders the EVIDENCE_OVERLAY section as
// a single deterministic block. The section is labeled
// "(experimental)" so legacy v3 contract consumers can detect
// it without breaking their existing parsers.
//
// Each file renders as:
//
//	### root/path  size=N
//	<preview>
//
// or, when the preview cannot be read:
//
//	### root/path  size=N
//	(read_failed: <reason>)
//
// File contents are read through a traversal-resistant
// os.Root handle so a concurrent symlink swap cannot redirect
// the read outside overlay.RepoRoot.
//
// The omissions section is always rendered when non-empty so
// the overlay never silently claims completeness; truncation
// is reported via a top-level "truncated: true" line.
func RenderEvidenceOverlay(overlay EvidenceOverlay) string {
	var sb strings.Builder
	// renderOmissions collects the omissions discovered during the
	// ACTUAL ACQUISITION (a resource refusal, a vanished object). They
	// are rendered together with the collect-time omissions, so no
	// refusal is ever a silent drop.
	var renderOmissions []EvidenceOmission
	sb.WriteString("## EVIDENCE_OVERLAY (experimental)\n")
	if len(overlay.Roots) == 0 {
		sb.WriteString("(no evidence roots requested)\n")
		return sb.String()
	}
	sb.WriteString("repo_root: ")
	sb.WriteString(PathEscape(overlay.RepoRoot))
	sb.WriteString("\n")
	sb.WriteString("roots:\n")
	for _, r := range overlay.Roots {
		if r.Rejected {
			sb.WriteString(fmt.Sprintf("  - %s  REJECTED (%s)\n",
				PathEscape(r.Path), r.Reason))
		} else {
			sb.WriteString(fmt.Sprintf("  - %s\n", PathEscape(r.Path)))
		}
	}
	if len(overlay.Files) == 0 {
		sb.WriteString("\nfiles: (none)\n")
	} else {
		// Open the repository root ONCE so every preview
		// read is bounded by the same traversal-resistant
		// handle. Closing it at the end of the section
		// keeps the resource scope tight and removes any
		// TOCTOU window between successive previews.
		root, rootErr := openRoot(overlay.RepoRoot)
		if rootErr != nil {
			sb.WriteString(fmt.Sprintf("\nfiles: (render_unavailable: %s)\n", rootErr.Error()))
		} else {
			sb.WriteString("\nfiles:\n")
			// CORRECTION-02 (W1): the aggregate acquisition
			// allowance is INITIALISED INDEPENDENTLY of the
			// collector's estimated aggregate.
			//
			// The collector already accounted for the ADMITTED
			// sizes in overlay.Aggregated. Subtracting that
			// estimate here and then charging the ACTUAL
			// acquired bytes again would double-charge every
			// file and refuse admissible content with a spurious
			// aggregate_limit marker. The renderer's allowance
			// therefore starts at the FULL aggregate boundary
			// and is consumed ONLY by the bytes actually
			// acquired.
			remaining := MaxEvidenceAggregateBytes
			for _, f := range overlay.Files {
				sb.WriteString(fmt.Sprintf("### %s  size=%d\n", PathEscape(f.Path), f.Size))
				limit := MaxEvidencePerFileBytes
				boundary := boundaryPerFile
				if remaining < limit {
					// The remaining aggregate capacity is the
					// binding allowance. The refusal it produces
					// is an AGGREGATE refusal.
					limit = remaining
					boundary = boundaryAggregate
				}
				acq, readErr := previewEvidenceFile(
					root, f.Path, f.Identity, limit, boundary)
				// The ACTUAL acquired raw bytes are charged
				// exactly once, for textual AND for binary
				// acquisitions alike. A failed or overflowing
				// acquisition still consumed the bytes it read,
				// so those bytes are charged too.
				remaining -= acq.rawBytes
				if remaining < 0 {
					remaining = 0
				}
				switch {
				case readErr != nil:
					sb.WriteString(fmt.Sprintf("(read_failed: %s)\n", readErr.Error()))
					// A resource refusal is recorded as an omission
					// with a STABLE reason code, so it is never a
					// silent drop and never a truncated body.
					//
					// CORRECTION-02 (W1): the refusal classification
					// is derived from the RESOURCE SENTINEL, not
					// from the remaining allowance. An ordinary
					// filesystem read failure MUST NOT become an
					// aggregate resource refusal merely because
					// the remaining aggregate capacity is smaller
					// than the per-file limit.
					reason := overlayOmissionReason(readErr)
					renderOmissions = append(renderOmissions, EvidenceOmission{
						Path:   f.Path,
						Reason: reason,
					})
				case acq.isBinary:
					sb.WriteString("(binary file)\n")
				case acq.content != "":
					sb.WriteString(acq.content)
					if !strings.HasSuffix(acq.content, "\n") {
						sb.WriteString("\n")
					}
				}
			}
			_ = root.Close()
		}
	}
	allOmissions := append(append([]EvidenceOmission{},
		overlay.Omitted...), renderOmissions...)
	if len(allOmissions) > 0 {
		sb.WriteString("\nomissions:\n")
		for _, om := range allOmissions {
			sb.WriteString(fmt.Sprintf("  - path: %s\n    reason: %s\n",
				PathEscape(om.Path), om.Reason))
		}
	}
	if overlay.Truncated {
		sb.WriteString("\ntruncated: true\n")
	}
	return sb.String()
}
