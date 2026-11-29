# Factory: Digest Contract — Examples and Guidance

This companion document provides extended examples, migration walkthroughs,
and implementation guidance for the [digest contract](./digest-contract.md).

## Complete Digest Structure

```
<CONTRACT HEADER (6 field lines + blank separator)>
# Targeted digest

Generated at: <timestamp>
Repo: /path/to/repo
Mode: <mode>
...

## CHANGESET_MANIFEST
...

## CHANGESET_STATS
...

## REVIEW_MAP
...

## RISK_SIGNALS
...

## PATCH_HYGIENE
...

## EVIDENCE_HASHES
...

## GATE_SUMMARY
...

## PUBLIC_SURFACE_DELTA
...

## DEPENDENCY_DELTA
...

## Evidence budget policy
EvidenceBudgetPolicy:
  MaxTotalBytes: UNLIMITED
  MaxFileBytes: UNLIMITED

## Changed files
...

## Diffs
...

## Workflow anchors
...
```

The `## Evidence budget policy` block publishes the EFFECTIVE evidence
budget. Since `ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01` the default is
unlimited; a finite policy is only produced when the caller requests one
explicitly with `--max-total-bytes` / `--max-file-bytes`.

The block is published inside the file-evidence section, which is hashed as
`file_evidence_sha256`. The contract version is unchanged at `3`: no header
field was added, removed, renamed or reordered, and no hashed section was
added, removed or renamed.

An example with an explicit finite aggregate budget:

```
## Evidence budget policy
EvidenceBudgetPolicy:
  MaxTotalBytes: 4194304
  MaxFileBytes: UNLIMITED
```

## Example Headers

### v2 Header

```
LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 2
LEAMAS_VERSION: 0.1.0
LEAMAS_COMMIT: abc1234
LEAMAS_BUILD_TIME: 2026-07-09T10:24:46Z
DIGEST_MODE: dirty
DIGEST_CREATED_AT: 2026-09-07T10:50:00Z
```

### v3 Header

```
LEAMAS_TARGETED_DIGEST_CONTRACT_VERSION: 3
LEAMAS_VERSION: 0.2.0
LEAMAS_COMMIT: abc1234
LEAMAS_BUILD_TIME: 2026-07-09T10:24:46Z
DIGEST_MODE: dirty
DIGEST_CREATED_AT: 2026-09-07T10:50:00Z
```

## CHANGESET_MANIFEST Examples

### Simple manifest

```
## CHANGESET_MANIFEST
A  internal/factory/digest/review_evidence.go
M  internal/factory/digest/digest.go
M  internal/factory/digest/range.go
A  internal/factory/digest/review_evidence_test.go
```

### With renamed and copied files (v3)

```
## CHANGESET_MANIFEST
A  internal/factory/digest/new_feature.go
R  old/name.go -> new/name.go
C  internal/factory/digest/template.go -> internal/factory/digest/copy.go
M  internal/factory/digest/digest.go
```

### With type change (v3)

```
## CHANGESET_MANIFEST
T  internal/factory/digest/symlink.go
M  internal/factory/digest/digest.go
```

## CHANGESET_STATS Examples

### v2 Stats

```
## CHANGESET_STATS
files_changed=4
added_files=2
modified_files=2
deleted_files=0
renamed_files=0
copied_files=0
unmerged_files=0
untracked_files=1
binary_files=0
generated_files=0
test_files=1
doc_files=1
source_files=2
config_files=0
```

### v3 Stats (with new keys)

```
## CHANGESET_STATS
files_changed=7
added_files=2
modified_files=2
deleted_files=1
type_changed_files=1
renamed_files=1
copied_files=1
unmerged_files=0
unknown_files=0
broken_pair_files=0
untracked_files=1
binary_files=0
generated_files=0
test_files=1
doc_files=1
source_files=2
config_files=0
```

## REVIEW_MAP Example

```
## REVIEW_MAP
production:
  - internal/factory/digest/digest.go
  - internal/factory/digest/range.go
tests:
  - internal/factory/digest/digest_test.go
docs:
  - docs/factory/digest-contract.md
config:
  - none
generated:
  - none
binary:
  - none
```

## RISK_SIGNALS Examples

### Clean change set

```
## RISK_SIGNALS
production_without_tests=false
tests_without_production=false
docs_without_code=false
generated_files_changed=false
config_files_changed=false
deleted_files_changed=false
unmerged_files_present=false
large_file_changed=false
large_file_threshold_bytes=1048576
```

### Risky change set

```
## RISK_SIGNALS
production_without_tests=true
tests_without_production=false
docs_without_code=false
generated_files_changed=false
config_files_changed=true
deleted_files_changed=false
unmerged_files_present=false
large_file_changed=true
large_file_threshold_bytes=1048576
```

## v2 to v3 Migration

### What changed

v3 introduced:

1. **New status codes**: `T` (type change), `R<N>` (renamed with score dropped),
   `C<N>` (copied with score dropped), `X` (unknown), `B` (pairing broken)
2. **New CHANGESET_STATS keys**: `type_changed_files`, `unknown_files`,
   `broken_pair_files`
3. **Path escaping**: Non-printable characters in paths are escaped
4. **Full rename/copy paths**: Both old and new paths for R/C entries

### Compatibility

- v2 consumers reading v3 output will see unrecognized status codes
- v2 consumers can ignore unknown `CHANGESET_STATS` keys
- The `CHANGESET_STATS` key order changed; v2 consumers reading the first
  N keys will still parse correctly

### Migration guidance

1. Update parsers to handle the new status codes gracefully
2. Update stats aggregation to compute the three new keys
3. Update manifest rendering to include both paths for R/C entries
4. Update path escaping to handle the full character set

## File Classification Examples

### Test files

- `internal/factory/digest_test.go`
- `internal/factory/digest_test_helpers_test.go`
- `cmd/leamas/claim_cli_test.go`
- `frontend/components/button.test.tsx`

### Doc files

- `docs/factory/digest-contract.md`
- `README.md`
- `docs/README.md`

### Config files

- `Makefile`
- `packaging/deb.mk`
- `go.mod`
- `.github/workflows/ci.yml`

### Generated files

Files containing the canonical marker:
```
// Code generated by protoc-gen-go. DO NOT EDIT.
```

### Binary files

Files containing null bytes (`\x00`).

## Path Escaping Examples (v3)

Characters that get escaped:

| Character | Escape |
|-----------|--------|
| Tab | `\t` |
| Newline | `\n` |
| Carriage return | `\r` |
| Backslash | `\\` |
| Control bytes | `\xXX` |

Example:
```
## CHANGESET_MANIFEST
M  path/with\tembedded\ttab.go
M  path/with\nnewline.go
M  normal/path.go
```

## Related

- [Digest Contract](./digest-contract.md)
- [PATCH_HYGIENE Specification](./digest-patch-hygiene.md)
- [EVIDENCE_HASHES Specification](./digest-evidence-hashes.md)
- [Redaction Policy](./digest-redaction-policy.md)
