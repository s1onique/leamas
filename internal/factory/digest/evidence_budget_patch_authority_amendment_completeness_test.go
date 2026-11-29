// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget_patch_authority_amendment_completeness_test.go
// holds the AMENDMENT-01 FINALIZATION (F2) aggregate-completeness
// witnesses for ACT-LEAMAS-RANGE-PATCH-BUDGET-AUTHORITY-01.
//
// F2  a patch that the AGGREGATE budget cut short must still publish
//
//	its completeness disposition.
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01: the writer now separates
// MANDATORY METADATA from evidence PAYLOAD. The completeness
// disposition is METADATA: it is never suppressed by a budget and
// never counted against the payload budget. The witnesses below
// therefore assert that the disposition survives an EXPLICIT
// aggregate exhaustion, and that the payload budget itself remains
// conserved.
//
// The companion file
// evidence_budget_patch_authority_amendment_test.go holds the A1, A2
// and A6 witnesses, and
// evidence_budget_patch_authority_amendment_identity_test.go holds the
// A3, A4 and F1 witnesses.
package digest

import (
	"strings"
	"testing"
)

// TestAmendment_F2_CompletenessDispositionSurvivesAggregateExhaustion
// verifies that the completeness disposition is published even when
// the EXPLICIT aggregate (total) payload budget has been exhausted.
//
// PRECONDITION: the total budget is exhausted before the disposition
// is written.
//
// POSTCONDITION: the disposition is nevertheless present in the
// rendered output, AND the total payload budget remains conserved.
func TestAmendment_F2_CompletenessDispositionSurvivesAggregateExhaustion(t *testing.T) {
	w := newBudgetWriter(EvidenceBudget{
		MaxTotalBytes: LegacyMaxTotalRenderBytes,
	})
	w.beginFile()
	w.meta("## Diffs\n")

	// Fill the total budget with payloads that FIT, until the writer
	// refuses to accept any more.
	chunk := strings.Repeat("x", 8*1024)
	for i := 0; i < 1000; i++ {
		w.beginFile()
		if !w.payload(chunk) {
			break
		}
	}
	// PRECONDITION: the total budget really is exhausted.
	if !w.Exhausted() {
		t.Fatalf("fixture setup: the total budget must be exhausted "+
			"for this witness to be a discriminator. used=%d",
			w.Used())
	}
	usedBeforeDisposition := w.Used()

	// The completeness disposition is METADATA: it is published even
	// though the payload budget is exhausted.
	w.meta("\nEvidenceCompleteness: INCOMPLETE\n" +
		"SuppressionReason: PAYLOAD_BYTES_EXCEED_TOTAL_BUDGET\n")

	out := w.String()
	if !strings.Contains(out, "EvidenceCompleteness: INCOMPLETE") {
		t.Fatalf("aggregate completeness violated: the "+
			"completeness disposition was DROPPED after the total "+
			"budget was exhausted. A partial publication must never "+
			"be presented without its completeness statement. "+
			"Writer used=%d", w.Used())
	}
	if !strings.Contains(out, "PAYLOAD_BYTES_EXCEED_TOTAL_BUDGET") {
		t.Fatalf("aggregate completeness violated: the "+
			"suppression reason was dropped together with the "+
			"disposition. Writer used=%d", w.Used())
	}

	// PROPERTY 1 (truthful completeness disposition): the section
	// must NOT claim COMPLETE.
	if strings.Contains(out, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("aggregate completeness violated: a partial "+
			"publication claimed COMPLETE. The disposition must be "+
			"truthful. Writer used=%d", w.Used())
	}

	// PROPERTY 2 (total payload budget conserved): the disposition is
	// METADATA and therefore does not consume the payload budget.
	if w.Used() != usedBeforeDisposition {
		t.Fatalf("hard-cap conservation violated: the metadata "+
			"disposition consumed %d payload bytes; metadata must "+
			"never be counted against the payload budget",
			w.Used()-usedBeforeDisposition)
	}
	if w.Used() > LegacyMaxTotalRenderBytes {
		t.Fatalf("hard-cap conservation violated: the writer emitted "+
			"%d payload bytes, which exceeds the total render budget "+
			"of %d bytes", w.Used(), LegacyMaxTotalRenderBytes)
	}
}

// TestAmendment_F2_CompleteDispositionSurvivesAggregateExhaustion
// verifies the SAME guarantee for the COMPLETE disposition.
func TestAmendment_F2_CompleteDispositionSurvivesAggregateExhaustion(t *testing.T) {
	w := newBudgetWriter(EvidenceBudget{
		MaxTotalBytes: LegacyMaxTotalRenderBytes,
	})
	w.beginFile()
	w.meta("## Diffs\n")

	chunk := strings.Repeat("x", 8*1024)
	for i := 0; i < 1000; i++ {
		w.beginFile()
		if !w.payload(chunk) {
			break
		}
	}
	if !w.Exhausted() {
		t.Fatalf("fixture setup: the total budget must be exhausted "+
			"for this witness to be a discriminator. used=%d",
			w.Used())
	}

	w.meta("EvidenceCompleteness: COMPLETE\n")

	out := w.String()
	if !strings.Contains(out, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("aggregate completeness violated: the COMPLETE "+
			"disposition was dropped after the total budget was "+
			"exhausted. Writer used=%d", w.Used())
	}
}

// TestAmendment_F2_UnlimitedBudgetNeverExhausts verifies the
// corrected DEFAULT: with an UNLIMITED aggregate budget the writer
// never exhausts and every payload is published.
func TestAmendment_F2_UnlimitedBudgetNeverExhausts(t *testing.T) {
	w := newBudgetWriter(DefaultEvidenceBudget())
	w.beginFile()
	chunk := strings.Repeat("x", 1024*1024)
	for i := 0; i < 8; i++ {
		w.beginFile()
		if !w.payload(chunk) {
			t.Fatalf("unlimited payload must always be published")
		}
	}
	if w.Exhausted() {
		t.Fatalf("unlimited budget must never exhaust")
	}
	if w.Used() != int64(len(chunk)*8) {
		t.Fatalf("unlimited budget accounting wrong: used=%d want %d",
			w.Used(), len(chunk)*8)
	}
}
