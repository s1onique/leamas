// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_aggregate_admission_amendment_test.go holds
// the W4 witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01.
//
// The witnesses exercise the SINGLE admission authority of the budget
// writer with EXACT byte accounting.
package digest

import (
	"strings"
	"testing"
)

// TestW4_AggregateAdmissionIsDeterministicInFileOrder verifies the
// required admission witness:
//
//	Aggregate capacity: 100 bytes
//	First payload:       60 bytes -> ACCEPT
//	Second payload:      50 bytes -> REJECT
//	Third payload:       30 bytes -> ACCEPT
//
//	Published bytes:     90
//	Remaining capacity:  10
//	Rejected payloads:    1
func TestW4_AggregateAdmissionIsDeterministicInFileOrder(t *testing.T) {
	w := newBudgetWriter(EvidenceBudget{MaxTotalBytes: 100})
	w.beginFile()
	if !w.payload(strings.Repeat("a", 60)) {
		t.Fatalf("W4 setup: the first payload must be accepted")
	}
	if w.payload(strings.Repeat("b", 50)) {
		t.Fatalf("W4 violated: the second payload must be REJECTED")
	}
	if !w.payload(strings.Repeat("c", 30)) {
		t.Fatalf("W4 violated: the third payload must be ACCEPTED " +
			"against the remaining capacity")
	}
	if w.Used() != 90 {
		t.Fatalf("W4 violated: published bytes = %d, want 90", w.Used())
	}
	if w.RemainingCapacity() != 10 {
		t.Fatalf("W4 violated: remaining capacity = %d, want 10",
			w.RemainingCapacity())
	}
	if w.RejectedTotal() != 1 {
		t.Fatalf("W4 violated: rejected payloads = %d, want 1",
			w.RejectedTotal())
	}
	if w.Exhausted() {
		t.Fatalf("W4 violated: the aggregate capacity is not exhausted")
	}
	if w.Used() > 100 {
		t.Fatalf("W4 violated: the aggregate budget was exceeded")
	}
}

// TestW4_ExactAggregateBoundary verifies the exact aggregate boundary.
func TestW4_ExactAggregateBoundary(t *testing.T) {
	for _, tc := range []struct {
		name    string
		payload int
		accept  bool
	}{
		{"N-1", 99, true},
		{"N", 100, true},
		{"N+1", 101, false},
	} {
		w := newBudgetWriter(EvidenceBudget{MaxTotalBytes: 100})
		w.beginFile()
		got := w.payload(strings.Repeat("x", tc.payload))
		if got != tc.accept {
			t.Fatalf("W4 violated (%s): accepted=%v want %v",
				tc.name, got, tc.accept)
		}
	}
}

// TestW4_PerFileBoundaryIsIndependent verifies that the per-file budget
// is independent of the aggregate budget.
func TestW4_PerFileBoundaryIsIndependent(t *testing.T) {
	w := newBudgetWriter(EvidenceBudget{
		MaxTotalBytes: 1000,
		MaxFileBytes:  100,
	})
	w.beginFile()
	if !w.payload(strings.Repeat("x", 100)) {
		t.Fatalf("W4 setup: a payload of exactly the per-file budget " +
			"must be accepted")
	}
	w.beginFile()
	if w.payload(strings.Repeat("y", 101)) {
		t.Fatalf("W4 violated: a payload above the per-file budget " +
			"must be rejected")
	}
	if w.RejectedPerFile() != 1 {
		t.Fatalf("W4 violated: the per-file rejection was not counted")
	}
	if w.RejectedTotal() != 0 {
		t.Fatalf("W4 violated: the rejection was counted as an " +
			"aggregate rejection")
	}
}

// TestW4_PerFileRejectionWithoutAggregateExhaustion verifies that a
// per-file rejection leaves the aggregate capacity intact.
func TestW4_PerFileRejectionWithoutAggregateExhaustion(t *testing.T) {
	w := newBudgetWriter(EvidenceBudget{
		MaxTotalBytes: 1000,
		MaxFileBytes:  10,
	})
	w.beginFile()
	if w.payload(strings.Repeat("x", 11)) {
		t.Fatalf("W4 setup: the oversized payload must be rejected")
	}
	if w.Exhausted() {
		t.Fatalf("W4 violated: a per-file rejection exhausted the " +
			"aggregate budget")
	}
	if w.RemainingCapacity() != 1000 {
		t.Fatalf("W4 violated: remaining capacity = %d, want 1000",
			w.RemainingCapacity())
	}
}

// TestW4_UnlimitedModes verifies the unlimited aggregate mode, the
// unlimited per-file mode and both budgets unlimited.
func TestW4_UnlimitedModes(t *testing.T) {
	for _, tc := range []struct {
		name   string
		budget EvidenceBudget
	}{
		{"unlimited aggregate", EvidenceBudget{MaxFileBytes: 1000}},
		{"unlimited per file", EvidenceBudget{MaxTotalBytes: 100000}},
		{"both unlimited", DefaultEvidenceBudget()},
	} {
		w := newBudgetWriter(tc.budget)
		w.beginFile()
		for i := 0; i < 20; i++ {
			w.beginFile()
			if !w.payload(strings.Repeat("x", 500)) {
				t.Fatalf("W4 violated (%s): the payload was "+
					"rejected", tc.name)
			}
		}
		if w.Exhausted() {
			t.Fatalf("W4 violated (%s): the writer exhausted", tc.name)
		}
	}
}

// TestW4_AdmissionReasonNamesTheBlockingBudget verifies that the
// admission decision names the budget that blocked the payload.
func TestW4_AdmissionReasonNamesTheBlockingBudget(t *testing.T) {
	w := newBudgetWriter(EvidenceBudget{
		MaxTotalBytes: 1000,
		MaxFileBytes:  10,
	})
	w.beginFile()
	if got := w.admissionReason(11); got !=
		"PAYLOAD_BYTES_EXCEED_PER_FILE_BUDGET" {
		t.Fatalf("W4 violated: the per-file budget was not named; "+
			"got %q", got)
	}
	w2 := newBudgetWriter(EvidenceBudget{MaxTotalBytes: 10})
	w2.beginFile()
	if got := w2.admissionReason(11); got !=
		"PAYLOAD_BYTES_EXCEED_TOTAL_BUDGET" {
		t.Fatalf("W4 violated: the aggregate budget was not named; "+
			"got %q", got)
	}
}
