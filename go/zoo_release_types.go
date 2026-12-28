package hanzo

// Canonical Server-Sent Events emitted on GET /v1/zoo/stream.
const (
	ZooEventSnapshot           = "snapshot"
	ZooEventGenerationUpdated  = "generation_updated"
	ZooEventStatusUpdate       = "status_update"
	ZooEventLeaseClaimed       = "lease_claimed"
	ZooEventLeaseRenewed       = "lease_renewed"
	ZooEventLeaseReleased      = "lease_released"
	ZooEventAuditUpdated       = "audit_updated"
	ZooEventAuditConfirmed     = "audit_confirmed"
	ZooEventAgentHeartbeat     = "agent_heartbeat"
	ZooEventAgentDeleted       = "agent_deleted"
	ZooEventPublicationChanged = "publication_changed"
	ZooEventRevisionSaved      = "revision_saved"
	ZooEventUpdatePosted       = "update_posted"
	ZooEventModelUpdated       = "model_updated"
	ZooEventGateUpdated        = "gate_updated"
)

// ZooEventPublicationUpdated is the older native spelling. The service emits ZooEventPublicationChanged.
const ZooEventPublicationUpdated = "publication_updated"

// AllZooStreamEvents lists all canonical SSE event names emitted by /v1/zoo/stream.
var AllZooStreamEvents = []string{
	ZooEventSnapshot,
	ZooEventGenerationUpdated,
	ZooEventStatusUpdate,
	ZooEventLeaseClaimed,
	ZooEventLeaseRenewed,
	ZooEventLeaseReleased,
	ZooEventAuditUpdated,
	ZooEventAuditConfirmed,
	ZooEventAgentHeartbeat,
	ZooEventAgentDeleted,
	ZooEventPublicationChanged,
	ZooEventRevisionSaved,
	ZooEventUpdatePosted,
	ZooEventModelUpdated,
	ZooEventGateUpdated,
}

// Canonical generation lease modes.
const (
	LeaseModeExclusive = "exclusive"
	LeaseModeBranch    = "branch"
)

// ── Atomic Generation Leases ─────────────────────────────────────────────────

type GenerationLease struct {
	Family       string `json:"family"`
	Species      string `json:"species,omitempty"`
	Generation   string `json:"generation"`
	Track        string `json:"track"`
	Mode         string `json:"mode"`
	Active       bool   `json:"active"`
	Holder       string `json:"holder,omitempty"`
	Work         string `json:"work,omitempty"`
	Node         string `json:"node,omitempty"`
	JobID        string `json:"job_id,omitempty"`
	FencingToken int64  `json:"fencing_token"`
	ClaimedAt    string `json:"claimed_at,omitempty"`
	RenewedAt    string `json:"renewed_at,omitempty"`
	ExpiresAt    string `json:"expires_at,omitempty"`
	TTLSeconds   int    `json:"ttl_seconds,omitempty"`
}

type ClaimLeaseRequest struct {
	Org        string `json:"org,omitempty"`
	Holder     string `json:"holder,omitempty"`
	AgentID    string `json:"agent_id,omitempty"`
	Work       string `json:"work,omitempty"`
	Node       string `json:"node,omitempty"`
	JobID      string `json:"job_id,omitempty"`
	Track      string `json:"track,omitempty"`
	Mode       string `json:"mode,omitempty"`
	TTLSeconds int    `json:"ttl_seconds,omitempty"`
	Force      bool   `json:"force,omitempty"`
}

type RenewLeaseRequest struct {
	Org          string `json:"org,omitempty"`
	Holder       string `json:"holder,omitempty"`
	AgentID      string `json:"agent_id,omitempty"`
	Track        string `json:"track,omitempty"`
	FencingToken int64  `json:"fencing_token"`
	TTLSeconds   int    `json:"ttl_seconds,omitempty"`
	Work         string `json:"work,omitempty"`
	Node         string `json:"node,omitempty"`
	JobID        string `json:"job_id,omitempty"`
}

type ReleaseLeaseRequest struct {
	Org          string `json:"org,omitempty"`
	Holder       string `json:"holder,omitempty"`
	AgentID      string `json:"agent_id,omitempty"`
	Track        string `json:"track,omitempty"`
	FencingToken int64  `json:"fencing_token,omitempty"`
	Force        bool   `json:"force,omitempty"`
}

type ZooLeaseResponse struct {
	Visibility string          `json:"visibility"`
	Lease      GenerationLease `json:"lease"`
}

// ── Release Audit Matrix & Confirmation Sign-Off ─────────────────────────────

type AuditCheck struct {
	Status         string   `json:"status"`
	Score          *float64 `json:"score,omitempty"`
	Summary        string   `json:"summary,omitempty"`
	ReceiptURL     string   `json:"receipt_url,omitempty"`
	MeasuredSHA256 string   `json:"measured_sha256,omitempty"`
}

type WeightAuditChecks struct {
	Identity           AuditCheck `json:"identity"`
	Propaganda         AuditCheck `json:"propaganda"`
	Privacy            AuditCheck `json:"privacy"`
	Safety             AuditCheck `json:"safety"`
	Benchmarks         AuditCheck `json:"benchmarks"`
	Performance        AuditCheck `json:"performance"`
	ChecksumProvenance AuditCheck `json:"checksum_provenance"`
}

// AuditDeclaration contains reporter claims. Only WeightAudit's derived
// fields represent current Science evidence.
type AuditDeclaration struct {
	HFSHA256Match bool   `json:"hf_sha256_match"`
	GateProgram   string `json:"gate_program,omitempty"`
	GatesPassed   int    `json:"gates_passed"`
	GatesTotal    int    `json:"gates_total"`
}

type WeightAudit struct {
	Reported        *AuditDeclaration `json:"reported,omitempty"`
	EvidenceDigest  string            `json:"evidence_digest,omitempty"`
	Family          string            `json:"family"`
	Species         string            `json:"species"`
	Generation      string            `json:"generation"`
	ArtifactKey     string            `json:"artifact_key"`
	Format          string            `json:"format"`
	HFRepo          string            `json:"hf_repo"`
	HFURL           string            `json:"hf_url,omitempty"`
	HFRevision      string            `json:"hf_revision,omitempty"`
	WeightSHA256    string            `json:"weight_sha256"`
	HFSHA256Match   bool              `json:"hf_sha256_match"`
	SHAVerified     bool              `json:"sha_verified"`
	DecodeTokS      *float64          `json:"decode_tok_s,omitempty"`
	TTFTMS          *float64          `json:"ttft_ms,omitempty"`
	PeakVRAMGiB     *float64          `json:"peak_vram_gib,omitempty"`
	GateProgram     string            `json:"gate_program,omitempty"`
	GatesPassed     int               `json:"gates_passed"`
	GatesTotal      int               `json:"gates_total"`
	Track           string            `json:"track,omitempty"`
	Visibility      string            `json:"visibility"`
	Checks          WeightAuditChecks `json:"checks"`
	Status          string            `json:"status"`
	Confirmed       bool              `json:"confirmed"`
	ConfirmedBy     string            `json:"confirmed_by,omitempty"`
	ConfirmedAt     string            `json:"confirmed_at,omitempty"`
	ConfirmedSHA256 string            `json:"confirmed_sha256,omitempty"`
	ConfirmNote     string            `json:"confirm_note,omitempty"`
	UpdatedAt       string            `json:"updated_at,omitempty"`
	UpdatedBy       string            `json:"updated_by,omitempty"`
}

type RecordAuditRequest struct {
	Org           string            `json:"org,omitempty"`
	ArtifactKey   string            `json:"artifact_key,omitempty"`
	Format        string            `json:"format"`
	HFRepo        string            `json:"hf_repo"`
	HFRevision    string            `json:"hf_revision"`
	WeightSHA256  string            `json:"weight_sha256"`
	HFSHA256Match bool              `json:"hf_sha256_match"`
	DecodeTokS    *float64          `json:"decode_tok_s,omitempty"`
	TTFTMS        *float64          `json:"ttft_ms,omitempty"`
	PeakVRAMGiB   *float64          `json:"peak_vram_gib,omitempty"`
	GateProgram   string            `json:"gate_program,omitempty"`
	GatesPassed   int               `json:"gates_passed"`
	GatesTotal    int               `json:"gates_total,omitempty"`
	Track         string            `json:"track,omitempty"`
	Visibility    string            `json:"visibility,omitempty"`
	Checks        WeightAuditChecks `json:"checks"`
}

type ConfirmAuditRequest struct {
	// Use the digest from the current ready or confirmed report, including for revocation.
	EvidenceDigest string `json:"evidence_digest"`
	Org            string `json:"org,omitempty"`
	ArtifactKey    string `json:"artifact_key"`
	WeightSHA256   string `json:"weight_sha256"`
	Confirmed      bool   `json:"confirmed"`
	Note           string `json:"note,omitempty"`
}

type ZooWeightAuditResponse struct {
	Visibility string      `json:"visibility"`
	Audit      WeightAudit `json:"audit"`
}

type ZooReleaseIndexOpts struct {
	Species        string
	Family         string
	Status         string
	Confirmed      *bool
	Org            string
	IncludePrivate *bool
}

type ReleaseIndexSummary struct {
	TotalArtifacts     int `json:"total_artifacts"`
	ConfirmedArtifacts int `json:"confirmed_artifacts"`
	AuditedArtifacts   int `json:"audited_artifacts"`
	ReadyArtifacts     int `json:"ready_artifacts"`
	StaleArtifacts     int `json:"stale_artifacts"`
	FailingArtifacts   int `json:"failing_artifacts"`
	PendingArtifacts   int `json:"pending_artifacts"`
	ActiveLeases       int `json:"active_leases"`
	BranchTracks       int `json:"branch_tracks"`
}

type ReleaseIndexEntry struct {
	Family         string            `json:"family"`
	FamilyName     string            `json:"family_name"`
	Species        string            `json:"species"`
	Generation     string            `json:"generation"`
	GenerationName string            `json:"generation_name"`
	Stage          string            `json:"stage"`
	Visibility     string            `json:"visibility"`
	Audit          WeightAudit       `json:"audit"`
	Lease          *GenerationLease  `json:"lease,omitempty"`
	Leases         []GenerationLease `json:"leases,omitempty"`
}

type ReleaseIndexGroup struct {
	Family     string              `json:"family"`
	FamilyName string              `json:"family_name"`
	Species    string              `json:"species"`
	Entries    []ReleaseIndexEntry `json:"entries"`
}

type ZooReleaseIndexResponse struct {
	Visibility string              `json:"visibility"`
	Summary    ReleaseIndexSummary `json:"summary"`
	Data       []ReleaseIndexEntry `json:"data"`
	ByLineage  []ReleaseIndexGroup `json:"by_lineage"`
	Total      int                 `json:"total"`
}
