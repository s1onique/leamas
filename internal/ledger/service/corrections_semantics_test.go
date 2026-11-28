package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s1onique/leamas/internal/ledger/domain"
	"github.com/s1onique/leamas/internal/ledger/store"
)

// TestUnlinkPreservesTheCompleteOriginalEdge proves the W2 invariant: the
// withdrawn edge is conserved COMPLETELY.
//
// The original note, the required outcome and the byte-exact source
// references of the removed edge survive the correction. The correction
// justification is recorded separately.
func TestUnlinkPreservesTheCompleteOriginalEdge(t *testing.T) {
	svc := newTestService(t)
	from := createItem(t, svc, "EPIC-A", "ITEM-A", "Source")
	to := createItem(t, svc, "EPIC-A", "ITEM-B", "Target")

	// Seed an edge with a nonempty note, a required outcome and source
	// references.
	original := domain.Dependency{
		Kind:            domain.DependencyBlocks,
		Ref:             to.Scoped(),
		Note:            "the original operator note",
		RequiredOutcome: "the original required outcome",
		SourceRefs: []domain.SourceRef{{
			Path:      "docs/board.md",
			StartLine: 10,
			EndLine:   12,
			SHA256:    "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		}},
	}
	txn, err := svc.Store.BeginMutation("tx-seed")
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	state, err := txn.LoadCurrent()
	if err != nil {
		t.Fatalf("load current: %v", err)
	}
	fromItem, ok := state.ItemByScoped(from.Scoped())
	if !ok {
		t.Fatal("source item not found")
	}
	fromItem.Dependencies = []domain.Dependency{original}
	fromItem.Revision++
	if err := txn.PutItem(fromItem); err != nil {
		t.Fatalf("put item: %v", err)
	}
	if err := txn.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}

	updated, err := svc.Unlink("tx-unlink", UnlinkOptions{
		From:        from.Scoped(),
		To:          to.Scoped(),
		Kind:        domain.DependencyBlocks,
		ExpectedRev: currentRevision(t, svc, from.Scoped()),
		Actor:       "operator-1",
		Note:        "the correction justification",
	})
	if err != nil {
		t.Fatalf("unlink: %v", err)
	}
	if len(updated.WithdrawnRelations) != 1 {
		t.Fatalf("expected one withdrawn relation, got %d", len(updated.WithdrawnRelations))
	}
	conserved := updated.WithdrawnRelations[0]
	if conserved.Note != original.Note {
		t.Fatalf("the original note was not preserved: %q", conserved.Note)
	}
	if conserved.RequiredOutcome != original.RequiredOutcome {
		t.Fatalf("the original required outcome was not preserved: %q", conserved.RequiredOutcome)
	}
	if len(conserved.SourceRefs) != 1 {
		t.Fatalf("the original source references were not preserved: %v", conserved.SourceRefs)
	}
	if conserved.SourceRefs[0] != original.SourceRefs[0] {
		t.Fatalf("the original source reference was changed: %v", conserved.SourceRefs[0])
	}
	// The correction justification is recorded SEPARATELY.
	if updated.CorrectionActor != "operator-1" {
		t.Fatalf("the correction actor was not recorded: %q", updated.CorrectionActor)
	}
	if updated.CorrectionNote != "the correction justification" {
		t.Fatalf("the correction note was not recorded: %q", updated.CorrectionNote)
	}
}

// TestDeferIsASemanticNoOpOnReplay proves the W3 invariant: an identical
// deferral changes no canonical byte and does not increment the revision.
//
// The first deferral changes the state. The identical deferral is a
// semantic no-op.
func TestDeferIsASemanticNoOpOnReplay(t *testing.T) {
	svc := newTestService(t)
	a := createItem(t, svc, "EPIC-A", "ITEM-A", "Deferred")

	first, err := svc.Defer("tx-defer", DeferOptions{
		ScopedID:    a.Scoped(),
		ExpectedRev: a.Revision,
		Actor:       "operator-1",
		Note:        "not now",
	})
	if err != nil {
		t.Fatalf("first defer: %v", err)
	}
	if first.Acceptance != domain.AcceptanceDeferred {
		t.Fatalf("expected the acceptance state to be deferred, got %q", first.Acceptance)
	}
	if first.Revision == a.Revision {
		t.Fatal("the first deferral did not change the state")
	}

	before := ledgerBytes(t, svc.Store.Root)
	replay, err := svc.Defer("tx-defer-replay", DeferOptions{
		ScopedID:    a.Scoped(),
		ExpectedRev: first.Revision,
		Actor:       "operator-1",
		Note:        "not now",
	})
	if err != nil {
		t.Fatalf("replayed defer: %v", err)
	}
	if replay.Revision != first.Revision {
		t.Fatalf("the replayed deferral incremented the revision: %d -> %d", first.Revision, replay.Revision)
	}
	after := ledgerBytes(t, svc.Store.Root)
	assertBytesUnchanged(t, before, after)

	// The deferred work remains OUTSTANDING but non-executable.
	l, err := svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	item, ok := l.ItemByScoped(a.Scoped())
	if !ok {
		t.Fatal("work item not found")
	}
	if domain.IsTerminalAcceptance(item.Acceptance) {
		t.Fatalf("the deferred obligation became terminal: %q", item.Acceptance)
	}
	if domain.IsReady(l, item, false) {
		t.Fatal("the deferred work is executable")
	}
}

// TestDeferRejectsStaleRevision proves that the stale-revision rejection
// survives the semantic no-op behaviour.
func TestDeferRejectsStaleRevision(t *testing.T) {
	svc := newTestService(t)
	a := createItem(t, svc, "EPIC-A", "ITEM-A", "Deferred")
	if _, err := svc.Defer("tx-defer", DeferOptions{
		ScopedID:    a.Scoped(),
		ExpectedRev: a.Revision,
		Actor:       "operator-1",
	}); err != nil {
		t.Fatalf("defer: %v", err)
	}
	before := ledgerBytes(t, svc.Store.Root)
	if _, err := svc.Defer("tx-defer-stale", DeferOptions{
		ScopedID:    a.Scoped(),
		ExpectedRev: a.Revision,
		Actor:       "operator-1",
	}); err == nil {
		t.Fatal("expected the stale revision to be rejected")
	}
	after := ledgerBytes(t, svc.Store.Root)
	assertBytesUnchanged(t, before, after)
}

// TestSupersedeReplayIsASemanticNoOp proves that an exact supersession
// replay changes no canonical byte.
//
// The replay is NOT a second supersession: the record already carries the
// supersession.
func TestSupersedeReplayIsASemanticNoOp(t *testing.T) {
	svc := newTestService(t)
	a := createItem(t, svc, "EPIC-A", "ITEM-A", "Duplicate A")
	b := createItem(t, svc, "EPIC-A", "ITEM-B", "Carrier")

	first, err := svc.Supersede("tx-sup", SupersedeOptions{
		ScopedID:     a.Scoped(),
		SupersededBy: b.Scoped(),
		ExpectedRev:  a.Revision,
		Actor:        "operator-1",
	})
	if err != nil {
		t.Fatalf("supersede: %v", err)
	}

	before := ledgerBytes(t, svc.Store.Root)
	replay, err := svc.Supersede("tx-sup-replay", SupersedeOptions{
		ScopedID:     a.Scoped(),
		SupersededBy: b.Scoped(),
		ExpectedRev:  first.Revision,
		Actor:        "operator-1",
	})
	if err != nil {
		t.Fatalf("replayed supersede: %v", err)
	}
	if replay.Revision != first.Revision {
		t.Fatalf("the replayed supersession incremented the revision: %d -> %d",
			first.Revision, replay.Revision)
	}
	after := ledgerBytes(t, svc.Store.Root)
	assertBytesUnchanged(t, before, after)
}

// TestStoreInitStillRefusesRepeatedInitialization is a small guard that the
// store-level initialization witness of the predecessor remains in force.
func TestStoreInitStillRefusesRepeatedInitialization(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ledger")
	st := store.New(root)
	if err := st.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	if err := st.Init(); err == nil {
		t.Fatal("expected the repeated initialization to be refused")
	}
	if _, err := os.Stat(filepath.Join(root, "meta.json")); err != nil {
		t.Fatalf("expected meta.json to exist: %v", err)
	}
}
