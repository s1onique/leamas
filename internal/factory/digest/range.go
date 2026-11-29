// SPDX-License-Identifier: Apache-2.0

package digest

import (
	"fmt"
	"strings"
	"time"

	"github.com/s1onique/leamas/internal/version"
)

// RenderRangeDigest creates digest for commit range changes.
func RenderRangeDigest(repoRoot string, files []RangeFile, revRange string) (string, error) {
	resolved := &ResolvedMode{
		Mode:   ModeRange,
		Range:  revRange,
		Reason: "explicit range mode",
	}
	return renderRangeDigestInternal(repoRoot, files, resolved, "", nil)
}

// RenderRangeDigestWithResolved creates digest for commit range with
// resolved mode info. The bounded evidence renderer is always used;
// the digest's own output path is excluded via Generate's
// opts.Output. Callers that need to control the output path
// explicitly use the internal variant.
func RenderRangeDigestWithResolved(repoRoot string, files []RangeFile,
	resolved *ResolvedMode) (string, error) {
	return renderRangeDigestInternal(repoRoot, files, resolved, "", nil)
}

// renderRangeDigestInternal is the private output-aware variant.
// `outputAbs` is the canonicalised absolute path of the digest's
// own output file (empty when unknown). The optional
// `evidencePaths` slice, when non-empty, adds an EVIDENCE_OVERLAY
// section after the file evidence.
func renderRangeDigestInternal(repoRoot string, files []RangeFile,
	resolved *ResolvedMode, outputAbs string, evidencePaths []string) (string, error) {
	return renderRangeDigestInternalBudget(repoRoot, files, resolved,
		outputAbs, evidencePaths, DefaultEvidenceBudget())
}

// renderRangeDigestInternalBudget is the budget-aware variant of
// renderRangeDigestInternal.
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01: the effective evidence
// budget policy is threaded through the range mode as well.
func renderRangeDigestInternalBudget(repoRoot string, files []RangeFile,
	resolved *ResolvedMode, outputAbs string, evidencePaths []string,
	budget EvidenceBudget) (string, error) {
	var sb strings.Builder

	v := version.Get()
	createdAt := time.Now().UTC().Format(time.RFC3339)

	headerInfo := HeaderInfo{
		Version:   v.Version,
		Commit:    v.Commit,
		BuildTime: v.BuildTime,
		Mode:      resolved.Mode,
		CreatedAt: createdAt,
	}
	sb.WriteString(RenderContractHeader(headerInfo))

	manifest := BuildRangeManifest(files)
	stats := ComputeStats(manifest, repoRoot)
	reviewMap := BuildReviewMap(manifest, repoRoot)
	riskSignals := ComputeRiskSignals(stats, manifest, repoRoot)

	sb.WriteString("# Targeted digest\n\n")
	sb.WriteString(fmt.Sprintf("Generated at: %s\n", createdAt))
	sb.WriteString(fmt.Sprintf("Repo: %s\n", repoRoot))
	sb.WriteString(fmt.Sprintf("Mode: %s\n", resolved.Mode))
	sb.WriteString(fmt.Sprintf("Range: %s\n", resolved.Range))
	// Only show "Resolved from: auto" for auto-detected ranges, not explicit ones.
	// Use ResolutionSource as the structured source of truth.
	if resolved.ResolutionSource == "explicit_cli" {
		// Explicit range: show reason but not "Resolved from: auto"
		sb.WriteString(fmt.Sprintf("Reason: %s\n", resolved.Reason))
	} else if resolved.Reason != "" {
		sb.WriteString(fmt.Sprintf("Resolved from: auto\n"))
		sb.WriteString(fmt.Sprintf("Reason: %s\n", resolved.Reason))
	}
	sb.WriteString("\n")

	manifestSection := RenderManifest(manifest)
	statsSection := RenderStats(stats)
	reviewMapSection := RenderReviewMap(reviewMap)
	riskSignalsSection := RenderRiskSignals(riskSignals)

	sb.WriteString(manifestSection)
	sb.WriteString("\n")
	sb.WriteString(statsSection)
	sb.WriteString("\n")
	sb.WriteString(reviewMapSection)
	sb.WriteString("\n")
	sb.WriteString(riskSignalsSection)
	sb.WriteString("\n")

	// RANGE_SCOPE section: compute for explicit ranges only.
	// This is an advisory diagnostic; it does not change the digest range
	// or gate semantics. Always render the section (even if unavailable)
	// to ensure EXPLICIT_RANGE => RANGE_SCOPE_PRESENT.
	var rangeScopeSection string
	if resolved.ResolutionSource == "explicit_cli" && resolved.Range != "" {
		scope := CollectRangeScope(repoRoot, resolved.Range, len(files))
		rangeScopeSection = RenderRangeScope(scope)
	}
	sb.WriteString(rangeScopeSection)

	patchHygiene := RunPatchHygiene(repoRoot, resolved.Range)
	patchHygieneSection := RenderPatchHygiene(patchHygiene)
	sb.WriteString(patchHygieneSection)

	publicSurfaceDeltaSection := RenderEmptyPublicSurfaceDelta()
	if delta, err := CollectRangePublicSurfaceDelta(repoRoot, files, resolved.Range); err == nil {
		publicSurfaceDeltaSection = RenderPublicSurfaceDelta(delta)
	}

	dependencyDeltaSection := RenderEmptyDependencyDelta()
	if delta, err := CollectRangeDependencyDelta(repoRoot, files, resolved.Range); err == nil {
		dependencyDeltaSection = RenderDependencyDelta(delta)
	}

	fileEvidenceSection := renderRangeFileEvidenceBoundedWithRunner(
		realGitRunner{}, repoRoot, files, resolved.Range, outputAbs, budget)

	// GATE_SUMMARY section - use the shared adapter for all digest modes.
	// The resolved digest mode is threaded into the binding classifier so
	// the rendered section reports whether the discovered gate summary is
	// authoritative for the current digest.
	gateSummarySection := buildGateSummarySection(repoRoot, resolved)

	evidenceHashes := ComputeEvidenceHashes(
		manifestSection, statsSection, reviewMapSection, riskSignalsSection,
		patchHygieneSection, publicSurfaceDeltaSection, dependencyDeltaSection,
		gateSummarySection, fileEvidenceSection,
	)

	sb.WriteString(RenderEvidenceHashes(evidenceHashes))
	sb.WriteString(gateSummarySection)
	sb.WriteString(publicSurfaceDeltaSection)
	sb.WriteString("\n")
	sb.WriteString(dependencyDeltaSection)
	sb.WriteString(fileEvidenceSection)

	// EVIDENCE_OVERLAY section (experimental): appended AFTER
	// the file evidence so v3 consumers can ignore it without
	// losing the subject. The section is only included when
	// the caller asked for --evidence-path roots; absence
	// of the flag preserves the historical digest unchanged.
	if len(evidencePaths) > 0 {
		overlayRoots, vErr := ValidateEvidenceRoots(repoRoot, evidencePaths)
		if vErr != nil {
			return "", vErr
		}
		overlay, cErr := CollectEvidenceOverlay(repoRoot, overlayRoots)
		if cErr != nil {
			return "", cErr
		}
		sb.WriteString("\n")
		sb.WriteString(RenderEvidenceOverlay(overlay))
	}

	sb.WriteString("\n")
	sb.WriteString(RenderLifecycle(resolved))

	sb.WriteString("\n## Workflow anchors\n")

	anchorsConfig, err := LoadAnchors(repoRoot)
	if err != nil {
		return "", fmt.Errorf("failed to load anchors: %w", err)
	}
	sb.WriteString(RenderAnchors(anchorsConfig))

	return sb.String(), nil
}

// RenderDigestWithResolved creates digest with resolved mode
// information. The bounded evidence renderer is always used; the
// digest's own output path is excluded via Generate's opts.Output.
// Callers that need to control the output path explicitly use the
// internal variant.
func RenderDigestWithResolved(mode Mode, repoRoot string, files []ChangedFile, resolved *ResolvedMode, explicit bool) (string, error) {
	return renderDigestWithResolvedInternal(mode, repoRoot, files, resolved, explicit, "", nil)
}

// renderDigestWithResolvedInternal is the private output-aware
// variant of RenderDigestWithResolved. When evidencePaths is
// non-empty an EVIDENCE_OVERLAY section is appended after the
// file evidence.
func renderDigestWithResolvedInternal(mode Mode, repoRoot string, files []ChangedFile, resolved *ResolvedMode, explicit bool, outputAbs string, evidencePaths []string) (string, error) {
	return renderDigestWithResolvedInternalBudget(mode, repoRoot, files,
		resolved, explicit, outputAbs, evidencePaths, DefaultEvidenceBudget())
}

// renderDigestWithResolvedInternalBudget is the budget-aware variant of
// renderDigestWithResolvedInternal.
func renderDigestWithResolvedInternalBudget(mode Mode, repoRoot string, files []ChangedFile, resolved *ResolvedMode, explicit bool, outputAbs string, evidencePaths []string, budget EvidenceBudget) (string, error) {
	var sb strings.Builder

	v := version.Get()
	createdAt := time.Now().UTC().Format(time.RFC3339)

	headerInfo := HeaderInfo{
		Version:   v.Version,
		Commit:    v.Commit,
		BuildTime: v.BuildTime,
		Mode:      mode,
		CreatedAt: createdAt,
	}
	sb.WriteString(RenderContractHeader(headerInfo))

	manifest := BuildManifest(files)
	stats := ComputeStats(manifest, repoRoot)
	reviewMap := BuildReviewMap(manifest, repoRoot)
	riskSignals := ComputeRiskSignals(stats, manifest, repoRoot)

	sb.WriteString("# Targeted digest\n\n")
	sb.WriteString(fmt.Sprintf("Generated at: %s\n", createdAt))
	sb.WriteString(fmt.Sprintf("Repo: %s\n", repoRoot))
	sb.WriteString(fmt.Sprintf("Mode: %s\n", mode))

	if resolved != nil && !explicit {
		sb.WriteString("Resolved from: auto\n")
		sb.WriteString(fmt.Sprintf("Reason: %s\n", resolved.Reason))
	}
	sb.WriteString("\n")

	manifestSection := RenderManifest(manifest)
	statsSection := RenderStats(stats)
	reviewMapSection := RenderReviewMap(reviewMap)
	riskSignalsSection := RenderRiskSignals(riskSignals)

	sb.WriteString(manifestSection)
	sb.WriteString("\n")
	sb.WriteString(statsSection)
	sb.WriteString("\n")
	sb.WriteString(reviewMapSection)
	sb.WriteString("\n")
	sb.WriteString(riskSignalsSection)
	sb.WriteString("\n")

	var patchHygiene PatchHygiene
	if mode == ModeDirty {
		patchHygiene = RunPatchHygieneDirty(repoRoot)
	}
	patchHygieneSection := RenderPatchHygiene(patchHygiene)
	sb.WriteString(patchHygieneSection)

	publicSurfaceDeltaSection := RenderEmptyPublicSurfaceDelta()
	if delta, err := CollectPublicSurfaceDelta(mode, repoRoot, files); err == nil {
		publicSurfaceDeltaSection = RenderPublicSurfaceDelta(delta)
	}

	dependencyDeltaSection := RenderEmptyDependencyDelta()
	if delta, err := CollectDependencyDelta(mode, repoRoot, files); err == nil {
		dependencyDeltaSection = RenderDependencyDelta(delta)
	}

	fileEvidenceSection := renderChangedFilesAndDiffsBounded(repoRoot, files, outputAbs, budget)

	// GATE_SUMMARY section - use the shared adapter for all digest modes.
	// The resolved digest mode is threaded into the binding classifier
	// when available so the rendered section reports whether the
	// discovered gate summary is authoritative for the digest.
	gateSummarySection := buildGateSummarySection(repoRoot, resolved)

	evidenceHashes := ComputeEvidenceHashes(
		manifestSection, statsSection, reviewMapSection, riskSignalsSection,
		patchHygieneSection, publicSurfaceDeltaSection, dependencyDeltaSection,
		gateSummarySection, fileEvidenceSection,
	)

	sb.WriteString(RenderEvidenceHashes(evidenceHashes))
	sb.WriteString(gateSummarySection)
	sb.WriteString(publicSurfaceDeltaSection)
	sb.WriteString("\n")
	sb.WriteString(dependencyDeltaSection)
	sb.WriteString(fileEvidenceSection)

	// EVIDENCE_OVERLAY section (experimental): appended AFTER
	// the file evidence so v3 consumers can ignore it without
	// losing the subject. The section is only included when
	// the caller asked for --evidence-path roots; absence
	// of the flag preserves the historical digest unchanged.
	if len(evidencePaths) > 0 {
		overlayRoots, vErr := ValidateEvidenceRoots(repoRoot, evidencePaths)
		if vErr != nil {
			return "", vErr
		}
		overlay, cErr := CollectEvidenceOverlay(repoRoot, overlayRoots)
		if cErr != nil {
			return "", cErr
		}
		sb.WriteString("\n")
		sb.WriteString(RenderEvidenceOverlay(overlay))
	}

	if resolved != nil {
		sb.WriteString("\n")
		sb.WriteString(RenderLifecycle(resolved))
	}

	sb.WriteString("\n## Workflow anchors\n")

	anchorsConfig, err := LoadAnchors(repoRoot)
	if err != nil {
		return "", fmt.Errorf("failed to load anchors: %w", err)
	}
	sb.WriteString(RenderAnchors(anchorsConfig))

	return sb.String(), nil
}

// splitNULList splits NUL-delimited string into slice.
func splitNULList(output string) []string {
	if output == "" {
		return nil
	}
	parts := strings.Split(output, "\x00")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

// UniqueRangeFiles removes duplicate files from a range file list.
func UniqueRangeFiles(files []RangeFile) []RangeFile {
	if len(files) <= 1 {
		return files
	}
	seen := make(map[string]bool)
	result := make([]RangeFile, 0, len(files))
	for _, f := range files {
		if !seen[f.Path] {
			seen[f.Path] = true
			result = append(result, f)
		}
	}
	return result
}
