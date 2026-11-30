// SPDX-License-Identifier: Apache-2.0

// Package mutationmatrix: negative_control_panic_test.go holds the
// CORRECTION-02 (W2) negative controls that the predecessor lacked:
// an UNEXPECTED WITNESS PANIC and an UNRELATED FIXTURE ASSERTION
// FAILURE.
//
// Both MUST be rejected as mutation detections.
package mutationmatrix

import (
	"strings"
	"testing"
)

// TestNegativeControl_UnexpectedWitnessPanicIsNotADetection proves
// that an UNEXPECTED panic in the named witness is classified as a
// PANIC and is NOT counted as a detection.
//
// CORRECTION-02 (W2): Go prints the `--- FAIL: <witness>` marker for a
// panicking test, so the predecessor harness counted the panic as an
// expected behavioural assertion. The panic MUST NOT be a detection.
//
// The panic is injected through an ADDITIONAL test file in the
// isolated copy, so the production source is untouched.
func TestNegativeControl_UnexpectedWitnessPanicIsNotADetection(t *testing.T) {
	source := repoRoot(t)
	isolated := t.TempDir()
	copyTree(t, source, isolated)

	// The injected witness panics unconditionally.
	writeFile(t, isolated,
		"internal/factory/digest/zz_mutationmatrix_panic_probe_test.go",
		`package digest

import "testing"

// TestMutationMatrixPanicProbe panics unconditionally so the harness
// observes an unexpected panic instead of a behavioural assertion.
func TestMutationMatrixPanicProbe(t *testing.T) {
	var m map[string]string
	m["boom"] = "unrelated panic"
}
`)

	res := evaluate(t, isolated, "internal/factory/digest",
		"TestMutationMatrixPanicProbe")
	if res.FailureKind != kindPanic {
		t.Fatalf("negative control violated: the unexpected panic was "+
			"classified as %s, want %s.\n%s",
			res.FailureKind, kindPanic, describe("panic", res))
	}
	// The panic MUST NOT be reported as a detection, even though Go
	// printed the named test's FAIL marker.
	if res.detected() {
		t.Fatalf("negative control violated: an unexpected panic was " +
			"reported as a detection")
	}
	if !strings.Contains(res.Output, "FAIL") {
		t.Fatalf("negative control setup: the panic did not produce a "+
			"FAIL marker. Output:\n%s", res.Output)
	}
}

// TestNegativeControl_UnrelatedFixtureFailureIsNotADetection proves
// that an UNRELATED fixture assertion failure is NOT counted as a
// detection of the named witness.
//
// CORRECTION-02 (W2): the fixture failure belongs to a DIFFERENT
// test, so the named witness never fails. The harness must not
// interpret an arbitrary named-test failure as the expected
// behavioural assertion.
func TestNegativeControl_UnrelatedFixtureFailureIsNotADetection(t *testing.T) {
	source := repoRoot(t)
	isolated := t.TempDir()
	copyTree(t, source, isolated)

	// An UNRELATED test fails its assertion. The named witness is a
	// DIFFERENT test that passes.
	writeFile(t, isolated,
		"internal/factory/digest/zz_mutationmatrix_fixture_probe_test.go",
		`package digest

import "testing"

// TestMutationMatrixUnrelatedFixtureProbe fails its assertion. It is
// NOT the named witness of the evaluation.
func TestMutationMatrixUnrelatedFixtureProbe(t *testing.T) {
	t.Fatalf("unrelated fixture assertion failure")
}
`)

	res := evaluate(t, isolated, "internal/factory/digest",
		"TestWitness_B01_AggregateExceeds256KiB_AllPatchesIncluded")
	// The named witness passed: the unrelated fixture failure did not
	// touch it.
	if !res.WitnessPassed {
		t.Fatalf("negative control setup: the named witness did not "+
			"pass.\n%s", describe("fixture", res))
	}
	if res.FailureKind != kindNone {
		t.Fatalf("negative control violated: the unrelated fixture "+
			"failure was classified as %s, want %s.\n%s",
			res.FailureKind, kindNone, describe("fixture", res))
	}
	if res.detected() {
		t.Fatalf("negative control violated: an unrelated fixture " +
			"failure was reported as a detection")
	}
}
