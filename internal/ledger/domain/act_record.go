package domain

// act_record.go owns the canonical ACT EXECUTION RECORD: the durable record
// of an ACT verdict bound to a work item.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02, W2.

// ActExecution is an ACT execution record bound to a work item.
type ActExecution struct {
	SchemaVersion int          `json:"schema_version"`
	ActID         ActID        `json:"act_id"`
	ItemID        ScopedItemID `json:"item_id,omitempty"`
	// ItemIDs are all work items the ACT addresses. An ACT may address
	// several work items; each keeps its own acceptance state and its own
	// retained obligation.
	ItemIDs []ScopedItemID `json:"item_ids,omitempty"`

	// UnresolvedItemIDs are the work-item associations of the ACT that did
	// NOT resolve to a known work item.
	//
	// They are conserved EXPLICITLY: an association the historical index
	// carried is never silently dropped because its target is unknown.
	// They are not work-item obligations: they are the preserved,
	// unresolved association.
	UnresolvedItemIDs []string   `json:"unresolved_item_ids,omitempty"`
	Title             string     `json:"title,omitempty"`
	Verdict           ActVerdict `json:"verdict"`
	Revision          int        `json:"revision"`
	Archived          bool       `json:"archived,omitempty"`

	// TerminalDisposition preserves the original terminal disposition.
	TerminalDisposition string `json:"terminal_disposition,omitempty"`

	// RetainedObligation records that the terminal verdict did NOT retire
	// the linked engineering obligation. It is the explicit, machine
	// readable form of "a terminal ACT must not automatically close its
	// associated engineering obligations".
	RetainedObligation string `json:"retained_obligation,omitempty"`

	// Evidence references bound to this ACT execution.
	Evidence []EvidenceRef `json:"evidence,omitempty"`

	// Note is a free-form operator note. It is never authority.
	Note string `json:"note,omitempty"`

	// OriginalVerdict preserves the ORIGINAL verdict of the historical
	// execution attempt.
	//
	// It is conserved verbatim. It is never an acceptance decision about
	// the engineering obligation the ACT touched.
	OriginalVerdict string `json:"original_verdict,omitempty"`

	// EvidenceLocators are the source locators of the historical evidence
	// of the execution attempt. They are locators, not registered evidence
	// records: they never satisfy an acceptance criterion.
	EvidenceLocators []string `json:"evidence_locators,omitempty"`

	// SourceRefs are the byte-exact source locations the historical record
	// was indexed from.
	SourceRefs []SourceRef `json:"source_refs,omitempty"`

	// Reconciliation records how confidently the historical identity was
	// reconciled with the source.
	Reconciliation string `json:"reconciliation,omitempty"`

	Provenance *Provenance `json:"provenance,omitempty"`
}

// IsTerminal reports whether the ACT execution reached a terminal verdict.
func (a ActExecution) IsTerminal() bool {
	return IsTerminalActVerdict(a.Verdict)
}
