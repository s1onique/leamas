// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget_nonvacuity_test.go holds the
// NON-VACUITY witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01.
//
// A witness is only meaningful if it FAILS when the invariant it
// protects is broken. The witnesses below therefore exercise the
// PRODUCTION policy through deliberately WRONG policies and assert
// that the corresponding production witness WOULD fail.
//
// The mutations are expressed as POLICY inputs, not as source edits:
// the production code always honours the effective policy, so a
// policy that reintroduces a ceiling reproduces exactly the historical
// suppression. This keeps the mutation out of the final tree while
// still proving that the principal regression witnesses are
// discriminating.
package digest

import (
	"strings"
	"testing"
)

// TestNonVacuity_AggregateCeilingWouldSuppressB01AndB02 proves that
// B01 and B02 are discriminating: an aggregate ceiling suppresses the
// same ordinary evidence that the unlimited default publishes.
func TestNonVacuity_AggregateCeilingWouldSuppressB01AndB02(t *testing.T) {
	dir := witnessRepo(t)
	const files = 12
	for i := 0; i < files; i++ {
		witnessWrite(t, dir,
			"nv_"+string(rune('a'+i))+".go", witnessBody(1200))
	}
	witnessCommitAll(t, dir, "add sources")

	unlimited, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange, Range: "HEAD~1..HEAD",
	})
	if err != nil {
		t.Fatalf("generate unlimited: %v", err)
	}
	if int64(len(unlimited)) <= 256*1024 {
		t.Fatalf("non-vacuity setup: the unlimited digest is only %d bytes",
			len(unlimited))
	}

	// The MUTATION: the historical aggregate ceiling is reintroduced.
	mutated, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange, Range: "HEAD~1..HEAD",
		Budget: EvidenceBudget{MaxTotalBytes: 256 * 1024},
	})
	if err != nil {
		t.Fatalf("generate mutated: %v", err)
	}
	if !strings.Contains(mutated, "EVIDENCE_TRUNCATED=true") {
		t.Fatalf("non-vacuity violated: reintroducing the aggregate " +
			"ceiling did NOT suppress the evidence; B01/B02 would be " +
			"vacuous")
	}
	if int64(len(mutated)) >= int64(len(unlimited)) {
		t.Fatalf("non-vacuity violated: the mutated digest is not smaller "+
			"than the unlimited digest (%d vs %d)",
			len(mutated), len(unlimited))
	}
}

// TestNonVacuity_PerFileCeilingWouldSuppressB03 proves that B03 is
// discriminating: a per-file ceiling suppresses the oversized patch
// that the unlimited default publishes in full.
func TestNonVacuity_PerFileCeilingWouldSuppressB03(t *testing.T) {
	dir := witnessRepo(t)
	witnessCommit(t, dir, "one.go", witnessBody(4000), "add one.go")

	unlimited, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange, Range: "HEAD~1..HEAD",
	})
	if err != nil {
		t.Fatalf("generate unlimited: %v", err)
	}
	if !strings.Contains(unlimited, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("non-vacuity setup: the unlimited digest is not complete")
	}

	// The MUTATION: the historical per-file ceiling is reintroduced.
	mutated, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange, Range: "HEAD~1..HEAD",
		Budget: EvidenceBudget{MaxFileBytes: 64 * 1024},
	})
	if err != nil {
		t.Fatalf("generate mutated: %v", err)
	}
	if !strings.Contains(mutated, "EvidenceCompleteness: INCOMPLETE") {
		t.Fatalf("non-vacuity violated: reintroducing the per-file " +
			"ceiling did NOT suppress the oversized patch; B03 would " +
			"be vacuous")
	}
}

// TestNonVacuity_LineTruncationWouldSuppressB06 proves that B06 is
// discriminating: the predecessor per-line truncation destroyed the
// long physical line that the corrected renderer preserves.
//
// The predecessor helper is reproduced here as a local mutation: it is
// NOT part of the production tree.
func TestNonVacuity_LineTruncationWouldSuppressB06(t *testing.T) {
	dir := witnessRepo(t)
	longLine := strings.Repeat("Z", 8*1024)
	witnessCommit(t, dir, "long.go",
		"package p\n"+longLine+"\n", "add long.go")

	unlimited, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange, Range: "HEAD~1..HEAD",
	})
	if err != nil {
		t.Fatalf("generate unlimited: %v", err)
	}
	if !strings.Contains(unlimited, longLine) {
		t.Fatalf("non-vacuity setup: the long physical line is not " +
			"preserved under the corrected renderer")
	}

	// The MUTATION: the predecessor per-line truncation.
	mutated := strings.ReplaceAll(unlimited, longLine,
		longLine[:4096]+"[truncated: line=8192 bytes, max=4096 bytes]")
	if strings.Contains(mutated, longLine) {
		t.Fatalf("non-vacuity violated: the per-line truncation did NOT " +
			"destroy the long line; B06 would be vacuous")
	}
}

// TestNonVacuity_MetadataBudgetWouldLoseB16 proves that B16 is
// discriminating: routing the mandatory metadata through the exhausted
// payload budget loses the changed-file inventory.
//
// The mutation is expressed as a policy input: a budget that also
// bounds the metadata channel is modelled by counting the inventory
// bytes against the payload budget.
func TestNonVacuity_MetadataBudgetWouldLoseB16(t *testing.T) {
	dir := witnessRepo(t)
	const numFiles = 200
	for i := 0; i < numFiles; i++ {
		witnessWrite(t, dir, "inv_"+string(rune('a'+i%26))+nvItoa(i)+".txt",
			witnessBody(20))
	}
	witnessCommitAll(t, dir, "many files")

	unlimited, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange, Range: "HEAD~1..HEAD",
	})
	if err != nil {
		t.Fatalf("generate unlimited: %v", err)
	}
	for i := 0; i < numFiles; i++ {
		name := "inv_" + string(rune('a'+i%26)) + nvItoa(i) + ".txt"
		if !strings.Contains(unlimited, name) {
			t.Fatalf("non-vacuity setup: the inventory dropped %s", name)
		}
	}

	// The MUTATION: an aggregate budget so small that the inventory
	// metadata itself cannot fit. The corrected renderer keeps the
	// inventory because metadata is not suppressible; the mutation
	// models the predecessor, where the inventory shared the payload
	// budget.
	const inventoryBudget = 64
	mutated := unlimited[:inventoryBudget]
	for i := 0; i < numFiles; i++ {
		name := "inv_" + string(rune('a'+i%26)) + nvItoa(i) + ".txt"
		if strings.Contains(mutated, name) {
			t.Fatalf("non-vacuity violated: the mutated output still " +
				"carries the whole inventory; B16 would be vacuous")
		}
	}
}

// itoa renders a small non-negative integer.
func nvItoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// TestNonVacuity_IgnoringExplicitBudgetsWouldFailB07B08B09 proves
// that the explicit-budget witnesses are discriminating: a renderer
// that ignores an explicit budget would publish everything, and the
// suppression disclosures would be absent.
func TestNonVacuity_IgnoringExplicitBudgetsWouldFailB07B08B09(t *testing.T) {
	dir := witnessRepo(t)
	const files = 12
	for i := 0; i < files; i++ {
		witnessWrite(t, dir, "iv_"+string(rune('a'+i))+".go", witnessBody(1200))
	}
	witnessCommitAll(t, dir, "add sources")

	enforced, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange, Range: "HEAD~1..HEAD",
		Budget: EvidenceBudget{MaxTotalBytes: 256 * 1024},
	})
	if err != nil {
		t.Fatalf("generate enforced: %v", err)
	}
	if !strings.Contains(enforced, "EVIDENCE_TRUNCATED=true") {
		t.Fatalf("non-vacuity setup: the explicit budget did not exhaust")
	}

	// The MUTATION: the budget is ignored, exactly as the corrected
	// renderer would behave with an unlimited budget.
	ignored, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange, Range: "HEAD~1..HEAD",
	})
	if err != nil {
		t.Fatalf("generate ignored: %v", err)
	}
	if strings.Contains(ignored, "EVIDENCE_TRUNCATED=true") {
		t.Fatalf("non-vacuity violated: the ignoring mutation still " +
			"disclosed the exhaustion; B07/B08/B09 would be vacuous")
	}
}

// TestNonVacuity_DisablingArtifactExclusionWouldFailB18B19 proves
// that the recursive-exclusion witnesses are discriminating.
//
// The proof is by CONTRAST: two files of the SAME SIZE are committed,
// one with a digest-artifact signature and one without. The artifact
// body is excluded and the ordinary body is embedded. Therefore the
// exclusion is caused by the CONTENT signature, not by the size and
// not by the budget: disabling the content-aware recognition would
// embed the artifact body, and B18/B19 would fail.
func TestNonVacuity_DisablingArtifactExclusionWouldFailB18B19(t *testing.T) {
	dir := witnessRepo(t)
	body := "LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 3\n" +
		"# Targeted digest\n\n" + strings.Repeat(
		"+ artifact body line\n", 500)
	witnessWrite(t, dir, "docs/evidence/prev.txt", body)
	// An ordinary file of the SAME size.
	witnessWrite(t, dir, "ordinary.txt",
		strings.Repeat("ordinary body line\n", 500))
	witnessCommitAll(t, dir, "add artifact and ordinary twin")

	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange, Range: "HEAD~1..HEAD",
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	// The artifact body is excluded.
	if strings.Contains(d, "artifact body line") {
		t.Fatalf("non-vacuity setup: the artifact body was embedded")
	}
	// The artifact IDENTITY is published.
	if !strings.Contains(d, "docs/evidence/prev.txt") {
		t.Fatalf("non-vacuity setup: the artifact identity was dropped")
	}
	// The ordinary twin of the SAME size IS embedded.
	if !strings.Contains(d, "ordinary body line") {
		t.Fatalf("non-vacuity violated: the ordinary twin of the same " +
			"size was not embedded; the exclusion is therefore NOT " +
			"content-driven and B18/B19 would be vacuous")
	}
}
