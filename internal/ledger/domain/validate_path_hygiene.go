package domain

// validate_path_hygiene.go owns the REPOSITORY PATH INVARIANT of the ACT
// documents.
//
// ACT-CLINEMM-FWL-CANONICAL-ACT-PATH-01.
//
// ACT documents are supporting artifacts of the ledger, not a competing
// work-management authority. Exactly ONE repository location carries them:
//
//	.factory/acts   canonical
//	factory/acts    forbidden (retired; its reintroduction is rejected)
//
// The invariant is enforced HERE, at the canonical validation boundary, so
// that no agent has to remember the convention. It is deliberately narrow:
//
//   - it rejects the forbidden path when it exists as a directory, a file or
//     a symlink (including a DANGLING symlink), even when it is empty: an
//     empty forbidden directory is the seed of the next duplicate;
//   - it rejects ACTIVE ledger references (evidence artifacts, ACT source
//     references and ACT evidence locators) that target the forbidden root,
//     even when the path no longer exists;
//   - it never prohibits unrelated content under factory/;
//   - it never rejects historical prose merely mentioning factory/acts;
//   - it never mutates the repository.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	// CanonicalActRoot is the single canonical repository location of ACT
	// documents.
	CanonicalActRoot = ".factory/acts"

	// ForbiddenActRoot is the retired ACT document root. A repository that
	// carries ACT documents here carries two artifact authorities.
	ForbiddenActRoot = "factory/acts"

	// CodeNonCanonicalActDirectory is emitted when a repository carries the
	// forbidden ACT root, or when an active ledger reference targets it.
	CodeNonCanonicalActDirectory = "non_canonical_act_directory"
)

// ValidateRepositoryHygiene runs the repository-level invariants that the
// record-level semantic validation cannot see.
//
// It performs the semantic validation as well, so a caller has a single
// entry point for "is this repository a valid canonical ledger state".
func ValidateRepositoryHygiene(repoRoot string, l Ledger) ValidationResult {
	res := ValidateLedger(l)
	validateActPathHygiene(repoRoot, l, &res)
	sortFindings(res.Findings)
	return res
}

// validateActPathHygiene enforces the canonical ACT root.
func validateActPathHygiene(repoRoot string, l Ledger, res *ValidationResult) {
	if repoRoot == "" {
		return
	}
	forbidden := filepath.Join(repoRoot, filepath.FromSlash(ForbiddenActRoot))
	info, err := os.Lstat(forbidden)
	switch {
	case err == nil:
		res.add(ForbiddenActRoot, CodeNonCanonicalActDirectory,
			fmt.Sprintf("forbidden ACT path %q is present as a %s; "+
				"canonical ACT path is %q: migrate the ACT documents to the canonical directory and remove the forbidden path",
				ForbiddenActRoot, pathKind(info), CanonicalActRoot))
	case errors.Is(err, fs.ErrNotExist):
		// The path is absent: the filesystem half of the invariant holds.
	default:
		res.add(ForbiddenActRoot, CodeNonCanonicalActDirectory,
			fmt.Sprintf("cannot inspect forbidden ACT path %q: %v", ForbiddenActRoot, err))
	}
	validateActReferenceRoots(l, res)
}

// pathKind names what occupies a filesystem path.
func pathKind(info os.FileInfo) string {
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		return "symlink"
	case info.IsDir():
		return "directory"
	default:
		return "file"
	}
}

// validateActReferenceRoots rejects ACTIVE ledger references that target the
// forbidden ACT root.
//
// Archived records are historical: their locators are conserved as recorded
// and are never rewritten. Only a live (non-archived) record states where the
// ACT documents of THIS repository live.
func validateActReferenceRoots(l Ledger, res *ValidationResult) {
	for _, rec := range l.Evidence {
		if rec.Archived {
			continue
		}
		if isForbiddenActPath(rec.RelativePath) {
			res.add(fmt.Sprintf("evidence[%s].relative_path", string(rec.EvidenceID)),
				CodeNonCanonicalActDirectory,
				actReferenceMessage("evidence artifact", rec.RelativePath))
		}
	}
	for _, k := range l.Knowledge {
		if k.Archived {
			continue
		}
		if isForbiddenActPath(k.RelativePath) {
			res.add(fmt.Sprintf("knowledge[%s].relative_path", string(k.KnowledgeID)),
				CodeNonCanonicalActDirectory,
				actReferenceMessage("knowledge artifact", k.RelativePath))
		}
	}
	for _, a := range l.Acts {
		if a.Archived {
			continue
		}
		for i, ref := range a.SourceRefs {
			if isForbiddenActPath(ref.Path) {
				res.add(fmt.Sprintf("acts[%s].source_refs[%d].path", string(a.ActID), i),
					CodeNonCanonicalActDirectory,
					actReferenceMessage("ACT source reference", ref.Path))
			}
		}
		for i, locator := range a.EvidenceLocators {
			if isForbiddenActPath(locator) {
				res.add(fmt.Sprintf("acts[%s].evidence_locators[%d]", string(a.ActID), i),
					CodeNonCanonicalActDirectory,
					actReferenceMessage("ACT evidence locator", locator))
			}
		}
	}
}

// actReferenceMessage renders the rejection of a single ledger reference.
func actReferenceMessage(what, ref string) string {
	return fmt.Sprintf("active %s %q targets the forbidden ACT root %q; canonical ACT root is %q",
		what, ref, ForbiddenActRoot, CanonicalActRoot)
}

// isForbiddenActPath reports whether a repository-relative artifact path is
// the forbidden ACT root or lives under it.
//
// Only repository-relative paths are classified: an absolute path or a path
// that escapes the repository is not an ACT document locator.
func isForbiddenActPath(rel string) bool {
	trimmed := strings.TrimSpace(rel)
	if trimmed == "" {
		return false
	}
	if err := ValidateRelativePath(trimmed); err != nil {
		return false
	}
	cleaned := path.Clean(trimmed)
	return cleaned == ForbiddenActRoot || strings.HasPrefix(cleaned, ForbiddenActRoot+"/")
}
