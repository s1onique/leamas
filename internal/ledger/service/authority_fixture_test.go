// SPDX-License-Identifier: Apache-2.0

// authority_fixture_test.go owns the disposable three-level prerequisite
// fixture used by the authority witnesses.
//
//	A  <- B  <- C
//
// A and B carry their own accepted, artifact-backed evidence, so the chain is
// transitively satisfied while every artifact is available.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02, W3.

package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s1onique/leamas/internal/ledger/domain"
	"github.com/s1onique/leamas/internal/ledger/store"
)

// authorityFixture is a disposable repository with a three-level prerequisite
// chain: C waits for B, B waits for A.
//
//	A  <- B  <- C
//
// A and B carry their own accepted, artifact-backed evidence, so the chain is
// transitively satisfied while every artifact is available.
type authorityFixture struct {
	svc       *Service
	repoRoot  string
	aID       domain.ScopedItemID
	bID       domain.ScopedItemID
	cID       domain.ScopedItemID
	aArtifact string
	bArtifact string
}

// newAuthorityFixture builds the A <- B <- C chain.
func newAuthorityFixture(t *testing.T) *authorityFixture {
	t.Helper()
	repoRoot := t.TempDir()
	svc := New(store.New(filepath.Join(repoRoot, ".leamas", "ledger"))).WithRepoRoot(repoRoot)
	if err := svc.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}

	f := &authorityFixture{svc: svc, repoRoot: repoRoot}

	// A: the root prerequisite.
	aArtifact := filepath.Join(repoRoot, "a.md")
	if err := os.WriteFile(aArtifact, []byte("artifact A\n"), 0o644); err != nil {
		t.Fatalf("write a: %v", err)
	}
	a, err := svc.CreateItem("tx-a", CreateItemOptions{
		EpicID:   "EPIC-A",
		ItemID:   "A",
		Title:    "root prerequisite",
		Criteria: []string{"criterion A"},
	})
	if err != nil {
		t.Fatalf("create A: %v", err)
	}
	if _, err := svc.AddEvidence("tx-a-ev", AddEvidenceOptions{
		EvidenceID:   "EV-A",
		Kind:         "file",
		Title:        "artifact A",
		RelativePath: "a.md",
		SHA256:       sha256Of(t, aArtifact),
		ItemID:       a.Scoped(),
		Class:        domain.EvidenceClassStructural,
		Criterion:    "criterion A",
		ByteSize:     int64(len("artifact A\n")),
		ExpectedRev:  a.Revision,
	}); err != nil {
		t.Fatalf("add evidence A: %v", err)
	}
	f.aID = a.Scoped()

	// B: the intermediate prerequisite.
	bArtifact := filepath.Join(repoRoot, "b.md")
	if err := os.WriteFile(bArtifact, []byte("artifact B\n"), 0o644); err != nil {
		t.Fatalf("write b: %v", err)
	}
	b, err := svc.CreateItem("tx-b", CreateItemOptions{
		EpicID:   "EPIC-A",
		ItemID:   "B",
		Title:    "intermediate prerequisite",
		Criteria: []string{"criterion B"},
	})
	if err != nil {
		t.Fatalf("create B: %v", err)
	}
	if _, err := svc.AddEvidence("tx-b-ev", AddEvidenceOptions{
		EvidenceID:   "EV-B",
		Kind:         "file",
		Title:        "artifact B",
		RelativePath: "b.md",
		SHA256:       sha256Of(t, bArtifact),
		ItemID:       b.Scoped(),
		Class:        domain.EvidenceClassStructural,
		Criterion:    "criterion B",
		ByteSize:     int64(len("artifact B\n")),
		ExpectedRev:  b.Revision,
	}); err != nil {
		t.Fatalf("add evidence B: %v", err)
	}
	f.bID = b.Scoped()

	// C: the dependent obligation.
	c, err := svc.CreateItem("tx-c", CreateItemOptions{
		EpicID:   "EPIC-A",
		ItemID:   "C",
		Title:    "dependent obligation",
		Criteria: []string{"criterion C"},
	})
	if err != nil {
		t.Fatalf("create C: %v", err)
	}
	f.cID = c.Scoped()

	// B waits for A. The evidence registration advanced B's revision, so
	// the current revision is re-read before the link.
	l, err := svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	bCurrent, _ := l.ItemByScoped(f.bID)
	if _, err := svc.Link("tx-link-b", LinkOptions{
		From:        f.bID,
		To:          f.aID,
		Kind:        domain.DependencyBlocks,
		ExpectedRev: bCurrent.Revision,
	}); err != nil {
		t.Fatalf("link B->A: %v", err)
	}
	// C waits for B.
	l, err = svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	cCurrent, _ := l.ItemByScoped(f.cID)
	if _, err := svc.Link("tx-link-c", LinkOptions{
		From:        f.cID,
		To:          f.bID,
		Kind:        domain.DependencyBlocks,
		ExpectedRev: cCurrent.Revision,
	}); err != nil {
		t.Fatalf("link C->B: %v", err)
	}

	f.aArtifact = aArtifact
	f.bArtifact = bArtifact

	// Accept A and B legitimately.
	f.accept(t, f.aID)
	f.accept(t, f.bID)
	return f
}

// accept performs an explicit engineering acceptance of the item.
func (f *authorityFixture) accept(t *testing.T, id domain.ScopedItemID) {
	t.Helper()
	l, err := f.svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	item, ok := l.ItemByScoped(id)
	if !ok {
		t.Fatalf("item %s disappeared", id.String())
	}
	accepted, err := f.svc.Accept("tx-accept-"+string(id), AcceptOptions{
		ScopedID:    id,
		ExpectedRev: item.Revision,
		AcceptedBy:  "tester",
		Basis:       "fixture",
	})
	if err != nil {
		t.Fatalf("accept %s: %v", id.String(), err)
	}
	if accepted.Acceptance != domain.AcceptanceAccepted {
		t.Fatalf("acceptance of %s = %q, want %q", id.String(),
			accepted.Acceptance, domain.AcceptanceAccepted)
	}
}
