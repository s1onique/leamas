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
		return w.String()
	}

	for _, f := range files {
		w.beginFile()

		class, size := classifyWorktreeFile(repoRoot, f.Path, outputAbs)
		if class != ClassNormal {
			// Artifact IDENTITY policy: the body is excluded
			// regardless of the effective budget.
			renderArtifactDisposition(w, repoRoot, f.Path, class, size)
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

		payload, ok := dirtyStagedPayload(repoRoot, f)
		if !ok {
			w.meta("EvidenceCompleteness: UNAVAILABLE\n")
			continue
		}
		if payload == "" {
			w.meta("(no diff available)\n")
			w.meta("EvidenceCompleteness: COMPLETE\n")
			continue
		}
		if !w.payload(payload) {
			// The payload did not fit the effective budget. The
			// evidence is suppressed EXPLICITLY and truthfully; no
			// partial body is published.
			w.metaBlock(
				"EvidenceCompleteness: INCOMPLETE\n"+
					"SuppressionReason: %s\n",
				w.payloadSuppressionReason(len(payload)))
			continue
		}
		w.meta("EvidenceCompleteness: COMPLETE\n")
	}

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

// dirtyStagedPayload returns the evidence payload of one changed file
// in the dirty/staged modes.
//
// The payload is the COMPLETE body: no physical line is truncated and
// no size gate is applied. The second return value is false when the
// evidence could not be acquired at all.
func dirtyStagedPayload(repoRoot string, f ChangedFile) (string, bool) {
	fullPath := filepath.Join(repoRoot, f.Path)
	if f.Untracked {
		content, isBinary := ReadFileFull(fullPath)
		if isBinary {
			return "(binary file)\n", true
		}
		return "--- untracked file content ---\n" + content, true
	}
	var sb strings.Builder
	if f.StagedPresent {
		diff, err := RunGit(repoRoot, []string{
			"diff", "--cached", "--", f.Path})
		if err != nil {
			return "", false
		}
		if diff != "" {
			sb.WriteString("--- staged diff ---\n" + diff)
		}
	}
	if f.UnstagedPresent {
		diff, err := RunGit(repoRoot, []string{
			"diff", "--", f.Path})
		if err != nil {
			return "", false
		}
		if diff != "" {
			sb.WriteString("--- unstaged diff ---\n" + diff)
		}
	}
	return sb.String(), true
}

// suppressionReasonFor names the budget that suppressed the payload.
//
// The reason distinguishes an EXPLICIT aggregate exhaustion from an
// EXPLICIT per-file exhaustion. It never describes an artifact
// exclusion as a budget exhaustion, and never describes a budget
// omission as an artifact exclusion.
