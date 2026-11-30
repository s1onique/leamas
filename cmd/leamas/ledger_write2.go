package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/s1onique/leamas/internal/ledger/domain"
	"github.com/s1onique/leamas/internal/ledger/service"
	"github.com/s1onique/leamas/internal/ledger/store"
)

func runLedgerEvidence(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "ERROR: evidence requires a subcommand (add)")
		return 1
	}
	switch args[0] {
	case "add":
		return runLedgerEvidenceAdd(args[1:])
	case "lookup":
		return runLedgerEvidenceLookup(args[1:])
	case "revalidate":
		return runLedgerEvidenceRevalidate(args[1:])
	case "withdraw":
		return runLedgerEvidenceWithdraw(args[1:])
	case "repoint":
		return runLedgerEvidenceRepoint(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown ledger evidence subcommand: %s\n", args[0])
		return 1
	}
}

// runLedgerEvidenceWithdraw withdraws an incorrect evidence-to-criterion
// association.
//
// The historical evidence record is never deleted: the record keeps its
// artifact identity and keeps the withdrawn criterion visible. Only the
// effective association is withdrawn.
func runLedgerEvidenceWithdraw(args []string) int {
	fs := flag.NewFlagSet("evidence withdraw", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	root := fs.String("root", store.DefaultRoot, "ledger root directory")
	id := fs.String("id", "", "evidence identity (required)")
	item := fs.String("item", "", "work item the evidence is associated with (required)")
	note := fs.String("note", "", "operator note")
	actor := fs.String("actor", "", "acting authority (required)")
	expectedRev := fs.Int("expect-revision", 0, "expected revision of the work item (required, positive)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *id == "" || *item == "" {
		fmt.Fprintln(os.Stderr, "ERROR: evidence withdraw requires --id and --item")
		return 1
	}
	if *actor == "" {
		fmt.Fprintln(os.Stderr, "ERROR: evidence withdraw requires --actor")
		return 1
	}
	if *expectedRev <= 0 {
		fmt.Fprintln(os.Stderr, "ERROR: evidence withdraw requires a positive --expect-revision")
		return 1
	}
	updated, err := ledgerService(*root).WithdrawEvidence("ledger-evidence-withdraw",
		service.WithdrawEvidenceOptions{
			ScopedID:    domain.ScopedItemID(*item),
			EvidenceID:  domain.EvidenceID(*id),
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
	fmt.Printf("withdrew evidence %s from %s\n", *id, *item)
	return 0
}

func runLedgerEvidenceAdd(args []string) int {
	fs := flag.NewFlagSet("evidence add", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	root := fs.String("root", store.DefaultRoot, "ledger root directory")
	id := fs.String("id", "", "evidence identity (required)")
	kind := fs.String("kind", "file", "evidence kind")
	title := fs.String("title", "", "evidence title (required)")
	relPath := fs.String("relative-path", "", "repository-relative artifact path")
	digest := fs.String("sha256", "", "artifact SHA-256 digest")
	item := fs.String("item", "", "work item to bind the evidence to")
	quality := fs.String("quality", string(domain.EvidenceQualityDeclared), "evidence quality")
	class := fs.String("class", string(domain.EvidenceClassStructural), "evidence class (structural, live_qualification, review)")
	criterion := fs.String("criterion", "", "acceptance criterion this evidence supports")
	byteSize := fs.Int64("byte-size", 0, "declared artifact size in bytes")
	sourceHead := fs.String("source-head", "", "tested source HEAD the evidence was produced against")
	publicationHead := fs.String("publication-head", "", "repository HEAD that published the evidence artifact, when it differs from the tested source")
	expectedRev := fs.Int("expect-revision", 0, "expected revision of the bound work item (required and positive when --item is given)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *id == "" || *title == "" {
		fmt.Fprintln(os.Stderr, "ERROR: evidence add requires --id and --title")
		return 1
	}
	// Binding evidence to an existing work item is an externally initiated
	// mutation of that record: the caller must state the revision it
	// observed.
	if *item != "" && *expectedRev <= 0 {
		fmt.Fprintln(os.Stderr, "ERROR: evidence add requires a positive --expect-revision when --item is given")
		return 1
	}
	created, err := ledgerService(*root).AddEvidence("ledger-evidence", service.AddEvidenceOptions{
		EvidenceID:      domain.EvidenceID(*id),
		Kind:            *kind,
		Title:           *title,
		RelativePath:    *relPath,
		SHA256:          *digest,
		ItemID:          domain.ScopedItemID(*item),
		Quality:         domain.EvidenceQuality(*quality),
		Class:           domain.EvidenceClass(*class),
		Criterion:       *criterion,
		ByteSize:        *byteSize,
		SourceHead:      *sourceHead,
		PublicationHead: *publicationHead,
		ExpectedRev:     *expectedRev,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 1
	}
	if *jsonOut {
		emitJSON(map[string]any{"ok": true, "evidence": created})
		return 0
	}
	fmt.Printf("added evidence %s\n", created.EvidenceID)
	return 0
}

func runLedgerCheckpoint(args []string) int {
	fs := flag.NewFlagSet("checkpoint", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	root := fs.String("root", store.DefaultRoot, "ledger root directory")
	id := fs.String("id", "", "work item identity (required)")
	lifecycle := fs.String("lifecycle", string(domain.LifecycleInProgress), "new lifecycle state")
	summary := fs.String("summary", "", "checkpoint summary")
	expectedRev := fs.Int("expect-revision", 0, "expected revision (optimistic concurrency)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *id == "" {
		fmt.Fprintln(os.Stderr, "ERROR: checkpoint requires --id")
		return 1
	}
	updated, err := ledgerService(*root).Checkpoint("ledger-checkpoint", service.CheckpointOptions{
		ScopedID:    domain.ScopedItemID(*id),
		ExpectedRev: *expectedRev,
		Lifecycle:   domain.LifecycleState(*lifecycle),
		Summary:     *summary,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 1
	}
	if *jsonOut {
		emitJSON(map[string]any{"ok": true, "item": updated})
		return 0
	}
	fmt.Printf("checkpoint recorded on %s (revision %d)\n", updated.Scoped(), updated.Revision)
	return 0
}

func runLedgerClose(args []string) int {
	fs := flag.NewFlagSet("close", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	root := fs.String("root", store.DefaultRoot, "ledger root directory")
	actID := fs.String("act", "", "ACT execution record identity (required)")
	item := fs.String("item", "", "work item the ACT is bound to")
	alsoItem := repeatableStringFlag(fs, "also-item", "additional work item the ACT addresses (repeatable)")
	title := fs.String("title", "", "ACT title")
	verdict := fs.String("verdict", string(domain.ActVerdictClosed), "terminal ACT verdict")
	note := fs.String("note", "", "operator note")
	disposition := fs.String("terminal-disposition", "", "preserved terminal disposition")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *actID == "" {
		fmt.Fprintln(os.Stderr, "ERROR: close requires --act")
		return 1
	}
	var itemIDs []domain.ScopedItemID
	for _, extra := range alsoItem.List() {
		itemIDs = append(itemIDs, domain.ScopedItemID(extra))
	}
	closed, err := ledgerService(*root).CloseAct("ledger-close", service.CloseActOptions{
		ActID:               domain.ActID(*actID),
		ItemID:              domain.ScopedItemID(*item),
		ItemIDs:             itemIDs,
		Title:               *title,
		Verdict:             domain.ActVerdict(*verdict),
		Note:                *note,
		TerminalDisposition: *disposition,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 1
	}
	if *jsonOut {
		emitJSON(map[string]any{"ok": true, "act": closed})
		return 0
	}
	fmt.Printf("closed %s with verdict %s\n", closed.ActID, closed.Verdict)
	return 0
}

func runLedgerArchive(args []string) int {
	fs := flag.NewFlagSet("archive", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	root := fs.String("root", store.DefaultRoot, "ledger root directory")
	id := fs.String("id", "", "work item identity (required)")
	reopen := repeatableStringFlag(fs, "reopen-condition", "reopen condition (repeatable)")
	transfer := fs.String("transfer-to", "", "work item that conserves the obligation of an unfinished record")
	expectedRev := fs.Int("expect-revision", 0, "expected revision (optimistic concurrency)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *id == "" {
		fmt.Fprintln(os.Stderr, "ERROR: archive requires --id")
		return 1
	}
	var conditions []domain.ReopenCondition
	for _, c := range reopen.List() {
		conditions = append(conditions, domain.ReopenCondition{Kind: c})
	}
	archived, err := ledgerService(*root).Archive("ledger-archive", service.ArchiveOptions{
		ScopedID:         domain.ScopedItemID(*id),
		ExpectedRev:      *expectedRev,
		ReopenConditions: conditions,
		TransferTo:       domain.ScopedItemID(*transfer),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 1
	}
	if *jsonOut {
		emitJSON(map[string]any{"ok": true, "item": archived})
		return 0
	}
	fmt.Printf("archived %s\n", archived.Scoped())
	return 0
}

func runLedgerRestore(args []string) int {
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	root := fs.String("root", store.DefaultRoot, "ledger root directory")
	id := fs.String("id", "", "work item identity (required)")
	expectedRev := fs.Int("expect-revision", 0, "expected revision (optimistic concurrency)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return 1
	}
	if *id == "" {
		fmt.Fprintln(os.Stderr, "ERROR: restore requires --id")
		return 1
	}
	restored, err := ledgerService(*root).Restore("ledger-restore", service.RestoreOptions{
		ScopedID:    domain.ScopedItemID(*id),
		ExpectedRev: *expectedRev,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 1
	}
	if *jsonOut {
		emitJSON(map[string]any{"ok": true, "item": restored})
		return 0
	}
	fmt.Printf("restored %s\n", restored.Scoped())
	return 0
}
