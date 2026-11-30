// SPDX-License-Identifier: Apache-2.0

// evidence_availability_authority_test.go is the executable witness for the
// CURRENT availability of accepted evidence.
//
// The defect this witnesses is concrete: the acceptance authority
// (domain.EvaluateAcceptance) is a PURE function of the canonical state and
// never touches the filesystem. An accepted item whose evidence artifact is
// MISSING from the working tree therefore still satisfied every downstream
// prerequisite, and the canonical validation still passed. The historical
// registration-time verification was silently treated as a CURRENT
// verification.
//
// The correction separates the two concerns explicitly:
//
//   - HISTORICAL registration-time verification is a conserved record: the
//     evidence record keeps its verified flag and its artifact identity;
//   - CURRENT availability and CURRENT verification are a live property of
//     the artifact, checked against the repository.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W4.

package service

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/s1onique/leamas/internal/ledger/domain"
	"github.com/s1onique/leamas/internal/ledger/store"
)

// sha256Of returns the hexadecimal SHA-256 digest of the file at path.
func sha256Of(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// newAvailabilityFixture creates a service over a disposable repository root
// with one accepted work item backed by one verified evidence artifact.
func newAvailabilityFixture(t *testing.T) (*Service, domain.ScopedItemID, domain.EvidenceID, string) {
	t.Helper()
	repoRoot := t.TempDir()
	artifact := filepath.Join(repoRoot, "artifact.md")
	if err := os.WriteFile(artifact, []byte("evidence bytes\n"), 0o644); err != nil {
		t.Fatalf("write artifact: %v", err)
	}
	svc := New(store.New(filepath.Join(repoRoot, ".leamas", "ledger"))).WithRepoRoot(repoRoot)
	if err := svc.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}

	item, err := svc.CreateItem("tx-create", CreateItemOptions{
		EpicID:   "EPIC-A",
		ItemID:   "ITEM-1",
		Title:    "item",
		Criteria: []string{"criterion A"},
	})
	if err != nil {
		t.Fatalf("create item: %v", err)
	}
	rec, err := svc.AddEvidence("tx-evidence", AddEvidenceOptions{
		EvidenceID:   "EV-A",
		Kind:         "file",
		Title:        "artifact",
		RelativePath: "artifact.md",
		SHA256:       sha256Of(t, artifact),
		ItemID:       item.Scoped(),
		Class:        domain.EvidenceClassStructural,
		Criterion:    "criterion A",
		ByteSize:     int64(len("evidence bytes\n")),
		ExpectedRev:  item.Revision,
	})
	if err != nil {
		t.Fatalf("add evidence: %v", err)
	}
	if !rec.Verified {
		t.Fatal("expected the registered artifact to carry verified integrity")
	}
	l, err := svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	item, _ = l.ItemByScoped(item.Scoped())
	accepted, err := svc.Accept("tx-accept", AcceptOptions{
		ScopedID:    item.Scoped(),
		ExpectedRev: item.Revision,
		AcceptedBy:  "tester",
		Basis:       "fixture",
	})
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	if accepted.Acceptance != domain.AcceptanceAccepted {
		t.Fatalf("acceptance = %q, want %q", accepted.Acceptance, domain.AcceptanceAccepted)
	}
	return svc, item.Scoped(), "EV-A", artifact
}

// TestAcceptedEvidenceAvailabilityIsCurrentlyVerified proves the CURRENT
// availability authority: a previously verified artifact that BECOMES
// MISSING no longer authorizes the acceptance.
//
// The historical acceptance record is preserved: the invalidation is
// reported, never silent.
func TestAcceptedEvidenceAvailabilityIsCurrentlyVerified(t *testing.T) {
	svc, itemID, evidenceID, artifact := newAvailabilityFixture(t)

	l, err := svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	item, ok := l.ItemByScoped(itemID)
	if !ok {
		t.Fatal("the work item disappeared")
	}
	if !domain.CurrentlyAuthorizedWithArtifacts(svc.RepoRoot(), l, item) {
		t.Fatal("expected the accepted item to be currently authorized while the artifact exists")
	}

	// The artifact becomes missing.
	if err := os.Remove(artifact); err != nil {
		t.Fatalf("remove artifact: %v", err)
	}
	l, err = svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	rec, ok := l.EvidenceByID(evidenceID)
	if !ok {
		t.Fatal("the evidence record disappeared")
	}
	if !rec.Verified {
		t.Fatal("expected the historical verification flag to be preserved")
	}
	validation := domain.RevalidateEvidence(svc.RepoRoot(), rec)
	if validation.Valid {
		t.Fatal("expected the revalidation of a missing artifact to fail")
	}
}

// TestMismatchedReplacementDoesNotInheritVerification proves that a
// mismatched replacement artifact does NOT inherit the previous
// verification: the declared identity is what counts.
func TestMismatchedReplacementDoesNotInheritVerification(t *testing.T) {
	svc, _, evidenceID, artifact := newAvailabilityFixture(t)

	if err := os.WriteFile(artifact, []byte("different bytes\n"), 0o644); err != nil {
		t.Fatalf("modify artifact: %v", err)
	}
	l, err := svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	rec, ok := l.EvidenceByID(evidenceID)
	if !ok {
		t.Fatal("the evidence record disappeared")
	}
	validation := domain.RevalidateEvidence(svc.RepoRoot(), rec)
	if validation.Valid {
		t.Fatal("expected the revalidation of a modified artifact to fail")
	}
}

// TestMissingArtifactDoesNotAuthorizeDownstreamPrerequisite is the decisive
// authority-gap witness.
//
// The accepted item's artifact becomes MISSING. The accepted item must no
// longer satisfy a downstream prerequisite: the downstream obligation is
// blocked until the supporting evidence is available again.
//
// The historical acceptance record is preserved on the item: the
// invalidation is reported, never silently erased.
func TestMissingArtifactDoesNotAuthorizeDownstreamPrerequisite(t *testing.T) {
	svc, itemID, _, artifact := newAvailabilityFixture(t)

	// A dependent obligation whose only blocking prerequisite is the
	// accepted item.
	dependent, err := svc.CreateItem("tx-dep", CreateItemOptions{
		EpicID:   "EPIC-A",
		ItemID:   "ITEM-2",
		Title:    "dependent",
		Criteria: []string{"criterion D"},
	})
	if err != nil {
		t.Fatalf("create dependent: %v", err)
	}
	linked, err := svc.Link("tx-link", LinkOptions{
		From:        dependent.Scoped(),
		To:          itemID,
		Kind:        domain.DependencyBlocks,
		ExpectedRev: dependent.Revision,
	})
	if err != nil {
		t.Fatalf("link: %v", err)
	}

	l, err := svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !domain.IsReady(l, linked, false) {
		t.Fatal("expected the dependent obligation to be ready while the artifact exists")
	}

	// The artifact becomes missing: the prerequisite is no longer
	// currently authorized.
	if err := os.Remove(artifact); err != nil {
		t.Fatalf("remove artifact: %v", err)
	}
	l, err = svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	item, _ := l.ItemByScoped(itemID)
	if item.Acceptance != domain.AcceptanceAccepted {
		t.Fatalf("acceptance = %q, want the historical acceptance %q to be preserved",
			item.Acceptance, domain.AcceptanceAccepted)
	}
	if domain.CurrentlyAuthorizedWithArtifacts(svc.RepoRoot(), l, item) {
		t.Fatal("expected the accepted item to no longer be currently authorized " +
			"while its evidence artifact is missing")
	}
	if domain.IsReadyWithArtifacts(svc.RepoRoot(), l, linked, false) {
		t.Fatal("expected the dependent obligation to be blocked by the " +
			"unavailable prerequisite")
	}
}

// discriminator: the artifact restored with its EXACT original bytes
// regains its current verification.
func TestRestoredArtifactRegainsCurrentVerification(t *testing.T) {
	svc, _, evidenceID, artifact := newAvailabilityFixture(t)

	original, err := os.ReadFile(artifact)
	if err != nil {
		t.Fatalf("read artifact: %v", err)
	}
	if err := os.Remove(artifact); err != nil {
		t.Fatalf("remove artifact: %v", err)
	}
	l, err := svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	rec, _ := l.EvidenceByID(evidenceID)
	if domain.RevalidateEvidence(svc.RepoRoot(), rec).Valid {
		t.Fatal("expected the revalidation of a missing artifact to fail")
	}

	if err := os.WriteFile(artifact, original, 0o644); err != nil {
		t.Fatalf("restore artifact: %v", err)
	}
	l, err = svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	rec, _ = l.EvidenceByID(evidenceID)
	if !domain.RevalidateEvidence(svc.RepoRoot(), rec).Valid {
		t.Fatal("expected the restored artifact to regain its current verification")
	}
}
