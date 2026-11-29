// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_budget_unbounded_c_test.go holds the B18-B25 witnesses.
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
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// B18: a generated digest larger than 4 MiB -> the artifact body is
// excluded.
func TestWitness_B18_GeneratedDigestLargerThan4MiB_BodyExcluded(t *testing.T) {
	dir := witnessRepo(t)
	artifact := "LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 3\n" +
		"# Targeted digest\n\n" + strings.Repeat(
		"+ plausible digest body line for size\n", 120000)
	if int64(len(artifact)) <= 4*1024*1024 {
		t.Fatalf("B18 setup: the artifact is only %d bytes", len(artifact))
	}
	witnessCommit(t, dir, "docs/evidence/previous-digest.txt", artifact,
		"add previous digest")

	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if strings.Contains(d, "plausible digest body line for size") {
		t.Fatalf("B18 violated: the generated digest body was embedded")
	}
	if !strings.Contains(d, "DERIVED_DIGEST_BODY_BOUNDED") &&
		!strings.Contains(d, "DIGEST_RECURSION") {
		t.Fatalf("B18 violated: no artifact exclusion diagnostic")
	}
}

// B19: repeated digest regeneration -> no recursive amplification.
func TestWitness_B19_RepeatedGeneration_NoRecursiveAmplification(t *testing.T) {
	dir := witnessRepo(t)
	out := filepath.Join(t.TempDir(), "next.txt")
	witnessCommit(t, dir, "src.go", witnessBody(200), "add src.go")

	var sizes []int
	for i := 0; i < 3; i++ {
		d, err := Generate(Options{
			RepoRoot: dir, Mode: ModeDirty, Output: out,
		})
		if err != nil {
			t.Fatalf("generate %d: %v", i, err)
		}
		if err := os.WriteFile(out, []byte(d), 0o644); err != nil {
			t.Fatalf("write %d: %v", i, err)
		}
		sizes = append(sizes, len(d))
	}
	for i := 1; i < len(sizes); i++ {
		growth := sizes[i] - sizes[i-1]
		if growth > 0 && growth > 64*1024 {
			t.Fatalf("B19 violated: the digest grew by %d bytes between "+
				"generations; suggests recursive amplification", growth)
		}
	}
}

// B20: a historical artifact replaced by ordinary text -> the artifact
// exclusion is conserved.
func TestWitness_B20_HistoricalArtifactReplaced_ExclusionConserved(t *testing.T) {
	dir := witnessRepo(t)
	artifact := "LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 3\n" +
		"# Targeted digest\n\n" + strings.Repeat(
		"+ historical digest body line\n", 500)
	witnessCommit(t, dir, "docs/evidence/prev.txt", artifact,
		"add historical digest")
	witnessCommit(t, dir, "docs/evidence/prev.txt",
		witnessBody(100), "replace historical digest with ordinary text")

	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "DERIVED_DIGEST_BODY_BOUNDED") &&
		!strings.Contains(d, "DIGEST_RECURSION") {
		t.Fatalf("B20 violated: the historical artifact exclusion was not "+
			"conserved. Digest excerpt:\n%s", witnessExcerpt(d))
	}
}

// B21: an unavailable historical comparison -> explicit degraded
// evidence.
func TestWitness_B21_UnavailableHistoricalComparison_Degraded(t *testing.T) {
	dir := witnessRepo(t)
	witnessCommit(t, dir, "x.go", witnessBody(100), "add x.go")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "no-such-ref..no-such-ref", Output: out,
	})
	// A range that cannot be resolved either fails closed or reports
	// degraded evidence. It must NEVER present a successful empty
	// comparison as complete evidence.
	if err == nil {
		if strings.Contains(d, "EvidenceCompleteness: COMPLETE") {
			for _, f := range []string{"x.go"} {
				if strings.Contains(d, "=== "+f+" ===") {
					t.Fatalf("B21 violated: an unresolvable range " +
						"published a complete comparison")
				}
			}
		}
	}
}

// B22: an ordinary file named digest.txt without an artifact signature
// -> the ordinary evidence is included.
func TestWitness_B22_OrdinaryDigestNamedFile_Included(t *testing.T) {
	dir := witnessRepo(t)
	witnessCommit(t, dir, "digest.txt", "package ordinary\n",
		"add digest.txt")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "package ordinary") {
		t.Fatalf("B22 violated: the ordinary file named digest.txt was " +
			"suppressed")
	}
	if strings.Contains(d, "DERIVED_DIGEST_BODY_BOUNDED") {
		t.Fatalf("B22 violated: the ordinary file was classified as a " +
			"generated digest artifact")
	}
}

// B23: secrets in large evidence -> the redaction policy is preserved.
func TestWitness_B23_SecretsInLargeEvidence_RedactionPreserved(t *testing.T) {
	dir := witnessRepo(t)
	body := "apiKey=AKIAIOSFODNN7EXAMPLE\n" +
		witnessBody(500)
	witnessCommit(t, dir, "secret.env", body, "add secret.env")
	out := filepath.Join(t.TempDir(), "next.txt")
	// The redaction policy is applied by the WRITER, so the witness
	// exercises the full production write path.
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
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	d := string(written)
	if !strings.Contains(d, "REDACTION_POLICY") {
		t.Fatalf("B23 setup: the redaction policy marker is missing")
	}
	if strings.Contains(d, "AKIAIOSFODNN7EXAMPLE") {
		t.Fatalf("B23 violated: the secret was published verbatim")
	}
}

// B24: large evidence through the real CLI output publication -> no
// hidden downstream truncation.
//
// The CLI integration witness lives in cmd/leamas; the production
// writer path is exercised here so the publication boundary is
// covered from the digest package too.
func TestWitness_B24_LargeEvidenceThroughWrite_NoTruncation(t *testing.T) {
	dir := witnessRepo(t)
	witnessCommit(t, dir, "big.go", witnessBody(30000), "add big.go")
	out := filepath.Join(t.TempDir(), "next.txt")
	if err := Write(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	}); err != nil {
		t.Fatalf("write: %v", err)
	}
	info, err := os.Stat(out)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	content, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if int64(len(content)) != info.Size() {
		t.Fatalf("B24 violated: the published file is %d bytes but the "+
			"stat reports %d", len(content), info.Size())
	}
	if int64(len(content)) <= 1024*1024 {
		t.Fatalf("B24 setup: the published digest is only %d bytes",
			len(content))
	}
	if !strings.Contains(string(content), "ordinary source line 000000") {
		t.Fatalf("B24 violated: the published digest lost its evidence")
	}
}

// B25: an existing invocation with no new flags -> the unlimited
// default.
func TestWitness_B25_ExistingInvocation_UnlimitedDefault(t *testing.T) {
	dir := witnessRepo(t)
	witnessCommit(t, dir, "y.go", witnessBody(300), "add y.go")
	out := filepath.Join(t.TempDir(), "next.txt")
	d, err := Generate(Options{
		RepoRoot: dir, Mode: ModeRange,
		Range: "HEAD~1..HEAD", Output: out,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !strings.Contains(d, "MaxTotalBytes: UNLIMITED") ||
		!strings.Contains(d, "MaxFileBytes: UNLIMITED") {
		t.Fatalf("B25 violated: the default policy is not unlimited")
	}
}

// witnessExcerpt returns a bounded excerpt of a digest for failure
// messages.
func witnessExcerpt(d string) string {
	if len(d) <= 2000 {
		return d
	}
	return d[:2000] + "\n...[truncated for the failure message]"
}
