// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget_render_range.go is the range-mode
// half of the evidence budget renderer.
//
// # ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01
//
// PATCH BUDGET AUTHORITY (ACT-LEAMAS-RANGE-PATCH-BUDGET-AUTHORITY-01)
//
// The per-file evidence budget applies to the ACTUAL UNIFIED PATCH,
// never to the size of the underlying source blob. The blob size is
// retained as metadata (BlobSize) but NEVER decides inclusion.
//
// THE CORRECTION (ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01)
//
// The historical policy installed a HARD-CODED 256 KiB aggregate
// ceiling, a 64 KiB per-file ceiling, a 4 KiB per-line ceiling and a
// 1 MiB blob-size gate. Those ceilings suppressed legitimate
// ordinary source-code evidence.
//
// The corrected policy:
//
//   - the DEFAULT budget is UNLIMITED, so every eligible patch is
//     published in FULL;
//   - an EXPLICIT finite budget, when requested, suppresses payload
//     and the suppression is disclosed;
//   - MANDATORY metadata (inventory, identity, completeness, omission)
//     is never suppressed, so the changed-file inventory is conserved.
//
// The artifact-exclusion policy (digest self-output, recognised digest
// artifact, structural recursion) is IDENTITY policy and remains in
// force regardless of the effective budget.
//
// The companion files are:
//   - evidence_budget_policy.go                   (the policy authority)
//   - evidence_budget_render.go                   (budgetWriter)
//   - evidence_budget_render_range_disposition.go (dispositions)
package digest

import (
	"os"
	"path/filepath"
)

// renderRangeFileEvidenceBoundedWithRunner renders the range-mode file
// evidence under the given budget policy.
func renderRangeFileEvidenceBoundedWithRunner(
	runner gitRunner, repoRoot string, files []RangeFile,
	rangeSpec string, outputAbs string, budget EvidenceBudget,
) string {
	w := newBudgetWriter(budget)

	w.meta(RenderEvidenceBudgetPolicy(budget))
	w.meta("## Changed files\n")
	if len(files) == 0 {
		w.meta("No changed files found in range.\n")
	} else {
		for _, f := range files {
			w.metaBlock("%s  [%s]\n", PathEscape(f.Path), f.Status)
		}
	}
	w.meta("\n")

	w.meta("## Diffs\n")
	if len(files) == 0 {
		w.meta("No diffs to show.\n")
		return w.String()
	}

	rangeMaxBytes := computeRangeMaxBytes(runner, repoRoot,
		files, rangeSpec)
	left, right, _ := resolveRangeEndpoints(runner, repoRoot, rangeSpec)

	// The comparison endpoints are resolved ONCE for the whole range
	// and are the single authority for both the generated patches and
	// the published retrieval commands.
	immutableBase, immutableHead, _, _, dotDot :=
		resolvePatchEndpoints(runner, repoRoot, rangeSpec, left, right)

	if immutableBase != "" && immutableHead != "" {
		w.metaBlock("RangeRetrievalPath: %s\n",
			formatRangeRetrieval(immutableBase, immutableHead, dotDot))
	} else {
		w.metaBlock(
			"RangeRetrievalPath: unavailable\n"+
				"RangeRetrievalUnavailableReason: %s\n",
			WarningCodeComparisonEndpointsUnavailable)
	}

	// Batch-lookup the range blob OIDs in one Git process, and batch the
	// HISTORICAL classification of both endpoints.
	refs := make([]string, 0, 2*len(files))
	histPaths := make([]string, 0, len(files))
	baseHistPaths := make([]string, 0, len(files))
	for _, f := range files {
		refs = append(refs, left+":"+rangeBaseIdentityPath(f))
		refs = append(refs, right+":"+f.Path)
		histPaths = append(histPaths, f.Path)
		baseHistPaths = append(baseHistPaths, rangeBaseIdentityPath(f))
	}
	rangeBlobOIDMap := rangeBlobOIDsBatch(runner, repoRoot, refs)
	historicalClassifier := loadHistoricalClassifierDataBatch(
		runner, repoRoot, immutableHead, histPaths)
	baseHistoricalClassifier := loadHistoricalClassifierDataBatch(
		runner, repoRoot, immutableBase, baseHistPaths)

	ledger := newOmissionLedger()
	for _, f := range files {
		// CORRECTION-01 (W4): the DISCOVERED identity is recorded
		// before its terminal disposition is decided, so the
		// accounting relationship is exact.
		ledger.recordDiscovered(f.Path)
		w.beginFile()

		fullPath := filepath.Join(repoRoot, f.Path)
		var worktreeSize int64
		if info, err := os.Stat(fullPath); err == nil {
			worktreeSize = info.Size()
		}

		// BlobSize is METADATA ONLY: it never decides whether the
		// unified patch is included.
		blobSize := worktreeSize
		if rs, ok := rangeMaxBytes[f.Path]; ok && rs > blobSize {
			blobSize = rs
		}

		hist := historicalClassifier[f.Path]
		baseHist := baseHistoricalClassifier[rangeBaseIdentityPath(f)]

		class, evidenceSource, historicalEvidenceAvailable :=
			classifyHistoricalRangeFile(repoRoot, f, fullPath, blobSize,
				outputAbs, hist, baseHist)

		if !historicalEvidenceAvailable {
			class = ClassHistoricalEvidenceUnavailable
		}

		// Content-driven dispositions (digest self-output, recognised
		// digest artifact, structural recursion) are decided BEFORE
		// patch generation: they describe the artifact's identity, not
		// its size.
		if class == ClassBoundedSelfOutput ||
			class == ClassBoundedRecursive ||
			class == ClassBoundedDerivedDigest {
			renderRangeIdentityDisposition(w, repoRoot, f,
				class, blobSize, rangeBlobOIDMap, left, right,
				evidenceSource)
			ledger.recordExclusion(f.Path)
			continue
		}

		// The ACTUAL unified patch is produced by the CANONICAL
		// PatchSpec, the very same specification whose serialization is
		// published as the retrieval path.
		spec := newPatchSpec(immutableBase, immutableHead,
			"", "", dotDot, f)

		// A `git diff` WITHOUT comparison endpoints does not fail: it
		// compares the mutable WORKTREE against the index and exits 0.
		// Such a "successful" comparison is against the WRONG
		// authority, so it is refused and reported as unavailable.
		if !spec.HasComparison() {
			renderRangeEndpointUnavailableDisposition(w, f)
			// CORRECTION-01 (W4): the unavailable disposition MUST
			// be recorded in the omission ledger. The predecessor
			// bypassed the ledger on this terminal branch, so the
			// file identity was discovered but never accounted for.
			ledger.recordUnavailable(f.Path)
			continue
		}

		patch, patchErr := runner.Run(repoRoot, spec.Args())
		patchBytes := len(patch)

		if patchErr != nil {
			// A diff ERROR is not a budget disposition. Report the
			// failure honestly and never fall back to an empty-tree
			// comparison.
			w.metaBlock("\n=== %s ===\n", PathEscape(f.Path))
			w.metaBlock("Status: %s\n\n", f.Status)
			w.metaBlock("(range diff unavailable: %v)\n", patchErr)
			w.meta("EvidenceCompleteness: UNAVAILABLE\n")
			w.metaBlock("AcquisitionDisposition: %s\n",
				AcquisitionReadFailed)
			ledger.recordUnavailable(f.Path)
			continue
		}

		// The per-file budget applies to the ACTUAL patch bytes.
		//
		// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W4):
		// the admission decision is taken by the SINGLE authority
		// (budgetWriter.admissionReason), not by an independent
		// comparison in this renderer.
		if w.admissionReason(patchBytes) ==
			"PAYLOAD_BYTES_EXCEED_PER_FILE_BUDGET" {
			renderRangeIncompleteDisposition(w, f, blobSize,
				patchBytes, rangeBlobOIDMap, left, right, spec)
			ledger.recordPerFileRejection(f.Path)
			continue
		}

		w.metaBlock("\n=== %s ===\n", PathEscape(f.Path))
		w.metaBlock("Status: %s\n\n", f.Status)
		w.metaBlock("PatchBytes: %d\n", patchBytes)
		w.metaBlock("BlobSize: %d\n", blobSize)

		// The historical endpoint identities are MANDATORY metadata.
		// They are published for EVERY file, whether or not its patch
		// fits the budget, so the historical identity authority is
		// conserved under any evidence policy.
		baseRes := rangeBlobOIDMap[left+":"+rangeBaseIdentityPath(f)]
		headRes := rangeBlobOIDMap[right+":"+f.Path]
		w.metaBlock(
			"RangeBaseBlobOID: %s\n"+
				"RangeBaseBlobStatus: %s\n"+
				"RangeHeadBlobOID: %s\n"+
				"RangeHeadBlobStatus: %s\n",
			baseRes.OID, baseRes.Status.String(),
			headRes.OID, headRes.Status.String())

		if !historicalEvidenceAvailable {
			w.metaBlock(
				"Classification: %s\n"+
					"WarningCode: %s\n"+
					"HistoricalEvidenceSource: NONE\n"+
					"Note: the historical blob of this file could "+
					"not be recovered at either endpoint of the "+
					"range. The current working tree was NOT "+
					"used as a substitute, because mutable state "+
					"cannot be the classification authority of "+
					"an immutable historical range.\n",
				ClassHistoricalEvidenceUnavailable,
				WarningCodeHistoricalEvidenceUnavailable)
		} else if evidenceSource == "BASE" {
			w.metaBlock("HistoricalEvidenceSource: %s\n", evidenceSource)
		}

		if patch == "" {
			w.meta("(no diff available)\n")
			w.meta("EvidenceCompleteness: COMPLETE\n")
			ledger.recordComplete(f.Path)
			continue
		}

		if !w.payload(patch) {
			// The payload did not fit the effective aggregate budget.
			// The identity and the omission reason are still
			// published: the budget never loses the inventory.
			reason := w.admissionReason(len(patch))
			if reason == "PAYLOAD_BYTES_EXCEED_PER_FILE_BUDGET" {
				ledger.recordPerFileRejection(f.Path)
			} else {
				ledger.recordAggregateRejection(f.Path)
			}
			w.metaBlock(
				"EvidenceCompleteness: INCOMPLETE\n"+
					"SuppressionReason: %s\n",
				reason)
			continue
		}
		w.meta("EvidenceCompleteness: COMPLETE\n")
		ledger.recordComplete(f.Path)
	}

	emitOmissionSummary(w, ledger)
	return w.String()
}
