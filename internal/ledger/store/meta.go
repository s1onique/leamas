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
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/s1onique/leamas/internal/ledger/domain"
)

// ErrIncompatibleSchema is returned when the persisted ledger schema version
// is not the version this executable understands.
var ErrIncompatibleSchema = fmt.Errorf(
	"incompatible ledger schema version: this executable understands version %d",
	domain.LedgerSchemaVersion)

// ErrAmbiguousMetadata is returned when the persisted metadata record is not
// exactly one unambiguous JSON document.
//
// An ambiguous metadata document must never authorize a canonical mutation:
// a reader that accepted the first of two records, or one that resolved a
// duplicated member name silently, would act on a version the writer did not
// declare.
var ErrAmbiguousMetadata = errors.New("ambiguous ledger metadata record")

// MetaFileName is the name of the persisted ledger metadata record.
const MetaFileName = "meta.json"

// readMeta reads the persisted metadata record of the ledger root.
//
// A missing metadata record is reported as such: the ledger is incomplete,
// not empty, and an incomplete ledger is never silently treated as a
// compatible one.
//
// The decoding boundary is STRICT. The reader consumes EXACTLY ONE
// unambiguous metadata document:
//
//   - an unknown member name is refused;
//   - a duplicated member name is refused, whether the duplicates agree or
//     conflict: the declared version must be unambiguous;
//   - a second JSON value after the document is refused;
//   - trailing bytes that are not JSON are refused;
//   - trailing whitespace after the document is accepted.
//
// The strictness is what makes the compatibility check meaningful: an
// executable that resolved an ambiguous document could act on a schema
// version the writer never declared.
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
	if err := checkMetadataUnambiguous(data); err != nil {
		return meta, err
	}
	if err := checkMetadataExactSchemaKey(data); err != nil {
		return meta, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&meta); err != nil {
		return meta, fmt.Errorf("decode ledger metadata record: %w", err)
	}
	if err := requireMetadataEOF(dec); err != nil {
		return meta, err
	}
	return meta, nil
}

// schemaVersionKey is the EXACT top-level member name that declares the
// persisted wire format.
//
// It is spelled out here rather than derived from the struct tag so that the
// exact-key check and the typed decode cannot drift apart.
const schemaVersionKey = "schema_version"

// checkMetadataExactSchemaKey refuses a metadata document whose schema
// declaration is not spelled EXACTLY as the canonical key.
//
// The Go standard decoder matches object member names CASE-INSENSITIVELY and
// lets the LAST matching member win. A typed decode therefore resolved these
// documents silently:
//
//	{"schema_version":99,"SCHEMA_VERSION":1}   -> decoded as version 1
//	{"SCHEMA_VERSION":1}                       -> decoded as version 1
//	{"schema_version":1,"Schema_Version":1}    -> decoded as version 1
//
// The reader would then act on a schema version the writer never declared
// under the canonical key. An aliased spelling is not a supported schema
// declaration: it is REFUSED, never resolved.
//
// The check is an EXACT allowed top-level key check for schema v1. It does
// not introduce a schema migration framework and it does not perform a
// generic recursive scan: the metadata record of schema v1 declares exactly
// one supported member.
func checkMetadataExactSchemaKey(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	opening, err := dec.Token()
	if err != nil {
		// A syntactically invalid document is reported by the decoder
		// itself, with the ordinary decode diagnostic.
		return nil
	}
	delim, ok := opening.(json.Delim)
	if !ok || delim != '{' {
		// A non-object document is refused by the typed decode below.
		return nil
	}
	seenSchemaKey := false
	for dec.More() {
		keyToken, err := dec.Token()
		if err != nil {
			return nil
		}
		key, ok := keyToken.(string)
		if !ok {
			return nil
		}
		if key != schemaVersionKey {
			return fmt.Errorf("%w: unknown field %q in the ledger metadata record; "+
				"schema version %d requires exactly the member %q",
				ErrAmbiguousMetadata, key, domain.LedgerSchemaVersion, schemaVersionKey)
		}
		seenSchemaKey = true
		if err := skipMetadataValue(dec); err != nil {
			return nil
		}
	}
	if !seenSchemaKey {
		return fmt.Errorf("%w: the ledger metadata record declares no %q member; "+
			"schema version %d requires exactly the member %q",
			ErrAmbiguousMetadata, schemaVersionKey, domain.LedgerSchemaVersion,
			schemaVersionKey)
	}
	return nil
}

// requireMetadataEOF confirms that the decoder consumed exactly one JSON
// value and that only whitespace follows it.
//
// Trailing bytes that are not JSON are a DECODE failure: the document does
// not end where a JSON document must end. Trailing bytes that ARE a second
// JSON value are an AMBIGUITY failure: the document declares more than one
// record.
func requireMetadataEOF(dec *json.Decoder) error {
	if _, err := dec.Token(); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return fmt.Errorf("decode ledger metadata record: %w", err)
	}
	return fmt.Errorf("%w: extra JSON after the metadata record", ErrAmbiguousMetadata)
}

// checkMetadataUnambiguous refuses a metadata document that carries a
// duplicated object member name.
//
// The scan is a token-stream walk over the WHOLE document. It descends into
// every nested object and array and reports the first member name it observes
// twice inside the SAME object.
//
// A duplicated member name is refused whether the duplicates AGREE or
// CONFLICT: a document that declares "schema_version" twice is ambiguous
// even when both spellings agree, because the reader cannot know which
// declaration the writer meant.
func checkMetadataUnambiguous(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	// Consume the opening delimiter of the top-level object. A document
	// that is not an object is refused by the typed decode below.
	opening, err := dec.Token()
	if err != nil {
		// A syntactically invalid document is reported by the decoder
		// itself, with the ordinary decode diagnostic.
		return nil
	}
	delim, ok := opening.(json.Delim)
	if !ok || delim != '{' {
		return nil
	}
	return scanMetadataObject(dec)
}

// scanMetadataObject consumes the members of the object the decoder is
// positioned at and reports a duplicated member name.
func scanMetadataObject(dec *json.Decoder) error {
	seen := map[string]bool{}
	for dec.More() {
		keyToken, err := dec.Token()
		if err != nil {
			return nil
		}
		key, ok := keyToken.(string)
		if !ok {
			return nil
		}
		if seen[key] {
			return fmt.Errorf("%w: duplicate member name %q in the metadata record",
				ErrAmbiguousMetadata, key)
		}
		seen[key] = true
		if err := skipMetadataValue(dec); err != nil {
			return nil
		}
	}
	// Consume the closing delimiter of the object.
	if _, err := dec.Token(); err != nil {
		return nil
	}
	return nil
}

// skipMetadataValue consumes exactly one JSON value from the decoder.
//
// A nested object is scanned for duplicated member names as well: an
// ambiguous nested object is an ambiguous document.
func skipMetadataValue(dec *json.Decoder) error {
	token, err := dec.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		return scanMetadataObject(dec)
	case '[':
		for dec.More() {
			if err := skipMetadataValue(dec); err != nil {
				return err
			}
		}
		if _, err := dec.Token(); err != nil {
			return nil
		}
	}
	return nil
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
