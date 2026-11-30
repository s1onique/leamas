// SPDX-License-Identifier: Apache-2.0

// meta_alias_test.go is the executable witness for the UNAMBIGUOUS schema
// declaration boundary of the canonical metadata record.
//
// The defect this witnesses is concrete: the canonical metadata reader used a
// typed json.Decoder with DisallowUnknownFields. The Go standard decoder
// matches object member names CASE-INSENSITIVELY, so a metadata document that
// declared the schema under an aliased spelling was silently accepted:
//
//	{"schema_version":99,"SCHEMA_VERSION":1}   -> decoded as version 1
//	{"SCHEMA_VERSION":1}                       -> decoded as version 1
//	{"schema_version":1,"Schema_Version":1}    -> decoded as version 1
//
// The last matching member wins, so the reader acted on a schema version the
// writer did not declare under the canonical key. The canonical metadata
// reader must require EXACTLY ONE supported, unambiguous schema declaration.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02, W4.

package store

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestReadMetaRejectsAliasedSchemaDeclaration is the mandatory alias matrix.
//
// For schema v1 the reader requires an EXACT top-level "schema_version" key.
// An aliased spelling is not a supported schema declaration: it is refused
// rather than resolved.
func TestReadMetaRejectsAliasedSchemaDeclaration(t *testing.T) {
	cases := []struct {
		name    string
		content string
		wantErr string
	}{
		{
			name:    "alias after canonical key hides an unsupported version",
			content: "{\"schema_version\":99,\"SCHEMA_VERSION\":1}\n",
			wantErr: "schema version",
		},
		{
			name:    "alias only declares no supported schema",
			content: "{\"SCHEMA_VERSION\":1}\n",
			wantErr: "schema version",
		},
		{
			name:    "mixed case alias declares no supported schema",
			content: "{\"schema_version\":1,\"Schema_Version\":1}\n",
			wantErr: "schema version",
		},
		{
			name:    "escaped key alias declares no supported schema",
			content: "{\"\\u0053CHEMA_VERSION\":1}\n",
			wantErr: "schema version",
		},
		{
			name:    "alias hides an unsupported version behind a canonical key",
			content: "{\"schema_version\":1,\"SCHEMA_VERSION\":99}\n",
			wantErr: "schema version",
		},
		{
			name:    "escaped canonical key is the canonical key",
			content: "{\"\\u0073chema_version\":1}\n",
		},
		{
			name:    "null schema declaration",
			content: "{\"schema_version\":null}\n",
			wantErr: "schema version",
		},
		{
			name:    "non object document",
			content: "42\n",
			wantErr: "decode ledger metadata record",
		},
		{
			name:    "array document",
			content: "[1]\n",
			wantErr: "decode ledger metadata record",
		},
		{
			name:    "invalid schema type",
			content: "{\"schema_version\":\"1\"}\n",
			wantErr: "decode ledger metadata record",
		},
		{
			name:    "exact canonical declaration is accepted",
			content: "{\"schema_version\":1}\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "ledger")
			s := New(root)
			if err := s.Init(); err != nil {
				t.Fatalf("init: %v", err)
			}
			writeMetaBytes(t, root, tc.content)

			_, err := s.Load()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("expected the metadata document to be accepted, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected the metadata document %q to be refused", tc.content)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected a %q diagnostic, got %q", tc.wantErr, err.Error())
			}
		})
	}
}

// TestAliasedMetadataRefusesCanonicalMutation proves the production-path
// refusal: an ambiguous schema declaration must not authorize a canonical
// mutation, and the canonical file set and bytes must be conserved.
//
// This exercises the ACTUAL canonical mutation refusal, not a Load followed
// by a byte comparison: the mutation is attempted and must fail.
func TestAliasedMetadataRefusesCanonicalMutation(t *testing.T) {
	for _, content := range []string{
		"{\"schema_version\":99,\"SCHEMA_VERSION\":1}\n",
		"{\"SCHEMA_VERSION\":1}\n",
		"{\"schema_version\":1,\"Schema_Version\":1}\n",
	} {
		root := filepath.Join(t.TempDir(), "ledger")
		s := New(root)
		if err := s.Init(); err != nil {
			t.Fatalf("init: %v", err)
		}
		writeMetaBytes(t, root, content)

		before := canonicalBytes(t, root)
		if _, err := s.Load(); err == nil {
			t.Fatalf("expected the aliased metadata document %q to be refused", content)
		}

		// The ACTUAL canonical mutation is attempted: the transaction
		// begins, and the mutation fails at the canonical read that
		// precedes every publication.
		txn, err := New(root).BeginMutation("alias-mutation")
		if err == nil {
			_, loadErr := txn.LoadCurrent()
			if loadErr == nil {
				txn.Release()
				t.Fatalf("expected the canonical mutation to be refused for %q", content)
			}
			txn.Release()
		}
		after := canonicalBytes(t, root)
		if len(after) != len(before) {
			t.Fatalf("canonical file set changed: %d files before, %d after",
				len(before), len(after))
		}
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
}
