package service

// The evidence REPOINT mutation: a byte-identical artifact relocation.
//
// ACT-CLINEMM-FWL-CANONICAL-ACT-PATH-01, W4/W5: the active evidence locators
// of the ledger must follow the ACT documents to their canonical root. The
// relocation is a SUPPORTED ledger mutation, not a hand edit of the canonical
// JSON records.

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/s1onique/leamas/internal/ledger/domain"
	"github.com/s1onique/leamas/internal/ledger/store"
)

// repointFixture creates a repository with one verified evidence artifact and
// returns the service, the repository root, the artifact bytes and the record.
func repointFixture(t *testing.T) (*Service, string, []byte, domain.EvidenceRefRecord) {
	t.Helper()
	repoRoot := t.TempDir()
	svc := New(store.New(filepath.Join(repoRoot, ".leamas", "ledger"))).WithRepoRoot(repoRoot)
	if err := svc.Init(); err != nil {
		t.Fatalf("init ledger: %v", err)
	}
	created := createItem(t, svc, "EPIC-A", "ITEM-1", "canonical ACT path")

	payload := []byte("receipt bytes\n")
	oldRel := "factory/acts/ACT-A/RECEIPT.txt"
	oldAbs := filepath.Join(repoRoot, filepath.FromSlash(oldRel))
	if err := os.MkdirAll(filepath.Dir(oldAbs), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(oldAbs, payload, 0o644); err != nil {
		t.Fatalf("write artifact: %v", err)
	}
	digest := hex.EncodeToString(sha256Sum(payload))

	rec, err := svc.AddEvidence("tx-evidence", AddEvidenceOptions{
		EvidenceID:   "EVIDENCE-A",
		Kind:         "run_receipt",
		Title:        "A receipt",
		RelativePath: oldRel,
		SHA256:       digest,
		ItemID:       created.Scoped(),
		Quality:      domain.EvidenceQualityVerified,
		Class:        domain.EvidenceClassLiveQualification,
		Criterion:    "the receipt is durable",
		ExpectedRev:  currentRevision(t, svc, created.Scoped()),
	})
	if err != nil {
		t.Fatalf("add evidence: %v", err)
	}
	return svc, repoRoot, payload, rec
}

// sha256Sum returns the SHA-256 digest of the payload.
func sha256Sum(payload []byte) []byte {
	sum := sha256.Sum256(payload)
	return sum[:]
}

// TestRepointEvidenceMovesAByteIdenticalArtifact proves the supported
// relocation: the locator moves, the identity and the binding are conserved.
func TestRepointEvidenceMovesAByteIdenticalArtifact(t *testing.T) {
	svc, repoRoot, payload, rec := repointFixture(t)

	newRel := ".factory/acts/ACT-A/RECEIPT.txt"
	newAbs := filepath.Join(repoRoot, filepath.FromSlash(newRel))
	if err := os.MkdirAll(filepath.Dir(newAbs), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(newAbs, payload, 0o644); err != nil {
		t.Fatalf("write relocated artifact: %v", err)
	}

	moved, err := svc.RepointEvidence("tx-repoint", RepointEvidenceOptions{
		EvidenceID:   rec.EvidenceID,
		RelativePath: newRel,
		ExpectedRev:  rec.Revision,
	})
	if err != nil {
		t.Fatalf("repoint: %v", err)
	}
	if moved.RelativePath != newRel {
		t.Fatalf("expected the new locator %s, got %s", newRel, moved.RelativePath)
	}
	if moved.SHA256 != rec.SHA256 || moved.ByteSize != rec.ByteSize {
		t.Fatalf("the artifact identity changed: %+v -> %+v", rec, moved)
	}
	if moved.Criterion != rec.Criterion || moved.Class != rec.Class || moved.ItemID != rec.ItemID {
		t.Fatalf("the claim binding changed: %+v -> %+v", rec, moved)
	}
	if moved.Revision != rec.Revision+1 {
		t.Fatalf("expected the revision to advance, got %d", moved.Revision)
	}

	state, err := svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	stored, ok := state.EvidenceByID(rec.EvidenceID)
	if !ok {
		t.Fatal("the evidence record disappeared")
	}
	if stored.RelativePath != newRel {
		t.Fatalf("expected the persisted locator %s, got %s", newRel, stored.RelativePath)
	}
}

// TestRepointEvidenceRefusesADifferentArtifact proves the relocation never
// substitutes different bytes.
func TestRepointEvidenceRefusesADifferentArtifact(t *testing.T) {
	svc, repoRoot, _, rec := repointFixture(t)

	newRel := ".factory/acts/ACT-A/RECEIPT.txt"
	newAbs := filepath.Join(repoRoot, filepath.FromSlash(newRel))
	if err := os.MkdirAll(filepath.Dir(newAbs), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(newAbs, []byte("different bytes\n"), 0o644); err != nil {
		t.Fatalf("write artifact: %v", err)
	}

	_, err := svc.RepointEvidence("tx-repoint", RepointEvidenceOptions{
		EvidenceID:   rec.EvidenceID,
		RelativePath: newRel,
		ExpectedRev:  rec.Revision,
	})
	if err == nil {
		t.Fatal("the repoint substituted a different artifact")
	}

	state, err := svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	stored, _ := state.EvidenceByID(rec.EvidenceID)
	if stored.RelativePath != rec.RelativePath {
		t.Fatalf("the rejected repoint moved the locator to %s", stored.RelativePath)
	}
}
