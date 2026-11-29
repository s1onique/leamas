// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget.go holds the ARTIFACT IDENTITY
// policy of the evidence renderer.
//
// # ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01
//
// The predecessor ACT installed a hardcoded aggregate ceiling
// (256 KiB), a hardcoded per-file ceiling (64 KiB), a hardcoded
// per-line ceiling (4 KiB) and a hardcoded blob-size gate (1 MiB).
// Those ceilings suppressed LEGITIMATE ordinary source-code evidence.
//
// THE CORRECTION:
//
//	EVIDENCE_SIZE_POLICY      != ARTIFACT_IDENTITY_POLICY
//	ORDINARY_TEXT_SIZE_ALONE_MUST_NOT_SUPPRESS_EVIDENCE
//
// This file therefore holds ONLY the identity policy. The size policy
// lives in evidence_budget_policy.go, and its DEFAULT is UNLIMITED.
//
// Every changed file is classified by classifyFileEvidence into one of
// ClassNormal, ClassBoundedSelfOutput, ClassBoundedDerivedDigest,
// ClassBoundedRecursive or ClassHistoricalEvidenceUnavailable.
//
// Classification is CONTENT-AWARE; a filename alone is NEVER
// authoritative, and a FILE SIZE alone is NEVER authoritative. The
// current Leamas digest artifact is recognised by its canonical
// contract marker (LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 3) and the
// legacy `# Targeted digest` heading.
//
// The output path of the digest itself is excluded via
// ClassBoundedSelfOutput.
package digest

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// EvidenceClass is the bounded-renderer classification of a
// changed file. See package doc for the full taxonomy.
type EvidenceClass string

const (
	// ClassNormal: render full content with the existing
	// untruncated semantics. Used for ordinary small source
	// changes that pass every bounded-renderer gate.
	ClassNormal EvidenceClass = "NORMAL"

	// ClassBoundedBody: the file's evidence was suppressed by an
	// EXPLICIT budget (not by its size). The suppression reason is
	// published alongside the identity.
	//
	// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01: this class is no
	// longer produced by a SIZE gate. Ordinary text is never
	// classified as BOUNDED_BODY merely because it is large.
	ClassBoundedBody EvidenceClass = "BOUNDED_BODY"

	// ClassBoundedSelfOutput: the file is the digest's own
	// output path. Emit a stub that explains the exclusion so
	// reviewers can confirm the digest did not ingest itself.
	ClassBoundedSelfOutput EvidenceClass = "BOUNDED_SELF_OUTPUT"

	// ClassBoundedDerivedDigest: the file is recognised as a
	// Leamas digest artifact by content signature (current
	// contract header or legacy `# Targeted digest` heading),
	// but the body does NOT contain structural recursion.
	// Emit identity, hashes, and a DERIVED_DIGEST_BODY_BOUNDED
	// diagnostic; do not embed the body.
	ClassBoundedDerivedDigest EvidenceClass = "BOUNDED_DERIVED_DIGEST"

	// ClassBoundedRecursive: the file is recognised as a Leamas
	// digest artifact AND the body exhibits structural recursion
	// (multiple nested contract markers or a self-diff of the
	// same path). Emit identity, hashes, and a DIGEST_RECURSION
	// diagnostic; do not embed the body.
	ClassBoundedRecursive EvidenceClass = "BOUNDED_RECURSIVE"

	// ClassHistoricalEvidenceUnavailable: the historical blob of
	// the file could not be recovered at EITHER endpoint of the
	// range.
	//
	// AMENDMENT-01 FINALIZATION (F1): this class exists so that a
	// missing historical artifact is reported EXPLICITLY instead
	// of being silently classified from the CURRENT WORKTREE. The
	// worktree is mutable state and must never become the
	// classification authority of an immutable historical range.
	//
	// The disposition is degraded: the identity of the file is
	// reported, but no content-driven classification is claimed.
	ClassHistoricalEvidenceUnavailable EvidenceClass = "HISTORICAL_EVIDENCE_UNAVAILABLE"
)

// WarningCode values rendered into the digest for bounded files.
//
// The companion file evidence_budget_warning_codes.go holds the
// warning code constants.
//
// classifierInput bundles the inputs needed to classify a single
// changed file.
// classifierPrefixBytes is the size of the head-byte prefix that
// classifyFileEvidence inspects to detect digest-artifact
// signatures AND pathological physical lines. The value is large
// enough to span at least one MaxPerLineBytes + 1 line so the
// pathological-line classifier can fire on production
// classifications (NOT just unit tests injecting raw prefixes).
// 16 KiB covers the largest plausible single-line content a
// production classification will encounter.
const classifierPrefixBytes = 16 * 1024

// classifierScanCap is the maximum number of bytes the classifier
// reads from a file. The bytes feed two checks: the
// classifierPrefixBytes head-byte prefix and the deeper
// structural-recursion scan. The cap is enforced BEFORE allocation
// (F8 CORRECTION02) so a 20 GiB changed file only allocates 4 MiB.
//
// The 4 MiB value is large enough to span many nested digest
// markers and several diff hunks, but small enough to keep the
// classifier itself O(1) in pathological inputs.
const classifierScanCap = 4 * 1024 * 1024

type classifierInput struct {
	repoRoot  string
	relPath   string
	fullPath  string
	size      int64
	rawPrefix string // head bytes for content checks (see classifierPrefixBytes)
	outputAbs string // absolute output path; "" if unknown
	// bodyBytes is the full file body (or empty for range-mode
	// classification where the working-tree file does not
	// necessarily reflect range evidence). When non-empty, used to
	// detect structural recursion inside the digest body.
	bodyBytes []byte
}

// classifyFileEvidence classifies `in` according to the ARTIFACT
// IDENTITY policy. The decision is deterministic and content-aware;
// neither a filename nor a FILE SIZE ever overrides content.
//
// Precedence (highest first):
//
//  1. Path == canonical output: BOUNDED_SELF_OUTPUT
//  2. Content matches digest artifact signatures AND body
//     exhibits structural recursion: BOUNDED_RECURSIVE
//  3. Content matches digest artifact signatures (no
//     structural recursion): BOUNDED_DERIVED_DIGEST
//  4. Otherwise: NORMAL
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01: the predecessor also
// classified a file as BOUNDED_BODY when its size exceeded 1 MiB or
// when it contained a physical line longer than 4 KiB. Those were
// IMPLICIT ordinary-text suppressions and they are removed: ordinary
// text is never classified as BOUNDED_BODY merely because of its size
// or its line length.
func classifyFileEvidence(in classifierInput) EvidenceClass {
	if in.outputAbs != "" && in.fullPath != "" {
		if pathsReferToSameFile(in.fullPath, in.outputAbs) {
			return ClassBoundedSelfOutput
		}
	}
	if isLeamasDigestArtifactContent(in.rawPrefix) {
		if hasStructuralRecursion(in.bodyBytes, in.relPath) {
			return ClassBoundedRecursive
		}
		return ClassBoundedDerivedDigest
	}
	return ClassNormal
}

// pathsReferToSameFile returns true when a and b resolve to the
// same file. Uses filepath.Clean + filepath.EvalSymlinks (when
// possible) so trivial aliases do not defeat output
// self-exclusion.
func pathsReferToSameFile(a, b string) bool {
	ca := filepath.Clean(a)
	cb := filepath.Clean(b)
	if ca == cb {
		return true
	}
	ea, errA := filepath.EvalSymlinks(ca)
	eb, errB := filepath.EvalSymlinks(cb)
	if errA == nil && errB == nil && ea == eb {
		return true
	}
	return false
}

// isLeamasDigestArtifactContent returns true when the content
// matches the canonical Leamas digest artifact signatures.
//
// We accept both the current v3 contract header and the legacy
// heading. A bare mention of "Targeted digest" deep inside a
// markdown body does NOT trigger recognition: we only fire on a
// heading-style match.
func isLeamasDigestArtifactContent(prefix string) bool {
	if prefix == "" {
		return false
	}
	for _, line := range strings.SplitN(prefix, "\n", 20) {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed,
			"LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION:") {
			return true
		}
		if trimmed == "# Targeted digest" {
			return true
		}
	}
	return false
}

// hasPathologicalLine returns true when any physical line in
// `prefix` exceeds the given byte threshold.
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01: this helper is retained for
// DIAGNOSTIC use only. A pathological line must NEVER truncate or
// suppress admissible textual evidence, so the classifier does not
// consult it.
func hasPathologicalLine(prefix string, threshold int) bool {
	if prefix == "" {
		return false
	}
	for _, line := range strings.Split(prefix, "\n") {
		if len(line) > threshold {
			return true
		}
	}
	return false
}

// loadClassifierData returns (prefix, bodyBytes, ok) for the file
// at fullPath. The prefix is at most classifierPrefixBytes and is
// used for content-aware classification. The body is at most
// classifierScanCap bytes read with io.LimitReader so the recursion
// detector can scan deeper than the prefix WITHOUT first
// allocating the working-tree file's full size. Returns
// ok=false on any error.
//
// F8 (CORRECTION02): the previous implementation called
// `body := make([]byte, info.Size())` and only THEN sliced the
// result down to scanCap. For a 20 GiB changed file that
// allocated 20 GiB before throwing it away. We now allocate at
// most classifierScanCap and read it via io.LimitReader.
func loadClassifierData(fullPath string) (string, []byte, bool) {
	f, err := os.Open(fullPath)
	if err != nil {
		return "", nil, false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", nil, false
	}
	size := info.Size()
	if size < 0 {
		return "", nil, false
	}
	scan := int64(classifierScanCap)
	if size < scan {
		scan = size
	}
	body := make([]byte, scan)
	if scan > 0 {
		if _, err := io.ReadFull(f, body); err != nil &&
			err != io.ErrUnexpectedEOF && err != io.EOF {
			return "", nil, false
		}
	}
	prefix := body
	if len(prefix) > classifierPrefixBytes {
		prefix = prefix[:classifierPrefixBytes]
	}
	return string(prefix), body, true
}

// hasStructuralRecursion returns true when `body` exhibits the
// structural fingerprint of a recursive digest artifact. A
// recognition-only artifact (one contract header, no nested
// markers, no self-diff) is NOT structural recursion and returns
// false.
//
// Structural recursion signals (any one is sufficient):
//
//   - two or more LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION markers
//     in the body (nested digest headers);
//   - one or more `diff --git a/<relPath> b/<relPath>` lines where
//     `relPath` is the path of the artifact being classified
//     (i.e. the digest body contains a self-diff of the same path).
//
// F9 (CORRECTION02): the previous implementation labelled any
// `diff --git a/` substring as recursion, which falsely flagged
// every healthy digest that reviewed ordinary source files. The
// recursion check is now path-aware and consults `relPath`.
//
// The check is bounded: it scans at most classifierScanCap bytes
// of `body` to keep the recursion detector itself O(1) in
// pathological inputs.
func hasStructuralRecursion(body []byte, relPath string) bool {
	s := string(body)
	markerCount := strings.Count(s,
		"LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION:")
	if markerCount >= 2 {
		return true
	}
	if relPath == "" {
		return false
	}
	selfDiffSig := "diff --git a/" + relPath + " b/" + relPath
	return strings.Contains(s, selfDiffSig)
}

// resolveAbsoluteOutputPath canonicalises `output` against
// `repoRoot`. When output is empty, "" is returned. When output is
// relative, it is interpreted relative to repoRoot. The result is
// suitable for pathsReferToSameFile comparisons.
func resolveAbsoluteOutputPath(output, repoRoot string) string {
	if output == "" {
		return ""
	}
	if filepath.IsAbs(output) {
		return filepath.Clean(output)
	}
	if repoRoot == "" {
		return filepath.Clean(output)
	}
	return filepath.Clean(filepath.Join(repoRoot, output))
}

// sha256HexFile returns the lowercase hex SHA-256 of the file at
// fullPath, or "" if the file cannot be read.
func sha256HexFile(fullPath string) string {
	f, err := os.Open(fullPath)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// rangeBlobOID returns the Git object ID of the blob at
// <ref>:<path>. F13 (CORRECTION02): this is the canonical Git
// identity for the suppressed historical artifact and is
// preferred over SHA-256 of arbitrary bytes.
func rangeBlobOID(runner gitRunner, repoRoot, ref, path string) string {
	if ref == "" || path == "" {
		return ""
	}
	out, err := runner.Run(repoRoot, []string{
		"rev-parse", ref + ":" + path})
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}
