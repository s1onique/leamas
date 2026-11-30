// SPDX-License-Identifier: Apache-2.0

// Package mutationmatrix: harness_test.go is the MUTATION DETECTION
// AUTHORITY of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-01 (W2).
//
// The predecessor harness interpreted an ARBITRARY subprocess failure
// as a successful mutation detection. A compile error, a missing test,
// a timeout or a broken execution environment therefore all counted as
// "the mutation was detected".
//
// This harness distinguishes every failure kind explicitly:
//
//	COMPILATION_FAILURE          the mutated source does not compile
//	VET_FAILURE                  the mutated source compiles but fails vet
//	TEST_SELECTION_FAILURE       the named witness does not exist
//	EXPECTED_BEHAVIORAL_ASSERTION the named witness ran and FAILED
//	TIMEOUT                      the witness did not finish in time
//	INFRASTRUCTURE_FAILURE       the execution environment broke
//	OTHER_FAILURE                an unclassified failure
//
// ONLY EXPECTED_BEHAVIORAL_ASSERTION counts as a detected mutation.
//
// The harness uses a COMPILED TEST BINARY and the ANCHORED `-test.run`
// selection, so the witness is bound to its NAME: the output must
// contain `--- FAIL: <witness>` for the failure to be accepted.
package mutationmatrix

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// failureKind classifies the outcome of one witness execution.
type failureKind string

const (
	// kindNone means the witness PASSED.
	kindNone failureKind = "NONE"

	// kindCompile means the source did not compile.
	kindCompile failureKind = "COMPILATION_FAILURE"

	// kindVet means the source compiled but failed `go vet`.
	kindVet failureKind = "VET_FAILURE"

	// kindSelection means the named witness does not exist or did not
	// run.
	kindSelection failureKind = "TEST_SELECTION_FAILURE"

	// kindAssertion means the named witness RAN and FAILED an
	// assertion. It is the ONLY kind that counts as a detected
	// mutation.
	kindAssertion failureKind = "EXPECTED_BEHAVIORAL_ASSERTION"

	// kindPanic means the named witness PANICKED.
	//
	// CORRECTION-02 (W2): a panic aborts the test binary, so the
	// `--- FAIL: <witness>` marker that Go prints for a panicking
	// test proves NOTHING about a behavioural assertion. A panic is
	// therefore NEVER a detected mutation.
	kindPanic failureKind = "PANIC"

	// kindTimeout means the witness did not finish in time.
	kindTimeout failureKind = "TIMEOUT"

	// kindInfra means the execution environment broke.
	kindInfra failureKind = "INFRASTRUCTURE_FAILURE"

	// kindOther is an unclassified failure.
	kindOther failureKind = "OTHER_FAILURE"
)

// stateResult is the outcome of ONE state (unmodified, mutated or
// restored) of ONE mutation.
type stateResult struct {
	// CompileOK reports whether the package and its test binary
	// compiled.
	CompileOK bool

	// VetOK reports whether `go vet` accepted the package.
	VetOK bool

	// WitnessExecuted reports whether the NAMED witness actually ran.
	WitnessExecuted bool

	// WitnessPassed reports whether the named witness passed.
	WitnessPassed bool

	// FailureKind classifies a failure. It is kindNone when the
	// witness passed.
	FailureKind failureKind

	// Output is the bounded diagnostic output.
	Output string

	// FileHash is the SHA-256 of the mutated production file in this
	// state.
	FileHash string
}

// detected reports whether this state is a GENUINE mutation detection.
//
// ONLY an expected behavioural assertion failure of the NAMED witness
// counts. A compilation failure, a vet failure, a missing test, a
// panic, a timeout and an infrastructure failure NEVER count.
//
// CORRECTION-02 (W2): the PANIC is explicitly excluded, because Go
// prints the named test's FAIL marker for a panicking test even
// though the panic proves nothing about a behavioural assertion.
func (r stateResult) detected() bool {
	return r.CompileOK && r.VetOK && r.WitnessExecuted &&
		!r.WitnessPassed && r.FailureKind == kindAssertion
}

// harnessTimeout bounds every harness subprocess.
const harnessTimeout = 20 * time.Minute

// runGo runs a Go toolchain command in `dir` and returns its combined
// output, its exit status and whether it timed out.
//
// A spawn failure (the toolchain could not be started at all) is
// reported as exit status -1 with timedOut=false, so the caller can
// classify it as an INFRASTRUCTURE failure.
func runGo(dir string, args ...string) (string, int, bool) {
	return runGoPhase(dir, nil, args...)
}

// runGoEnv runs a Go toolchain command with an OVERRIDDEN environment.
//
// It exists so the negative controls can inject an EXECUTION
// INFRASTRUCTURE failure deterministically.
func runGoEnv(dir string, env []string, args ...string) (string, int, bool) {
	return runGoPhase(dir, env, args...)
}

// runGoPhase is the SINGLE Go toolchain invocation seam.
//
// A nil `env` means "inherit the current environment". A non-nil
// `env` REPLACES the environment, which is how the negative controls
// remove the toolchain from PATH and deterministically produce an
// execution infrastructure failure.
//
// CORRECTION-02 (W2): the toolchain binary is resolved THROUGH the
// effective environment's PATH. When the environment does not carry a
// usable PATH, the toolchain CANNOT BE SPAWNED at all and the
// invocation reports exit status -1, which the evaluator classifies
// as an INFRASTRUCTURE failure. The infrastructure path is therefore
// genuinely exercised, not merely approximated by a broken build.
func runGoPhase(dir string, env []string, args ...string) (string, int, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), harnessTimeout)
	defer cancel()

	// The effective environment of the child process.
	childEnv := os.Environ()
	if env != nil {
		childEnv = env
	}
	childEnv = append(childEnv, "CGO_ENABLED=0")

	// Resolve the toolchain through the EFFECTIVE PATH.
	goBin, lookErr := lookPathIn(childEnv, "go")
	if lookErr != nil {
		// The toolchain cannot be started: this is an execution
		// infrastructure failure.
		return "toolchain unavailable: " + lookErr.Error(), -1, false
	}

	cmd := exec.CommandContext(ctx, goBin, args...)
	cmd.Dir = dir
	cmd.Env = childEnv
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return string(out), -1, true
	}
	if err == nil {
		return string(out), 0, false
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return string(out), exitErr.ExitCode(), false
	}
	return string(out), -1, false
}

// lookPathIn resolves `name` through the PATH carried by `env`.
//
// It exists so the negative controls can remove the Go toolchain from
// the effective PATH and produce a genuine SPAWN failure.
func lookPathIn(env []string, name string) (string, error) {
	pathValue := ""
	for _, kv := range env {
		if strings.HasPrefix(kv, "PATH=") {
			pathValue = strings.TrimPrefix(kv, "PATH=")
			break
		}
	}
	if pathValue == "" {
		return "", errors.New("PATH is not set in the effective environment")
	}
	for _, dir := range filepath.SplitList(pathValue) {
		if dir == "" {
			continue
		}
		candidate := filepath.Join(dir, name)
		info, err := os.Stat(candidate)
		if err != nil || info.IsDir() {
			continue
		}
		if info.Mode().Perm()&0o111 == 0 {
			continue
		}
		return candidate, nil
	}
	return "", fmt.Errorf("executable %q not found in PATH %q", name, pathValue)
}

// bounded truncates a diagnostic output.
func bounded(s string) string {
	if len(s) <= 6000 {
		return s
	}
	return s[:6000] + "\n...[truncated]"
}

// fileHash returns the SHA-256 of a file's bytes.
func fileHash(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// describe renders a state result for a failure message.
func describe(id string, r stateResult) string {
	return fmt.Sprintf(
		"mutation %s: compile=%v vet=%v witness_executed=%v "+
			"witness_passed=%v failure_kind=%s\noutput:\n%s",
		id, r.CompileOK, r.VetOK, r.WitnessExecuted, r.WitnessPassed,
		r.FailureKind, r.Output)
}
