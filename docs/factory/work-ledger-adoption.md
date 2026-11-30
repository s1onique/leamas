# Factory Work Ledger — Repository Adoption Contract

**ACT**: ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01

## Status

Reusable, executable adoption contract. Leamas owns the ledger domain
model, CLI, canonical storage, validation and transaction semantics. The
target repository owns the canonical work records.

## Purpose

This document is the **minimal reusable adoption contract**: the smallest
repository integration that makes ordinary Factory Work Ledger operation
possible in a consumer repository. It is deliberately not a tutorial and
not a second specification. The domain semantics live in
[work-ledger.md](./work-ledger.md); the decision record lives in
[ADR-0007](../adr/0007-factory-work-ledger.md); the command reference lives
in the [skill](./skills/work-ledger.md).

## The Four Distinct Identities

An adoption is only safe when these four are never conflated:

| Identity | Question it answers | Where it comes from |
|----------|--------------------|---------------------|
| Source revision | Which code is being developed? | `git rev-parse HEAD` |
| Executable | Which binary performs the ledger operations? | `leamas version` |
| Schema | Which wire format does that executable understand? | `leamas ledger init --json` → `schema_version` |
| Canonical state | Which records are being operated upon? | `.leamas/ledger/**.json` |

The executable and the source revision may differ. The schema version is a
property of the **executable**, not of the repository.

## 1. Repository-Local Canonical Records

Canonical state lives under the repository-relative ledger root:

```text
.leamas/ledger/meta.json                  ledger metadata (schema version)
.leamas/ledger/epics/<EPIC-ID>.json        epic scopes
.leamas/ledger/items/<EPIC>__<ITEM>.json   work items
.leamas/ledger/acts/<ACT-ID>.json          ACT execution records
.leamas/ledger/evidence/<ID>.json          evidence references
.leamas/ledger/decisions/<ID>.json         durable decisions
.leamas/ledger/knowledge/<ID>.json         knowledge references
.leamas/ledger/migrations/<ID>.json        durable migration reconciliation
```

The JSON records are the **only** authoritative representation. Markdown and
text output are derived projections.


## 2. Initialization Semantics

```bash
leamas ledger init
```

The initialization is **guarded**, not idempotent-by-overwrite:

| Condition | Behavior |
|-----------|----------|
| Empty destination | Initializes successfully |
| Destination holds `meta.json` | Refuses: `ledger already initialized` |
| Destination holds canonical records but no `meta.json` | Refuses: the ledger is incomplete, not empty |
| Destination holds a foreign record layout | Refuses: the destination is not empty |
| Destination holds pending transaction state | Refuses: run `leamas ledger recover` first |

**An initialization never removes or rewrites an existing canonical record.**
Repeating the adoption procedure against an initialized repository therefore
**conserves the canonical records** — the second invocation refuses and
changes no byte.

| Step | Natively idempotent? |
|------|----------------------|
| `leamas ledger init` on an empty destination | No — it refuses the second time, conserving the records |
| `leamas ledger validate` | Yes — read-only |
| `leamas ledger render` / `prime` | Yes — read-only projections |
| `leamas ledger evidence revalidate` | Yes — re-derives the verified flag from the artifact |

Steps that are **not** natively idempotent require an explicit prerequisite
check: `leamas ledger init` (guarded), and every mutating operation, which
requires a positive `--expect-revision`.

### Recovery from Partial or Malformed State

| Symptom | Supported recovery |
|---------|-------------------|
| Pending transaction journal | `leamas ledger recover` |
| Missing `meta.json` with records present | Restore `meta.json` from version control, or re-create the ledger deliberately |
| Malformed JSON record | The canonical read fails with a decode diagnostic; restore the record from version control |
| Incompatible `schema_version` | The canonical read is refused; use an executable that understands that schema version |


## 3. Version-Controlled Authority Declaration

The canonical records are version-controlled: they are the repository's
engineering state and must travel with the code.

```bash
git add .leamas/ledger
```

The runtime artifacts must be excluded. The ledger's advisory lock file is a
runtime artifact, not a canonical record:

```text
.leamas/ledger/.lock
```

A consumer repository therefore excludes exactly one path:

```gitignore
.leamas/ledger/.lock
```

Everything else under `.leamas/ledger/` — including `meta.json` — is
canonical state and is committed.

### Deterministic Executable Selection

When several executables are available, select one deterministically and
record its identity:

```bash
leamas version
shasum -a 256 "$(command -v leamas)"
```

The reported `version`, `declared_version`, `commit` and `build_time` are
the executable's identity. The SHA-256 of the built binary is the
AUTHORITATIVE executable identity: the reported commit string is a
convenience, not a substitute for it.

The selection must be DETERMINISTIC. When more than one executable is
present, the selection rule is stated explicitly — for example "the
executable at the absolute path recorded in the adoption receipt" — and the
selected executable's absolute path and digest are recorded. An ambiguous
selection is a blocker, never a silent "whichever was on PATH".

### Minimum Permitted Writer Capability

A writer needs the ledger root and the repository root. It does NOT need
network access, provider credentials or any capability beyond the local
filesystem.

```text
REQUIRED   read+write  <repository-root>/.leamas/ledger/**
REQUIRED   read        <repository-root>/**            (evidence artifacts)
FORBIDDEN  network access
FORBIDDEN  provider credentials
```

### Backwards Compatibility Is Not Claimed

The persisted schema-version check is NEW. It protects a ledger from an
executable that READS the persisted metadata record.

It does NOT retroactively protect a ledger from an executable that PREVIOUSLY
IGNORED the persisted metadata: such an executable never consulted the
persisted version and would operate on the records as before. No
old-binary witness was executed, so no universal backwards-safety claim is
made here.

The minimum permitted writer capability is therefore stated for WRITERS
that read the persisted metadata record. An executable that ignores it is
outside the compatibility boundary and must not be used against a shared
ledger root.

### Incompatible Executable Refusal

An executable MUST refuse a ledger whose persisted `schema_version` it does
not understand. The canonical read fails before any record is read, so an
incompatible executable can neither observe nor mutate canonical records it
does not understand. There is no silent upgrade path.

## 4. Ordinary Operation

| Situation | Command |
|-----------|---------|
| Discover obligations | `leamas ledger prime --epic <EPIC-ID>` |
| Select ready work | `leamas ledger next` |
| Claim an item | `leamas ledger claim --id <ID> --owner <owner> --expect-revision <N>` |
| Scoped checkpoint | `leamas ledger checkpoint --id <ID> --expect-revision <N> --summary "..."` |
| Register evidence | `leamas ledger evidence add --id <EV> --item <ID> --expect-revision <N> ...` |
| Withdraw an evidence association | `leamas ledger evidence withdraw --id <EV> --item <ID> --actor <actor> --expect-revision <N>` |
| Record an ACT verdict | `leamas ledger close --act <ACT> --item <ID> --verdict <verdict>` |
| Accept engineering work | `leamas ledger accept --id <ID> --accepted-by <actor> --expect-revision <N>` |
| Reopen an accepted item | `leamas ledger reopen --id <ID> --expect-revision <N>` |
| Validate canonical state | `leamas ledger validate` |
| Regenerate projections | `leamas ledger render --view board` |

Every mutating operation against an existing record requires a positive
`--expect-revision`. Every correction requires an explicit `--actor`. Every
acceptance requires an explicit `--accepted-by`. These parameters are not
optional: they are the authority and the concurrency guard.

Read commands never require provider credentials or network access.

## 5. Evidence Discovery

Evidence is a **repository-owned artifact reference**. When a relative path
and a digest are declared, the artifact identity is **actually verified**:
the file must exist at the declared path, its byte size must match and its
SHA-256 must match.

```bash
leamas ledger evidence add --id <EV> --kind file --title "<title>" \
  --relative-path <repo-relative-path> --sha256 <digest> \
  --byte-size <size> \
  --item <EPIC-ID>/<ITEM-ID> --class <structural|live_qualification|review> \
  --criterion "<acceptance criterion>" \
  --expect-revision <N> [--source-head <revision>]
```

The `--expect-revision` parameter is required when `--item` is given: the
binding mutates the work item. The `--sha256` and `--byte-size` parameters
are the declared artifact identity; the registration verifies them against
the repository.

A missing, incorrect or unavailable artifact never acquires verified
integrity, and the registration is rejected.

There is **no** silent migration, no automatic upgrade and no destructive
recovery. A malformed ledger fails closed and stays diagnosable.

### Evidence Durability and Current Availability

An evidence artifact must be **obtainable by a consumer**, and the
historical registration-time verification must not be mistaken for a
current one. Both rules are stated in full in
[work-ledger-evidence-durability.md](./work-ledger-evidence-durability.md).

## 6. Scoped Continuation

A continuation checkpoint records durable progress. It never accepts the
item.

```bash
leamas ledger checkpoint --id <EPIC-ID>/<ITEM-ID> \
  --expect-revision <N> \
  --lifecycle in_progress --summary "<what changed>"
```

`leamas ledger prime` is the scoped bootstrap: it renders the live work
items of a scope with their lifecycle, acceptance state, acceptance criteria
and blockers. It reads only the canonical records.

## 7. Generated Board Projection

Where the board projection is already supported, it is regenerated from the
canonical records:

```bash
leamas ledger render --view board
```

The projection is **explicitly non-authoritative**. It is a derived view:
identical canonical input produces byte-identical output. A failed
projection never becomes an alternative authority, and a failed ledger
operation never falls back to a mutable Markdown board.

## 8. Non-Destructive Suspension and Recovery

Suspension means: stop mutating the canonical records while leaving them
intact. It does **not** authorize dual writing.

| Step | Command | Effect |
|------|---------|--------|
| Suspend | stop all `leamas ledger` mutating operations | Canonical records unchanged |
| Verify integrity | `leamas ledger validate` | Confirms the canonical state is intact |
| Recover an interrupted write | `leamas ledger recover` | Rolls the interrupted transaction back deterministically |
| Resume | the ordinary mutating operations | Continue under the single-writer restriction |

Suspension preserves the canonical records and the historical evidence. It
never deletes, truncates or rewrites a record.

## 9. Single-Writer Operational Restriction

The ledger storage is guarded by an operating-system advisory file lock. A
writer holds it in EXCLUSIVE mode for the whole publication; a reader holds
it in SHARED mode for the whole read.

The consequence is the **single-writer restriction**:

- Only one writer may operate on a ledger root at a time.
- A second writer is refused by the lock, not silently serialized into a
  lost update.
- A reader never observes a partially published multi-record transaction.
- A recovery takes the **same** exclusive authority as a writer, so it can
  never roll back an active foreign publication.

During an adoption, therefore:

- Do not run two `leamas ledger` mutations against the same repository
  concurrently.
- Do not run a mutation while a closure transaction is publishing.
- A refusal from the lock is a **blocker**, never a retry-with-force.

## 10. Prohibitions

### During an Incomplete Adoption

- Do not delete, move or rewrite the canonical records to "clean up" the
  ledger.
- Do not edit the canonical JSON records by hand. Use the ledger CLI, which
  validates the candidate state and publishes it atomically.
- Do not treat a rendered Markdown board as the engineering state.
- Do not accept a work item without admissible, verified evidence.
- Do not import a board and then delete the source before the reconciliation
  receipt is reviewed.

### Under the Single-Writer Restriction

- Do not run concurrent ledger mutations against one ledger root.
- Do not bypass the advisory lock.
- Do not run a recovery while a writer is active.
- Do not copy a ledger root between repositories while it is being written.

## 11. Adoption Checklist

The checklist is EXECUTABLE against an eligible consumer repository. It is
also REPEATABLE: repeating it against an already-adopted repository must not
accumulate duplicate configuration.

```bash
# 1. Obtain the executable deterministically and record its identity.
#    Record the EXECUTABLE digest, not only the reported commit string.
leamas version
shasum -a 256 "$(command -v leamas)"

# 2. Initialize the canonical records (guarded; refuses a populated root).
#    Repeating this step against an initialized repository REFUSES and
#    changes no byte. It is therefore safe to repeat.
leamas ledger init

# 3. Exclude the runtime artifact. APPEND, never overwrite: an existing
#    .gitignore must keep every other entry.
grep -qxF '.leamas/ledger/.lock' .gitignore 2>/dev/null \
  || printf '.leamas/ledger/.lock\n' >> .gitignore

# 4. Reconcile the source obligation inventory against the canonical
#    records BEFORE the authoritative cutover. The reconciliation must be
#    complete: no unmapped objective, no unsupported substitution.
leamas ledger reconcile --source <source-board.json>

# 5. Validate the canonical state.
leamas ledger validate

# 6. Commit the canonical records.
git add .leamas/ledger .gitignore
git commit -m "adopt the Factory Work Ledger"

# 7. Declare the authority in the agent context files (AGENTS.md).
#    See the adoption section of this document.
```

Steps 2 through 5 are safe to repeat: step 2 refuses, step 3 is guarded by
the `grep -qxF` test, and steps 4 and 5 are read-only. Step 6 is the
authoritative cutover, and it happens only AFTER the reconciliation and the
validation have passed.

**Suspension does not authorize dual writing.** If the adoption is suspended
mid-procedure, stop the mutating operations; do not run a second writer.

## 12. Reuse Boundary

This contract is portable. The following are **repository-specific** and
must be adapted per consumer:

| Element | Portable? | Adaptation |
|---------|----------|------------|
| The commands | Yes | None |
| The canonical layout | Yes | None |
| The initialization semantics | Yes | None |
| The runtime exclusion path | Yes | None |
| The skill text | Yes | None |
| The epic and item identities | No | Consumer-defined |
| The agent-context declaration | Partly | The wording is the same; the scope names differ |
| The `.gitignore` entry | Yes | Append, never overwrite |

The reuse boundary is a DECLARATION. It is not a qualification: the
independent-consumer adoption is a separate obligation that must be
EXECUTED in the consumer repository. A declaration that an element is
portable is not evidence that it was adopted.

## References

- [work-ledger.md](./work-ledger.md) — the domain contract
- [skills/work-ledger.md](./skills/work-ledger.md) — the command reference
- [work-ledger-migration.md](./work-ledger-migration.md) — historical migration
- [work-ledger-interchange.md](./work-ledger-interchange.md) — migration interchange
- [ADR-0007](../adr/0007-factory-work-ledger.md) — the decision record
- [work-ledger-operational-safety.md](./work-ledger-operational-safety.md) — the operational-safety contract
- [fwl-supervisory-identity-map.md](./fwl-supervisory-identity-map.md) — the supervisory-to-native identity map
- [fwl-dependency-reconciliation.md](./fwl-dependency-reconciliation.md) — the dependency and ready-work reconciliation
