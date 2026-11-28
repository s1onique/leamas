package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/s1onique/leamas/internal/ledger/domain"
	"github.com/s1onique/leamas/internal/ledger/service"
	"github.com/s1onique/leamas/internal/ledger/store"
)

// runLedgerUnlink removes an erroneous relationship.
//
// The removal is revision-guarded and requires an explicit acting authority.
// The removed edge is conserved in the withdrawn-relations history of the
// record: the correction never erases the historical relationship.
func runLedgerUnlink(args []string) int {
	fs := flag.NewFlagSet("unlink", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	root := fs.String("root", store.DefaultRoot, "ledger root directory")
	from := fs.String("from", "", "source work item identity (required)")
	to := fs.String("to", "", "target work item identity (required)")
	kind := fs.String("kind", string(domain.DependencyBlocks), "dependency kind (blocks, requires, relates)")
	note := fs.String("note", "", "operator note")
	actor := fs.String("actor", "", "acting authority (required)")
	expectedRev := fs.Int("expect-revision", 0, "expected revision of the source work item (required, positive)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *from == "" || *to == "" {
		fmt.Fprintln(os.Stderr, "ERROR: unlink requires --from and --to")
		return 1
	}
	if *actor == "" {
		fmt.Fprintln(os.Stderr, "ERROR: unlink requires --actor")
		return 1
	}
	if *expectedRev <= 0 {
		fmt.Fprintln(os.Stderr, "ERROR: unlink requires a positive --expect-revision")
		return 1
	}
	updated, err := ledgerService(*root).Unlink("ledger-unlink", service.UnlinkOptions{
		From:        domain.ScopedItemID(*from),
		To:          domain.ScopedItemID(*to),
		Kind:        domain.DependencyKind(*kind),
		ExpectedRev: *expectedRev,
		Actor:       *actor,
		Note:        *note,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 1
	}
	if *jsonOut {
		emitJSON(map[string]any{"ok": true, "item": updated})
		return 0
	}
	fmt.Printf("unlinked %s -> %s (%s)\n", *from, *to, *kind)
	return 0
}

// runLedgerDefer explicitly defers a work item.
//
// The deferral never grants acceptance: the work stays visible and keeps its
// outstanding obligation.
func runLedgerDefer(args []string) int {
	fs := flag.NewFlagSet("defer", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	root := fs.String("root", store.DefaultRoot, "ledger root directory")
	id := fs.String("id", "", "work item identity (required)")
	note := fs.String("note", "", "operator note")
	actor := fs.String("actor", "", "acting authority (required)")
	expectedRev := fs.Int("expect-revision", 0, "expected revision (required, positive)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *id == "" {
		fmt.Fprintln(os.Stderr, "ERROR: defer requires --id")
		return 1
	}
	if *actor == "" {
		fmt.Fprintln(os.Stderr, "ERROR: defer requires --actor")
		return 1
	}
	if *expectedRev <= 0 {
		fmt.Fprintln(os.Stderr, "ERROR: defer requires a positive --expect-revision")
		return 1
	}
	updated, err := ledgerService(*root).Defer("ledger-defer", service.DeferOptions{
		ScopedID:    domain.ScopedItemID(*id),
		ExpectedRev: *expectedRev,
		Actor:       *actor,
		Note:        *note,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 1
	}
	if *jsonOut {
		emitJSON(map[string]any{"ok": true, "item": updated})
		return 0
	}
	fmt.Printf("deferred %s\n", updated.Scoped())
	return 0
}

// runLedgerSupersede supersedes an erroneous duplicate obligation.
//
// The superseded record keeps its identity and history: the correction never
// deletes a record and never creates a second obligation.
func runLedgerSupersede(args []string) int {
	fs := flag.NewFlagSet("supersede", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	root := fs.String("root", store.DefaultRoot, "ledger root directory")
	id := fs.String("id", "", "superseded work item identity (required)")
	by := fs.String("by", "", "superseding work item identity (required)")
	note := fs.String("note", "", "operator note")
	actor := fs.String("actor", "", "acting authority (required)")
	expectedRev := fs.Int("expect-revision", 0, "expected revision of the superseded item (required, positive)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *id == "" || *by == "" {
		fmt.Fprintln(os.Stderr, "ERROR: supersede requires --id and --by")
		return 1
	}
	if *actor == "" {
		fmt.Fprintln(os.Stderr, "ERROR: supersede requires --actor")
		return 1
	}
	if *expectedRev <= 0 {
		fmt.Fprintln(os.Stderr, "ERROR: supersede requires a positive --expect-revision")
		return 1
	}
	updated, err := ledgerService(*root).Supersede("ledger-supersede", service.SupersedeOptions{
		ScopedID:     domain.ScopedItemID(*id),
		SupersededBy: domain.ScopedItemID(*by),
		ExpectedRev:  *expectedRev,
		Actor:        *actor,
		Note:         *note,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 1
	}
	if *jsonOut {
		emitJSON(map[string]any{"ok": true, "item": updated})
		return 0
	}
	fmt.Printf("superseded %s by %s\n", *id, *by)
	return 0
}
