package service

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/s1onique/leamas/internal/ledger/domain"
	"github.com/s1onique/leamas/internal/ledger/store"
)

// ledgerBytes returns the canonical bytes of every record file of the
// ledger, keyed by the ledger-root-relative path.
//
// The lock file is the exclusion mechanism, not a canonical record.
func ledgerBytes(t *testing.T, root string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		if rel == store.LockFileName {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		out[rel] = data
		return nil
	})
	if err != nil {
		t.Fatalf("walk ledger: %v", err)
	}
	return out
}

// assertBytesUnchanged proves that no canonical byte changed.
func assertBytesUnchanged(t *testing.T, before, after map[string][]byte) {
	t.Helper()
	for rel, data := range before {
		got, ok := after[rel]
		if !ok {
			t.Fatalf("canonical record %s disappeared", rel)
		}
		if string(got) != string(data) {
			t.Fatalf("canonical record %s was rewritten", rel)
		}
	}
	for rel := range after {
		if _, ok := before[rel]; !ok {
			t.Fatalf("canonical record %s was created by a rejected operation", rel)
		}
	}
}

// TestSupersedeRejectsSupersessionCycle proves the P0 invariant: a
// supersession cycle is rejected.
//
// The unacceptable outcome is a cycle in which BOTH records are withdrawn and
// no surviving carrier remains: the obligation would exist nowhere.
func TestSupersedeRejectsSupersessionCycle(t *testing.T) {
	svc := newTestService(t)
	a := createItem(t, svc, "EPIC-A", "ITEM-A", "Duplicate A")
	b := createItem(t, svc, "EPIC-A", "ITEM-B", "Duplicate B")

	if _, err := svc.Supersede("tx-sup-a", SupersedeOptions{
		ScopedID:     a.Scoped(),
		SupersededBy: b.Scoped(),
		ExpectedRev:  a.Revision,
		Actor:        "operator-1",
	}); err != nil {
		t.Fatalf("supersede A by B: %v", err)
	}

	before := ledgerBytes(t, svc.Store.Root)
	_, err := svc.Supersede("tx-sup-b", SupersedeOptions{
		ScopedID:     b.Scoped(),
		SupersededBy: a.Scoped(),
		ExpectedRev:  currentRevision(t, svc, b.Scoped()),
		Actor:        "operator-1",
	})
	if err == nil {
		t.Fatal("expected the supersession cycle to be rejected")
	}
	if !errors.Is(err, ErrSupersessionRejected) {
		t.Fatalf("expected ErrSupersessionRejected, got %v", err)
	}
	after := ledgerBytes(t, svc.Store.Root)
	assertBytesUnchanged(t, before, after)

	// Exactly one outstanding representative survives.
	l, err := svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	outstanding := 0
	for _, it := range l.Items {
		if it.SupersededBy == "" && !domain.IsTerminalAcceptance(it.Acceptance) {
			outstanding++
		}
	}
	if outstanding != 1 {
		t.Fatalf("expected exactly one outstanding representative, got %d", outstanding)
	}
}

// TestSupersedeRejectsSelfSupersession proves that a record cannot supersede
// itself.
func TestSupersedeRejectsSelfSupersession(t *testing.T) {
	svc := newTestService(t)
	a := createItem(t, svc, "EPIC-A", "ITEM-A", "Duplicate A")
	before := ledgerBytes(t, svc.Store.Root)
	_, err := svc.Supersede("tx-sup-self", SupersedeOptions{
		ScopedID:     a.Scoped(),
		SupersededBy: a.Scoped(),
		ExpectedRev:  a.Revision,
		Actor:        "operator-1",
	})
	if err == nil {
		t.Fatal("expected the self-supersession to be rejected")
	}
	if !errors.Is(err, ErrSupersessionRejected) {
		t.Fatalf("expected ErrSupersessionRejected, got %v", err)
	}
	after := ledgerBytes(t, svc.Store.Root)
	assertBytesUnchanged(t, before, after)
}

// TestSupersedeRejectsAlreadySupersededTarget proves that an already
// superseded record cannot become the carrier of another obligation.
func TestSupersedeRejectsAlreadySupersededTarget(t *testing.T) {
	svc := newTestService(t)
	a := createItem(t, svc, "EPIC-A", "ITEM-A", "Duplicate A")
	b := createItem(t, svc, "EPIC-A", "ITEM-B", "Carrier")
	c := createItem(t, svc, "EPIC-A", "ITEM-C", "Third")

	if _, err := svc.Supersede("tx-sup-a", SupersedeOptions{
		ScopedID:     a.Scoped(),
		SupersededBy: b.Scoped(),
		ExpectedRev:  a.Revision,
		Actor:        "operator-1",
	}); err != nil {
		t.Fatalf("supersede A by B: %v", err)
	}

	before := ledgerBytes(t, svc.Store.Root)
	_, err := svc.Supersede("tx-sup-c", SupersedeOptions{
		ScopedID:     c.Scoped(),
		SupersededBy: a.Scoped(),
		ExpectedRev:  c.Revision,
		Actor:        "operator-1",
	})
	if err == nil {
		t.Fatal("expected the supersession by an already superseded record to be rejected")
	}
	if !errors.Is(err, ErrSupersessionRejected) {
		t.Fatalf("expected ErrSupersessionRejected, got %v", err)
	}
	after := ledgerBytes(t, svc.Store.Root)
	assertBytesUnchanged(t, before, after)
}

// TestSupersedeRejectsConflictingReSupersession proves that an existing
// supersession is not silently re-pointed at another carrier.
func TestSupersedeRejectsConflictingReSupersession(t *testing.T) {
	svc := newTestService(t)
	a := createItem(t, svc, "EPIC-A", "ITEM-A", "Duplicate A")
	b := createItem(t, svc, "EPIC-A", "ITEM-B", "Carrier")
	c := createItem(t, svc, "EPIC-A", "ITEM-C", "Other")

	if _, err := svc.Supersede("tx-sup-a", SupersedeOptions{
		ScopedID:     a.Scoped(),
		SupersededBy: b.Scoped(),
		ExpectedRev:  a.Revision,
		Actor:        "operator-1",
	}); err != nil {
		t.Fatalf("supersede A by B: %v", err)
	}

	before := ledgerBytes(t, svc.Store.Root)
	_, err := svc.Supersede("tx-sup-again", SupersedeOptions{
		ScopedID:     a.Scoped(),
		SupersededBy: c.Scoped(),
		ExpectedRev:  currentRevision(t, svc, a.Scoped()),
		Actor:        "operator-1",
	})
	if err == nil {
		t.Fatal("expected the conflicting re-supersession to be rejected")
	}
	if !errors.Is(err, ErrSupersessionRejected) {
		t.Fatalf("expected ErrSupersessionRejected, got %v", err)
	}
	after := ledgerBytes(t, svc.Store.Root)
	assertBytesUnchanged(t, before, after)
}

// TestSupersededRecordIsNotResurrected proves that the related operations
// may not resurrect a superseded duplicate.
//
// A reopen, an acceptance and a generic update would each make the duplicate
// a second live obligation again. They are all refused, and the canonical
// bytes stay unchanged.
func TestSupersededRecordIsNotResurrected(t *testing.T) {
	svc := newTestService(t)
	a := createItem(t, svc, "EPIC-A", "ITEM-A", "Duplicate A")
	b := createItem(t, svc, "EPIC-A", "ITEM-B", "Carrier")

	if _, err := svc.Supersede("tx-sup", SupersedeOptions{
		ScopedID:     a.Scoped(),
		SupersededBy: b.Scoped(),
		ExpectedRev:  a.Revision,
		Actor:        "operator-1",
	}); err != nil {
		t.Fatalf("supersede: %v", err)
	}
	before := ledgerBytes(t, svc.Store.Root)

	// A reopen would make the duplicate live again.
	_, err := svc.Reopen("tx-reopen", ReopenOptions{
		ScopedID:    a.Scoped(),
		ExpectedRev: currentRevision(t, svc, a.Scoped()),
	})
	if err == nil {
		t.Fatal("expected the reopen of a superseded record to be rejected")
	}
	if !errors.Is(err, ErrSupersessionRejected) {
		t.Fatalf("expected ErrSupersessionRejected, got %v", err)
	}

	// An acceptance would make the duplicate authoritative again.
	_, err = svc.Accept("tx-accept", AcceptOptions{
		ScopedID:    a.Scoped(),
		ExpectedRev: currentRevision(t, svc, a.Scoped()),
		AcceptedBy:  "operator-1",
	})
	if err == nil {
		t.Fatal("expected the acceptance of a superseded record to be rejected")
	}
	if !errors.Is(err, ErrSupersessionRejected) {
		t.Fatalf("expected ErrSupersessionRejected, got %v", err)
	}

	// A generic update may not restore the acceptance state either.
	acceptance := domain.AcceptancePending
	_, err = svc.UpdateItem("tx-update", UpdateItemOptions{
		ScopedID:    a.Scoped(),
		ExpectedRev: currentRevision(t, svc, a.Scoped()),
		Acceptance:  &acceptance,
	})
	if err == nil {
		t.Fatal("expected the update of a superseded record to be rejected")
	}
	if !errors.Is(err, ErrSupersessionRejected) {
		t.Fatalf("expected ErrSupersessionRejected, got %v", err)
	}

	// A benign field update of a superseded record is still permitted: the
	// record stays conserved and discoverable.
	title := "Duplicate A (corrected title)"
	if _, err := svc.UpdateItem("tx-update-title", UpdateItemOptions{
		ScopedID:    a.Scoped(),
		ExpectedRev: currentRevision(t, svc, a.Scoped()),
		Title:       &title,
	}); err != nil {
		t.Fatalf("the benign update of a superseded record was rejected: %v", err)
	}

	after := ledgerBytes(t, svc.Store.Root)
	if string(after["items/EPIC-A__ITEM-A.json"]) == string(before["items/EPIC-A__ITEM-A.json"]) {
		t.Fatal("the benign update was not published")
	}
}

// refused when the carrier does not conserve the criteria of the superseded
// record.
//
// The obligation must survive the supersession: a carrier that does not
// declare the criteria would silently drop them.
func TestSupersedeRequiresConservedCriteria(t *testing.T) {
	svc := newTestService(t)
	created, err := svc.CreateItem("tx-a", CreateItemOptions{
		EpicID:   "EPIC-A",
		ItemID:   "ITEM-A",
		Title:    "Duplicate A",
		Criteria: []string{"first criterion", "second criterion"},
	})
	if err != nil {
		t.Fatalf("create A: %v", err)
	}
	// The carrier declares only ONE of the two criteria.
	carrier, err := svc.CreateItem("tx-b", CreateItemOptions{
		EpicID:   "EPIC-A",
		ItemID:   "ITEM-B",
		Title:    "Carrier",
		Criteria: []string{"first criterion"},
	})
	if err != nil {
		t.Fatalf("create B: %v", err)
	}

	before := ledgerBytes(t, svc.Store.Root)
	_, err = svc.Supersede("tx-sup", SupersedeOptions{
		ScopedID:     created.Scoped(),
		SupersededBy: carrier.Scoped(),
		ExpectedRev:  created.Revision,
		Actor:        "operator-1",
	})
	if err == nil {
		t.Fatal("expected the supersession with unconserved criteria to be rejected")
	}
	if !errors.Is(err, ErrSupersessionRejected) {
		t.Fatalf("expected ErrSupersessionRejected, got %v", err)
	}
	after := ledgerBytes(t, svc.Store.Root)
	assertBytesUnchanged(t, before, after)
}
