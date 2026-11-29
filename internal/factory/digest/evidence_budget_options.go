// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget_options.go holds the budget-aware
// render entry points of the dirty/staged digest renderer.
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01: the effective evidence budget
// policy is threaded through EVERY supported digest mode. The default
// policy is UNLIMITED, so an existing invocation publishes the complete
// eligible evidence.
package digest

// renderDigestInternal is the private output-aware variant.
// `outputAbs` is the canonicalised absolute path of the digest's
// own output file (empty when unknown). It is threaded through to
// the bounded evidence renderer so the digest cannot ingest
// itself or amplify recursively.
func renderDigestInternal(mode Mode, repoRoot string, files []ChangedFile,
	outputAbs string, evidencePaths []string) (string, error) {
	return renderDigestInternalV2(renderDigestInput{
		mode:          mode,
		repoRoot:      repoRoot,
		files:         files,
		outputAbs:     outputAbs,
		evidencePaths: evidencePaths,
		budget:        DefaultEvidenceBudget(),
	})
}

// renderDigestInternalWithBudget is the budget-aware variant of
// renderDigestInternal.
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01: the effective evidence
// budget policy is threaded through EVERY supported digest mode.
func renderDigestInternalWithBudget(mode Mode, repoRoot string,
	files []ChangedFile, outputAbs string, evidencePaths []string,
	budget EvidenceBudget) (string, error) {
	return renderDigestInternalV2(renderDigestInput{
		mode:          mode,
		repoRoot:      repoRoot,
		files:         files,
		outputAbs:     outputAbs,
		evidencePaths: evidencePaths,
		budget:        budget,
	})
}
