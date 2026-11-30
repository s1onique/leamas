package domain

// authority.go owns the CURRENT EXECUTION AUTHORITY of the ledger: the
// transitive, artifact-aware predicate that decides whether an accepted work
// item may satisfy a downstream prerequisite NOW.
//
// The authority separates three concerns that must never substitute for one
// another:
//
//   - HISTORICAL registration-time verification: a conserved record. The
//     evidence record keeps its verified flag and its declared identity.
//   - CURRENT availability and CURRENT verification: a live property of the
//     artifact. An artifact that was removed, modified or replaced no longer
//     carries the declared identity.
//   - CURRENT PREREQUISITE authority: the transitive property. An item whose
//     own artifact is valid but whose own prerequisite lost its current
//     authority does not authorize its dependents either.
//
// The authority NEVER falls back to the historical projection: an
// unavailable artifact-resolution root does not authorize execution. The
// historical projection is available explicitly through CurrentlyAuthorized.

// CurrentlyAuthorizedWithArtifacts reports whether the item's acceptance is a
// CURRENTLY VALID authority that may satisfy a downstream prerequisite,
// taking the CURRENT availability of the supporting artifacts into account.
//
// It is the SAME acceptance authority, extended with the artifact-identity
// check.
//
// A downstream prerequisite must be satisfied by evidence that is available
// NOW. An accepted item whose artifact is missing therefore does not
// authorize its dependents, even though its historical acceptance record is
// preserved on the item.
//
// The authority is TRANSITIVE. The invalidation is never confined to the
// direct dependents. The traversal is bounded by the number of items and is
// deterministic.
//
// The repository root may be empty: with an empty root the artifact check
// cannot be performed, and the CURRENT authority REFUSES. An unavailable
// artifact-resolution root never authorizes execution. Use
// CurrentlyAuthorized for the explicit historical projection.
func CurrentlyAuthorizedWithArtifacts(repoRoot string, l Ledger, it WorkItem) bool {
	if it.Acceptance != AcceptanceAccepted {
		return false
	}
	if !EvaluateAcceptance(l, it).Admissible {
		return false
	}
	if repoRoot == "" {
		// The CURRENT execution authority cannot qualify the artifact
		// identity without a resolution root. It refuses. It never falls
		// back to the historical projection.
		return false
	}
	if !ownArtifactsAvailable(repoRoot, l, it) {
		return false
	}
	// The authority is transitive: the item's own blocking
	// prerequisites must also carry a CURRENT authority.
	return prerequisitesAuthorized(repoRoot, l, it)
}

// ownArtifactsAvailable reports whether every evidence artifact of the item
// currently carries its declared identity.
//
// An item that declares no artifact identity is not invalidated by artifact
// drift: there is nothing to re-check.
func ownArtifactsAvailable(repoRoot string, l Ledger, it WorkItem) bool {
	for _, ref := range it.Evidence {
		rec, ok := l.EvidenceByID(ref.EvidenceID)
		if !ok {
			return false
		}
		if !rec.Verified {
			return false
		}
		if rec.RelativePath == "" || rec.SHA256 == "" {
			// The record declares no artifact: there is nothing to
			// re-check, and it is not invalidated by artifact drift.
			continue
		}
		if !RevalidateEvidence(repoRoot, rec).Valid {
			return false
		}
	}
	return true
}

// prerequisitesAuthorized reports whether every blocking prerequisite of the
// item carries a CURRENT authority.
//
// The traversal is bounded: it visits at most one entry per item and stops at
// the first item already on the current path, so a cyclic dependency set
// terminates deterministically instead of recursing forever.
func prerequisitesAuthorized(repoRoot string, l Ledger, it WorkItem) bool {
	return prerequisitesAuthorizedPath(repoRoot, l, it, map[ScopedItemID]bool{})
}

// prerequisitesAuthorizedPath is the bounded traversal of the prerequisite
// authority.
func prerequisitesAuthorizedPath(repoRoot string, l Ledger, it WorkItem, path map[ScopedItemID]bool) bool {
	if path[it.Scoped()] {
		// A cycle was already resolved on this path. The cycle guard
		// keeps the traversal bounded; the other edges of the cycle
		// still decide the verdict.
		return true
	}
	path[it.Scoped()] = true
	defer delete(path, it.Scoped())

	for _, dep := range it.Dependencies {
		if !dep.Kind.IsBlocking() {
			continue
		}
		other, ok := l.ItemByScoped(dep.Ref)
		if !ok {
			// An unresolved blocking prerequisite is a durable
			// blocker, not a satisfied precondition.
			return false
		}
		if other.Acceptance != AcceptanceAccepted {
			return false
		}
		if !EvaluateAcceptance(l, other).Admissible {
			return false
		}
		if !ownArtifactsAvailable(repoRoot, l, other) {
			return false
		}
		if !prerequisitesAuthorizedPath(repoRoot, l, other, path) {
			return false
		}
	}
	return true
}
