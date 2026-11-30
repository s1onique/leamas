package domain

// evidence_record.go owns the canonical EVIDENCE REFERENCE RECORD: the
// repository-owned artifact reference that carries the artifact identity, the
// claim binding and the historical verification fact.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02, W5.

// EvidenceRefRecord is a repository-owned evidence reference.
type EvidenceRefRecord struct {
	SchemaVersion int             `json:"schema_version"`
	EvidenceID    EvidenceID      `json:"evidence_id"`
	Kind          string          `json:"kind"`
	Title         string          `json:"title"`
	RelativePath  string          `json:"relative_path,omitempty"`
	SHA256        string          `json:"sha256,omitempty"`
	ItemID        ScopedItemID    `json:"item_id,omitempty"`
	Quality       EvidenceQuality `json:"quality,omitempty"`
	Revision      int             `json:"revision"`
	Archived      bool            `json:"archived,omitempty"`
	Provenance    *Provenance     `json:"provenance,omitempty"`

	// Class is the explicit evidence class. It separates artifact
	// integrity from claim binding: a verified artifact of the structural
	// class can never establish a live qualification.
	Class EvidenceClass `json:"class,omitempty"`

	// Criterion is the acceptance criterion this evidence supports. It is
	// the explicit criterion/scope association.
	Criterion string `json:"criterion,omitempty"`

	// ByteSize is the verified size of the artifact in bytes. It is
	// recorded by the verification pass, never by the caller.
	ByteSize int64 `json:"byte_size,omitempty"`

	// SourceHead binds the evidence to the repository/source HEAD it was
	// produced against. It is empty only when the evidence is not bound to
	// a source revision.
	//
	// It names the TESTED SUBJECT: the revision whose code produced the
	// observed result. It is NOT the revision that published the evidence
	// artifact; that identity is recorded in PublicationHead.
	SourceHead string `json:"source_head,omitempty"`

	// PublicationHead names the repository revision that PUBLISHED the
	// evidence artifact, when it differs from the tested subject.
	//
	// The two identities are distinct and are never conflated:
	//
	//   - SourceHead is the tested subject: the code the observation was
	//     made against;
	//   - PublicationHead is the evidence publication identity: the
	//     revision that carries the durable artifact bytes.
	//
	// A durable evidence artifact is normally published AFTER the subject
	// it describes. Recording only one of the two identities would leave
	// the other unstated, and the artifact would then be attributed to the
	// wrong revision.
	PublicationHead string `json:"publication_head,omitempty"`

	// Verified records that the artifact identity was actually checked
	// against the repository: the file exists at the declared relative
	// path, its byte size matches and its SHA-256 matches.
	Verified bool `json:"verified,omitempty"`

	// VerifiedAt is the verification timestamp. It is never authority.
	VerifiedAt string `json:"verified_at,omitempty"`

	// WithdrawnCriterion conserves the criterion association this record
	// carried before it was withdrawn.
	//
	// The withdrawal of an incorrect association never deletes the evidence
	// record and never erases the historical association: the withdrawn
	// criterion stays visible here, and the effective Criterion field is
	// cleared so the record can no longer support any criterion.
	WithdrawnCriterion string `json:"withdrawn_criterion,omitempty"`
}
