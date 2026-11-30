package domain

// The mandatory witnesses of the canonical ACT path invariant.
//
// ACT-CLINEMM-FWL-CANONICAL-ACT-PATH-01, W2 (V01..V08, V10).
//
// The V09 witness (validation invoked from a repository subdirectory) is a
// CLI-level witness and lives in the cmd/leamas test package, where the real
// command boundary is exercised.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hygieneRepo creates an empty temporary repository root.
func hygieneRepo(t *testing.T) string {
	t.Helper()
	return t.TempDir()
}

// mkdir creates a directory below the repository root.
func mkdir(t *testing.T, repoRoot, rel string) string {
	t.Helper()
	dir := filepath.Join(repoRoot, filepath.FromSlash(rel))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	return dir
}

// writeFile creates a file below the repository root.
func writeFile(t *testing.T, repoRoot, rel, content string) string {
	t.Helper()
	full := filepath.Join(repoRoot, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
	return full
}

// expectHygieneCode asserts the non-canonical ACT path rejection.
func expectHygieneCode(t *testing.T, res ValidationResult) Finding {
	t.Helper()
	if res.OK() {
		t.Fatalf("expected the forbidden ACT path to be rejected")
	}
	for _, f := range res.Findings {
		if f.Code == CodeNonCanonicalActDirectory {
			return f
		}
	}
	t.Fatalf("expected code %q, got %v", CodeNonCanonicalActDirectory, codes(res))
	return Finding{}
}

// V01 — only the canonical ACT directory exists → ACCEPT.
func TestV01CanonicalActDirectoryOnlyAccepted(t *testing.T) {
	repoRoot := hygieneRepo(t)
	writeFile(t, repoRoot, ".factory/acts/ACT-A.md", "act\n")

	res := ValidateRepositoryHygiene(repoRoot, baseLedger())
	if !res.OK() {
		t.Fatalf("expected acceptance, got %v", codes(res))
	}
}

// V02 — both ACT directories exist → REJECT.
func TestV02BothActDirectoriesRejected(t *testing.T) {
	repoRoot := hygieneRepo(t)
	writeFile(t, repoRoot, ".factory/acts/ACT-A.md", "act\n")
	writeFile(t, repoRoot, "factory/acts/ACT-A.md", "act\n")

	expectHygieneCode(t, ValidateRepositoryHygiene(repoRoot, baseLedger()))
}

// V02 RED precondition — the record-level validator alone does NOT reject a
// forbidden directory. This witnesses that the new expectation is genuinely
// new at the boundary: the semantic validator has no filesystem reach.
func TestV02PreFixSemanticValidatorAcceptedForbiddenDirectory(t *testing.T) {
	repoRoot := hygieneRepo(t)
	writeFile(t, repoRoot, "factory/acts/ACT-A.md", "act\n")

	if res := ValidateLedger(baseLedger()); !res.OK() {
		t.Fatalf("the semantic validator has no filesystem reach: %v", codes(res))
	}
}

// V03 — only the forbidden directory exists → REJECT.
func TestV03ForbiddenActDirectoryOnlyRejected(t *testing.T) {
	repoRoot := hygieneRepo(t)
	writeFile(t, repoRoot, "factory/acts/ACT-A.md", "act\n")

	f := expectHygieneCode(t, ValidateRepositoryHygiene(repoRoot, baseLedger()))
	if !strings.Contains(f.Message, CanonicalActRoot) {
		t.Fatalf("the diagnostic must name the canonical path, got %q", f.Message)
	}
}

// V04 — the forbidden directory is empty → REJECT.
func TestV04EmptyForbiddenActDirectoryRejected(t *testing.T) {
	repoRoot := hygieneRepo(t)
	mkdir(t, repoRoot, ForbiddenActRoot)

	expectHygieneCode(t, ValidateRepositoryHygiene(repoRoot, baseLedger()))
}

// V05 — the forbidden directory holds untracked/ignored content → REJECT.
func TestV05ForbiddenActDirectoryWithIgnoredContentRejected(t *testing.T) {
	repoRoot := hygieneRepo(t)
	writeFile(t, repoRoot, "factory/acts/.gitignore", "*\n")
	writeFile(t, repoRoot, "factory/acts/scratch/red-witness.txt", "witness\n")

	expectHygieneCode(t, ValidateRepositoryHygiene(repoRoot, baseLedger()))
}

// V06 — the forbidden path is a symlink (live or dangling) → REJECT.
func TestV06ForbiddenActPathSymlinkRejected(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target string
	}{
		{name: "live symlink", target: ".factory/acts"},
		{name: "dangling symlink", target: "factory/acts-missing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repoRoot := hygieneRepo(t)
			writeFile(t, repoRoot, ".factory/acts/ACT-A.md", "act\n")
			mkdir(t, repoRoot, "factory")
			link := filepath.Join(repoRoot, filepath.FromSlash(ForbiddenActRoot))
			if err := os.Symlink(tc.target, link); err != nil {
				t.Fatalf("symlink: %v", err)
			}

			f := expectHygieneCode(t, ValidateRepositoryHygiene(repoRoot, baseLedger()))
			if !strings.Contains(f.Message, "symlink") {
				t.Fatalf("the diagnostic must classify the symlink, got %q", f.Message)
			}
		})
	}
}

// V07 — neither ACT directory exists → ACCEPT.
func TestV07AbsentActDirectoriesAccepted(t *testing.T) {
	repoRoot := hygieneRepo(t)

	res := ValidateRepositoryHygiene(repoRoot, baseLedger())
	if !res.OK() {
		t.Fatalf("expected acceptance, got %v", codes(res))
	}
}

// V08 — unrelated factory/ content exists → ACCEPT.
func TestV08UnrelatedFactoryContentAccepted(t *testing.T) {
	repoRoot := hygieneRepo(t)
	writeFile(t, repoRoot, "factory/README.md", "factory tooling\n")
	writeFile(t, repoRoot, "factory/scripts/fwl/ledger-bootstrap.sh", "#!/usr/bin/env bash\n")
	writeFile(t, repoRoot, "factory/acts-not-here/notes.md", "unrelated\n")

	res := ValidateRepositoryHygiene(repoRoot, baseLedger())
	if !res.OK() {
		t.Fatalf("factory/ content is not forbidden: %v", codes(res))
	}
}

// V10 — an ACTIVE ledger reference targets the forbidden ACT root → REJECT,

// even when the forbidden path no longer exists.
func TestV10ActiveLedgerReferenceToForbiddenRootRejected(t *testing.T) {
	t.Run("evidence artifact", func(t *testing.T) {
		repoRoot := hygieneRepo(t)
		l := baseLedger()
		l.Evidence = []EvidenceRefRecord{{
			SchemaVersion: LedgerSchemaVersion,
			EvidenceID:    "EVIDENCE-A",
			Kind:          "run_receipt",
			Title:         "A receipt",
			RelativePath:  "factory/acts/ACT-A/RECEIPT.txt",
			Revision:      1,
		}}

		f := expectHygieneCode(t, ValidateRepositoryHygiene(repoRoot, l))
		if !strings.Contains(f.Path, "EVIDENCE-A") {
			t.Fatalf("the diagnostic must locate the record, got %q", f.Path)
		}
	})

	t.Run("act source reference", func(t *testing.T) {
		repoRoot := hygieneRepo(t)
		l := baseLedger()
		l.Acts = []ActExecution{{
			SchemaVersion: LedgerSchemaVersion,
			ActID:         "ACT-A",
			Verdict:       ActVerdictClosed,
			Revision:      1,
			SourceRefs:    []SourceRef{{Path: "factory/acts/ACT-A.md", StartLine: 1, EndLine: 2}},
		}}

		expectHygieneCode(t, ValidateRepositoryHygiene(repoRoot, l))
	})

	t.Run("act evidence locator", func(t *testing.T) {
		repoRoot := hygieneRepo(t)
		l := baseLedger()
		l.Acts = []ActExecution{{
			SchemaVersion:    LedgerSchemaVersion,
			ActID:            "ACT-A",
			Verdict:          ActVerdictClosed,
			Revision:         1,
			EvidenceLocators: []string{"factory/acts/ACT-A/REPORT.md"},
		}}

		expectHygieneCode(t, ValidateRepositoryHygiene(repoRoot, l))
	})

	t.Run("knowledge artifact", func(t *testing.T) {
		repoRoot := hygieneRepo(t)
		l := baseLedger()
		l.Knowledge = []Knowledge{{
			SchemaVersion: LedgerSchemaVersion,
			KnowledgeID:   "KNOWLEDGE-A",
			Title:         "A knowledge reference",
			RelativePath:  "factory/acts/ACT-A/REPORT.md",
			Revision:      1,
		}}

		f := expectHygieneCode(t, ValidateRepositoryHygiene(repoRoot, l))
		if !strings.Contains(f.Path, "KNOWLEDGE-A") {
			t.Fatalf("the diagnostic must locate the record, got %q", f.Path)
		}
	})
}

// An ARCHIVED record conserves its historical locator verbatim: history is
// never rewritten to make a repository-wide search return zero.
func TestArchivedActReferenceToForbiddenRootAccepted(t *testing.T) {
	repoRoot := hygieneRepo(t)
	l := baseLedger()
	l.Evidence = []EvidenceRefRecord{{
		SchemaVersion: LedgerSchemaVersion,
		EvidenceID:    "EVIDENCE-OLD",
		Kind:          "run_receipt",
		Title:         "A historical receipt",
		RelativePath:  "factory/acts/ACT-OLD/RECEIPT.txt",
		Revision:      1,
		Archived:      true,
	}}

	if res := ValidateRepositoryHygiene(repoRoot, l); !res.OK() {
		t.Fatalf("an archived locator is historical: %v", codes(res))
	}
}

// Prose that merely mentions the forbidden path is not a reference.
func TestProseMentioningForbiddenPathAccepted(t *testing.T) {
	repoRoot := hygieneRepo(t)
	l := baseLedger()
	l.Items[0].Title = "Consolidate factory/acts into .factory/acts"

	if res := ValidateRepositoryHygiene(repoRoot, l); !res.OK() {
		t.Fatalf("prose must not be classified as a locator: %v", codes(res))
	}
}

// A path that merely shares the prefix is not under the forbidden root.
func TestSiblingDirectoryAccepted(t *testing.T) {
	repoRoot := hygieneRepo(t)
	l := baseLedger()
	l.Evidence = []EvidenceRefRecord{{
		SchemaVersion: LedgerSchemaVersion,
		EvidenceID:    "EVIDENCE-B",
		Kind:          "run_receipt",
		Title:         "A sibling",
		RelativePath:  "factory/acts-archive/RECEIPT.txt",
		Revision:      1,
	}}

	if res := ValidateRepositoryHygiene(repoRoot, l); !res.OK() {
		t.Fatalf("a sibling directory is not the forbidden root: %v", codes(res))
	}
}
