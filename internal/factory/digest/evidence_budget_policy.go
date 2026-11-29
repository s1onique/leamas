// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget_policy.go is the SINGLE authority for
// the size limits applied to rendered digest evidence.
//
// # ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01
//
// The predecessor ACT installed a hardcoded aggregate ceiling (256 KiB),
// a hardcoded per-file ceiling (64 KiB), a hardcoded per-line ceiling
// (4 KiB) and a hardcoded blob-size gate (1 MiB). Those ceilings
// suppressed LEGITIMATE ordinary source-code evidence and made Leamas
// unusable for reviewing substantial implementation changes.
//
// This file establishes the corrected policy:
//
//	DEFAULT_AGGREGATE_BUDGET   = UNLIMITED
//	DEFAULT_PER_FILE_BUDGET    = UNLIMITED
//	DEFAULT_TEXT_TRUNCATION    = DISABLED
//
// EVIDENCE_SIZE_POLICY != ARTIFACT_IDENTITY_POLICY: a size budget may
// suppress PAYLOAD, but it may never classify an ordinary source file as
// a generated digest artifact.
//
// The zero value of EvidenceBudget means UNLIMITED. A positive value is
// an explicit finite budget in bytes. A negative value is an invalid
// configuration and is rejected before any evidence is generated.
package digest

import (
	"fmt"
	"strconv"
)

// EvidenceBudget is the single typed evidence budget policy.
//
// Semantics of each field:
//
//	zero     -> unlimited
//	positive -> explicit finite budget in bytes
//	negative -> invalid configuration
//
// The zero value therefore represents unlimited evidence, and the
// DEFAULT production policy contains no finite aggregate or per-file
// publication limit.
type EvidenceBudget struct {
	// MaxTotalBytes is the aggregate budget for rendered evidence
	// PAYLOAD bytes. Zero means unlimited.
	MaxTotalBytes int64

	// MaxFileBytes is the per-file budget for rendered evidence
	// PAYLOAD bytes. Zero means unlimited.
	MaxFileBytes int64
}

// UnlimitedBudgetBytes is the sentinel that denotes an unlimited
// budget. It is NOT a ceiling: it is the absence of a ceiling.
const UnlimitedBudgetBytes int64 = 0

// Legacy budget presets.
//
// These values are the HISTORICAL ceilings of the predecessor ACT. They
// are retained as named constants so the migrated regression tests can
// request an EXPLICIT finite budget without inventing new magic
// numbers. They are NEVER a default.
//
//	LegacyMaxTotalRenderBytes = 256 KiB (historical aggregate ceiling)
//	LegacyMaxPerFileBytes     =  64 KiB (historical per-file ceiling)
//	LegacyMaxPerLineBytes     =   4 KiB (historical per-line ceiling)
const (
	LegacyMaxTotalRenderBytes int64 = 256 * 1024
	LegacyMaxPerFileBytes     int64 = 64 * 1024
	LegacyMaxPerLineBytes     int64 = 4 * 1024
	// LegacyMaxFileSizeForFull is the historical 1 MiB blob-size gate.
	// It is retained so the migrated regression tests can request the
	// historical behaviour explicitly. It is NEVER a default.
	LegacyMaxFileSizeForFull int64 = 1024 * 1024
)

// DefaultEvidenceBudget returns the DEFAULT production policy.
//
// The default is UNLIMITED: evidence publication is not restricted by
// size unless the caller explicitly asks for a finite budget.
func DefaultEvidenceBudget() EvidenceBudget {
	return EvidenceBudget{
		MaxTotalBytes: UnlimitedBudgetBytes,
		MaxFileBytes:  UnlimitedBudgetBytes,
	}
}

// Validate reports whether the budget is a usable configuration.
//
// A negative budget is invalid: it has no meaningful interpretation and
// MUST be rejected before evidence generation starts.
func (b EvidenceBudget) Validate() error {
	if b.MaxTotalBytes < 0 {
		return fmt.Errorf(
			"invalid evidence budget: max total bytes must not be negative (got %d)",
			b.MaxTotalBytes)
	}
	if b.MaxFileBytes < 0 {
		return fmt.Errorf(
			"invalid evidence budget: max file bytes must not be negative (got %d)",
			b.MaxFileBytes)
	}
	return nil
}

// TotalUnlimited reports whether the aggregate budget is unlimited.
func (b EvidenceBudget) TotalUnlimited() bool {
	return b.MaxTotalBytes == UnlimitedBudgetBytes
}

// FileUnlimited reports whether the per-file budget is unlimited.
func (b EvidenceBudget) FileUnlimited() bool {
	return b.MaxFileBytes == UnlimitedBudgetBytes
}

// totalLimit returns the aggregate payload ceiling, or zero when the
// aggregate budget is unlimited.
func (b EvidenceBudget) totalLimit() int64 {
	if b.TotalUnlimited() {
		return UnlimitedBudgetBytes
	}
	return b.MaxTotalBytes
}

// fileLimit returns the per-file payload ceiling, or zero when the
// per-file budget is unlimited.
func (b EvidenceBudget) fileLimit() int64 {
	if b.FileUnlimited() {
		return UnlimitedBudgetBytes
	}
	return b.MaxFileBytes
}

// RenderEvidenceBudgetPolicy renders the EFFECTIVE evidence policy in
// the digest, using the existing contract conventions.
//
// The rendered policy states the CONFIGURED limits. It never conflates a
// configured limit with the MEASURED evidence size.
func RenderEvidenceBudgetPolicy(b EvidenceBudget) string {
	sb := "## Evidence budget policy\n"
	sb += "EvidenceBudgetPolicy:\n"
	sb += "  MaxTotalBytes: " + budgetLimitLabel(b.MaxTotalBytes) + "\n"
	sb += "  MaxFileBytes: " + budgetLimitLabel(b.MaxFileBytes) + "\n"
	return sb
}

// budgetLimitLabel renders a single budget limit. Zero renders as
// UNLIMITED; a positive value renders as its decimal byte count.
func budgetLimitLabel(v int64) string {
	if v == UnlimitedBudgetBytes {
		return "UNLIMITED"
	}
	return strconv.FormatInt(v, 10)
}

// ParseBudgetBytes parses an explicit evidence budget byte count.
//
// The value MUST be a non-negative decimal integer. A negative value,
// a malformed value and an overflowing value are all REJECTED.
//
// This is the SINGLE parsing authority for the budget flags, so the
// CLI and the library cannot disagree about what a budget value means.
func ParseBudgetBytes(raw string) (int64, error) {
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf(
			"invalid evidence budget value %q: must be a non-negative "+
				"integer number of bytes", raw)
	}
	if value < 0 {
		return 0, fmt.Errorf(
			"invalid evidence budget value %q: must not be negative "+
				"(0 means unlimited)", raw)
	}
	return value, nil
}
