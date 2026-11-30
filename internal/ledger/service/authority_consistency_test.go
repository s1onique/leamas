// SPDX-License-Identifier: Apache-2.0

// authority_consistency_test.go is the executable witness for the UNIFIED
// CURRENT EXECUTION AUTHORITY of the ledger.
//
// The defect this witnesses is concrete. The ledger offered TWO authority
// predicates per concern:
//
//   - the PURE canonical predicate (CurrentlyAuthorized, IsReady,
//     SelectReady, BlockersFor), which never touches the filesystem;
//   - the ARTIFACT-AWARE predicate (CurrentlyAuthorizedWithArtifacts,
//     IsReadyWithArtifacts, SelectReadyWithArtifacts, BlockersForWithArtifacts),
//     which qualifies the CURRENT availability of the supporting artifacts.
//
// The two were selected by the caller through the repository root, and the
// selection FELL BACK to the pure predicate when the repository root was
// empty. An unavailable repository root therefore SILENTLY authorized
// execution through the historical predicate: the same dependent obligation
// was executable when the artifact root could not be resolved and
// non-executable when it could.
//
// The correction separates the two concerns by their CONTRACT, not by the
// incidental presence of a root:
//
//   - HISTORICAL_PROJECTION is explicit and filesystem-independent. It
//     reports the CONSERVED historical acceptance.
//   - CURRENT_EXECUTION_AUTHORITY is artifact-aware and NEVER falls back. An
//     unavailable repository root does not authorize execution.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02, W3.

package service

import (
	"os"
	"testing"

	"github.com/s1onique/leamas/internal/ledger/domain"
)

// TestTransitivePrerequisiteMatrix is the mandatory transitive prerequisite
// matrix.
//
// While A's supporting artifact is invalid, C must NOT derive current
// authority through B. Restoring A's EXACT artifact bytes must recover the
// authority. The historical acceptance records of A and B are preserved
// throughout.
func TestTransitivePrerequisiteMatrix(t *testing.T) {
	f := newAuthorityFixture(t)

	l, err := f.svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	c, _ := l.ItemByScoped(f.cID)
	b, _ := l.ItemByScoped(f.bID)
	a, _ := l.ItemByScoped(f.aID)

	// 1. Every artifact is present and valid: C is executable.
	if !domain.CurrentlyAuthorizedWithArtifacts(f.svc.RepoRoot(), l, a) {
		t.Fatal("expected A to be currently authorized while its artifact exists")
	}
	if !domain.CurrentlyAuthorizedWithArtifacts(f.svc.RepoRoot(), l, b) {
		t.Fatal("expected B to be currently authorized while its artifact exists")
	}
	if !domain.IsReadyWithArtifacts(f.svc.RepoRoot(), l, c, false) {
		t.Fatal("expected C to be ready while every artifact is available")
	}

	// 2. A's supporting artifact becomes MISSING. The original bytes are
	// captured before the removal so the exact restore can be exercised.
	originalA, err := os.ReadFile(f.aArtifact)
	if err != nil {
		t.Fatalf("read a artifact: %v", err)
	}
	if err := os.Remove(f.aArtifact); err != nil {
		t.Fatalf("remove a artifact: %v", err)
	}
	l, err = f.svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	c, _ = l.ItemByScoped(f.cID)
	b, _ = l.ItemByScoped(f.bID)
	a, _ = l.ItemByScoped(f.aID)

	// A's own artifact-backed authority is gone. B's own artifact is still
	// valid, but B derives its own authority THROUGH A, so B's transitive
	// authority is invalidated as well: the invalidation is never confined
	// to the direct dependents.
	if domain.CurrentlyAuthorizedWithArtifacts(f.svc.RepoRoot(), l, a) {
		t.Fatal("expected A to lose its current authority while its artifact is missing")
	}
	if domain.CurrentlyAuthorizedWithArtifacts(f.svc.RepoRoot(), l, b) {
		t.Fatal("expected B to lose its transitive current authority through the invalidated A")
	}
	// C must NOT derive current authority through B while A's mandatory
	// prerequisite authority is invalid.
	if domain.IsReadyWithArtifacts(f.svc.RepoRoot(), l, c, false) {
		t.Fatal("expected C to lose its current authority through the invalidated A")
	}

	// The historical acceptance records are preserved throughout.
	if a.Acceptance != domain.AcceptanceAccepted {
		t.Fatalf("A acceptance = %q, want the historical acceptance preserved",
			a.Acceptance)
	}
	if b.Acceptance != domain.AcceptanceAccepted {
		t.Fatalf("B acceptance = %q, want the historical acceptance preserved",
			b.Acceptance)
	}

	// 3. A's artifact is restored BYTE-IDENTICALLY: the authority recovers.
	if err := os.WriteFile(f.aArtifact, originalA, 0o644); err != nil {
		t.Fatalf("restore a artifact: %v", err)
	}
	l, err = f.svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	c, _ = l.ItemByScoped(f.cID)
	a, _ = l.ItemByScoped(f.aID)
	if !domain.CurrentlyAuthorizedWithArtifacts(f.svc.RepoRoot(), l, a) {
		t.Fatal("expected A to regain its current authority after the exact restore")
	}
	if !domain.IsReadyWithArtifacts(f.svc.RepoRoot(), l, c, false) {
		t.Fatal("expected C to regain its current authority after the exact restore")
	}
}

// TestUnavailableRepositoryRootDoesNotAuthorizeExecution proves the
// execution-authority fallback defect is closed.
//
// The CURRENT execution authority (CurrentlyAuthorizedWithArtifacts) cannot
// qualify the artifact identity without a resolution root, so it REFUSES. It
// never falls back to the historical predicate.
//
// The HISTORICAL projection (CurrentlyAuthorized) remains filesystem-
// independent and shows the conserved historical acceptance.
func TestUnavailableRepositoryRootDoesNotAuthorizeExecution(t *testing.T) {
	f := newAuthorityFixture(t)

	l, err := f.svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	c, _ := l.ItemByScoped(f.cID)
	a, _ := l.ItemByScoped(f.aID)

	// The CURRENT execution authority refuses with an unavailable root.
	if domain.CurrentlyAuthorizedWithArtifacts("", l, a) {
		t.Fatal("expected the CURRENT execution authority to refuse when the " +
			"repository artifact-resolution root is unavailable")
	}
	// The HISTORICAL projection is filesystem-independent and shows the
	// conserved historical acceptance.
	if !domain.CurrentlyAuthorized(l, a) {
		t.Fatal("expected the HISTORICAL projection to remain filesystem-independent " +
			"and to show the conserved historical acceptance")
	}
	// The CURRENT authority projection with an unavailable root agrees with
	// the CURRENT execution authority: the dependent obligation is blocked.
	if domain.IsReadyWithArtifacts("", l, c, false) {
		t.Fatal("expected the CURRENT execution authority to refuse when the " +
			"repository artifact-resolution root is unavailable")
	}
	blockers := domain.BlockersForWithArtifacts("", l, c)
	if len(blockers) == 0 {
		t.Fatal("expected the CURRENT authority projection to report a blocker " +
			"when the repository artifact-resolution root is unavailable")
	}
}

// TestClaimRefusesWhenCurrentPrerequisitesAreNotAuthorized proves that a
// mutation that grants execution authority refuses when the mandatory
// CURRENT prerequisites are not authorized.
//
// A claim moves the item into execution: it is the operation that assigns
// the work. It must therefore consult the SAME current execution authority
// that the readiness gate consults.
func TestClaimRefusesWhenCurrentPrerequisitesAreNotAuthorized(t *testing.T) {
	f := newAuthorityFixture(t)

	// Invalidate A's artifact: C's transitive prerequisite authority is
	// gone.
	if err := os.Remove(f.aArtifact); err != nil {
		t.Fatalf("remove a artifact: %v", err)
	}
	l, err := f.svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	c, _ := l.ItemByScoped(f.cID)

	_, err = f.svc.Claim("tx-claim-c", ClaimOptions{
		ScopedID:    f.cID,
		ExpectedRev: c.Revision,
		Owner:       "worker",
	})
	if err == nil {
		t.Fatal("expected the claim to be refused while the mandatory current " +
			"prerequisite authority is invalid")
	}

	// The canonical state is conserved: the claim did not move the item
	// into execution.
	l, err = f.svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	c, _ = l.ItemByScoped(f.cID)
	if c.Owner != "" {
		t.Fatalf("owner = %q, want the refused claim to leave the owner empty", c.Owner)
	}
	if c.Lifecycle == domain.LifecycleInProgress {
		t.Fatalf("lifecycle = %q, want the refused claim to leave the item unclaimed",
			c.Lifecycle)
	}
}

// TestClaimSucceedsWhenCurrentPrerequisitesAreAuthorized is the positive
// control: a claim succeeds while the mandatory current prerequisites are
// authorized.
func TestClaimSucceedsWhenCurrentPrerequisitesAreAuthorized(t *testing.T) {
	f := newAuthorityFixture(t)

	l, err := f.svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	c, _ := l.ItemByScoped(f.cID)

	claimed, err := f.svc.Claim("tx-claim-c", ClaimOptions{
		ScopedID:    f.cID,
		ExpectedRev: c.Revision,
		Owner:       "worker",
	})
	if err != nil {
		t.Fatalf("expected the claim to succeed while the prerequisites are authorized: %v", err)
	}
	if claimed.Owner != "worker" {
		t.Fatalf("owner = %q, want %q", claimed.Owner, "worker")
	}
}

// TestCurrentAuthorityProjectionAgreesWithExecutionAuthority proves that the
// CURRENT authority projection and the CURRENT execution authority never
// disagree.
func TestCurrentAuthorityProjectionAgreesWithExecutionAuthority(t *testing.T) {
	f := newAuthorityFixture(t)

	// Invalidate A's artifact.
	if err := os.Remove(f.aArtifact); err != nil {
		t.Fatalf("remove a artifact: %v", err)
	}
	l, err := f.svc.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	c, _ := l.ItemByScoped(f.cID)

	ready := domain.IsReadyWithArtifacts(f.svc.RepoRoot(), l, c, false)
	blockers := domain.BlockersForWithArtifacts(f.svc.RepoRoot(), l, c)
	if ready && len(blockers) > 0 {
		t.Fatal("the CURRENT authority projection and the CURRENT execution " +
			"authority disagree: the item is ready and also blocked")
	}
	if !ready && len(blockers) == 0 {
		t.Fatal("the CURRENT authority projection and the CURRENT execution " +
			"authority disagree: the item is blocked and reports no blocker")
	}
}
