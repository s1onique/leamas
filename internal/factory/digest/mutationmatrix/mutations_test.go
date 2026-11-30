// SPDX-License-Identifier: Apache-2.0

// Package mutationmatrix: mutations.go holds the mutation matrix of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W7).
//
// Every mutation is a textual edit of a REAL production file and is
// restored by the witness harness. No mutated production code is ever
// retained.
package mutationmatrix

// mutation is one controlled production mutation.
//
// The type exists ONLY in the test build: the mutation infrastructure
// is never part of the production surface.
type mutation struct {
	// id identifies the mutation in the qualification receipt.
	id string

	// file is the production file, relative to the repository root.
	file string

	// old is the exact production text that is replaced.
	old string

	// replacement is the mutated production text. It MUST be
	// syntactically valid, compilable Go code.
	replacement string

	// pkg is the package whose witness must detect the mutation.
	pkg string

	// witness is the NAME of the detecting witness. The selection is
	// anchored, so the witness is bound to this exact name.
	witness string
}

// mutations returns the production mutation matrix.
func mutations() []mutation {
	return []mutation{
		{
			id:   "restore-finite-aggregate-default",
			file: "internal/factory/digest/evidence_budget_policy.go",
			old: `func (b EvidenceBudget) totalLimit() int64 {
	if b.TotalUnlimited() {
		return UnlimitedBudgetBytes
	}
	return b.MaxTotalBytes
}`,
			replacement: `func (b EvidenceBudget) totalLimit() int64 {
	if b.TotalUnlimited() {
		return LegacyMaxTotalRenderBytes
	}
	return b.MaxTotalBytes
}`,
			pkg:     "internal/factory/digest",
			witness: "TestWitness_B01_AggregateExceeds256KiB_AllPatchesIncluded",
		},
		{
			id:   "restore-finite-per-file-default",
			file: "internal/factory/digest/evidence_budget_policy.go",
			old: `func (b EvidenceBudget) fileLimit() int64 {
	if b.FileUnlimited() {
		return UnlimitedBudgetBytes
	}
	return b.MaxFileBytes
}`,
			replacement: `func (b EvidenceBudget) fileLimit() int64 {
	if b.FileUnlimited() {
		return LegacyMaxPerFileBytes
	}
	return b.MaxFileBytes
}`,
			pkg:     "internal/factory/digest",
			witness: "TestWitness_B03_SinglePatchExceeds64KiB_FullPatchIncluded",
		},
		{
			id:   "restore-implicit-line-truncation",
			file: "internal/factory/digest/evidence_budget_render.go",
			old: `	w.sb.WriteString(s)
	w.used += int64(len(s))`,
			replacement: `	w.sb.WriteString(truncateLongLinesForMutation(s))
	w.used += int64(len(s))`,
			pkg:     "internal/factory/digest",
			witness: "TestWitness_B06_LongPhysicalLine_Preserved",
		},
		{
			id:   "route-mandatory-metadata-through-payload-admission",
			file: "internal/factory/digest/evidence_budget_render.go",
			old: `	w.sb.WriteString(s)
	return len(s)
}`,
			replacement: `	if !w.payload(s) {
		return 0
	}
	return len(s)
}`,
			pkg:     "internal/factory/digest",
			witness: "TestWitness_B16_ThousandsOfFiles_CompleteInventoryRetained",
		},
		{
			// CORRECTION-01 (W2): the replacement is SYNTACTICALLY
			// VALID and COMPILABLE Go code. The predecessor replaced
			// only the function HEADER, which left the original body
			// dangling and produced a source that did not compile.
			// A non-compiling mutation is NOT a mutation detection.
			id:   "disable-artifact-recognition",
			file: "internal/factory/digest/evidence_budget.go",
			old: `func isLeamasDigestArtifactContent(prefix string) bool {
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
}`,
			replacement: `func isLeamasDigestArtifactContent(prefix string) bool {
	_ = prefix
	return false
}`,
			pkg:     "internal/factory/digest",
			witness: "TestWitness_B18_GeneratedDigestLargerThan4MiB_BodyExcluded",
		},
		{
			id:   "ignore-explicit-finite-budget",
			file: "internal/factory/digest/evidence_budget_render.go",
			old: `	if w.totalCap > 0 && w.used+int64(n) > w.totalCap {
		return false, true
	}`,
			replacement: `	if false && w.totalCap > 0 && w.used+int64(n) > w.totalCap {
		return false, true
	}`,
			pkg:     "internal/factory/digest",
			witness: "TestWitness_B07_Explicit256KiBAggregate_TruthfulSuppression",
		},
		{
			id:   "restore-erroneous-argument-cursor-advancement",
			file: "cmd/leamas/factory_digest.go",
			old: `	return value, 1, nil
}`,
			replacement: `	return value, 2, nil
}`,
			pkg:     "cmd/leamas",
			witness: "TestDigestCLICursor_SpaceSeparatedBudgetFlagsDoNotSkipArguments",
		},
		{
			id:   "treat-acquisition-failure-as-successful-evidence",
			file: "internal/factory/digest/evidence_acquisition.go",
			old: `	info, err := ops.Stat(path)
	if err != nil {
		return AcquisitionResult{
			Disposition: AcquisitionFileUnavailable,`,
			replacement: `	info, err := ops.Stat(path)
	if err != nil {
		return AcquisitionResult{
			Disposition: AcquisitionTextAcquired,`,
			pkg:     "internal/factory/digest",
			witness: "TestW2_UntrackedFileDisappearsBetweenEnumerationAndAcquisition",
		},
		{
			id:   "omit-per-file-rejection-from-summary",
			file: "internal/factory/digest/evidence_omission.go",
			old: `func (l *omissionLedger) recordPerFileRejection(path string) {
	l.perFile = append(l.perFile, path)
}`,
			replacement: `func (l *omissionLedger) recordPerFileRejection(path string) {
}`,
			pkg:     "internal/factory/digest",
			witness: "TestW3_TwelveFilesRejectedByPerFileBudgetAreReported",
		},
		{
			// CORRECTION-02 (W1): the predecessor renderer
			// DOUBLE-CHARGED every acquired file: it subtracted the
			// collector's ESTIMATED aggregate from the acquisition
			// allowance and then charged the ACTUAL acquired bytes
			// again. The mutation restores the double-charge
			// initialisation, so the O01 witness MUST fail.
			//
			// The mutation is the NON-VACUITY witness of the overlay
			// accounting correction.
			id:          "restore-overlay-double-charge-initialisation",
			file:        "internal/factory/digest/evidence_overlay_render.go",
			old:         `			remaining := MaxEvidenceAggregateBytes`,
			replacement: `			remaining := MaxEvidenceAggregateBytes - overlay.Aggregated`,
			pkg:         "internal/factory/digest",
			witness:     "TestW1_O01_SixUnchangedOneMiBFilesAreAllPublished",
		},
	}
}
