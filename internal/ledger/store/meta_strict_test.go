// SPDX-License-Identifier: Apache-2.0

// meta_strict_test.go is the executable witness for the STRICT metadata
// decoding boundary of the canonical ledger storage.
//
// The defect this witnesses is concrete: the canonical metadata reader used
// a single json.Decoder.Decode call. It therefore accepted a metadata
// document with a SECOND JSON value after it, with trailing garbage after
// it, and with a DUPLICATE "schema_version" member — all of which are
// ambiguous or incompatible metadata documents. An ambiguous metadata
// document must not authorize canonical mutation.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W6.

package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeMetaBytes writes the exact bytes of the persisted metadata record.
func writeMetaBytes(t *testing.T, root, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, MetaFileName), []byte(content), 0o644); err != nil {
		t.Fatalf("write meta: %v", err)
	}
}

// TestReadMetaStrictDecodingBoundary is the mandatory metadata matrix.
//
// The canonical metadata reader must consume EXACTLY ONE unambiguous
// supported metadata record. Every ambiguous or incompatible document is
// refused.
func TestReadMetaStrictDecodingBoundary(t *testing.T) {
	cases := []struct {
		name    string
		content string
		wantErr string
	}{
		{
			name:    "supported schema",
			content: "{\n  \"schema_version\": 1\n}\n",
		},
		{
			name:    "supported schema with trailing whitespace",
			content: "{\"schema_version\":1}   \n\n  ",
		},
		{
			name:    "unsupported schema",
			content: "{\"schema_version\":99}\n",
			wantErr: "schema version",
		},
		{
			name:    "missing schema",
			content: "{}\n",
			wantErr: "schema version",
		},
		{
			name:    "unknown fields",
			content: "{\"schema_version\":1,\"extra\":true}\n",
			wantErr: "unknown field",
		},
		{
			name:    "malformed JSON",
			content: "{not json",
			wantErr: "decode ledger metadata record",
		},
		{
			name:    "trailing JSON value",
			content: "{\"schema_version\":1}\n{\"schema_version\":1}\n",
			wantErr: "extra JSON",
		},
		{
			name:    "trailing scalar",
			content: "{\"schema_version\":1}\n42\n",
			wantErr: "extra JSON",
		},
		{
			name:    "trailing invalid bytes",
			content: "{\"schema_version\":1} garbage\n",
			wantErr: "decode ledger metadata record",
		},
		{
			name:    "duplicate schema-version keys",
			content: "{\"schema_version\":1,\"schema_version\":1}\n",
			wantErr: "duplicate",
		},
		{
			name:    "conflicting schema-version keys",
			content: "{\"schema_version\":1,\"schema_version\":99}\n",
			wantErr: "duplicate",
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
				t.Fatalf("expected the metadata document to be refused")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected a %q diagnostic, got %q", tc.wantErr, err.Error())
			}
		})
	}
}

// TestAmbiguousMetadataRefusesCanonicalMutation proves the production-path
// rejection: an ambiguous metadata document must not authorize a canonical
// mutation, and the canonical bytes must be conserved.
func TestAmbiguousMetadataRefusesCanonicalMutation(t *testing.T) {
	for _, content := range []string{
		"{\"schema_version\":1}\n{\"schema_version\":1}\n",
		"{\"schema_version\":1} garbage\n",
		"{\"schema_version\":1,\"schema_version\":1}\n",
	} {
		root := filepath.Join(t.TempDir(), "ledger")
		s := New(root)
		if err := s.Init(); err != nil {
			t.Fatalf("init: %v", err)
		}
		writeMetaBytes(t, root, content)

		before := canonicalBytes(t, root)
		if _, err := s.Load(); err == nil {
			t.Fatalf("expected the ambiguous metadata document %q to be refused", content)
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
}
