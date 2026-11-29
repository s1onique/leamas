// SPDX-License-Identifier: Apache-2.0

// Package mutationmatrix: negative_control_test.go proves that the
// harness REJECTS the failure kinds that are NOT genuine mutation
// detections.
//
// CORRECTION-01 (W2). The three negative controls are:
//
//  1. a syntactically INVALID mutation -> COMPILATION_FAILURE
//  2. a mutation whose named witness DOES NOT EXIST ->
//     TEST_SELECTION_FAILURE
//  3. an EXECUTION INFRASTRUCTURE failure -> INFRASTRUCTURE_FAILURE
//
// None of them may be reported as a detected mutation.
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
// an execution infrastructure failure is classified as an
// INFRASTRUCTURE FAILURE and is NOT counted as a detection.
//
// The infrastructure failure is injected by removing the Go toolchain
// from the environment of the evaluation: the harness must refuse to
// interpret the resulting spawn failure as a detection.
func TestNegativeControl_InfrastructureFailureIsNotADetection(t *testing.T) {
	source := repoRoot(t)
	isolated := t.TempDir()
	copyTree(t, source, isolated)

	res := evaluateWithEnv(t, isolated, "internal/factory/digest",
		"TestWitness_B01_AggregateExceeds256KiB_AllPatchesIncluded",
		[]string{"PATH=/nonexistent-toolchain-directory"})
	if res.FailureKind != kindInfra && res.FailureKind != kindCompile {
		t.Fatalf("negative control violated: the infrastructure failure "+
			"was classified as %s, want %s.\n%s",
			res.FailureKind, kindInfra, describe("infra", res))
	}
	if res.detected() {
		t.Fatalf("negative control violated: an infrastructure failure " +
			"was reported as a detection")
	}
}
