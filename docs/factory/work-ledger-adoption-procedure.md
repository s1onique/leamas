# Factory Work Ledger — Adoption Procedure

Companion to [work-ledger-adoption.md](./work-ledger-adoption.md).

ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02, W6.

The procedure below is the ORDINARY ADOPTION PROCEDURE. It is executable
against an eligible consumer repository, and it covers the whole procedure:
obtaining and selecting the executable, initializing the ledger, CREATING OR
IMPORTING the current engineering obligations, reconciling against the actual
source inventory, validating and registering durable evidence, declaring the
authority and cutting over, repeating the procedure against an already
adopted repository, and suspending without dual writing.

A checklist that initializes an EMPTY ledger and then reconciles it without
first importing or creating the obligations is INCOMPLETE: the
reconciliation would have nothing to reconcile against.

## 11. Adoption Checklist

The checklist is EXECUTABLE against an eligible consumer repository. It
covers the WHOLE ordinary adoption procedure: obtaining and selecting the
executable, initializing the ledger, CREATING OR IMPORTING the current
engineering obligations, reconciling against the actual source inventory,
validating and registering durable evidence, declaring the authority and
cutting over, repeating the procedure against an already adopted
repository, and suspending without dual writing.

A checklist that initializes an EMPTY ledger and then reconciles it without
first importing or creating the obligations is INCOMPLETE: the
reconciliation would have nothing to reconcile against.

```bash
# 1. Obtain the executable from an EXACT qualified source or artifact and
#    select it DETERMINISTICALLY.
#
#    The qualified source is the exact revision or artifact the adoption
#    qualification was executed against. Do not substitute "whatever is on
#    PATH". Build from the exact qualified revision, or install the exact
#    qualified artifact.
#
#    Record the ABSOLUTE PATH of the selected executable together with its
#    digest. Every subsequent command uses that absolute path: a binary is
#    never hashed through one path and then executed through an unqualified
#    PATH lookup.
#
#    The reported commit string is NOT a substitute for the digest: the
#    binary is the artifact that is actually executed.
QUALIFIED_PATH=<the absolute path of the selected executable>
leamas_version=$("$QUALIFIED_PATH" version)
leamas_digest=$(shasum -a 256 "$QUALIFIED_PATH" | cut -d' ' -f1)

# 2. Initialize the canonical records (guarded; refuses a populated root).
#    Repeating this step against an initialized repository REFUSES and
#    changes no byte. It is therefore safe to repeat.
"$QUALIFIED_PATH" ledger init

# 3. Exclude the runtime artifact. APPEND, never overwrite: an existing
#    .gitignore must keep every other entry.
grep -qxF '.leamas/ledger/.lock' .gitignore 2>/dev/null \
  || printf '.leamas/ledger/.lock\n' >> .gitignore

# 4. NATIVE CREATION OR IMPORT of the current engineering obligations.
#
#    The ledger must carry the obligations BEFORE the reconciliation: the
#    reconciliation compares the actual source inventory against the
#    canonical records, and an empty ledger has nothing to compare.
#
#    Either create the obligations natively:
"$QUALIFIED_PATH" ledger create --epic <EPIC-ID> --item <ITEM-ID> \
  --title "<title>" --criterion "<criterion>" --criterion "<criterion>"
#
#    ... or import the existing obligation inventory through the native
#    interchange or migration path:
"$QUALIFIED_PATH" ledger import-interchange --package <package-dir>

# 5. Reconcile the source obligation inventory against the canonical
#    records BEFORE the authoritative cutover. The reconciliation must be
#    complete: no unmapped objective, no unsupported substitution.
"$QUALIFIED_PATH" ledger reconcile --source <source-board.json>

# 6. Validate the canonical state.
"$QUALIFIED_PATH" ledger validate

# 7. Register the DURABLE evidence for the obligations that have it. The
#    artifact must be tracked by the repository, so that a fresh clone
#    carries the artifact BYTES and not only the canonical metadata.
"$QUALIFIED_PATH" ledger evidence add --id <EV> --kind file \
  --title "<title>" --relative-path <repo-relative-path> \
  --sha256 <digest> --byte-size <size> \
  --item <EPIC-ID>/<ITEM-ID> --class <structural|live_qualification|review> \
  --criterion "<acceptance criterion>" \
  --expect-revision <N> --source-head <tested-subject-revision>

# 8. Declare the authority in the agent context files (AGENTS.md).
#    See the adoption section of this document.

# 9. Commit the canonical records and the runtime exclusion. This is the
#    authoritative cutover, and it happens only AFTER the reconciliation,
#    the validation and the evidence registration have passed.
git add .leamas/ledger .gitignore
git commit -m "adopt the Factory Work Ledger"
```

### 11.1 What is natively repeatable

| Step | Natively idempotent? |
|------|----------------------|
| 1. Executable selection | Yes — the selection rule is explicit and the identity is recorded |
| 2. `leamas ledger init` on an empty destination | No — it refuses the second time, conserving the records |
| 3. `.gitignore` exclusion | Yes — guarded by the `grep -qxF` test |
| 4. Obligation creation or import | No — creating an existing identity is refused; importing is transactional |
| 5. `leamas ledger reconcile` | Yes — read-only |
| 6. `leamas ledger validate` | Yes — read-only |
| 7. `leamas ledger evidence add` | No — a duplicate evidence identity is refused |
| 8. Authority declaration | Manual — append, never overwrite |
| 9. `git commit` | Manual — an empty commit is refused by the source control |

Steps 5 and 6 are safe to repeat unconditionally. Steps 2, 4 and 7 fail
SAFELY on a repeat: they refuse and change no byte. That is what makes the
procedure repeatable against an already adopted repository: the second run
reports the refusals and leaves the canonical state untouched.

**A command sequence is NOT repeatable merely because its individual
operations fail safely.** Repeatability is a property of the PROCEDURE:
the second run must reach the same canonical state, must not accumulate
duplicate configuration, and must not require the operator to undo anything.

### 11.2 Repeat execution against an already adopted repository

```bash
"$QUALIFIED_PATH" ledger init                       # refuses: already initialized
grep -qxF '.leamas/ledger/.lock' .gitignore 2>/dev/null \
  || printf '.leamas/ledger/.lock\n' >> .gitignore    # no-op
"$QUALIFIED_PATH" ledger reconcile --source <source-board.json>  # read-only
"$QUALIFIED_PATH" ledger validate                    # read-only
```

The canonical records and the canonical bytes are conserved across the
repeat.

### 11.3 Suspension without dual writing

```bash
# Suspend: stop all `leamas ledger` mutating operations.
# The canonical records are left intact and unchanged.

# Verify integrity while suspended.
"$QUALIFIED_PATH" ledger validate

# Recover an interrupted write under the SAME exclusive authority.
"$QUALIFIED_PATH" ledger recover

# Resume under the single-writer restriction.
```

Suspension does not authorize dual writing. A refusal from the advisory
lock is a BLOCKER, never a retry-with-force.
