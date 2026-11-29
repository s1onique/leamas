// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget_render_render.go contains the
// dirty/staged file-evidence renderer.
//
// # ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01
//
// The renderer separates MANDATORY METADATA from EVIDENCE PAYLOAD:
//
//   - the changed-file INVENTORY, the per-file identity blocks, the
//     completeness dispositions and the omission record are metadata.
//     They are NEVER suppressed by a budget, so the inventory is
//     conserved even when the payload budget is exhausted;
//   - the patch bodies and the untracked file contents are PAYLOAD.
//     They are counted against the effective budget.
//
// Ordinary textual evidence is NEVER suppressed by size alone: a large
// file, a long physical line or a large underlying blob does not make
// the evidence ineligible. Only an EXPLICIT finite budget suppresses
// payload, and the suppression is disclosed.
//
// The companion files are:
//   - evidence_budget_policy.go     (the EvidenceBudget policy authority)
//   - evidence_budget_render.go     (budgetWriter, artifact dispositions)
package digest

import (
	"fmt"
	"path/filepath"
	"strings"
)

// renderChangedFilesAndDiffsBounded renders the changed-file inventory
// and the diff evidence for the dirty/staged modes under the given
// budget policy.
func renderChangedFilesAndDiffsBounded(
	repoRoot string, files []ChangedFile, outputAbs string,
	budget EvidenceBudget,
) string {
	w := newBudgetWriter(budget)
	ledger := newOmissionLedger()

	w.meta(RenderEvidenceBudgetPolicy(budget))
	w.meta("## Changed files\n")
	if len(files) == 0 {
		w.meta("No changed files found.\n")
	} else {
		for _, f := range files {
			w.meta(changedFileInventoryLine(f))
		}
	}
	w.meta("\n")

	w.meta("## Diffs\n")
	if len(files) == 0 {
		w.meta("No diffs to show.\n")
		emitOmissionSummary(w, ledger)
		return w.String()
	}

	for _, f := range files {
		// CORRECTION-01 (W4): the DISCOVERED identity is recorded
		// before its terminal disposition is decided, so the
		// accounting relationship is exact.
		ledger.recordDiscovered(f.Path)
		w.beginFile()

		class, size := classifyWorktreeFile(repoRoot, f.Path, outputAbs)
		if class != ClassNormal {
			// Artifact IDENTITY policy: the body is excluded
			// regardless of the effective budget.
			renderArtifactDisposition(w, repoRoot, f.Path, class, size)
			ledger.recordExclusion(f.Path)
			continue
		}

		w.metaBlock("\n=== %s ===\n", PathEscape(f.Path))
		if f.Tracked {
			stagedStr := "yes"
			if !f.StagedPresent {
				stagedStr = "no"
			}
			unstagedStr := "yes"
			if !f.UnstagedPresent {
				unstagedStr = "no"
			}
			w.metaBlock("Metadata: tracked, staged present: "+
				"%s, unstaged present: %s\n",
				stagedStr, unstagedStr)
		} else {
			w.meta("Metadata: untracked, staged present: no, " +
				"unstaged present: yes\n")
		}
		w.meta("\n")

		acq := dirtyStagedAcquisition(repoRoot, f)

		// CORRECTION-01 (W3): the ACQUISITION of a comparison and the
		// PUBLICATION of the file's payload are SEPARATE authorities.
		//
		// The admission decision is taken FIRST, so the per-comparison
		// status can name the truth:
		//
		//	COMPLETE               acquired AND published
		//	ACQUIRED_NOT_PUBLISHED  acquired, but the payload was
		//	                       suppressed by an explicit budget
		//	UNAVAILABLE             the comparison could not be
		//	                       acquired
		//
		// A comparison that was successfully acquired but NOT published
		// is therefore NEVER described as completely published
		// evidence.
		reason := ""
		if !acq.failed && acq.payload != "" {
			reason = w.admissionReason(len(acq.payload))
		}
		published := !acq.failed && acq.payload != "" && reason == ""

		for _, c := range acq.comparisons {
			w.metaBlock("%sEvidence: %s\n", c.label,
				comparisonPublicationStatus(c, published))
		}
		if acq.failed {
			// An acquisition failure is NEVER published as
			// COMPLETE. The file is explicitly UNAVAILABLE and
			// the diagnostic names the failed comparison.
			w.metaBlock("EvidenceCompleteness: UNAVAILABLE\n"+
				"AcquisitionDisposition: %s\n"+
				"AcquisitionDiagnostic: %s\n",
				acq.disposition, acq.diagnostic)
			ledger.recordUnavailable(f.Path)
			continue
		}
		if acq.payload == "" {
			w.meta("(no diff available)\n")
			w.meta("EvidenceCompleteness: COMPLETE\n")
			ledger.recordComplete(f.Path)
			continue
		}
		if reason != "" {
			// The payload did not fit the effective budget. The
			// evidence is suppressed EXPLICITLY and truthfully; no
			// partial body is published.
			w.metaBlock(
				"EvidenceCompleteness: INCOMPLETE\n"+
					"SuppressionReason: %s\n",
				reason)
			if reason == "PAYLOAD_BYTES_EXCEED_PER_FILE_BUDGET" {
				ledger.recordPerFileRejection(f.Path)
			} else {
				ledger.recordAggregateRejection(f.Path)
			}
			continue
		}
		if !w.payload(acq.payload) {
			// The admission decision was taken against the same
			// remaining capacity, so this branch is a defensive
			// double check. The rejection reason is named exactly.
			blocked := w.admissionReason(len(acq.payload))
			w.metaBlock(
				"EvidenceCompleteness: INCOMPLETE\n"+
					"SuppressionReason: %s\n",
				blocked)
			if blocked == "PAYLOAD_BYTES_EXCEED_PER_FILE_BUDGET" {
				ledger.recordPerFileRejection(f.Path)
			} else {
				ledger.recordAggregateRejection(f.Path)
			}
			continue
		}
		if acq.binary {
			// The binary disposition is an ANNOTATION of the
			// complete textual disposition, not an additional
			// terminal disposition: the accounting is explicitly
			// non-additive (see evidence_omission.go).
			ledger.recordBinary(f.Path)
		}
		w.meta("EvidenceCompleteness: COMPLETE\n")
		ledger.recordComplete(f.Path)
	}

	emitOmissionSummary(w, ledger)
	return w.String()
}

// changedFileInventoryLine renders one changed-file inventory record.
//
// The inventory is MANDATORY metadata: it names every discovered
// changed file exactly once, with its change status.
func changedFileInventoryLine(f ChangedFile) string {
	kindStr := string(f.Kind)
	if f.Untracked {
		kindStr = StatusUntracked
	}
	escapedPath := PathEscape(f.Path)
	if f.Tracked {
		stagedStr := "no"
		if f.StagedPresent {
			stagedStr = "yes"
		}
		unstagedStr := "no"
		if f.UnstagedPresent {
			unstagedStr = "yes"
		}
		if f.OldPath != "" && f.OldPath != f.Path {
			return fmt.Sprintf(
				"%s  [tracked, kind: %s, staged present: %s, "+
					"unstaged present: %s, old path: %s]\n",
				escapedPath, kindStr, stagedStr, unstagedStr,
				PathEscape(f.OldPath))
		}
		return fmt.Sprintf(
			"%s  [tracked, kind: %s, staged present: %s, "+
				"unstaged present: %s]\n",
			escapedPath, kindStr, stagedStr, unstagedStr)
	}
	return fmt.Sprintf(
		"%s  [untracked, staged present: no, unstaged present: yes]\n",
		escapedPath)
}

// comparisonAcquisition is the acquisition result of ONE comparison
// (the staged side or the unstaged side) of a tracked file.
type comparisonAcquisition struct {
	// label is the rendered label of the comparison.
	label string

	// status is the rendered status of the comparison.
	status string

	// payload is the acquired body of the comparison (empty when the
	// comparison produced no diff).
	payload string

	// failed is true when the comparison could not be acquired.
	failed bool

	// disposition is the explicit acquisition disposition.
	disposition AcquisitionDisposition

	// diagnostic explains a failure truthfully.
	diagnostic string
}

// fileAcquisition is the aggregated acquisition result of ONE file.
type fileAcquisition struct {
	// payload is the acquired body of the file.
	payload string

	// comparisons are the per-comparison acquisition results.
	comparisons []comparisonAcquisition

	// failed is true when AT LEAST ONE comparison could not be
	// acquired. A partial acquisition is never reported as COMPLETE.
	failed bool

	// binary is true when the acquired content is binary.
	binary bool

	// disposition is the explicit acquisition disposition of the file.
	disposition AcquisitionDisposition

	// diagnostic explains the failure truthfully.
	diagnostic string
}

// dirtyStagedAcquisition acquires the evidence of one changed file in
// the dirty/staged modes.
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W2): the
// acquisition is ERROR-AWARE. A failure to acquire one comparison of a
// tracked file NEVER yields COMPLETE, and the other comparison's
// success NEVER converts the file into a complete representation of
// both.
func dirtyStagedAcquisition(repoRoot string, f ChangedFile) fileAcquisition {
	if f.Untracked {
		return untrackedFileAcquisition(repoRoot, f)
	}
	return trackedFileAcquisition(repoRoot, f)
}

// untrackedFileAcquisition acquires the content of an untracked file.
func untrackedFileAcquisition(repoRoot string, f ChangedFile) fileAcquisition {
	fullPath := filepath.Join(repoRoot, f.Path)
	res := AcquireFileEvidence(fullPath)
	acq := fileAcquisition{disposition: res.Disposition}
	switch res.Disposition {
	case AcquisitionTextAcquired:
		acq.payload = "--- untracked file content ---\n" + res.Content
		acq.comparisons = []comparisonAcquisition{{
			label:   "Untracked",
			status:  "COMPLETE",
			payload: acq.payload,
		}}
	case AcquisitionBinaryIdentified:
		acq.binary = true
		acq.payload = "(binary file)\n"
		acq.comparisons = []comparisonAcquisition{{
			label:       "Untracked",
			status:      "BINARY_IDENTIFIED",
			payload:     acq.payload,
			disposition: AcquisitionBinaryIdentified,
		}}
	default:
		acq.failed = true
		acq.diagnostic = res.Detail
		acq.comparisons = []comparisonAcquisition{{
			label:       "Untracked",
			status:      "UNAVAILABLE",
			failed:      true,
			disposition: res.Disposition,
			diagnostic:  res.Detail,
		}}
	}
	return acq
}

// trackedFileAcquisition acquires the staged and unstaged comparisons
// of a tracked file.
//
// Each comparison is acquired INDEPENDENTLY: a failure of one
// comparison is reported truthfully and never silently absorbed.
func trackedFileAcquisition(repoRoot string, f ChangedFile) fileAcquisition {
	acq := fileAcquisition{disposition: AcquisitionTextAcquired}
	var sb strings.Builder
	if f.StagedPresent {
		c := acquireComparison(repoRoot, f.Path, "Staged",
			[]string{"diff", "--cached", "--", f.Path})
		acq.comparisons = append(acq.comparisons, c)
		sb.WriteString(c.payload)
	}
	if f.UnstagedPresent {
		c := acquireComparison(repoRoot, f.Path, "Unstaged",
			[]string{"diff", "--", f.Path})
		acq.comparisons = append(acq.comparisons, c)
		sb.WriteString(c.payload)
	}
	for _, c := range acq.comparisons {
		if c.failed {
			acq.failed = true
			acq.disposition = c.disposition
			acq.diagnostic = c.label + " comparison unavailable: " +
				c.diagnostic
		}
	}
	acq.payload = sb.String()
	return acq
}

// comparisonGitRunner is the injection seam of the comparison
// acquisition.
//
// CORRECTION-01 (W3): the seam exists so the production acquisition
// path can be exercised with DETERMINISTIC staged and unstaged
// comparison faults. Permission-based fixtures are not used: they are
// unreliable under a privileged execution environment.
var comparisonGitRunner = func(repoRoot string, args []string) (string, error) {
	return RunGit(repoRoot, args)
}

// setComparisonGitRunner installs an injected comparison runner and
// returns a function that restores the previous one.
func setComparisonGitRunner(
	runner func(repoRoot string, args []string) (string, error)) func() {
	previous := comparisonGitRunner
	comparisonGitRunner = runner
	return func() { comparisonGitRunner = previous }
}

// acquireComparison acquires ONE comparison of a tracked file.
//
// The comparison is acquired through the canonical Git diff. A Git
// failure is an UNAVAILABLE acquisition, never an empty success.
func acquireComparison(repoRoot, path, label string, args []string) comparisonAcquisition {
	diff, err := comparisonGitRunner(repoRoot, args)
	if err != nil {
		return comparisonAcquisition{
			label:       label,
			status:      "UNAVAILABLE",
			failed:      true,
			disposition: AcquisitionReadFailed,
			diagnostic:  err.Error(),
		}
	}
	if diff == "" {
		return comparisonAcquisition{
			label:       label,
			status:      "COMPLETE",
			disposition: AcquisitionTextAcquired,
		}
	}
	marker := "--- " + strings.ToLower(label) + " diff ---\n"
	return comparisonAcquisition{
		label:       label,
		status:      "COMPLETE",
		payload:     marker + diff,
		disposition: AcquisitionTextAcquired,
	}
}

// comparisonPublicationStatus names the PUBLICATION status of one
// comparison.
//
// CORRECTION-01 (W3): the acquisition status and the publication
// status are DISTINCT authorities.
//
//	ACQUIRED_NOT_PUBLISHED  the comparison was acquired, but the
//	                       file's payload was not published
//	UNAVAILABLE             the comparison could not be acquired
//	COMPLETE                the comparison was acquired AND its
//	                       content was published
//	BINARY_IDENTIFIED       the content is binary and is published as
//	                       a binary disposition
func comparisonPublicationStatus(
	c comparisonAcquisition, published bool) string {
	if c.failed {
		return "UNAVAILABLE"
	}
	if c.disposition == AcquisitionBinaryIdentified {
		return string(AcquisitionBinaryIdentified)
	}
	if !published {
		return "ACQUIRED_NOT_PUBLISHED"
	}
	return c.status
}

// suppressionReasonFor names the budget that suppressed the payload.
//
// The reason distinguishes an EXPLICIT aggregate exhaustion from an
// EXPLICIT per-file exhaustion. It never describes an artifact
// exclusion as a budget exhaustion, and never describes a budget
// omission as an artifact exclusion.
