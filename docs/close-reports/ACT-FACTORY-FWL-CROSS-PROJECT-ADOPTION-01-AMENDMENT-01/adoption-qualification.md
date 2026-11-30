# FWL-06.A Adoption Qualification Artifact (durable replacement)

Durable replacement for the ephemeral artifact
`build/fwl-adoption/qualification-artifact.md`.

ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W4 and W5.
ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02, W5.

## IDENTITY SEPARATION

The original artifact conflated several identities. This one states each
one separately.

| Identity | Value |
|----------|-------|
| ENTRY_HEAD | `f65dbb08665ffb44b18ba30dcf9d4222b4751fcf` |
| TESTED_SOURCE_HEAD | `607c782f89804346b31a5de67041da392058cbe4` |
| TESTED_SUBJECT_TREE | `af7748c783c633c76b18caa4af30b8259aa34a03` |
| QUALIFIER_EXECUTABLE | `/tmp/leamas-qual` (development checkout) |
| QUALIFIER_EXECUTABLE_SHA256 | `cecd2301f7f4e2278b998edf8c5f25c30ea3b25213b36d0e6365d1804afe8889` |
| REPORTED_VERSION | `0.1.0+dev.607c782f8980.20261130T061406Z` |
| REPORTED_COMMIT | `607c782f89804346b31a5de67041da392058cbe4` |
| SUPPORTED_LEDGER_SCHEMA | `1` |
| BUILD_COMMAND | `CGO_ENABLED=0 go build -trimpath -o <path> ./cmd/leamas` |
| PREREQUISITE_ENVIRONMENT | `CGO_ENABLED=0`; a Go toolchain; a writable repository root |

The executable identity is the SHA-256 of the BUILT BINARY. The reported
commit string is NOT a substitute for it: the binary is the artifact that
was actually executed.

The ORIGINAL artifact recorded `SOURCE_HEAD=b0a2a42a9645405eee99d3775308491ac82f4ebc`,
the PRE-ADOPTION entry revision, together with an executable digest that was
built from a DIFFERENT tree. That binding was wrong: it named the revision
the adoption started from, not the revision the qualification executed
against. This artifact names the revision the qualification actually ran
against.

## PROVENANCE CORRECTION (AMENDMENT-02)

The canonical evidence record that referenced this artifact carried
`source_head = 9b89e9d024985d3345c4e8affe07f54d32d487a2`, the commit that
PUBLISHED the durable artifact. The existing contract binds `source_head` to
the repository/source HEAD the evidence was **produced against**, which is
the TESTED SUBJECT `607c782f89804346b31a5de67041da392058cbe4` that this
artifact states.

The two identities are distinct and are never conflated:

| Identity | Value | Meaning |
|----------|-------|---------|
| TESTED_SOURCE_HEAD | `607c782f89804346b31a5de67041da392058cbe4` | the code the observation was made against |
| EVIDENCE_PUBLICATION_HEAD | `9b89e9d024985d3345c4e8affe07f54d32d487a2` | the revision that carries the durable artifact bytes |

The durable evidence record `EV-FWL06A-ADOPTION-QUALIFICATION-BOUND` carries
the tested subject in `source_head` and the publication identity in
`publication_head`. The superseded record
`EV-FWL06A-ADOPTION-QUALIFICATION-DURABLE` is CONSERVED with its withdrawn
criterion visible: the correction replaced the binding, it did not erase the
history.

## REPRODUCIBILITY

The executable is reproducible from a clean checkout of the tested subject:

```bash
git clone --no-local <repository> <checkout>
cd <checkout>
git rev-parse HEAD
CGO_ENABLED=0 go build -trimpath -o leamas ./cmd/leamas
shasum -a 256 leamas
./leamas version
```

A fresh clone of `607c782f89804346b31a5de67041da392058cbe4` produces a
binary with the same SHA-256
`cecd2301f7f4e2278b998edf8c5f25c30ea3b25213b36d0e6365d1804afe8889`.

Every qualified command below is executed through the **absolute path of the
selected executable**. A binary is never hashed through one path and
subsequently executed through an unqualified `PATH` lookup: that would
qualify an executable that was never the one whose identity was recorded.

This artifact is NOT self-referential: it does not contain its own digest.
The digest above is the digest of the QUALIFIER EXECUTABLE, and this
artifact is a DIFFERENT file with a different digest.

## LEDGER STATE AT QUALIFICATION

The qualification observes the canonical state through the selected
executable:

```bash
/tmp/leamas-qual ledger validate
/tmp/leamas-qual ledger next --epic EPIC-LEAMAS-FACTORY-EVOLUTION --json
/tmp/leamas-qual ledger stats
```

The qualified claim is narrow and explicit: Leamas consumes its own ledger
for ordinary engineering state. The canonical records are version-controlled
and the runtime advisory lock is excluded. The INDEPENDENT CONSUMER
qualification is NOT covered by this artifact.
