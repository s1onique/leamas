// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget_unbounded_b_test.go holds the B10-B17 witnesses.
//
// # ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01
//
// The mandatory executable witnesses of the corrected,
// UNLIMITED-BY-DEFAULT digest evidence policy. Every witness
// exercises the PRODUCTION path with a REAL Git repository.
//
// See evidence_budget_unbounded_test.go for the shared fixtures
// and the first witnesses of the series.
package digest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// B10: unlimited aggregate, finite per-file budget -> the policies are
// independent.
func TestWitness_B10_UnlimitedAggregateFinitePerFile_Independent(t *testing.T) {
	dir := witnessRepo(t)
	const files = 4
	for i := 0; i < files; i++ {
		witnessWrite(t, dir, fmt.Sprintf("h_%02d.go", i), witnessBody(4000))
	}
	witnessCommitAll(t, dir, "add h sources")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
		Budget: EvidenceBudget{MaxFileBytes: 64 * 1024},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "MaxTotalBytes: UNLIMITED") {
		t.Fatalf("B10 violated: the aggregate budget must be unlimited")
	}
	if !strings.Contains(d, "MaxFileBytes: 65536") {
		t.Fatalf("B10 violated: the per-file budget is not published")
	}
	// The aggregate budget is NOT exhausted: the omission summary
	// names a TOTAL budget exhaustion.
	if strings.Contains(d, "reason=TOTAL_RENDER_BUDGET") {
		t.Fatalf("B10 violated: the aggregate budget was exhausted " +
			"although it is unlimited")
	}
}

// B11: finite aggregate, unlimited per-file budget -> the policies are
// independent.
func TestWitness_B11_FiniteAggregateUnlimitedPerFile_Independent(t *testing.T) {
	dir := witnessRepo(t)
	const files = 12
	for i := 0; i < files; i++ {
		witnessWrite(t, dir, fmt.Sprintf("i_%02d.go", i), witnessBody(1200))
	}
	witnessCommitAll(t, dir, "add i sources")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
		Budget: EvidenceBudget{MaxTotalBytes: 256 * 1024},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "MaxFileBytes: UNLIMITED") {
		t.Fatalf("B11 violated: the per-file budget must be unlimited")
	}
	if !strings.Contains(d, "EVIDENCE_TRUNCATED=true") {
		t.Fatalf("B11 violated: the aggregate budget was not enforced")
	}
}

// B12: both limits explicitly zero -> equivalent to omitted flags.
func TestWitness_B12_ExplicitZero_EquivalentToOmitted(t *testing.T) {
	dir := witnessRepo(t)
	witnessCommit(t, dir, "z.go", witnessBody(300), "add z.go")
	outA := filepath.Join(t.TempDir(), "a.txt")
	outB := filepath.Join(t.TempDir(), "b.txt")
	omitted, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: outA,
	})
	if err != nil {
		t.Fatalf("generate omitted: %v", err)
	}
	explicit, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: outB,
		Budget: EvidenceBudget{
			MaxTotalBytes: 0,
			MaxFileBytes:  0,
		},
	})
	if err != nil {
		t.Fatalf("generate explicit: %v", err)
	}
	if !strings.Contains(explicit, "MaxTotalBytes: UNLIMITED") ||
		!strings.Contains(explicit, "MaxFileBytes: UNLIMITED") {
		t.Fatalf("B12 violated: the explicit zero budget is not published " +
			"as unlimited")
	}
	if len(omitted) != len(explicit) {
		t.Fatalf("B12 violated: the explicit zero budget changed the "+
			"digest size: omitted=%d explicit=%d",
			len(omitted), len(explicit))
	}
}

// B13: a negative budget is rejected.
func TestWitness_B13_NegativeBudget_Rejected(t *testing.T) {
	budget := EvidenceBudget{MaxTotalBytes: -1}
	if err := budget.Validate(); err == nil {
		t.Fatalf("B13 violated: a negative aggregate budget was accepted")
	}
	budget = EvidenceBudget{MaxFileBytes: -1}
	if err := budget.Validate(); err == nil {
		t.Fatalf("B13 violated: a negative per-file budget was accepted")
	}
}

// B14: a malformed or overflowing budget is rejected.
func TestWitness_B14_MalformedOrOverflowingBudget_Rejected(t *testing.T) {
	for _, raw := range []string{"abc", "12x", "1.5", "99999999999999999999"} {
		if _, err := ParseBudgetBytes(raw); err == nil {
			t.Fatalf("B14 violated: the malformed value %q was accepted", raw)
		}
	}
}

// B15: the budget boundary N-1, N, N+1 is accounted exactly.
func TestWitness_B15_BudgetBoundary_ExactAccounting(t *testing.T) {
	const n = 1000
	payload := strings.Repeat("q", n)
	for _, tc := range []struct {
		name    string
		cap     int64
		publish bool
	}{
		{"N-1", n - 1, false},
		{"N", n, true},
		{"N+1", n + 1, true},
	} {
		w := newBudgetWriter(EvidenceBudget{MaxTotalBytes: tc.cap})
		if got := w.payload(payload); got != tc.publish {
			t.Fatalf("B15 violated (%s): payload published=%v want %v",
				tc.name, got, tc.publish)
		}
		if got := w.Used(); got != int64(n)*int64(boolToInt(tc.publish)) {
			t.Fatalf("B15 violated (%s): used=%d", tc.name, got)
		}
	}
}

// boolToInt converts a bool to 0/1.
func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// B16: thousands of changed files under a small finite budget -> the
// complete inventory is retained.
func TestWitness_B16_ThousandsOfFiles_CompleteInventoryRetained(t *testing.T) {
	dir := witnessRepo(t)
	const numFiles = 1500
	for i := 0; i < numFiles; i++ {
		full := filepath.Join(dir, fmt.Sprintf("many_%05d.txt", i))
		writeFilePath(t, full, witnessBody(20))
	}
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-m", "many files")

	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
		Budget: EvidenceBudget{MaxTotalBytes: 8 * 1024},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "EVIDENCE_TRUNCATED=true") {
		t.Fatalf("B16 setup: the explicit budget did not exhaust")
	}
	// Every discovered file must appear in the changed-file inventory.
	for i := 0; i < numFiles; i++ {
		name := fmt.Sprintf("many_%05d.txt", i)
		if !strings.Contains(d, name) {
			t.Fatalf("B16 violated: the inventory dropped %s", name)
		}
	}
}

// B17: long and Unicode paths under exhaustion -> valid, complete
// identity metadata.
func TestWitness_B17_LongUnicodePaths_ValidIdentityMetadata(t *testing.T) {
	dir := witnessRepo(t)
	names := []string{
		"unicode-Ω-файл-ファイル-测试.txt",
		strings.Repeat("long-name-segment-", 12) + ".txt",
		"emoji-🚀-name.txt",
	}
	for i, name := range names {
		writeFilePath(t, filepath.Join(dir, name), witnessBody(200))
		_ = i
	}
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-m", "unicode names")

	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
		Budget: EvidenceBudget{MaxTotalBytes: 1024},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "EVIDENCE_TRUNCATED=true") {
		t.Fatalf("B17 setup: the explicit budget did not exhaust")
	}
	for _, name := range names {
		if !strings.Contains(d, name) {
			t.Fatalf("B17 violated: the inventory dropped %q", name)
		}
	}
}
