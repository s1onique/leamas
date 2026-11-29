// Package main provides the CLI argument cursor witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W1).
//
// The predecessor parsed the budget flags with a helper that reported
// the TOTAL number of argument slots the flag occupied, and the caller
// advanced the cursor by that amount IN ADDITION to the loop increment.
// The separated spelling (`--max-total-bytes 4194304`) therefore
// consumed the argument that FOLLOWED the budget value.
//
// Every successful witness below establishes:
//
//  1. exit status zero;
//  2. EXACTLY ONE writer invocation;
//  3. the correct effective budget;
//  4. the correct mode;
//  5. the correct output path.
//
// An uninitialised captured options struct can NOT satisfy a witness:
// the writer invocation itself is counted.
package main

import (
	"bytes"
	"testing"

	"github.com/s1onique/leamas/internal/factory/digest"
)

// digestCLICursorCase is one CLI argument-cursor case.
type digestCLICursorCase struct {
	name       string
	args       []string
	wantTotal  int64
	wantFile   int64
	wantMode   digest.Mode
	wantOutput string
}

// runDigestCLICursor runs the real command handler and asserts the
// full success witness.
func runDigestCLICursor(t *testing.T, tc digestCLICursorCase) {
	t.Helper()
	calls := 0
	var captured digest.Options
	code := runFactoryDigest(tc.args, &bytes.Buffer{}, &bytes.Buffer{},
		func(opts digest.Options) error {
			calls++
			captured = opts
			return nil
		})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (args=%v)", code, tc.args)
	}
	if calls != 1 {
		t.Fatalf("writer invocations = %d, want exactly 1", calls)
	}
	if captured.Budget.MaxTotalBytes != tc.wantTotal {
		t.Fatalf("effective total budget = %d, want %d",
			captured.Budget.MaxTotalBytes, tc.wantTotal)
	}
	if captured.Budget.MaxFileBytes != tc.wantFile {
		t.Fatalf("effective per-file budget = %d, want %d",
			captured.Budget.MaxFileBytes, tc.wantFile)
	}
	if captured.Mode != tc.wantMode {
		t.Fatalf("effective mode = %q, want %q", captured.Mode, tc.wantMode)
	}
	if captured.Output != tc.wantOutput {
		t.Fatalf("effective output = %q, want %q",
			captured.Output, tc.wantOutput)
	}
}

// TestDigestCLICursor_SpaceSeparatedBudgetFlagsDoNotSkipArguments
// exercises the separated spelling in every required position.
func TestDigestCLICursor_SpaceSeparatedBudgetFlagsDoNotSkipArguments(t *testing.T) {
	cases := []digestCLICursorCase{
		{
			name: "budget before mode selector",
			args: []string{
				"--max-total-bytes", "4194304",
				"--dirty",
				"--output", "/tmp/d.txt",
			},
			wantTotal:  4194304,
			wantMode:   digest.ModeDirty,
			wantOutput: "/tmp/d.txt",
		},
		{
			name: "budget between existing options",
			args: []string{
				"--dirty",
				"--max-total-bytes", "4194304",
				"--output", "/tmp/d.txt",
			},
			wantTotal:  4194304,
			wantMode:   digest.ModeDirty,
			wantOutput: "/tmp/d.txt",
		},
		{
			name: "budget at the end of the invocation",
			args: []string{
				"--dirty",
				"--output", "/tmp/d.txt",
				"--max-total-bytes", "4194304",
			},
			wantTotal:  4194304,
			wantMode:   digest.ModeDirty,
			wantOutput: "/tmp/d.txt",
		},
		{
			name: "adjacent budget flags",
			args: []string{
				"--dirty",
				"--max-total-bytes", "4194304",
				"--max-file-bytes", "65536",
				"--output", "/tmp/d.txt",
			},
			wantTotal:  4194304,
			wantFile:   65536,
			wantMode:   digest.ModeDirty,
			wantOutput: "/tmp/d.txt",
		},
		{
			name: "both budgets zero",
			args: []string{
				"--dirty",
				"--max-total-bytes", "0",
				"--max-file-bytes", "0",
				"--output", "/tmp/d.txt",
			},
			wantMode:   digest.ModeDirty,
			wantOutput: "/tmp/d.txt",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { runDigestCLICursor(t, tc) })
	}
}

// TestDigestCLICursor_InlineBudgetFlagsDoNotSkipArguments exercises the
// inline spelling (`--flag=value`) in the same positions.
func TestDigestCLICursor_InlineBudgetFlagsDoNotSkipArguments(t *testing.T) {
	cases := []digestCLICursorCase{
		{
			name: "inline total before mode",
			args: []string{
				"--max-total-bytes=4194304",
				"--dirty",
				"--output", "/tmp/d.txt",
			},
			wantTotal:  4194304,
			wantMode:   digest.ModeDirty,
			wantOutput: "/tmp/d.txt",
		},
		{
			name: "inline total between options",
			args: []string{
				"--dirty",
				"--max-total-bytes=4194304",
				"--output", "/tmp/d.txt",
			},
			wantTotal:  4194304,
			wantMode:   digest.ModeDirty,
			wantOutput: "/tmp/d.txt",
		},
		{
			name: "inline per-file between options",
			args: []string{
				"--dirty",
				"--max-file-bytes=65536",
				"--output", "/tmp/d.txt",
			},
			wantFile:   65536,
			wantMode:   digest.ModeDirty,
			wantOutput: "/tmp/d.txt",
		},
		{
			name: "inline budgets adjacent",
			args: []string{
				"--dirty",
				"--max-total-bytes=4194304",
				"--max-file-bytes=65536",
				"--output", "/tmp/d.txt",
			},
			wantTotal:  4194304,
			wantFile:   65536,
			wantMode:   digest.ModeDirty,
			wantOutput: "/tmp/d.txt",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { runDigestCLICursor(t, tc) })
	}
}

// TestDigestCLICursor_InvalidConfigurationRefusesBeforeTheWriter
// verifies that an invalid budget configuration produces a non-zero
// exit status and ZERO writer invocations.
func TestDigestCLICursor_InvalidConfigurationRefusesBeforeTheWriter(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{
			name: "separated negative total",
			args: []string{"--dirty", "--max-total-bytes", "-1",
				"--output", "/tmp/d.txt"},
		},
		{
			name: "separated malformed file",
			args: []string{"--dirty", "--max-file-bytes", "abc",
				"--output", "/tmp/d.txt"},
		},
		{
			name: "separated missing value",
			args: []string{"--dirty", "--max-total-bytes",
				"--output", "/tmp/d.txt"},
		},
		{
			name: "inline negative total",
			args: []string{"--dirty", "--max-total-bytes=-1",
				"--output", "/tmp/d.txt"},
		},
		{
			name: "inline malformed file",
			args: []string{"--dirty", "--max-file-bytes=12x",
				"--output", "/tmp/d.txt"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			code := runFactoryDigest(tc.args, &bytes.Buffer{}, &bytes.Buffer{},
				func(opts digest.Options) error {
					calls++
					return nil
				})
			if code == 0 {
				t.Fatalf("exit code = 0, want non-zero for %v", tc.args)
			}
			if calls != 0 {
				t.Fatalf("writer invocations = %d, want 0", calls)
			}
		})
	}
}
