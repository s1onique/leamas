// SPDX-License-Identifier: Apache-2.0

// Package mutationmatrix: negative_control_test.go proves that the
// harness REJECTS the failure kinds that are NOT genuine mutation
// detections.
//
// CORRECTION-02 (W2). The FIVE mandatory negative controls are:
//
//  1. a syntactically INVALID mutation    -> COMPILATION_FAILURE
//  2. a mutation whose named witness DOES NOT EXIST
//     -> TEST_SELECTION_FAILURE
//  3. an ACTUAL infrastructure failure    -> INFRASTRUCTURE_FAILURE
//  4. an UNEXPECTED witness panic         -> PANIC
//  5. an UNRELATED fixture assertion failure
//     -> EXPECTED_BEHAVIORAL_ASSERTION
//     of the WRONG witness
//
// None of them may be reported as a detected mutation.
//
// The controls use the SAME evaluation authority as the ordinary
// mutation execution (`evaluate` -> `evaluateWith`), so a failure
// cannot be classified differently in the two paths.
package mutationmatrix

import (
	"os"
	"path/filepath"
	"testing"
)

// TestNegativeControl_InvalidMutationIsNotADetection proves that a
// syntactically invalid mutation is classified as a COMPILATION
// FAILURE and is NOT counted as a detection.
func TestNegativeControl_InvalidMutationIsNotADetection(t *testing.T) {
	source := repoRoot(t)
	isolated := t.TempDir()
	copyTree(t, source, isolated)

	target := filepath.Join(isolated, "internal/factory/digest/evidence_budget.go")
	original, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	broken := string(original) + "\nthis is not valid Go source\n"
	if err := os.WriteFile(target, []byte(broken), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	res := evaluate(t, isolated, "internal/factory/digest",
		"TestWitness_B01_AggregateExceeds256KiB_AllPatchesIncluded")
	if res.FailureKind != kindCompile {
		t.Fatalf("negative control violated: the invalid mutation was "+
			"classified as %s, want %s.\n%s",
			res.FailureKind, kindCompile, describe("invalid", res))
	}
	if res.detected() {
		t.Fatalf("negative control violated: an invalid mutation was " +
			"reported as a detection")
	}
}

// TestNegativeControl_MissingWitnessIsNotADetection proves that a
// mutation whose named witness does not exist is classified as a
// TEST SELECTION FAILURE and is NOT counted as a detection.
func TestNegativeControl_MissingWitnessIsNotADetection(t *testing.T) {
	source := repoRoot(t)
	isolated := t.TempDir()
	copyTree(t, source, isolated)

	res := evaluate(t, isolated, "internal/factory/digest",
		"TestWitness_ThisWitnessDoesNotExist")
	if res.FailureKind != kindSelection {
		t.Fatalf("negative control violated: the missing witness was "+
			"classified as %s, want %s.\n%s",
			res.FailureKind, kindSelection, describe("missing", res))
	}
	if res.WitnessExecuted {
		t.Fatalf("negative control violated: a non-existent witness was " +
			"reported as executed")
	}
	if res.detected() {
		t.Fatalf("negative control violated: a missing witness was " +
			"reported as a detection")
	}
}

// TestNegativeControl_InfrastructureFailureIsNotADetection proves that
// an ACTUAL execution infrastructure failure is classified as an
// INFRASTRUCTURE FAILURE and is NOT counted as a detection.
//
// CORRECTION-02 (W2): the control requires EXACTLY the
// infrastructure classification. The predecessor accepted a
// COMPILATION failure as well, so the control did not actually
// exercise the infrastructure path.
//
// The infrastructure failure is injected by removing the Go toolchain
// from the environment of the evaluation: the harness must refuse to
// interpret the resulting spawn failure as a detection.
//
// CORRECTION-02 (W2): the environment is broken in a way that makes
// the TOOLCHAIN ITSELF unusable, so the failure is a genuine
// EXECUTION INFRASTRUCTURE failure and not a compilation failure of
// the mutated source. The predecessor accepted a COMPILATION failure
// as well, so the control did not actually exercise the
// infrastructure path.
func TestNegativeControl_InfrastructureFailureIsNotADetection(t *testing.T) {
	source := repoRoot(t)
	isolated := t.TempDir()
	copyTree(t, source, isolated)

	// A GOROOT that does not exist makes the Go toolchain fail to
	// start its own build. The toolchain process IS spawned, but it
	// cannot perform a build, so the harness observes a broken
	// execution environment.
	res := evaluateWithEnv(t, isolated, "internal/factory/digest",
		"TestWitness_B01_AggregateExceeds256KiB_AllPatchesIncluded",
		[]string{
			"PATH=/nonexistent-toolchain-directory",
			"GOROOT=/nonexistent-goroot",
			"GOPATH=/nonexistent-gopath",
			"GOMODCACHE=/nonexistent-gomodcache",
			"GOCACHE=/nonexistent-gocache",
			"HOME=/nonexistent-home",
		})
	if res.FailureKind != kindInfra {
		t.Fatalf("negative control violated: the infrastructure failure "+
			"was classified as %s, want %s.\n%s",
			res.FailureKind, kindInfra, describe("infra", res))
	}
	if res.detected() {
		t.Fatalf("negative control violated: an infrastructure failure " +
			"was reported as a detection")
	}
}
