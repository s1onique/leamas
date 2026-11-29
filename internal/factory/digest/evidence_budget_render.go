// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget_render.go is the rendering half of
// the evidence budget renderer.
//
// # ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01
//
// The writer has TWO channels:
//
//   - METADATA: mandatory inventory, identity, completeness and
//     omission statements. Metadata is NEVER suppressed and NEVER
//     counted against the budget. This is what makes
//     CHANGED_FILE_INVENTORY_MUST_NEVER_BE_LOST hold: no fixed
//     reservation is needed, because metadata is not suppressible.
//
//   - PAYLOAD: the rendered evidence bodies (patches, file contents).
//     Payload IS counted against the aggregate and per-file budgets.
//
// A zero cap means UNLIMITED. Unlimited operation is an explicit
// semantic branch: no arithmetic involving a zero cap can produce an
// accidental exhaustion, and no artificial reservation reduces the
// available payload capacity.
//
// A payload block is never written partially. Either the whole block is
// written or nothing is, so a partial patch can never be presented
// next to a completeness claim.
//
// The companion files are:
//   - evidence_budget_policy.go  (the EvidenceBudget policy authority)
//   - evidence_budget.go          (artifact classification)
//   - evidence_budget_render_render.go (dirty/staged renderer)
//   - evidence_budget_render_range.go   (range renderer)
package digest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// budgetWriter renders digest evidence under an explicit EvidenceBudget.
type budgetWriter struct {
	sb         strings.Builder
	used       int64 // PAYLOAD bytes written so far
	perFile    int64 // PAYLOAD bytes written in the current file
	totalCap   int64 // 0 == unlimited
	perFileCap int64 // 0 == unlimited

	// exhausted reports that the AGGREGATE capacity is FULLY
	// CONSUMED (used >= totalCap). It does NOT report that a single
	// payload was refused.
	//
	// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W4): the
	// predecessor set this flag whenever the aggregate budget refused
	// a payload, which produced a CONTRADICTORY state: the writer
	// claimed exhaustion while capacity remained and a smaller payload
	// could still be admitted. Refusing an oversized payload is a
	// REJECTION, not an exhaustion.
	exhausted bool

	// rejectedTotal counts the payloads refused by the AGGREGATE
	// budget; rejectedPerFile counts the payloads refused by the
	// PER-FILE budget.
	rejectedTotal   int64
	rejectedPerFile int64
}

// newBudgetWriter creates a writer for the given policy.
func newBudgetWriter(b EvidenceBudget) *budgetWriter {
	return &budgetWriter{
		totalCap:   b.totalLimit(),
		perFileCap: b.fileLimit(),
	}
}

// String returns the accumulated body.
func (w *budgetWriter) String() string { return w.sb.String() }

// Used returns the cumulative PAYLOAD bytes written.
func (w *budgetWriter) Used() int64 { return w.used }

// RemainingCapacity returns the aggregate capacity still available.
//
// A negative value means the aggregate budget is UNLIMITED.
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W4): the
// remaining capacity is the single authority for aggregate admission.
func (w *budgetWriter) RemainingCapacity() int64 {
	if w.totalCap <= 0 {
		return -1
	}
	return w.totalCap - w.used
}

// RejectedTotal returns the number of payloads refused by the
// AGGREGATE budget.
func (w *budgetWriter) RejectedTotal() int64 { return w.rejectedTotal }

// RejectedPerFile returns the number of payloads refused by the
// PER-FILE budget.
func (w *budgetWriter) RejectedPerFile() int64 { return w.rejectedPerFile }

// Exhausted reports whether the aggregate payload capacity is FULLY
// CONSUMED.
//
// It does NOT report that a payload was refused: refusing an oversized
// payload leaves capacity behind, and a smaller payload may still be
// admitted (see W4).
func (w *budgetWriter) Exhausted() bool { return w.exhausted }

// beginFile resets the per-file payload counter.
func (w *budgetWriter) beginFile() { w.perFile = 0 }

// meta writes MANDATORY metadata. It is never suppressed by a budget
// and never counted against the payload budget.
func (w *budgetWriter) meta(s string) int {
	if s == "" {
		return 0
	}
	w.sb.WriteString(s)
	return len(s)
}

// metaBlock formats a block and writes it as MANDATORY metadata.
func (w *budgetWriter) metaBlock(format string, args ...interface{}) int {
	return w.meta(fmt.Sprintf(format, args...))
}

// canWritePayload reports whether a payload of `n` bytes fits the
// current per-file and aggregate budgets.
//
// The per-file budget and the aggregate budget are INDEPENDENT: a
// payload may fit the aggregate budget while exceeding the per-file
// budget, and vice versa.
func (w *budgetWriter) canWritePayload(n int) bool {
	_, blocked := w.payloadBlocker(n)
	return !blocked
}

// payloadBlocker reports WHICH budget blocks a payload of `n` bytes.
//
// The per-file budget and the aggregate budget are independent, so the
// blocker is reported separately: a per-file exhaustion is never
// described as an aggregate exhaustion, and vice versa.
func (w *budgetWriter) payloadBlocker(n int) (perFile bool, blocked bool) {
	if w.perFileCap > 0 && w.perFile+int64(n) > w.perFileCap {
		return true, true
	}
	if w.totalCap > 0 && w.used+int64(n) > w.totalCap {
		return false, true
	}
	return false, false
}

// admissionReason names the budget that blocks a payload of `n` bytes.
// The empty string means the payload is admissible.
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W4): this is
// the SINGLE admission authority. Both the per-file and the aggregate
// admission decision are taken here, against the REMAINING capacity,
// in the existing file order.
func (w *budgetWriter) admissionReason(n int) string {
	perFile, blocked := w.payloadBlocker(n)
	if !blocked {
		return ""
	}
	if perFile {
		return "PAYLOAD_BYTES_EXCEED_PER_FILE_BUDGET"
	}
	return "PAYLOAD_BYTES_EXCEED_TOTAL_BUDGET"
}

// payloadSuppressionReason names the budget that blocks a payload of
// `n` bytes. The empty string means the payload fits.
func (w *budgetWriter) payloadSuppressionReason(n int) string {
	perFile, blocked := w.payloadBlocker(n)
	if !blocked {
		return ""
	}
	if perFile {
		return "PAYLOAD_BYTES_EXCEED_PER_FILE_BUDGET"
	}
	return "PAYLOAD_BYTES_EXCEED_TOTAL_BUDGET"
}

// payload writes evidence PAYLOAD subject to the budgets. The payload is
// written in full or not at all.
//
// Returns whether the payload was published.
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W4): the
// admission decision is taken against the REMAINING aggregate capacity.
// Rejecting an oversized payload does NOT exhaust the capacity: a
// subsequent, smaller payload is still considered and may be admitted.
func (w *budgetWriter) payload(s string) bool {
	if s == "" {
		return true
	}
	perFile, blocked := w.payloadBlocker(len(s))
	if blocked {
		if perFile {
			w.rejectedPerFile++
		} else {
			w.rejectedTotal++
		}
		return false
	}
	w.sb.WriteString(s)
	w.used += int64(len(s))
	w.perFile += int64(len(s))
	if w.totalCap > 0 && w.used >= w.totalCap {
		w.exhausted = true
	}
	return true
}

// markExhausted records that the aggregate payload capacity is fully
// consumed, so no further payload is published.
func (w *budgetWriter) markExhausted() { w.exhausted = true }

// renderArtifactDisposition renders the identity disposition of a
// CONTENT-DRIVEN artifact class (digest self-output, recognised digest
// artifact, structural recursion).
//
// These dispositions are artifact IDENTITY policy, not evidence size
// policy: they remain in force regardless of the effective budget.
//
// The disposition is MANDATORY metadata and is therefore never
// suppressed by a budget.
func renderArtifactDisposition(w *budgetWriter, repoRoot, relPath string,
	class EvidenceClass, size int64) {
	switch class {
	case ClassBoundedSelfOutput:
		w.metaBlock(
			"\n=== %s ===\n"+
				"Classification: %s\n"+
				"Status: excluded (digest output path)\n"+
				"Bytes: %d\n"+
				"Reason: this path is the digest's own "+
				"output; its body is never embedded to "+
				"prevent recursive amplification.\n"+
				"WarningCode: %s\n",
			PathEscape(relPath), class, size,
			WarningCodeSelfOutput)
	case ClassBoundedRecursive:
		w.metaBlock(
			"\n=== %s ===\n"+
				"Classification: %s\n"+
				"Status: recognised Leamas digest artifact "+
				"with structural recursion\n"+
				"Bytes: %d\n"+
				"SHA256: %s\n"+
				"Body: suppressed (DIGEST_RECURSION)\n"+
				"WarningCode: %s\n"+
				"Note: the digest artifact's body "+
				"contains structural recursion (nested "+
				"contract markers or a self-diff). Its "+
				"body is intentionally suppressed to "+
				"bound output size.\n",
			PathEscape(relPath), class, size,
			sha256HexFile(filepath.Join(repoRoot, relPath)),
			WarningCodeDigestRecursion)
	case ClassBoundedDerivedDigest:
		w.metaBlock(
			"\n=== %s ===\n"+
				"Classification: %s\n"+
				"Status: recognised Leamas digest "+
				"artifact\n"+
				"Bytes: %d\n"+
				"SHA256: %s\n"+
				"Body: suppressed "+
				"(DERIVED_DIGEST_BODY_BOUNDED)\n"+
				"WarningCode: %s\n"+
				"Note: a previous generation of the "+
				"targeted digest was detected. Its body "+
				"is suppressed to bound output size; no "+
				"structural recursion was observed.\n",
			PathEscape(relPath), class, size,
			sha256HexFile(filepath.Join(repoRoot, relPath)),
			WarningCodeDerivedDigestBounded)
	default:
		w.metaBlock(
			"\n=== %s ===\n"+
				"Classification: %s\n"+
				"Bytes: %d\n",
			PathEscape(relPath), class, size)
	}
}

// classifyWorktreeFile classifies a file in the WORKING TREE.
//
// The classification is CONTENT-AWARE: a filename or a file size alone
// never classifies ordinary source text as a generated digest artifact.
// The size of the underlying blob is NEVER a suppression reason.
func classifyWorktreeFile(repoRoot, relPath, outputAbs string) (
	EvidenceClass, int64) {
	fullPath := filepath.Join(repoRoot, relPath)
	var size int64
	if info, err := os.Stat(fullPath); err == nil {
		size = info.Size()
	}
	prefix, body, _ := loadClassifierData(fullPath)
	return classifyFileEvidence(classifierInput{
		repoRoot:  repoRoot,
		relPath:   relPath,
		fullPath:  fullPath,
		size:      size,
		rawPrefix: prefix,
		outputAbs: outputAbs,
		bodyBytes: body,
	}), size
}
