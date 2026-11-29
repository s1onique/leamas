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
func evaluate(t *testing.T, root, pkg, witness string) stateResult {
	t.Helper()
	res := stateResult{}

	// 1. Compile the package and its test binary. A compilation
	// failure is NOT a mutation detection.
	bin := filepath.Join(t.TempDir(), "witness.test")
	out, code, timedOut := runGo(root, "test", "-c", "-o", bin, "./"+pkg)
	if timedOut {
		res.FailureKind = kindTimeout
		res.Output = bounded(out)
		return res
	}
	if code != 0 {
		res.FailureKind = kindCompile
		res.Output = bounded(out)
		return res
	}
	res.CompileOK = true

	// 2. Vet the package. A vet failure is NOT a mutation detection.
	out, code, timedOut = runGo(root, "vet", "./"+pkg)
	if timedOut {
		res.FailureKind = kindTimeout
		res.Output = bounded(out)
		return res
	}
	if code != 0 {
		res.FailureKind = kindVet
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
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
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
	// The witness RAN and failed. The failure MUST be bound to the
	// named witness to count as an expected behavioural assertion.
	if strings.Contains(text, "--- FAIL: "+witness) {
		res.FailureKind = kindAssertion
		return res
	}
	if strings.Contains(text, "panic: test timed out") {
		res.FailureKind = kindTimeout
		return res
	}
	res.FailureKind = kindOther
	return res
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
	res := stateResult{}

	bin := filepath.Join(t.TempDir(), "witness.test")
	out, code, timedOut := runGoEnv(root, env, "test", "-c", "-o", bin, "./"+pkg)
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

	out, code, timedOut = runGoEnv(root, env, "vet", "./"+pkg)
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

	ctx, cancel := context.WithTimeout(context.Background(), harnessTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin,
		"-test.run", "^"+witness+"$", "-test.v", "-test.count=1")
	cmd.Dir = root
	cmd.Env = append(env, "CGO_ENABLED=0")
	runOut, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		res.FailureKind = kindTimeout
		res.Output = bounded(string(runOut))
		return res
	}
	text := string(runOut)
	res.Output = bounded(text)
	if !strings.Contains(text, "=== RUN   "+witness) {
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
	if strings.Contains(text, "--- FAIL: "+witness) {
		res.FailureKind = kindAssertion
		return res
	}
	res.FailureKind = kindOther
	return res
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
