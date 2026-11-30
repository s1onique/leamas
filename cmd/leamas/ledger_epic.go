// SPDX-License-Identifier: Apache-2.0

// ledger_epic.go implements the `leamas ledger epic` command: the
// creation path of an epic scope.
//
// The epic scope is a first-class canonical record. Without this command an
// epic could only ever appear through the migration importer, so an ordinary
// adoption could not declare its own scopes and the epic-scoped projections
// had nothing to project.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01.

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/s1onique/leamas/internal/ledger/domain"
	"github.com/s1onique/leamas/internal/ledger/service"
	"github.com/s1onique/leamas/internal/ledger/store"
)

// runLedgerEpic creates an epic scope.
func runLedgerEpic(args []string) int {
	fs := flag.NewFlagSet("epic", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	root := fs.String("root", store.DefaultRoot, "ledger root directory")
	id := fs.String("id", "", "epic scope identity (required)")
	title := fs.String("title", "", "epic scope title (required)")
	summary := fs.String("summary", "", "epic scope summary")
	status := fs.String("status", "", "epic scope status")
	priority := fs.String("priority", string(domain.PriorityP2), "epic scope priority")
	exitCriteria := repeatableStringFlag(fs, "exit-criterion", "epic exit criterion (repeatable)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *id == "" || *title == "" {
		fmt.Fprintln(os.Stderr, "ERROR: epic requires --id and --title")
		return 1
	}
	created, err := ledgerService(*root).CreateEpic("ledger-epic", service.CreateEpicOptions{
		EpicID:       domain.EpicID(*id),
		Title:        *title,
		Summary:      *summary,
		Status:       *status,
		Priority:     domain.Priority(*priority),
		ExitCriteria: exitCriteria.List(),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 1
	}
	if *jsonOut {
		emitJSON(map[string]any{"ok": true, "epic": created})
		return 0
	}
	fmt.Printf("created %s\n", created.EpicID)
	return 0
}
