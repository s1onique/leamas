// SPDX-License-Identifier: Apache-2.0

// meta.go owns the persisted ledger metadata record and the schema-version
// compatibility boundary of the canonical storage.
//
// The metadata record is the ONLY place where the canonical state declares
// which wire format it uses. An executable MUST compare the persisted
// version against the version it understands BEFORE it operates on canonical
// records. An incompatible executable that silently operated on records it
// did not understand would rewrite canonical state in a format no other
// consumer can read.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01, NC04.

package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/s1onique/leamas/internal/ledger/domain"
)

// ErrIncompatibleSchema is returned when the persisted ledger schema version
// is not the version this executable understands.
var ErrIncompatibleSchema = fmt.Errorf(
	"incompatible ledger schema version: this executable understands version %d",
	domain.LedgerSchemaVersion)

// MetaFileName is the name of the persisted ledger metadata record.
const MetaFileName = "meta.json"

// readMeta reads the persisted metadata record of the ledger root.
//
// A missing metadata record is reported as such: the ledger is incomplete,
// not empty, and an incomplete ledger is never silently treated as a
// compatible one.
func readMeta(root string) (Meta, error) {
	var meta Meta
	path := filepath.Join(root, MetaFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return meta, fmt.Errorf("ledger metadata record %s is missing: %w",
				MetaFileName, ErrLedgerNotFound)
		}
		return meta, fmt.Errorf("read ledger metadata record: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&meta); err != nil {
		return meta, fmt.Errorf("decode ledger metadata record: %w", err)
	}
	return meta, nil
}

// checkSchemaCompatibility refuses a ledger whose persisted schema version is
// not the version this executable understands.
//
// The check is the compatibility boundary of the self-hosting bootstrap: an
// incompatible executable must fail BEFORE it mutates or upgrades canonical
// records. There is no silent migration and no speculative upgrade.
func checkSchemaCompatibility(meta Meta) error {
	if meta.SchemaVersion != domain.LedgerSchemaVersion {
		return fmt.Errorf("%w: the persisted ledger declares version %d",
			ErrIncompatibleSchema, meta.SchemaVersion)
	}
	return nil
}
