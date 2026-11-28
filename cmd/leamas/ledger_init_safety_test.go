package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s1onique/leamas/internal/ledger/store"
)

// ledgerFileBytes returns the exact bytes of every canonical record file of
// the ledger, keyed by the ledger-root-relative path.
//
// The witness compares the CANONICAL BYTES before and after a rejected
// operation: a refused operation must not rewrite, truncate or replace a
// single canonical record.
func ledgerFileBytes(t *testing.T, root string) map[string][]byte {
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
		// The lock file is the exclusion mechanism, not a canonical record.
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

// TestLedgerCLIInitSucceedsOnEmptyDestination proves the initialization
// discriminator: an EMPTY destination initializes successfully.
func TestLedgerCLIInitSucceedsOnEmptyDestination(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ledger")
	code, _, stderr := ledgerCLI(t, root, "init")
	if code != 0 {
		t.Fatalf("init on an empty destination failed: %d %s", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "meta.json")); err != nil {
		t.Fatalf("expected meta.json to exist: %v", err)
	}
}

// TestLedgerCLIInitRefusesPopulatedDestination proves the initialization
// discriminator: a POPULATED destination refuses and changes no canonical
// bytes.
func TestLedgerCLIInitRefusesPopulatedDestination(t *testing.T) {
	root := newLedgerRoot(t)
	code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First")
	if code != 0 {
		t.Fatalf("create failed: %d %s", code, stderr)
	}
	before := ledgerFileBytes(t, root)

	code, _, stderr = ledgerCLI(t, root, "init")
	if code == 0 {
		t.Fatal("expected the initialization of a populated ledger to be refused")
	}
	if !strings.Contains(stderr, "already initialized") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
	after := ledgerFileBytes(t, root)
	assertLedgerBytesUnchanged(t, before, after)
}

// TestLedgerCLIInitRefusesMissingMetaWithRecords proves the initialization
// discriminator: a destination with existing canonical records but NO
// meta.json refuses and changes no canonical bytes.
//
// A missing meta.json is an INCOMPLETE ledger, not an empty one: the records
// are still canonical state and must never be re-initialized away.
func TestLedgerCLIInitRefusesMissingMetaWithRecords(t *testing.T) {
	root := newLedgerRoot(t)
	code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
		"--item", "ITEM-1", "--title", "First")
	if code != 0 {
		t.Fatalf("create failed: %d %s", code, stderr)
	}
	if err := os.Remove(filepath.Join(root, "meta.json")); err != nil {
		t.Fatalf("remove meta.json: %v", err)
	}
	before := ledgerFileBytes(t, root)

	code, _, stderr = ledgerCLI(t, root, "init")
	if code == 0 {
		t.Fatal("expected the initialization of a ledger with records to be refused")
	}
	if !strings.Contains(stderr, "already initialized") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
	after := ledgerFileBytes(t, root)
	assertLedgerBytesUnchanged(t, before, after)
}

// TestLedgerCLIInitRefusesPendingTransaction proves the initialization
// discriminator: a destination with pending transaction or recovery state
// refuses.
func TestLedgerCLIInitRefusesPendingTransaction(t *testing.T) {
	root := newLedgerRoot(t)
	journalDir := filepath.Join(root, ".txn")
	if err := os.MkdirAll(journalDir, 0o755); err != nil {
		t.Fatalf("mkdir journal dir: %v", err)
	}
	journal := []byte("{\"tx_id\":\"tx-pending\",\"entries\":[],\"state\":\"prepared\"}\n")
	if err := os.WriteFile(filepath.Join(journalDir, "journal.json"), journal, 0o644); err != nil {
		t.Fatalf("write journal: %v", err)
	}
	// The pending state is the discriminator: the metadata is removed so the
	// refusal can only come from the interrupted transaction.
	if err := os.Remove(filepath.Join(root, "meta.json")); err != nil {
		t.Fatalf("remove meta.json: %v", err)
	}
	before := ledgerFileBytes(t, root)

	code, _, stderr := ledgerCLI(t, root, "init")
	if code == 0 {
		t.Fatal("expected the initialization of a ledger with pending state to be refused")
	}
	if !strings.Contains(stderr, "interrupted transaction") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
	after := ledgerFileBytes(t, root)
	assertLedgerBytesUnchanged(t, before, after)
}

// TestLedgerCLIInitRefusesForeignRecordLayout proves the initialization
// discriminator for a populated destination whose records do NOT use the
// canonical record directories.
//
// A destination that holds ANY existing ledger state is refused. The
// initialization never publishes a fresh metadata record next to existing
// records: a ledger that reads as empty while its records are on disk is
// exactly the shape that loses work.
func TestLedgerCLIInitRefusesForeignRecordLayout(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ledger")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	legacy := []byte("{\"records\":[{\"id\":\"W-01\"},{\"id\":\"W-02\"}]}\n")
	if err := os.WriteFile(filepath.Join(root, "ledger.json"), legacy, 0o644); err != nil {
		t.Fatalf("write legacy record: %v", err)
	}
	before := ledgerFileBytes(t, root)

	code, _, stderr := ledgerCLI(t, root, "init")
	if code == 0 {
		t.Fatal("expected the initialization of a populated destination to be refused")
	}
	if !strings.Contains(stderr, "already initialized") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
	after := ledgerFileBytes(t, root)
	assertLedgerBytesUnchanged(t, before, after)
}

// TestLedgerCLIInitRefusesPopulatedForeignLayoutReproducesClineMMLoss
// reproduces the ClineMM operational observation against the current CLI.
//
// The observation was: `leamas ledger init` reduced a populated ledger from
// 405 records to one and the ledger then validated successfully.
//
// The mechanism is established here: the initialization only checked the
// metadata record, so a destination that held records in any other layout
// was accepted. The canonical reader then saw only the records published
// AFTER the initialization, the pre-existing records were orphaned on disk,
// and the reduced state validated successfully.
//
// The initialization must refuse such a destination and must change no
// canonical byte.
func TestLedgerCLIInitRefusesPopulatedForeignLayoutReproducesClineMMLoss(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ledger")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	var records strings.Builder
	records.WriteString("{\"records\":[")
	for i := 1; i <= 405; i++ {
		if i > 1 {
			records.WriteString(",")
		}
		fmt.Fprintf(&records, "{\"id\":\"W-%03d\"}", i)
	}
	records.WriteString("]}\n")
	populated := []byte(records.String())
	if err := os.WriteFile(filepath.Join(root, "ledger.json"), populated, 0o644); err != nil {
		t.Fatalf("write populated ledger: %v", err)
	}
	before := ledgerFileBytes(t, root)

	code, _, stderr := ledgerCLI(t, root, "init")
	if code == 0 {
		t.Fatal("expected the initialization of the populated ledger to be refused")
	}
	if !strings.Contains(stderr, "already initialized") {
		t.Fatalf("unexpected error message: %q", stderr)
	}
	after := ledgerFileBytes(t, root)
	assertLedgerBytesUnchanged(t, before, after)

	// The 405 pre-existing records survive, and the reduced canonical state
	// the ClineMM observation saw is never published.
	remaining, err := os.ReadFile(filepath.Join(root, "ledger.json"))
	if err != nil {
		t.Fatalf("read populated ledger: %v", err)
	}
	if string(remaining) != string(populated) {
		t.Fatal("the pre-existing records were changed")
	}
	if _, err := os.Stat(filepath.Join(root, "meta.json")); !os.IsNotExist(err) {
		t.Fatal("a fresh metadata record was published over the populated ledger")
	}
}

// assertLedgerBytesUnchanged proves that the canonical bytes of the ledger
// are identical before and after a refused operation.
func assertLedgerBytesUnchanged(t *testing.T, before, after map[string][]byte) {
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
			t.Fatalf("canonical record %s was created by a refused operation", rel)
		}
	}
}
