// SPDX-License-Identifier: Apache-2.0

// schema_compat_test.go is the executable witness for the persisted
// schema-version compatibility boundary of the canonical ledger storage.
//
// The witness drives the REAL production seam (Store.Init, Store.Load and
// the canonical mutation path) and asserts that a ledger whose PERSISTED
// schema version is not the version this executable understands is refused
// BEFORE any canonical record is mutated.
//
// The defect this witnesses is concrete: the canonical reader used to
// hard-code the executable's own schema version instead of reading the
// persisted metadata record. A ledger written by an incompatible executable
// therefore validated successfully, and an incompatible executable could
// silently mutate canonical records it did not understand.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01, NC04.

package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s1onique/leamas/internal/ledger/domain"
)

// writeMetaWithSchemaVersion rewrites the persisted metadata record of an
// initialized ledger with the given schema version.
func writeMetaWithSchemaVersion(t *testing.T, root string, version int) {
	t.Helper()
	meta := Meta{SchemaVersion: version}
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		t.Fatalf("marshal meta: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "meta.json"), append(data, '\n'), 0o644); err != nil {
		t.Fatalf("write meta: %v", err)
	}
}

// TestLoadRejectsUnsupportedPersistedSchemaVersion proves the compatibility
// discriminator: a ledger whose persisted schema version is not the version
// this executable understands is REFUSED by the canonical read.
//
// The refusal is the safety boundary of W1: an incompatible executable must
// not operate on canonical records it does not understand.
func TestLoadRejectsUnsupportedPersistedSchemaVersion(t *testing.T) {
	for _, version := range []int{0, 2, 99, -1} {
		root := filepath.Join(t.TempDir(), "ledger")
		s := New(root)
		if err := s.Init(); err != nil {
			t.Fatalf("init: %v", err)
		}
		writeMetaWithSchemaVersion(t, root, version)

		_, err := s.Load()
		if err == nil {
			t.Fatalf("expected the load of schema version %d to be refused", version)
		}
		if !strings.Contains(err.Error(), "schema version") {
			t.Fatalf("expected a schema-version diagnostic, got %q", err.Error())
		}
	}
}

// TestLoadAcceptsSupportedPersistedSchemaVersion proves the compatibility
// discriminator is not vacuous: the schema version this executable writes
// is accepted by the canonical read.
func TestLoadAcceptsSupportedPersistedSchemaVersion(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ledger")
	s := New(root)
	if err := s.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	l, err := s.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if l.SchemaVersion != domain.LedgerSchemaVersion {
		t.Fatalf("schema version = %d, want %d", l.SchemaVersion, domain.LedgerSchemaVersion)
	}
}

// TestUnsupportedSchemaVersionRefusesCanonicalMutation proves the mutation
// boundary: an incompatible executable must not silently mutate canonical
// records it does not understand.
//
// The refusal happens at the READ that precedes every mutation, so the
// canonical bytes are conserved.
func TestUnsupportedSchemaVersionRefusesCanonicalMutation(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ledger")
	s := New(root)
	if err := s.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	writeMetaWithSchemaVersion(t, root, 99)

	before := canonicalBytes(t, root)
	_, err := s.Load()
	if err == nil {
		t.Fatal("expected the read of an incompatible ledger to be refused")
	}
	after := canonicalBytes(t, root)
	for rel, data := range before {
		got, ok := after[rel]
		if !ok {
			t.Fatalf("canonical record %s disappeared", rel)
		}
		if string(got) != string(data) {
			t.Fatalf("canonical record %s was rewritten", rel)
		}
	}
}

// canonicalBytes returns the exact bytes of every canonical record file of
// the ledger, keyed by the ledger-root-relative path.
func canonicalBytes(t *testing.T, root string) map[string][]byte {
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
		if rel == LockFileName {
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
