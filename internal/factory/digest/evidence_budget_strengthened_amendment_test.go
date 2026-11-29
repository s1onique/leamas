// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget_strengthened_amendment_test.go holds
// the STRENGTHENED witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W6).
//
// The predecessor witnesses asserted the presence of a heading, the
// length of the digest or the presence of a single disposition. These
// witnesses assert the ACTUAL evidence: the exact file identity set,
// exactly one applicable disposition per eligible file, the COMPLETE
// publication of the canonical patch, and the exact payload bytes.
package digest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// evidenceSection extracts the `=== <path> ===` section of a digest.
func evidenceSection(t *testing.T, d, path string) string {
	t.Helper()
	marker := "=== " + path + " ==="
	start := strings.Index(d, marker)
	if start < 0 {
		t.Fatalf("the evidence section for %q is missing", path)
	}
	rest := d[start+len(marker):]
	if next := strings.Index(rest, "\n=== "); next >= 0 {
		return rest[:next]
	}
	return rest
}

// sectionDisposition returns the completeness disposition of a section.
func sectionDisposition(t *testing.T, section string) string {
	t.Helper()
	for _, line := range strings.Split(section, "\n") {
		if strings.HasPrefix(line, "EvidenceCompleteness: ") {
			return strings.TrimPrefix(line, "EvidenceCompleteness: ")
		}
	}
	return ""
}

// changedFileNames returns the file identities of the changed-file
// inventory section of a digest.
func changedFileNames(t *testing.T, d string) []string {
	t.Helper()
	var out []string
	inSection := false
	for _, line := range strings.Split(d, "\n") {
		if line == "## Changed files" {
			inSection = true
			continue
		}
		if inSection {
			if line == "" {
				continue
			}
			if strings.HasPrefix(line, "## ") {
				break
			}
			name := strings.Fields(line)[0]
			out = append(out, name)
		}
	}
	return out
}

// TestW6_B01_StrengthenedAggregateExceeds256KiB verifies that every
// eligible file's canonical patch is published COMPLETE and that the
// published payload equals the canonical Git patch.
//
// CORRECTION-01 (W7): the canonical comparison is made for EVERY
// eligible file, and the ACTUAL aggregate eligible patch bytes are
// measured, not estimated from the digest length.
func TestW6_B01_StrengthenedAggregateExceeds256KiB(t *testing.T) {
	dir := witnessRepo(t)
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
		t.Fatalf("B01 setup: the digest is only %d bytes", len(d))
	}
	names := changedFileNames(t, d)
	if len(names) != files {
		t.Fatalf("B01 violated: the inventory names %d files, want %d",
			len(names), files)
	}
	var aggregatePatchBytes int64
	for i := 0; i < files; i++ {
		name := fmt.Sprintf("src_%02d.go", i)
		expected, gErr := RunGit(dir, []string{
			"diff", "--unified=3", "HEAD~1..HEAD", "--", name})
		if gErr != nil {
			t.Fatalf("git diff %s: %v", name, gErr)
		}
		if expected == "" {
			t.Fatalf("B01 setup: %s has no canonical patch", name)
		}
		aggregatePatchBytes += int64(len(expected))
		section := evidenceSection(t, d, name)
		if got := sectionDisposition(t, section); got != "COMPLETE" {
			t.Fatalf("B01 violated: %s disposition = %q, want COMPLETE",
				name, got)
		}
		if !strings.Contains(section, expected) {
			t.Fatalf("B01 violated: the published payload of %s is "+
				"not the canonical Git patch", name)
		}
	}
	if aggregatePatchBytes <= 256*1024 {
		t.Fatalf("B01 setup: the ACTUAL aggregate eligible patch bytes "+
			"are only %d", aggregatePatchBytes)
	}
	if strings.Contains(d, "EvidenceCompleteness: INCOMPLETE") {
		t.Fatalf("B01 violated: an unexpected incomplete disposition")
	}
	if strings.Contains(d, "EvidenceCompleteness: UNAVAILABLE") {
		t.Fatalf("B01 violated: an unexpected unavailable disposition")
	}
}

// TestW6_B02_StrengthenedAggregateExceeds4MiB verifies the same
// obligations for evidence beyond the 4 MiB ceiling.
//
// CORRECTION-01 (W7): the ACTUAL aggregate eligible patch bytes are
// proved to exceed 4 MiB, and the published payload of EVERY eligible
// file is compared against the canonical Git bytes.
func TestW6_B02_StrengthenedAggregateExceeds4MiB(t *testing.T) {
	dir := witnessRepo(t)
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
		t.Fatalf("B02 setup: the digest is only %d bytes", len(d))
	}
	var aggregatePatchBytes int64
	for i := 0; i < files; i++ {
		name := fmt.Sprintf("big_%02d.go", i)
		expected, gErr := RunGit(dir, []string{
			"diff", "--unified=3", "HEAD~1..HEAD", "--", name})
		if gErr != nil {
			t.Fatalf("git diff %s: %v", name, gErr)
		}
		if expected == "" {
			t.Fatalf("B02 setup: %s has no canonical patch", name)
		}
		aggregatePatchBytes += int64(len(expected))
		section := evidenceSection(t, d, name)
		if got := sectionDisposition(t, section); got != "COMPLETE" {
			t.Fatalf("B02 violated: %s disposition = %q, want COMPLETE",
				name, got)
		}
		if !strings.Contains(section, expected) {
			t.Fatalf("B02 violated: the published payload of %s is "+
				"not the canonical Git patch", name)
		}
	}
	if aggregatePatchBytes <= 4*1024*1024 {
		t.Fatalf("B02 setup: the ACTUAL aggregate eligible patch bytes "+
			"are only %d, want more than 4 MiB", aggregatePatchBytes)
	}
	if strings.Contains(d, "EvidenceCompleteness: INCOMPLETE") ||
		strings.Contains(d, "EvidenceCompleteness: UNAVAILABLE") {
		t.Fatalf("B02 violated: an unexpected disposition")
	}
}

// TestW6_B19_StrengthenedPreviousGenerationBecomesEvidence verifies
// that a digest that BECOMES actual discovered repository evidence is
// excluded by body while the digest SIZE stays stable.
//
// The predecessor wrote its output OUTSIDE the repository, so the
// digest never became evidence and the amplification guard was never
// exercised.
func TestW6_B19_StrengthenedPreviousGenerationBecomesEvidence(t *testing.T) {
	for _, tc := range []struct {
		name    string
		tracked bool
	}{
		{"tracked previous generation", true},
		{"untracked previous generation", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := witnessRepo(t)
			witnessCommit(t, dir, "src.go", witnessBody(200), "add src.go")

			// The digest output lives INSIDE the repository, so it
			// becomes actual discovered evidence on the next run.
			out := filepath.Join(dir, "evidence", "digest.txt")
			if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			if err := Write(Options{
				RepoRoot: dir, Mode: ModeDirty, Output: out,
			}); err != nil {
				t.Fatalf("write: %v", err)
			}
			first, err := os.ReadFile(out)
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			if tc.tracked {
				runGit(t, dir, "add", "-A")
				runGit(t, dir, "commit", "-m", "track digest")
			}

			second := filepath.Join(dir, "evidence", "digest2.txt")
			if tc.tracked {
				// The tracked previous generation is HISTORICAL
				// evidence: the range that introduced it is the
				// comparison under review.
				if err := Write(Options{
					RepoRoot: dir, Mode: ModeRange,
					Range: "HEAD~1..HEAD", Output: second,
				}); err != nil {
					t.Fatalf("write second: %v", err)
				}
			} else if err := Write(Options{
				RepoRoot: dir, Mode: ModeDirty, Output: second,
			}); err != nil {
				t.Fatalf("write second: %v", err)
			}
			secondBytes, err := os.ReadFile(second)
			if err != nil {
				t.Fatalf("read second: %v", err)
			}
			// The previous generation is excluded by BODY, not by
			// silence: the exclusion diagnostic must be published.
			if !strings.Contains(string(secondBytes),
				"DERIVED_DIGEST_BODY_BOUNDED") &&
				!strings.Contains(string(secondBytes),
					"DIGEST_RECURSION") &&
				!strings.Contains(string(secondBytes),
					"SELF_OUTPUT_EXCLUDED") {
				t.Fatalf("B19 violated: the previous generation was " +
					"not excluded with a diagnostic")
			}
			// The SIZE stays stable: no recursive amplification.
			growth := len(secondBytes) - len(first)
			if growth > 64*1024 {
				t.Fatalf("B19 violated: the digest grew by %d bytes "+
					"when the previous generation became evidence",
					growth)
			}
		})
	}
}

// TestW6_B21_StrengthenedUnavailableComparison verifies that an
// unavailable comparison produces an explicit unavailable disposition
// and that no incorrect alternative comparison is executed.
//
// CORRECTION-01 (W7): the SPECIFIC outcome is asserted. An arbitrary
// error is NOT an acceptable outcome.
//
// The PRODUCTION renderer is exercised through the exported
// RenderRangeFileEvidence entry point with a range whose comparison
// endpoints cannot be resolved. The specific unavailable-comparison
// disposition AND the ledger accounting are asserted.
func TestW6_B21_StrengthenedUnavailableComparison(t *testing.T) {
	dir := witnessRepo(t)
	witnessCommit(t, dir, "x.go", witnessBody(100), "add x.go")

	// The comparison endpoints cannot be resolved: an empty range
	// specification yields NO comparison authority, so the renderer
	// MUST refuse to execute a diff against mutable worktree state.
	d := RenderRangeFileEvidence(dir,
		[]RangeFile{{Path: "x.go", Status: StatusModified}}, "")
	section := evidenceSection(t, d, "x.go")
	disp := sectionDisposition(t, section)
	if disp != "UNAVAILABLE" {
		t.Fatalf("B21 violated: the disposition is %q, want UNAVAILABLE. "+
			"Section:\n%s", disp, section)
	}
	if !strings.Contains(section, "COMPARISON_ENDPOINTS_UNAVAILABLE") {
		t.Fatalf("B21 violated: the unavailable-comparison reason is "+
			"missing. Section:\n%s", section)
	}
	if strings.Contains(section, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("B21 violated: an unresolvable comparison published a "+
			"COMPLETE disposition. Section:\n%s", section)
	}
	// The unavailable comparison MUST be accounted for in the ledger.
	if got := omissionField(t, d, "unavailable_evidence_files"); got != "1" {
		t.Fatalf("B21 violated: the unavailable comparison is not "+
			"accounted for in the ledger (unavailable_evidence_files=%q)",
			got)
	}
	if got := omissionField(t, d, "omitted_files"); got != "0" {
		t.Fatalf("B21 violated: the unavailable comparison was counted "+
			"as a budget rejection (omitted_files=%q)", got)
	}

	// The FULL PRODUCTION path with an unresolvable range must fail
	// closed with the SPECIFIC range-resolution diagnostic. It must
	// never publish a successful empty comparison as complete
	// evidence.
	out := filepath.Join(t.TempDir(), "next.txt")
	full, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "no-such-ref..no-such-ref", Output: out,
	})
	if err == nil {
		t.Fatalf("B21 violated: the unresolvable range produced a "+
			"digest. Digest excerpt:\n%s", witnessExcerpt(full))
	}
	if !strings.Contains(err.Error(), "failed to get range files") {
		t.Fatalf("B21 violated: the failure is not the specific "+
			"range-resolution diagnostic: %v", err)
	}
}

// TestW6_B10_InventoryAndDispositionsAreConserved verifies that the
// inventory identities and the per-file dispositions are conserved
// WITHIN their authoritative sections, not by searching arbitrary
// occurrences of the filenames throughout the digest.
func TestW6_B10_InventoryAndDispositionsAreConserved(t *testing.T) {
	dir := witnessRepo(t)
	const files = 6
	for i := 0; i < files; i++ {
		witnessWrite(t, dir, fmt.Sprintf("c_%02d.go", i), witnessBody(300))
	}
	witnessCommitAll(t, dir, "add c sources")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	names := changedFileNames(t, d)
	if len(names) != files {
		t.Fatalf("B10 violated: the inventory names %d files, want %d",
			len(names), files)
	}
	// Every inventory identity has EXACTLY ONE evidence section, and
	// every evidence section has EXACTLY ONE disposition.
	for _, name := range names {
		if strings.Count(d, "=== "+name+" ===") != 1 {
			t.Fatalf("B10 violated: %s does not have exactly one "+
				"evidence section", name)
		}
		section := evidenceSection(t, d, name)
		if got := strings.Count(section, "EvidenceCompleteness: "); got != 1 {
			t.Fatalf("B10 violated: %s has %d dispositions, want 1",
				name, got)
		}
		if got := sectionDisposition(t, section); got != "COMPLETE" {
			t.Fatalf("B10 violated: %s disposition = %q", name, got)
		}
	}
}

// TestW6_B23_LargeFixturePreservesRedactionPolicy verifies that a
// genuinely large fixture (beyond the historical publication ceilings)
// is published successfully and that the redaction policy is preserved.
//
// CORRECTION-01 (W7): a DETERMINISTIC SYNTHETIC SECRET is inserted
// into the large NON-SOURCE fixture. The secret must be redacted, and
// the SURROUNDING ordinary evidence must be preserved.
func TestW6_B23_LargeFixturePreservesRedactionPolicy(t *testing.T) {
	dir := witnessRepo(t)
	// A file beyond the historical 1 MiB blob-size gate and beyond the
	// historical 64 KiB per-file ceiling.
	const secret = "AKIAIOSFODNN7EXAMPLE"
	ordinary := witnessBody(60000)
	secretBody := "apiKey=" + secret + "\n" + ordinary + "apiKey=" + secret + "\n"
	if int64(len(secretBody)) <= 1024*1024 {
		t.Fatalf("B23 setup: the fixture is only %d bytes",
			len(secretBody))
	}
	witnessCommit(t, dir, "large.txt", secretBody, "add large")
	out := filepath.Join(t.TempDir(), "next.txt")
	content, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if _, err := WriteWithWarnings(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	}, content); err != nil {
		t.Fatalf("write: %v", err)
	}
	published, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	d := string(published)
	if !strings.Contains(d, "EvidenceCompleteness: COMPLETE") {
		t.Fatalf("B23 violated: the ordinary surrounding evidence was " +
			"not published")
	}
	if !strings.Contains(d, "REDACTION_POLICY") {
		t.Fatalf("B23 violated: the redaction policy metadata is missing")
	}
	// The synthetic secret must NOT be published verbatim.
	if strings.Contains(d, secret) {
		t.Fatalf("B23 violated: the synthetic secret was published " +
			"verbatim")
	}
	// The redaction must be DISCLOSED, and the surrounding ordinary
	// evidence must be preserved.
	if !strings.Contains(d, "REDACTED") {
		t.Fatalf("B23 violated: the redaction was not disclosed")
	}
	if !strings.Contains(d, witnessLine(0)) ||
		!strings.Contains(d, witnessLine(59999)) {
		t.Fatalf("B23 violated: the ordinary surrounding evidence was " +
			"lost by the redaction")
	}
}
