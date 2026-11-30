// Package render produces the deterministic derived views of the Factory
// Work Ledger.
//
// The rendered views are projections: identical canonical input produces
// byte-identical output. The only value that is not derived from the
// canonical state is the presentation timestamp, which is emitted in its
// own explicitly separated field.
package render

import (
	"fmt"
	"strings"

	"github.com/s1onique/leamas/internal/ledger/domain"
)

// Board renders the compact operational board.
func Board(l domain.Ledger) string {
	return BoardWithArtifacts("", l)
}

// BoardWithArtifacts renders the board with the CURRENT artifact-aware
// execution authority.
//
// It is the CURRENT AUTHORITY PROJECTION: the blockers it reports agree with
// the readiness gate.
func BoardWithArtifacts(repoRoot string, l domain.Ledger) string {
	var b strings.Builder
	b.WriteString("# Factory Work Ledger\n\n")
	for _, epic := range domain.BuildBoardWithArtifacts(repoRoot, l).Epics {
		fmt.Fprintf(&b, "## %s — %s\n\n", epic.EpicID, epic.Title)
		if len(epic.Items) == 0 {
			b.WriteString("_no work items_\n\n")
			continue
		}
		for _, item := range epic.Items {
			fmt.Fprintf(&b, "- `%s` [%s] %s — %s\n",
				item.ScopedID, item.Kind, item.Title, item.Lifecycle)
			if item.SupersededBy != "" {
				// A superseded record is conserved and discoverable, but
				// its obligation lives on the superseding record: the
				// board distinguishes it from an active obligation.
				fmt.Fprintf(&b, "  - superseded by %s\n", item.SupersededBy)
			}
			for _, blocker := range item.Blockers {
				fmt.Fprintf(&b, "  - blocked: %s\n", blocker)
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

// EpicView renders the epic-scoped view.
func EpicView(l domain.Ledger, epic domain.EpicID) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Epic %s\n\n", epic)
	items := []domain.WorkItem{}
	for _, it := range l.Items {
		if it.EpicID == epic {
			items = append(items, it)
		}
	}
	domain.SortItems(items)
	for _, it := range items {
		fmt.Fprintf(&b, "## `%s` %s\n\n", it.Scoped(), it.Title)
		fmt.Fprintf(&b, "- kind: %s\n", it.Kind)
		fmt.Fprintf(&b, "- lifecycle: %s\n", it.Lifecycle)
		fmt.Fprintf(&b, "- acceptance: %s\n", it.Acceptance)
		fmt.Fprintf(&b, "- priority: %s\n", it.Priority)
		fmt.Fprintf(&b, "- evidence quality: %s\n", it.Quality)
		if it.Owner != "" {
			fmt.Fprintf(&b, "- owner: %s\n", it.Owner)
		}
		for _, c := range it.AcceptanceCriteria {
			fmt.Fprintf(&b, "- criterion: %s\n", c)
		}
		for _, e := range it.ExitCriteria {
			fmt.Fprintf(&b, "- exit criterion: %s\n", e)
		}
		for _, d := range it.Dependencies {
			fmt.Fprintf(&b, "- depends (%s): %s\n", d.Kind, d.Ref)
		}
		for _, e := range it.Evidence {
			fmt.Fprintf(&b, "- evidence (%s): %s\n", e.Quality, e.EvidenceID)
		}
		for _, s := range it.Successors {
			fmt.Fprintf(&b, "- successor: %s\n", s)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// ReadyView renders the ready-work view.
//
// The view is a CURRENT AUTHORITY PROJECTION: it selects the work that may be
// started NOW. When a repository root is supplied, the selection qualifies
// the CURRENT availability of the supporting artifacts, exactly as the
// readiness gate does. With an empty root the selection is the pure
// historical projection.
//
// An empty root is never presented as current execution authorization.
func ReadyView(l domain.Ledger, opts domain.ReadyOptions) string {
	return ReadyViewWithArtifacts("", l, opts)
}

// ReadyViewWithArtifacts renders the ready-work view with the CURRENT
// artifact-aware execution authority.
func ReadyViewWithArtifacts(repoRoot string, l domain.Ledger, opts domain.ReadyOptions) string {
	var b strings.Builder
	b.WriteString("# Ready Work\n\n")
	ready := domain.SelectReadyWithArtifacts(repoRoot, l, opts)
	if len(ready) == 0 {
		b.WriteString("_no ready work_\n")
		return b.String()
	}
	for _, item := range ready {
		fmt.Fprintf(&b, "- `%s` [%s] %s\n", item.ScopedID, item.Kind, item.Title)
	}
	return b.String()
}

// BlockersView renders the blocker explanations.
//
// The view is a CURRENT AUTHORITY PROJECTION: it agrees with the readiness
// gate. When a repository root is supplied, a blocking prerequisite whose
// supporting artifact is unavailable is reported as a blocker.
//
// An empty root renders the pure historical projection.
func BlockersView(l domain.Ledger) string {
	return BlockersViewWithArtifacts("", l)
}

// BlockersViewWithArtifacts renders the blocker explanations with the CURRENT
// artifact-aware execution authority.
func BlockersViewWithArtifacts(repoRoot string, l domain.Ledger) string {
	var b strings.Builder
	b.WriteString("# Blockers\n\n")
	items := []domain.WorkItem{}
	for _, it := range l.Items {
		if it.Archived {
			continue
		}
		items = append(items, it)
	}
	domain.SortItems(items)
	for _, it := range items {
		blockers := domain.BlockersForWithArtifacts(repoRoot, l, it)
		if len(blockers) == 0 {
			continue
		}
		fmt.Fprintf(&b, "## `%s` %s\n\n", it.Scoped(), it.Title)
		for _, blocker := range blockers {
			fmt.Fprintf(&b, "- %s\n", blocker)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// HistoryView renders the historical lookup of terminal ACT verdicts.
func HistoryView(l domain.Ledger) string {
	var b strings.Builder
	b.WriteString("# History\n\n")
	acts := append([]domain.ActExecution(nil), l.Acts...)
	domain.SortActs(acts)
	for _, a := range acts {
		fmt.Fprintf(&b, "- `%s` %s — %s\n", a.ActID, a.Verdict, a.TerminalDisposition)
	}
	return b.String()
}

// WorkstreamView renders the workstream-scoped view.
//
// A workstream is a NARROWER scope than an epic: the historical board
// groups its work under a parent epic and a narrower workstream. The
// workstream view is the operational projection of that narrower scope.
func WorkstreamView(l domain.Ledger, workstream string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Workstream %s\n\n", workstream)
	items := []domain.WorkItem{}
	for _, it := range l.Items {
		if it.Archived {
			continue
		}
		if it.Workstream != workstream {
			continue
		}
		items = append(items, it)
	}
	domain.SortItems(items)
	if len(items) == 0 {
		b.WriteString("_no work items_\n")
		return b.String()
	}
	for _, it := range items {
		fmt.Fprintf(&b, "## `%s` %s\n\n", it.Scoped(), it.Title)
		fmt.Fprintf(&b, "- epic: %s\n", it.EpicID)
		fmt.Fprintf(&b, "- kind: %s\n", it.Kind)
		fmt.Fprintf(&b, "- lifecycle: %s\n", it.Lifecycle)
		fmt.Fprintf(&b, "- acceptance: %s\n", it.Acceptance)
		fmt.Fprintf(&b, "- priority: %s\n", it.Priority)
		fmt.Fprintf(&b, "- evidence quality: %s\n", it.Quality)
		for _, c := range it.AcceptanceCriteria {
			fmt.Fprintf(&b, "- criterion: %s\n", c)
		}
		for _, d := range it.Dependencies {
			fmt.Fprintf(&b, "- depends (%s): %s\n", d.Kind, d.Ref)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// AuthorityWarningsView renders the acceptance-authority warnings.
//
// It reports every accepted work item whose acceptance is NOT backed by
// currently admissible evidence. The historical acceptance is preserved:
// the warning is a REPORT, never a retraction.
func AuthorityWarningsView(l domain.Ledger) string {
	var b strings.Builder
	b.WriteString("# Acceptance Authority Warnings\n\n")
	res := domain.ValidateLedger(l)
	warnings := []domain.Finding{}
	for _, advisory := range res.Advisories {
		if advisory.Code == domain.CodeAcceptanceAuthorityInvalid {
			warnings = append(warnings, advisory)
		}
	}
	if len(warnings) == 0 {
		b.WriteString("_no acceptance authority warnings_\n")
		return b.String()
	}
	for _, warning := range warnings {
		fmt.Fprintf(&b, "- %s: %s\n", warning.Path, warning.Message)
	}
	return b.String()
}

// StatsView renders the ledger statistics.
func StatsView(l domain.Ledger) string {
	stats := domain.Stats(l)
	var b strings.Builder
	b.WriteString("# Ledger Statistics\n\n")
	fmt.Fprintf(&b, "- epics: %d\n", stats.Epics)
	fmt.Fprintf(&b, "- work items: %d\n", stats.Items)
	fmt.Fprintf(&b, "- live work items: %d\n", stats.LiveItems)
	fmt.Fprintf(&b, "- archived work items: %d\n", stats.ArchivedItems)
	fmt.Fprintf(&b, "- act records: %d\n", stats.Acts)
	fmt.Fprintf(&b, "- evidence references: %d\n", stats.Evidence)
	fmt.Fprintf(&b, "- unfinished obligations: %d\n", stats.Unfinished)
	fmt.Fprintf(&b, "- superseded work items: %d\n", stats.Superseded)
	fmt.Fprintf(&b, "- ready work items: %d\n", stats.Ready)
	fmt.Fprintf(&b, "- blocked work items: %d\n", stats.Blocked)
	fmt.Fprintf(&b, "- workstreams: %d\n", len(stats.Workstreams))
	return b.String()
}
