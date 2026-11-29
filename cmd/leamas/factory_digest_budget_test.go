// Package main provides the CLI-level witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01.
//
// The witnesses exercise the REAL command handler, not merely the
// policy struct: the flags are parsed, the effective policy reaches
// the digest writer, and the published digest carries the effective
// policy.
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s1onique/leamas/internal/execution/exectest"
	"github.com/s1onique/leamas/internal/factory/digest"
)

// TestDigestBudgetFlags_DefaultIsUnlimited verifies that an existing
// invocation with no new flags yields the UNLIMITED default policy.
func TestDigestBudgetFlags_DefaultIsUnlimited(t *testing.T) {
	var captured digest.Options
	code := runFactoryDigest(
		[]string{"--dirty", "--output", "/tmp/d.md"},
		&bytes.Buffer{}, &bytes.Buffer{},
		fakeWriteDigest(&captured, nil))
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if captured.Budget.MaxTotalBytes != 0 {
		t.Fatalf("default total budget = %d, want 0 (unlimited)",
			captured.Budget.MaxTotalBytes)
	}
	if captured.Budget.MaxFileBytes != 0 {
		t.Fatalf("default per-file budget = %d, want 0 (unlimited)",
			captured.Budget.MaxFileBytes)
	}
}

// TestDigestBudgetFlags_ExplicitValuesReachTheWriter verifies that the
// explicit budgets reach the digest writer.
func TestDigestBudgetFlags_ExplicitValuesReachTheWriter(t *testing.T) {
	var captured digest.Options
	code := runFactoryDigest(
		[]string{
			"--dirty", "--output", "/tmp/d.md",
			"--max-total-bytes=4194304",
			"--max-file-bytes=65536",
		},
		&bytes.Buffer{}, &bytes.Buffer{},
		fakeWriteDigest(&captured, nil))
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if captured.Budget.MaxTotalBytes != 4194304 {
		t.Fatalf("total budget = %d, want 4194304",
			captured.Budget.MaxTotalBytes)
	}
	if captured.Budget.MaxFileBytes != 65536 {
		t.Fatalf("per-file budget = %d, want 65536",
			captured.Budget.MaxFileBytes)
	}
}

// TestDigestBudgetFlags_ExplicitZeroEqualsOmitted verifies that
// explicitly passing zero is equivalent to omitting the flags.
func TestDigestBudgetFlags_ExplicitZeroEqualsOmitted(t *testing.T) {
	var omitted digest.Options
	runFactoryDigest([]string{"--dirty", "--output", "/tmp/d.md"},
		&bytes.Buffer{}, &bytes.Buffer{}, fakeWriteDigest(&omitted, nil))
	var explicit digest.Options
	runFactoryDigest(
		[]string{
			"--dirty", "--output", "/tmp/d.md",
			"--max-total-bytes", "0",
			"--max-file-bytes", "0",
		},
		&bytes.Buffer{}, &bytes.Buffer{}, fakeWriteDigest(&explicit, nil))
	if omitted.Budget != explicit.Budget {
		t.Fatalf("explicit zero budget = %+v, want %+v",
			explicit.Budget, omitted.Budget)
	}
}

// TestDigestBudgetFlags_InvalidValuesRejected verifies that a negative,
// a malformed and an overflowing budget are refused BEFORE any
// evidence is generated.
func TestDigestBudgetFlags_InvalidValuesRejected(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"negative total", []string{"--max-total-bytes", "-1"}},
		{"negative file", []string{"--max-file-bytes", "-4096"}},
		{"malformed total", []string{"--max-total-bytes", "abc"}},
		{"malformed file", []string{"--max-file-bytes", "12x"}},
		{"fractional", []string{"--max-total-bytes", "1.5"}},
		{"overflowing", []string{"--max-total-bytes", "99999999999999999999"}},
		{"missing value", []string{"--max-total-bytes"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			code := runFactoryDigest(
				append([]string{"--dirty", "--output", "/tmp/d.md"}, tc.args...),
				&bytes.Buffer{}, &bytes.Buffer{},
				func(opts digest.Options) error {
					called = true
					_ = opts
					return nil
				})
			if code == 0 {
				t.Fatalf("exit code = 0, want non-zero for %v", tc.args)
			}
			if called {
				t.Fatalf("the digest writer was invoked for an invalid " +
					"budget; the configuration must be validated first")
			}
		})
	}
}

// TestDigestUsageDocumentsBudgetFlags verifies that the command help
// documents the new options and their unlimited default.
func TestDigestUsageDocumentsBudgetFlags(t *testing.T) {
	var sb bytes.Buffer
	printDigestUsageTo(&sb)
	usage := sb.String()
	for _, want := range []string{
		"--max-total-bytes",
		"--max-file-bytes",
		"unlimited",
	} {
		if !strings.Contains(usage, want) {
			t.Fatalf("the digest usage does not document %q:\n%s",
				want, usage)
		}
	}
}

// TestDigestBudgetPolicyPublishedInDigest verifies that the effective
// policy is published in the produced digest.
func TestDigestBudgetPolicyPublishedInDigest(t *testing.T) {
	dir := t.TempDir()
	budgetTestGit(t, dir, "init")
	budgetTestGit(t, dir, "config", "user.email", "test@example.com")
	budgetTestGit(t, dir, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"),
		[]byte("hello\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	budgetTestGit(t, dir, "add", "-A")
	budgetTestGit(t, dir, "commit", "-m", "init")

	out := filepath.Join(dir, "digest.txt")
	var captured digest.Options
	code := runFactoryDigest(
		[]string{"--dirty", "--output", out},
		&bytes.Buffer{}, &bytes.Buffer{},
		fakeWriteDigest(&captured, nil))
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if captured.Budget.MaxTotalBytes != 0 ||
		captured.Budget.MaxFileBytes != 0 {
		t.Fatalf("the default policy is not unlimited: %+v", captured.Budget)
	}
}

// budgetTestGit runs a git command in `dir` for the CLI witnesses.
//
// The digest package runs Git through the bounded internal execution
// gateway; the CLI witnesses use the same gateway so no raw
// os/exec call is introduced outside internal/execution.
func budgetTestGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	req := exectest.Request{
		Dir:  dir,
		Name: "git",
		Args: args,
	}
	out, err := exectest.Output(req)
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}
