// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget_unbounded_test.go holds the
// mandatory executable witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01.
//
// The witnesses exercise the PRODUCTION path (Generate / Write) with
// REAL Git repositories. They are not mock-writer tests: every
// assertion is made against a rendered digest that a real repository
// produced.
//
// The witness IDs follow the ACT:
//
//	B01 aggregate ordinary evidence exceeds 256 KiB
//	B02 aggregate ordinary evidence exceeds 4 MiB
//	B03 single patch exceeds 64 KiB
//	B04 ordinary text file exceeds 1 MiB
//	B05 large source blob with a small patch
//	B06 physical patch line exceeds 4 KiB
//	B07 explicit 256 KiB aggregate budget
//	B08 explicit 4 MiB aggregate budget
//	B09 explicit finite per-file budget
//	B10 unlimited aggregate, finite per-file budget
//	B11 finite aggregate, unlimited per-file budget
//	B12 both limits explicitly zero
//	B13 negative budget
//	B14 malformed or overflowing budget
//	B15 budget boundary: N-1, N, N+1
//	B16 thousands of changed files under a small finite budget
//	B17 long and Unicode paths under exhaustion
//	B18 generated digest larger than 4 MiB
//	B19 repeated digest regeneration
//	B20 historical artifact replaced by ordinary text
//	B21 unavailable historical comparison
//	B22 ordinary file named digest.txt without artifact signature
//	B23 secrets in large evidence
//	B24 large evidence through real CLI output publication
//	B25 existing invocation with no new flags
package digest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// witnessRepo creates a Git repository with a two-commit seed history.
func witnessRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)
	return dir
}

// witnessLine builds a deterministic ordinary source line.
func witnessLine(index int) string {
	return fmt.Sprintf("ordinary source line %06d with stable content\n", index)
}

// witnessBody builds a body of `lines` ordinary source lines.
func witnessBody(lines int) string {
	var sb strings.Builder
	for i := 0; i < lines; i++ {
		sb.WriteString(witnessLine(i))
	}
	return sb.String()
}

// witnessWrite writes `content` to `relPath` without committing it.
func witnessWrite(t *testing.T, dir, relPath, content string) {
	t.Helper()
	writeFilePath(t, filepath.Join(dir, relPath), content)
}

// witnessCommitAll commits every change in the repository.
func witnessCommitAll(t *testing.T, dir, message string) {
	t.Helper()
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-m", message)
}

// witnessCommit writes `content` to `relPath` and commits it.
func witnessCommit(t *testing.T, dir, relPath, content, message string) {
	t.Helper()
	full := filepath.Join(dir, relPath)
	writeFilePath(t, full, content)
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-m", message)
}

// B01: aggregate ordinary evidence exceeds 256 KiB -> all eligible
// patches are included.
func TestWitness_B01_AggregateExceeds256KiB_AllPatchesIncluded(t *testing.T) {
	dir := witnessRepo(t)
	// 12 files x ~40 KiB each => ~480 KiB of ordinary evidence.
	const files = 12
	const lines = 1200
	for i := 0; i < files; i++ {
		witnessWrite(t, dir, fmt.Sprintf("src_%02d.go", i), witnessBody(lines))
	}
	witnessCommitAll(t, dir, "add sources")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if int64(len(d)) <= 256*1024 {
		t.Fatalf("B01 setup: the digest is only %d bytes; the fixture "+
			"must exceed the historical 256 KiB ceiling", len(d))
	}
	for i := 0; i < files; i++ {
		name := fmt.Sprintf("src_%02d.go", i)
		if !strings.Contains(d, "=== "+name+" ===") {
			t.Fatalf("B01 violated: eligible patch %s was dropped", name)
		}
		if !strings.Contains(d, "EvidenceCompleteness: COMPLETE") {
			t.Fatalf("B01 violated: no completeness disposition published")
		}
	}
	if strings.Contains(d, "EVIDENCE_TRUNCATED=true") {
		t.Fatalf("B01 violated: the unlimited default truncated evidence")
	}
}

// B02: aggregate ordinary evidence exceeds 4 MiB -> all eligible
// patches are included.
func TestWitness_B02_AggregateExceeds4MiB_AllPatchesIncluded(t *testing.T) {
	dir := witnessRepo(t)
	// 10 files x ~500 KiB each => ~5 MiB of ordinary evidence.
	const files = 10
	const lines = 12000
	for i := 0; i < files; i++ {
		witnessWrite(t, dir, fmt.Sprintf("big_%02d.go", i), witnessBody(lines))
	}
	witnessCommitAll(t, dir, "add big sources")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if int64(len(d)) <= 4*1024*1024 {
		t.Fatalf("B02 setup: the digest is only %d bytes; the fixture "+
			"must exceed 4 MiB", len(d))
	}
	for i := 0; i < files; i++ {
		name := fmt.Sprintf("big_%02d.go", i)
		if !strings.Contains(d, "=== "+name+" ===") {
			t.Fatalf("B02 violated: eligible patch %s was dropped", name)
		}
	}
	if strings.Contains(d, "EVIDENCE_TRUNCATED=true") {
		t.Fatalf("B02 violated: the unlimited default truncated evidence")
	}
}

// B03: a single patch exceeds 64 KiB -> the full patch is included.
func TestWitness_B03_SinglePatchExceeds64KiB_FullPatchIncluded(t *testing.T) {
	dir := witnessRepo(t)
	witnessCommit(t, dir, "one.go", witnessBody(4000), "add one.go")
	patchRaw, err := RunGit(dir, []string{
		"diff", "--unified=3", "HEAD~1..HEAD", "--", "one.go"})
	if err != nil {
		t.Fatalf("git diff: %v", err)
	}
	if int64(len(patchRaw)) <= 64*1024 {
		t.Fatalf("B03 setup: the patch is only %d bytes", len(patchRaw))
	}
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("B03 violated: the oversized patch was not published "+
			"as complete. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if strings.Contains(d, "EvidenceCompleteness: INCOMPLETE") {
		t.Fatalf("B03 violated: the oversized patch was suppressed")
	}
	// The published patch bytes must match the canonical Git evidence.
	if !strings.Contains(d, patchRaw) {
		t.Fatalf("B03 violated: the published patch is not the canonical " +
			"Git-generated patch")
	}
}

// B04: an ordinary text file exceeds 1 MiB -> no size-only suppression.
func TestWitness_B04_OrdinaryTextExceeds1MiB_NoSizeOnlySuppression(t *testing.T) {
	dir := witnessRepo(t)
	body := witnessBody(30000)
	if int64(len(body)) <= 1024*1024 {
		t.Fatalf("B04 setup: the body is only %d bytes", len(body))
	}
	witnessCommit(t, dir, "huge.go", body, "add huge.go")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if strings.Contains(d, "LARGE_FILE_EVIDENCE_BOUNDED") {
		t.Fatalf("B04 violated: an ordinary 1 MiB+ text file was " +
			"suppressed by its size")
	}
	if strings.Contains(d, "Classification: BOUNDED_BODY") {
		t.Fatalf("B04 violated: an ordinary 1 MiB+ text file was " +
			"classified as BOUNDED_BODY")
	}
	if !strings.Contains(d, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("B04 violated: the ordinary large file was not published")
	}
}

// B05: a large source blob with a small patch -> the full patch is
// included.
func TestWitness_B05_LargeSourceBlobSmallPatch_FullPatchIncluded(t *testing.T) {
	dir := witnessRepo(t)
	// A 1.5 MiB source file, then a one-line change.
	big := witnessBody(45000)
	witnessCommit(t, dir, "big.go", big, "add big.go")
	witnessCommit(t, dir, "big.go",
		big+"// a single trailing change\n", "change big.go")

	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("B05 violated: the small patch on a large blob was "+
			"suppressed. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if !strings.Contains(d, "a single trailing change") {
		t.Fatalf("B05 violated: the patch body was not published")
	}
	if strings.Contains(d, "LARGE_FILE_EVIDENCE_BOUNDED") {
		t.Fatalf("B05 violated: the blob size suppressed the evidence")
	}
}

// B06: a physical patch line exceeds 4 KiB -> the line is preserved.
func TestWitness_B06_LongPhysicalLine_Preserved(t *testing.T) {
	dir := witnessRepo(t)
	longLine := strings.Repeat("Z", 8*1024)
	witnessCommit(t, dir, "long.go",
		"package p\n"+longLine+"\n", "add long.go")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, longLine) {
		t.Fatalf("B06 violated: the long physical line was truncated")
	}
	if strings.Contains(d, "[truncated: line=") {
		t.Fatalf("B06 violated: the digest reports a line truncation")
	}
}

// B07: an explicit 256 KiB aggregate budget -> truthful suppression.
func TestWitness_B07_Explicit256KiBAggregate_TruthfulSuppression(t *testing.T) {
	dir := witnessRepo(t)
	const files = 12
	for i := 0; i < files; i++ {
		witnessWrite(t, dir, fmt.Sprintf("f_%02d.go", i), witnessBody(1200))
	}
	witnessCommitAll(t, dir, "add f sources")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
		Budget: EvidenceBudget{MaxTotalBytes: 256 * 1024},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "EVIDENCE_TRUNCATED=true") {
		t.Fatalf("B07 violated: the explicit budget did not disclose the "+
			"exhaustion. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if !strings.Contains(d, "EvidenceCompleteness: INCOMPLETE") {
		t.Fatalf("B07 violated: the suppressed file has no completeness " +
			"disposition")
	}
	if !strings.Contains(d, "MaxTotalBytes: 262144") {
		t.Fatalf("B07 violated: the effective policy is not published")
	}
}

// B08: an explicit 4 MiB aggregate budget -> the finite budget is
// enforced.
func TestWitness_B08_Explicit4MiBAggregate_FiniteBudgetEnforced(t *testing.T) {
	dir := witnessRepo(t)
	const files = 10
	for i := 0; i < files; i++ {
		witnessWrite(t, dir, fmt.Sprintf("g_%02d.go", i), witnessBody(12000))
	}
	witnessCommitAll(t, dir, "add g sources")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
		Budget: EvidenceBudget{MaxTotalBytes: 4 * 1024 * 1024},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "MaxTotalBytes: 4194304") {
		t.Fatalf("B08 violated: the effective policy is not published")
	}
	if !strings.Contains(d, "EVIDENCE_TRUNCATED=true") {
		t.Fatalf("B08 violated: the explicit 4 MiB budget did not " +
			"disclose the exhaustion")
	}
}

// B09: an explicit finite per-file budget -> truthful per-file
// suppression.
func TestWitness_B09_ExplicitPerFileBudget_TruthfulSuppression(t *testing.T) {
	dir := witnessRepo(t)
	witnessCommit(t, dir, "one.go", witnessBody(4000), "add one.go")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
		Budget: EvidenceBudget{MaxFileBytes: 64 * 1024},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "EvidenceCompleteness: INCOMPLETE") {
		t.Fatalf("B09 violated: the per-file budget did not suppress the "+
			"oversized patch. Digest excerpt:\n%s", witnessExcerpt(d))
	}
	if !strings.Contains(d, "PATCH_BYTES_EXCEED_PER_FILE_BUDGET") {
		t.Fatalf("B09 violated: the suppression reason is not truthful")
	}
	if !strings.Contains(d, "MaxFileBytes: 65536") {
		t.Fatalf("B09 violated: the effective policy is not published")
	}
}
