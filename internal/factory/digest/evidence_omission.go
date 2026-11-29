// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_omission.go owns the CANONICAL omission
// accounting of the digest evidence renderer.
//
// # ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W3)
//
// The predecessor collected omissions AD HOC: the range renderer kept
// its own `omitted []string` slice (which only ever received
// AGGREGATE rejections) and the dirty/staged renderer kept NO omission
// accounting at all. A file rejected by the PER-FILE budget was
// therefore never counted, and the dirty/staged modes published no
// omission record whatsoever.
//
// This file introduces ONE ledger, derived from the ACTUAL evidence
// dispositions, and ONE canonical summary renderer used by EVERY
// supported digest mode.
//
// The ledger distinguishes:
//
//	AGGREGATE_BUDGET_REJECTION  the payload did not fit the aggregate budget
//	PER_FILE_BUDGET_REJECTION   the payload did not fit the per-file budget
//	ARTIFACT_EXCLUSION          excluded by the artifact identity policy
//	BINARY_DISPOSITION          the file is binary; no textual body exists
//	UNAVAILABLE_EVIDENCE        the evidence could not be acquired
//	COMPLETE                    published in full
//
// Artifact exclusions and acquisition failures are NEVER counted as
// budget rejections.
//
// Field semantics (contract-v3 compatibility):
//
//	EVIDENCE_TRUNCATED / omitted_files / omitted_paths
//	    the TOTAL budget-omission summary (aggregate + per-file)
//	total_budget_omitted_files / total_budget_omitted_paths
//	    the separately named TOTAL budget-omission summary
//	aggregate_omitted_files / aggregate_omitted_paths
//	    the AGGREGATE-only summary (the predecessor's meaning)
//	reason
//	    TOTAL_RENDER_BUDGET when the aggregate budget caused a rejection,
//	    PER_FILE_RENDER_BUDGET when only the per-file budget did
package digest

import (
	"sort"
	"strings"
)

// omissionLedger records the evidence disposition of every eligible
// file. It is the single source of the omission summary.
type omissionLedger struct {
	aggregate   []string
	perFile     []string
	excluded    []string
	binary      []string
	unavailable []string
	complete    []string
}

// newOmissionLedger returns an empty ledger.
func newOmissionLedger() *omissionLedger { return &omissionLedger{} }

// recordAggregateRejection records a payload rejected by the AGGREGATE
// budget.
func (l *omissionLedger) recordAggregateRejection(path string) {
	l.aggregate = append(l.aggregate, path)
}

// recordPerFileRejection records a payload rejected by the PER-FILE
// budget.
func (l *omissionLedger) recordPerFileRejection(path string) {
	l.perFile = append(l.perFile, path)
}

// recordExclusion records a content-driven artifact exclusion.
func (l *omissionLedger) recordExclusion(path string) {
	l.excluded = append(l.excluded, path)
}

// recordBinary records a binary disposition.
func (l *omissionLedger) recordBinary(path string) {
	l.binary = append(l.binary, path)
}

// recordUnavailable records an acquisition failure.
func (l *omissionLedger) recordUnavailable(path string) {
	l.unavailable = append(l.unavailable, path)
}

// recordComplete records a fully published eligible payload.
func (l *omissionLedger) recordComplete(path string) {
	l.complete = append(l.complete, path)
}

// budgetOmitted returns the TOTAL budget-rejected paths: the aggregate
// rejections and the per-file rejections.
func (l *omissionLedger) budgetOmitted() []string {
	out := make([]string, 0, len(l.aggregate)+len(l.perFile))
	out = append(out, l.aggregate...)
	out = append(out, l.perFile...)
	sort.Strings(out)
	return out
}

// emitOmissionSummary writes the canonical omission summary.
//
// The summary is MANDATORY metadata: it is never suppressed, so the
// disclosure survives the exhaustion that caused it.
//
// The summary is emitted whenever ANY omission exists, in every
// supported digest mode. A digest with no omission publishes no
// omission section at all.
func emitOmissionSummary(w *budgetWriter, l *omissionLedger) {
	if l == nil {
		return
	}
	total := l.budgetOmitted()
	if len(total) == 0 && len(l.excluded) == 0 &&
		len(l.unavailable) == 0 && len(l.binary) == 0 {
		return
	}
	w.meta("---\n")
	w.meta("## File Evidence Omission\n")
	w.metaBlock("EVIDENCE_TRUNCATED=%t\n", len(total) > 0)
	w.metaBlock("omitted_files=%d\n", len(total))
	w.metaBlock("reason=%s\n", omissionReason(l))
	w.meta("omitted_paths:\n")
	for _, p := range total {
		w.metaBlock("  - %s\n", PathEscape(p))
	}
	// The separately named TOTAL budget-omission summary.
	w.metaBlock("total_budget_omitted_files=%d\n", len(total))
	w.meta("total_budget_omitted_paths:\n")
	for _, p := range total {
		w.metaBlock("  - %s\n", PathEscape(p))
	}
	// The AGGREGATE-only summary preserves the predecessor meaning of
	// the aggregate omission record.
	w.metaBlock("aggregate_omitted_files=%d\n", len(l.aggregate))
	w.meta("aggregate_omitted_paths:\n")
	for _, p := range l.aggregate {
		w.metaBlock("  - %s\n", PathEscape(p))
	}
	w.metaBlock("per_file_omitted_files=%d\n", len(l.perFile))
	w.meta("per_file_omitted_paths:\n")
	for _, p := range l.perFile {
		w.metaBlock("  - %s\n", PathEscape(p))
	}
	w.metaBlock("excluded_artifact_files=%d\n", len(l.excluded))
	w.meta("excluded_artifact_paths:\n")
	for _, p := range l.excluded {
		w.metaBlock("  - %s\n", PathEscape(p))
	}
	w.metaBlock("unavailable_evidence_files=%d\n", len(l.unavailable))
	w.meta("unavailable_evidence_paths:\n")
	for _, p := range l.unavailable {
		w.metaBlock("  - %s\n", PathEscape(p))
	}
	w.metaBlock("binary_evidence_files=%d\n", len(l.binary))
	w.meta("binary_evidence_paths:\n")
	for _, p := range l.binary {
		w.metaBlock("  - %s\n", PathEscape(p))
	}
	w.metaBlock("complete_evidence_files=%d\n", len(l.complete))
}

// omissionReason names the budget that caused the budget rejections.
//
// The AGGREGATE reason is preserved exactly (TOTAL_RENDER_BUDGET) so
// the predecessor's aggregate-only meaning is not redefined.
func omissionReason(l *omissionLedger) string {
	switch {
	case len(l.aggregate) > 0 && len(l.perFile) > 0:
		return "MIXED_RENDER_BUDGET"
	case len(l.aggregate) > 0:
		return "TOTAL_RENDER_BUDGET"
	case len(l.perFile) > 0:
		return "PER_FILE_RENDER_BUDGET"
	}
	return "NONE"
}

// omissionLedgerPaths renders the ledger as a deterministic, sorted
// summary of its categories. It exists for the production-path
// witnesses that must compare normalized evidence sections.
func omissionLedgerPaths(l *omissionLedger) string {
	if l == nil {
		return ""
	}
	var sb strings.Builder
	for _, p := range l.aggregate {
		sb.WriteString("aggregate\t" + p + "\n")
	}
	for _, p := range l.perFile {
		sb.WriteString("per_file\t" + p + "\n")
	}
	for _, p := range l.excluded {
		sb.WriteString("excluded\t" + p + "\n")
	}
	for _, p := range l.unavailable {
		sb.WriteString("unavailable\t" + p + "\n")
	}
	for _, p := range l.binary {
		sb.WriteString("binary\t" + p + "\n")
	}
	for _, p := range l.complete {
		sb.WriteString("complete\t" + p + "\n")
	}
	return sb.String()
}
