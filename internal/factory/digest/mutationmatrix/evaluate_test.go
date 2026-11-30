// SPDX-License-Identifier: Apache-2.0

// Package mutationmatrix: evaluate_test.go evaluates ONE state of ONE
// mutation against an isolated source copy.
//
// CORRECTION-01 (W2): the evaluation is the SINGLE authority of the
// detection outcome. It compiles the package, vets it, runs the
// ANCHORED named witness from the compiled test binary and classifies
// the outcome into an explicit failure kind.
//
// The unmodified, mutated and restored states are evaluated against the
// SAME isolated source copy, and the ORIGINAL source bytes are
// restored between the latter two states. The live worktree is never
// modified.
package mutationmatrix

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// evaluate compiles, vets and runs the named witness against the
// state of the isolated copy at `root`.
//
// The evaluation NEVER interprets an arbitrary failure as a detection.
//
// CORRECTION-02 (W2): the failure classification is EXPLICIT:
//
//	COMPILATION_FAILURE          the mutated source does not compile
//	VET_FAILURE                  the mutated source compiles but fails vet
//	TEST_SELECTION_FAILURE       the named witness does not exist
//	EXPECTED_BEHAVIORAL_ASSERTION the named witness ran and FAILED an assertion
//	PANIC                        the named witness PANICKED
//	TIMEOUT                      the witness did not finish in time
//	INFRASTRUCTURE_FAILURE       the execution environment broke
//	OTHER_FAILURE                an unclassified failure
//
// A PANIC is NEVER a detected mutation, even when Go prints the named
// test's FAIL marker: a panic aborts the test binary, so the FAIL
// marker proves nothing about a behavioural assertion.
//
// The COMPILATION invocation disables the implicit vet phase
// (`-vet=off`), so the compilation and the vet are INDEPENDENT
// authorities: a vet failure can never be silently absorbed by the
// compilation step and vice versa.
func evaluate(t *testing.T, root, pkg, witness string) stateResult {
	t.Helper()
	return evaluateWith(t, root, pkg, witness, nil)
}

// evaluateWithEnv evaluates a state with an OVERRIDDEN environment.
//
// It exists so the negative controls can inject an EXECUTION
// INFRASTRUCTURE failure deterministically: the toolchain cannot be
// started, so the harness must classify the outcome as an
// infrastructure failure and MUST NOT count it as a detection.
func evaluateWithEnv(t *testing.T, root, pkg, witness string,
	env []string) stateResult {
	t.Helper()
	return evaluateWith(t, root, pkg, witness, env)
}

// evaluateWith is the SINGLE evaluation authority. The ordinary
// mutation execution and the negative controls BOTH use it, so the
// classification of a failure cannot differ between them.
//
// A nil `env` means "inherit the current environment".
func evaluateWith(t *testing.T, root, pkg, witness string,
	env []string) stateResult {
	t.Helper()
	res := stateResult{}

	// 1. Compile the package and its test binary. A compilation
	// failure is NOT a mutation detection. The implicit vet phase is
	// DISABLED so the compilation and the vet stay INDEPENDENT
	// authorities.
	bin := filepath.Join(t.TempDir(), "witness.test")
	out, code, timedOut := runGoPhase(root, env,
		"test", "-vet=off", "-c", "-o", bin, "./"+pkg)
	if timedOut {
		res.FailureKind = kindTimeout
		res.Output = bounded(out)
		return res
	}
	if code != 0 {
		// A spawn failure (exit status -1) is an INFRASTRUCTURE
		// failure; a real non-zero exit status is a COMPILATION
		// failure.
		if code < 0 {
			res.FailureKind = kindInfra
		} else {
			res.FailureKind = kindCompile
		}
		res.Output = bounded(out)
		return res
	}
	res.CompileOK = true

	// 2. Vet the package. A vet failure is NOT a mutation detection.
	out, code, timedOut = runGoPhase(root, env, "vet", "./"+pkg)
	if timedOut {
		res.FailureKind = kindTimeout
		res.Output = bounded(out)
		return res
	}
	if code != 0 {
		if code < 0 {
			res.FailureKind = kindInfra
		} else {
			res.FailureKind = kindVet
		}
		res.Output = bounded(out)
		return res
	}
	res.VetOK = true

	// 3. Run the ANCHORED named witness from the compiled test binary.
	ctx, cancel := context.WithTimeout(context.Background(), harnessTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin,
		"-test.run", "^"+witness+"$", "-test.v", "-test.count=1")
	cmd.Dir = root
	if env == nil {
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	} else {
		cmd.Env = append(env, "CGO_ENABLED=0")
	}
	runOut, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		res.FailureKind = kindTimeout
		res.Output = bounded(string(runOut))
		return res
	}
	text := string(runOut)
	res.Output = bounded(text)

	if !strings.Contains(text, "=== RUN   "+witness) {
		// The named witness did not run: the selection failed, or
		// the binary never started.
		if err != nil {
			res.FailureKind = kindInfra
			return res
		}
		res.FailureKind = kindSelection
		return res
	}
	res.WitnessExecuted = true

	if err == nil {
		res.WitnessPassed = true
		res.FailureKind = kindNone
		return res
	}

	// CORRECTION-02 (W2): the PANIC is classified BEFORE the FAIL
	// marker is consulted. A panic aborts the test binary, so the
	// `--- FAIL: <witness>` marker that Go prints for a panicking
	// test proves NOTHING about a behavioural assertion. A panic is
	// therefore NEVER a detected mutation.
	if detectPanic(text) {
		res.FailureKind = kindPanic
		return res
	}
	if strings.Contains(text, "panic: test timed out") {
		res.FailureKind = kindTimeout
		return res
	}
	// The witness RAN and failed. The failure MUST be bound to the
	// named witness to count as an expected behavioural assertion.
	if strings.Contains(text, "--- FAIL: "+witness) {
		res.FailureKind = kindAssertion
		return res
	}
	res.FailureKind = kindOther
	return res
}

// detectPanic reports whether the captured test output contains a
// PANIC.
//
// The detection is deliberately CONSERVATIVE: it looks for the
// `panic:` runtime marker and for the `--- FAIL` marker that Go emits
// together with the `goroutine ... [running]:` stack header. A
// `FAIL` marker alone is NOT a panic.
func detectPanic(text string) bool {
	if strings.Contains(text, "\npanic:") ||
		strings.HasPrefix(text, "panic:") {
		return true
	}
	return strings.Contains(text, "goroutine ") &&
		strings.Contains(text, "[running]:")
}

// hashOf returns the SHA-256 of a file inside the isolated copy.
func hashOf(t *testing.T, root, rel string) string {
	t.Helper()
	sum, err := fileHash(filepath.Join(root, rel))
	if err != nil {
		t.Fatalf("hash %s: %v", rel, err)
	}
	return sum
}

// writeFile writes content into the isolated copy.
func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, rel),
		[]byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}
