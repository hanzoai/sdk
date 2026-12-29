package hanzo

import "encoding/json"

// Canonical top-level AI species identifiers on /v1/zoo/families.
const (
	SpeciesZen    = "zen"
	SpeciesKai    = "kai"
	SpeciesEnso   = "enso"
	SpeciesSekai  = "sekai"
	SpeciesJin    = "jin"
	SpeciesSatori = "satori"
	SpeciesZoo    = "zoo"
	SpeciesSearch = "search"
	SpeciesGuard  = "guard"
	SpeciesAgents = "agents"
)

// AllSpecies names known family keys. Families returns the current visible catalog.
var AllSpecies = []string{
	SpeciesZen,
	SpeciesKai,
	SpeciesEnso,
	SpeciesSekai,
	SpeciesJin,
	SpeciesSatori,
	SpeciesZoo,
	SpeciesSearch,
	SpeciesGuard,
	SpeciesAgents,
}

// ── Query Option Types ───────────────────────────────────────────────────────

type ZooScopeOpts struct {
	// Track selects a branch for private generation reads only.
	Track          string
	Org            string
	IncludePrivate *bool
}

type ZooFamiliesOpts struct {
	Species        string
	Family         string
	Q              string
	Org            string
	IncludePrivate *bool
}

type ZooUpdatesOpts struct {
	Species        string
	Family         string
	Generation     string
	Kind           string
	Limit          int
	Org            string
	IncludePrivate *bool
}

type ZooModelsOpts struct {
	Tier           string
	Family         string
	Status         string
	Q              string
	Org            string
	IncludePrivate *bool
}

type ZooRunsOpts struct {
	ExactModel     *bool
	Study          string
	System         string
	Model          string
	Domain         string
	Benchmark      string
	Scientist      string
	Outcome        string
	Q              string
	Limit          int
	Cursor         string
	Org            string
	IncludePrivate *bool
}

type ZooDatasetsOpts struct {
	Domain         string
	Q              string
	Org            string
	IncludePrivate *bool
}

type ZooCommonsOpts struct {
	Kind            string
	Scope           string
	CompatibleModel string
	Q               string
	Org             string
	IncludePrivate  *bool
}

type ZooMemoryBanksOpts struct {
	Kind            string
	Scope           string
	CompatibleModel string
	Q               string
	Org             string
	IncludePrivate  *bool
}

type ZooStreamOpts struct {
	// Mode "changes" requests an initial timestamp and invalidations only.
	Mode           string
	Org            string
	IncludePrivate *bool
	Species        string
	Family         string
}

type ZooReplayOpts struct {
	Org            string
	IncludePrivate *bool
	Cursor         uint64
	Species        string
	Family         string
}

type ZooRealtimeConfig struct {
	Protocol   string
	Endpoint   string
	WSEndpoint string
	Subjects   ZooRealtimeSubjects
}

// ── Mutation Request Bodies ──────────────────────────────────────────────────

type UpdateGenerationRequest struct {
	Org           string   `json:"org,omitempty"`
	Stage         string   `json:"stage,omitempty"`
	Visibility    string   `json:"visibility,omitempty"`
	Owner         string   `json:"owner,omitempty"`
	Workstream    string   `json:"workstream,omitempty"`
	Summary       string   `json:"summary,omitempty"`
	DocsMarkdown  string   `json:"docs_markdown,omitempty"`
	NextMilestone string   `json:"next_milestone,omitempty"`
	Blockers      []string `json:"blockers,omitempty"`
	FencingToken  int64    `json:"fencing_token,omitempty"`
	Holder        string   `json:"holder,omitempty"`
	Track         string   `json:"track,omitempty"`
}

type PostUpdateRequest struct {
	Org        string         `json:"org,omitempty"`
	Kind       string         `json:"kind"`
	Title      string         `json:"title"`
	Body       string         `json:"body,omitempty"`
	Metrics    map[string]any `json:"metrics,omitempty"`
	CommitSHA  string         `json:"commit_sha,omitempty"`
	ReceiptURL string         `json:"receipt_url,omitempty"`
	Visibility string         `json:"visibility,omitempty"`
}

// ── Health & Overview Responses ──────────────────────────────────────────────

type UpstreamStatus struct {
	Status    string `json:"status"`
	Detail    string `json:"detail,omitempty"`
	LatencyMS int64  `json:"latency_ms,omitempty"`
}

type HealthUpstreams struct {
	Research UpstreamStatus `json:"research"`
	Models   UpstreamStatus `json:"models"`
	Chain    UpstreamStatus `json:"chain"`
}

type ZooHealthResponse struct {
	OK        bool            `json:"ok"`
	Subsystem string          `json:"subsystem"`
	Upstreams HealthUpstreams `json:"upstreams"`
}

type ModelFamilySummary struct {
	Total    int            `json:"total"`
	ByFamily map[string]int `json:"by_family"`
}

type SatoriMilestone struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Status       string   `json:"status"`
	EvidenceRuns int      `json:"evidence_runs"`
	StudyIDs     []string `json:"study_ids"`
	Summary      string   `json:"summary"`
}

type FederatedOverview struct {
	Mode           string   `json:"mode"`
	RecordedRounds int      `json:"recorded_rounds"`
	Specs          []string `json:"specs"`
	GovernanceURL  string   `json:"governance_url"`
}

type MemoryBankOverview struct {
	Total           int    `json:"total"`
	PublicCount     int    `json:"public_count"`
	Endpoint        string `json:"endpoint"`
	CommonsTotal    int    `json:"commons_total"`
	CommonsPublic   int    `json:"commons_public"`
	CommonsEndpoint string `json:"commons_endpoint"`
	MarketplaceURL  string `json:"marketplace_url"`
}

type ChainOverview struct {
	Status          string `json:"status"`
	ZooChainID      int64  `json:"zoo_chain_id"`
	ZooHeight       uint64 `json:"zoo_height"`
	ZooHasQuorum    bool   `json:"zoo_has_quorum"`
	HanzoChainID    int64  `json:"hanzo_chain_id"`
	HanzoHeight     uint64 `json:"hanzo_height"`
	HanzoHasQuorum  bool   `json:"hanzo_has_quorum"`
	QChainHeight    uint64 `json:"qchain_height"`
	QuasarHasQuorum bool   `json:"quasar_has_quorum"`
	StateRoot       string `json:"state_root,omitempty"`
}

type ZooOverviewResponse struct {
	Realtime              *ZooRealtime       `json:"realtime,omitempty"`
	Sources               SourceReport       `json:"sources"`
	FamiliesEndpoint      string             `json:"families_endpoint,omitempty"`
	SpecimensEndpoint     string             `json:"specimens_endpoint,omitempty"`
	Governance            *GovernanceLinks   `json:"governance,omitempty"`
	Visibility            string             `json:"visibility"`
	Models                ModelFamilySummary `json:"models"`
	StudiesTotal          int                `json:"studies_total"`
	RunsTotal             int                `json:"runs_total"`
	DatasetsTotal         int                `json:"datasets_total"`
	ConfirmedImprovements int                `json:"confirmed_improvements"`
	Falsifications        int                `json:"falsifications"`
	ScientificCredit      int                `json:"scientific_credit"`
	SatoriMilestones      []SatoriMilestone  `json:"satori_milestones"`
	Federated             FederatedOverview  `json:"federated"`
	MemoryBanks           MemoryBankOverview `json:"memory_banks"`
	Chain                 ChainOverview      `json:"chain"`
}

// ── Species, Generations & Updates Responses ─────────────────────────────────

type FormatVariant struct {
	ModelID     string `json:"model_id,omitempty"`
	Revision    string `json:"revision,omitempty"`
	Name        string `json:"name"`
	Format      string `json:"format"`
	Precision   string `json:"precision,omitempty"`
	Size        string `json:"size,omitempty"`
	HFRepo      string `json:"hf_repo,omitempty"`
	HFURL       string `json:"hf_url,omitempty"`
	SHA256Ready bool   `json:"sha256_ready"`
	Status      string `json:"status"`
	Notes       string `json:"notes,omitempty"`
}

type GateStatus struct {
	Program          string   `json:"program"`
	GateTotal        int      `json:"gate_total"`
	BF16GatesPassed  int      `json:"bf16_gates_passed"`
	QuantGatesPassed int      `json:"quant_gates_passed"`
	Certified        bool     `json:"certified"`
	ReceiptRefs      []string `json:"receipt_refs"`
}

type GenerationRecord struct {
	ID              string            `json:"id"`
	Family          string            `json:"family"`
	Species         string            `json:"species"`
	ModelFamilyName string            `json:"model_family_name"`
	Name            string            `json:"name"`
	Title           string            `json:"title"`
	Order           int               `json:"order"`
	Stage           string            `json:"stage"`
	Visibility      string            `json:"visibility"`
	Architecture    string            `json:"architecture"`
	ParamsSummary   string            `json:"params_summary"`
	ContextLength   int               `json:"context_length,omitempty"`
	License         string            `json:"license"`
	Owner           string            `json:"owner"`
	Workstream      string            `json:"workstream"`
	Summary         string            `json:"summary"`
	DocsMarkdown    string            `json:"docs_markdown"`
	HFOrg           string            `json:"hf_org,omitempty"`
	HFURL           string            `json:"hf_url,omitempty"`
	SHA256Verified  bool              `json:"sha256_verified"`
	Formats         []FormatVariant   `json:"formats"`
	ModelIDs        []string          `json:"model_ids"`
	Gate            GateStatus        `json:"gate"`
	Blockers        []string          `json:"blockers"`
	NextMilestone   string            `json:"next_milestone,omitempty"`
	Lease           *GenerationLease  `json:"lease,omitempty"`
	Leases          []GenerationLease `json:"leases,omitempty"`
	UpdatedAt       string            `json:"updated_at,omitempty"`
	UpdatedBy       string            `json:"updated_by,omitempty"`
}

type FamilyReadiness struct {
	PublicWeights        int            `json:"public_weights"`
	CertifiedModels      int            `json:"certified_models"`
	GenerationsTotal     int            `json:"generations_total"`
	PublicGenerations    int            `json:"public_generations"`
	CertifiedGenerations int            `json:"certified_generations"`
	ActiveRuns           *int           `json:"active_runs"` // nil when managed assignments cannot be observed.
	Formats              []string       `json:"formats"`
	StageCounts          map[string]int `json:"stage_counts"`
	BF16GatesPassed      int            `json:"bf16_gates_passed"`
	QuantGatesPassed     int            `json:"quant_gates_passed"`
	GatesTotal           int            `json:"gates_total"`
}

type FamilySummary struct {
	RootArchitecture string              `json:"root_architecture"`
	BaseModels       []ZooBaseModelRef   `json:"base_models"`
	SpecimenCount    int                 `json:"specimen_count"`
	OpenWeight       bool                `json:"open_weight"`
	DefaultLicense   string              `json:"default_license,omitempty"`
	Governance       ZooFamilyGovernance `json:"governance"`
	EvolutionSummary ZooEvolutionSummary `json:"evolution_summary"`
	ID               string              `json:"id"`
	Species          string              `json:"species"`
	Name             string              `json:"name"`
	Tagline          string              `json:"tagline"`
	Category         string              `json:"category"`
	Order            int                 `json:"order"`
	Visibility       string              `json:"visibility"`
	Description      string              `json:"description"`
	Organization     string              `json:"organization"`
	HomepageURL      string              `json:"homepage_url,omitempty"`
	Readiness        FamilyReadiness     `json:"readiness"`
	Generations      []GenerationRecord  `json:"generations"`
}

type GlobalSpeciesSummary struct {
	SpeciesTotal        int  `json:"species_total"`
	GenerationsTotal    int  `json:"generations_total"`
	PublicWeights       int  `json:"public_weights"`
	CertifiedDual12     int  `json:"certified_dual_12"`
	ActiveRuns          *int `json:"active_runs"` // nil when managed assignments cannot be observed.
	ZenGenerationsTotal int  `json:"zen_generations_total"`
	RecentUpdatesTotal  int  `json:"recent_updates_total"`
}

type StatusUpdate struct {
	Digest     string         `json:"digest,omitempty"`
	Model      string         `json:"model,omitempty"`
	ID         string         `json:"id"`
	Family     string         `json:"family"`
	Species    string         `json:"species"`
	Generation string         `json:"generation"`
	Kind       string         `json:"kind"`
	Title      string         `json:"title"`
	Body       string         `json:"body,omitempty"`
	Metrics    map[string]any `json:"metrics,omitempty"`
	CommitSHA  string         `json:"commit_sha,omitempty"`
	ReceiptURL string         `json:"receipt_url,omitempty"`
	Visibility string         `json:"visibility"`
	Actor      string         `json:"actor"`
	CreatedAt  string         `json:"created_at"`
}

type ZooFamiliesResponse struct {
	Visibility string               `json:"visibility"`
	Data       []FamilySummary      `json:"data"`
	Total      int                  `json:"total"`
	Summary    GlobalSpeciesSummary `json:"summary"`
}

type ZooFamilyDetailResponse struct {
	Visibility    string         `json:"visibility"`
	Family        FamilySummary  `json:"family"`
	RecentRuns    []ZooRun       `json:"recent_runs"`
	RecentUpdates []StatusUpdate `json:"recent_updates"`
	Experiments   int            `json:"experiments_count"`
}

type ZooGenerationDetailResponse struct {
	Visibility    string                    `json:"visibility"`
	Family        string                    `json:"family"`
	Species       string                    `json:"species"`
	Generation    GenerationRecord          `json:"generation"`
	Lease         *GenerationLease          `json:"lease,omitempty"`
	Leases        []GenerationLease         `json:"leases,omitempty"`
	Audits        []WeightAudit             `json:"audits,omitempty"`
	Benchmarks    map[string]BenchmarkScore `json:"benchmarks"`
	RecentRuns    []ZooRun                  `json:"recent_runs"`
	RecentUpdates []StatusUpdate            `json:"recent_updates"`
}

type ZooPostUpdateResponse struct {
	Visibility string       `json:"visibility"`
	Update     StatusUpdate `json:"update"`
}

type ZooUpdatesResponse struct {
	Visibility string         `json:"visibility"`
	Data       []StatusUpdate `json:"data"`
	Total      int            `json:"total"`
}

// ── Models, Datasets, Runs, Federated, Chain, Commons & Memory Banks ─────────

type ModelPricing struct {
	PromptPer1MUSD     float64 `json:"prompt_per_1m_usd"`
	CompletionPer1MUSD float64 `json:"completion_per_1m_usd"`
	Free               bool    `json:"free"`
}

type ModelRadar struct {
	Math              *float64 `json:"math"`
	Science           *float64 `json:"science"`
	Coding            *float64 `json:"coding"`
	Speed             *float64 `json:"speed"`
	Efficiency        *float64 `json:"efficiency"`
	Safety            *float64 `json:"safety"`
	ContinualLearning *float64 `json:"continual_learning"`
}

type BenchmarkScore struct {
	Track       string   `json:"track"`
	Cohort      string   `json:"cohort,omitempty"`
	Checkpoint  string   `json:"checkpoint_sha256,omitempty"`
	Receipt     string   `json:"receipt_sha256,omitempty"`
	BaselineRun string   `json:"baseline_run,omitempty"`
	Score       float64  `json:"score"`
	Unit        string   `json:"unit"`
	Metric      string   `json:"metric"`
	DeltaPP     *float64 `json:"delta_pp"`
	RunID       string   `json:"run_id"`
	Completion  string   `json:"completion"`
	Verified    bool     `json:"verified"`
	MeasuredAt  string   `json:"measured_at,omitempty"`
}

type ModelTelemetry struct {
	RunID      string   `json:"run_id,omitempty"`
	MeasuredAt string   `json:"measured_at,omitempty"`
	Track      string   `json:"track,omitempty"`
	TokPerSec  *float64 `json:"tok_per_sec,omitempty"`
	TTFTMS     *float64 `json:"ttft_ms,omitempty"`
	RSSGB      *float64 `json:"rss_gb,omitempty"`
	KVCacheGB  *float64 `json:"kv_cache_gb,omitempty"`
}

type RunRef struct {
	Evidence   string `json:"evidence"`
	Ended      string `json:"ended,omitempty"`
	ID         string `json:"id"`
	Benchmark  string `json:"benchmark"`
	Study      string `json:"study,omitempty"`
	Domain     string `json:"domain"`
	Outcome    string `json:"outcome"`
	Completion string `json:"completion"`
	When       string `json:"when,omitempty"`
}

type MemoryBankRef struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	Scope         string `json:"scope"`
	SchemaVersion string `json:"schema_version"`
	Verified      bool   `json:"verified"`
	Endpoint      string `json:"endpoint"`
}

type ZooModel struct {
	JobLink             *JobLink          `json:"job_link,omitempty"`
	PublishedReceipts   []string          `json:"published_receipts,omitempty"`
	PublishedSummary    string            `json:"published_summary,omitempty"`
	PublishedClaims     []PublishedClaim  `json:"published_claims,omitempty"`
	PublishGateReceipts bool              `json:"publish_gate_receipts,omitempty"`
	Publication         *PublicationState `json:"publication,omitempty"`

	Releases          []*Release                `json:"releases,omitempty"`
	VariantRuns       []RunRef                  `json:"variant_runs,omitempty"`
	Activity          *Activity                 `json:"activity,omitempty"`
	Release           *Release                  `json:"release,omitempty"`
	Listed            bool                      `json:"listed"`
	Evidence          EvidenceCounts            `json:"evidence"`
	LastUpdated       string                    `json:"last_updated,omitempty"`
	FamilySlug        string                    `json:"family_slug,omitempty"`
	Generation        int                       `json:"generation,omitempty"`
	Visibility        string                    `json:"visibility,omitempty"`
	Availability      string                    `json:"availability,omitempty"`
	Foundation        string                    `json:"foundation,omitempty"`
	ThinkingMode      string                    `json:"thinking_mode,omitempty"`
	LoopingMode       string                    `json:"looping_mode,omitempty"`
	Capabilities      []string                  `json:"capabilities,omitempty"`
	HardwareClass     string                    `json:"hardware_class,omitempty"`
	SharedWeights     bool                      `json:"shared_weights,omitempty"`
	SharedWeightsBase string                    `json:"shared_weights_base,omitempty"`
	PairedRequired    bool                      `json:"paired_required,omitempty"`
	Certified         bool                      `json:"certified"`
	GatesSummary      *ZooGatesSummary          `json:"gates_summary,omitempty"`
	Formats           []ZooModelFormat          `json:"formats,omitempty"`
	HFRepos           []string                  `json:"hf_repos,omitempty"`
	Blockers          []string                  `json:"blockers,omitempty"`
	Owner             string                    `json:"owner,omitempty"`
	ETA               string                    `json:"eta,omitempty"`
	ActiveJobID       string                    `json:"active_job_id,omitempty"`
	Notes             string                    `json:"notes,omitempty"`
	UpdatedAt         string                    `json:"updated_at,omitempty"`
	ID                string                    `json:"id"`
	Name              string                    `json:"name"`
	Family            string                    `json:"family"`
	Tier              string                    `json:"tier,omitempty"`
	Architecture      string                    `json:"architecture,omitempty"`
	ContextLength     int                       `json:"context_length,omitempty"`
	Pricing           *ModelPricing             `json:"pricing,omitempty"`
	Status            string                    `json:"status"`
	License           string                    `json:"license,omitempty"`
	Radar             ModelRadar                `json:"radar"`
	Benchmarks        map[string]BenchmarkScore `json:"benchmarks"`
	Telemetry         *ModelTelemetry           `json:"telemetry,omitempty"`
	RecentRuns        []RunRef                  `json:"recent_runs"`
	SharedMemoryBanks []MemoryBankRef           `json:"shared_memory_banks,omitempty"`
}

type ZooModelsResponse struct {
	Sources    SourceReport   `json:"sources"`
	Visibility string         `json:"visibility"`
	Data       []ZooModel     `json:"data"`
	Total      int            `json:"total"`
	ByFamily   map[string]int `json:"by_family"`
}

type ZooModelDetailResponse struct {
	Sources    SourceReport        `json:"sources"`
	GateSpecs  []ZooGateSpec       `json:"gate_specs"`
	Provenance *ZooModelProvenance `json:"provenance,omitempty"`
	Updates    []ZooUpdateEntry    `json:"updates,omitempty"`
	Visibility string              `json:"visibility"`
	Model      ZooModel            `json:"model"`
}

type DatasetSplit struct {
	Name       string `json:"name"`
	Items      int    `json:"items"`
	Definition string `json:"definition,omitempty"`
}

type ZooDataset struct {
	ID                    string         `json:"id"`
	Name                  string         `json:"name"`
	Domain                string         `json:"domain"`
	Splits                []DatasetSplit `json:"splits"`
	ItemCount             int            `json:"item_count"`
	DecontaminationStatus string         `json:"decontamination_status"`
	ArtifactSHA256s       []string       `json:"artifact_sha256s"`
	LinkedStudies         []string       `json:"linked_studies"`
	LinkedRuns            []string       `json:"linked_runs"`
	License               string         `json:"license,omitempty"`
	Origin                string         `json:"origin,omitempty"`
	Tags                  []string       `json:"tags"`
	Visibility            string         `json:"visibility"`
}

type ZooDatasetsResponse struct {
	Sources    SourceReport `json:"sources"`
	Visibility string       `json:"visibility"`
	Data       []ZooDataset `json:"data"`
	Total      int          `json:"total"`
}

type ZooMeasure struct {
	Category string   `json:"category"`
	Metric   string   `json:"metric"`
	Value    float64  `json:"value"`
	Lo       *float64 `json:"lo,omitempty"`
	Hi       *float64 `json:"hi,omitempty"`
	N        *int     `json:"n,omitempty"`
	Of       *int     `json:"of,omitempty"`
}

type ZooRun struct {
	Attribution   *ScientificAttribution `json:"attribution,omitempty"`
	Track         string                 `json:"track,omitempty"`
	Receipt       string                 `json:"receipt_sha256,omitempty"`
	Checkpoint    string                 `json:"checkpoint_sha256,omitempty"`
	Evidence      string                 `json:"evidence"`
	ID            string                 `json:"id"`
	Domain        string                 `json:"domain"`
	Model         string                 `json:"model"`
	Study         string                 `json:"study,omitempty"`
	Benchmark     string                 `json:"benchmark"`
	Split         string                 `json:"split,omitempty"`
	Scientist     string                 `json:"scientist,omitempty"`
	Outcome       string                 `json:"outcome"`
	Completion    string                 `json:"completion"`
	Visibility    string                 `json:"visibility"`
	Baseline      bool                   `json:"baseline,omitempty"`
	Measures      []ZooMeasure           `json:"measures"`
	DatasetDigest string                 `json:"dataset_digest,omitempty"`
	When          string                 `json:"when,omitempty"`
	Ended         string                 `json:"ended,omitempty"`
	Notes         string                 `json:"notes,omitempty"`
}

type ZooRunsResponse struct {
	Sources    SourceReport `json:"sources"`
	Visibility string       `json:"visibility"`
	Data       []ZooRun     `json:"data"`
	Total      int          `json:"total"`
	NextCursor string       `json:"next_cursor,omitempty"`
}

type ZIPSpec struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	URL     string `json:"url"`
}

type FederatedRound struct {
	ID           string  `json:"id"`
	Study        string  `json:"study,omitempty"`
	Model        string  `json:"model"`
	Benchmark    string  `json:"benchmark,omitempty"`
	Outcome      string  `json:"outcome"`
	Completion   string  `json:"completion"`
	Score        float64 `json:"score,omitempty"`
	Metric       string  `json:"metric,omitempty"`
	ArtifactHash string  `json:"artifact_hash,omitempty"`
	Verified     bool    `json:"verified"`
	When         string  `json:"when,omitempty"`
}

type AggregationStatus struct {
	Algorithm        string `json:"algorithm"`
	VerifiedReceipts int    `json:"verified_receipts"`
	RejectedReceipts int    `json:"rejected_receipts"`
	PendingReceipts  int    `json:"pending_receipts"`
}

type ZooFederatedResponse struct {
	Sources        SourceReport      `json:"sources"`
	Visibility     string            `json:"visibility"`
	Mode           string            `json:"mode"`
	Specifications []ZIPSpec         `json:"specifications"`
	Rounds         []FederatedRound  `json:"rounds"`
	TotalRounds    int               `json:"total_rounds"`
	Aggregation    AggregationStatus `json:"aggregation"`
	GovernanceURL  string            `json:"governance_url"`
}

type ChainNetworkState struct {
	Key            string   `json:"key"`
	Brand          string   `json:"brand"`
	Network        string   `json:"network"`
	NetworkID      uint32   `json:"network_id"`
	ChainID        int64    `json:"chain_id"`
	GenesisHash    string   `json:"genesis_hash,omitempty"`
	Aliases        []string `json:"aliases,omitempty"`
	Height         uint64   `json:"height"`
	Quorum         int      `json:"quorum"`
	CommitteeSize  int      `json:"committee_size"`
	PeersConnected int      `json:"peers_connected"`
	PeersExpected  int      `json:"peers_expected"`
	HasQuorum      bool     `json:"has_quorum"`
}

type QChainState struct {
	Height              uint64 `json:"height"`
	TipHash             string `json:"tip_hash,omitempty"`
	Epoch               uint64 `json:"epoch"`
	EpochCommitmentRoot string `json:"epoch_commitment_root,omitempty"`
}

type QuasarServiceLease struct {
	Service string `json:"service"`
	Epoch   uint64 `json:"epoch"`
	// OwnerID stays empty on the public chain reader.
	OwnerID string `json:"owner_id"`
}

type QuasarState struct {
	Height                uint64              `json:"height"`
	HeadHash              string              `json:"head_hash,omitempty"`
	StateRoot             string              `json:"state_root,omitempty"`
	PublicStateHash       string              `json:"public_state_hash,omitempty"`
	QuorumTerm            uint64              `json:"quorum_term"`
	HasQuorum             bool                `json:"has_quorum"`
	CommitteeMembersAlive int                 `json:"committee_members_alive"`
	QuorumThreshold       int                 `json:"quorum_threshold"`
	KV                    *QuasarServiceLease `json:"kv,omitempty"`
	SQL                   *QuasarServiceLease `json:"sql,omitempty"`
}

// PoAIAnchor is a Hanzo Credited log. SettledAt is the optional block time.
// Verify finality separately using Tx. Wei amounts are unsigned decimal strings.
type PoAIAnchor struct {
	Claim       string `json:"claim"`
	ChainID     int64  `json:"chain_id"`
	Block       uint64 `json:"block"`
	Tx          string `json:"tx"`
	User        string `json:"user"`
	Provider    string `json:"provider"`
	UserWei     string `json:"user_wei"`
	ProviderWei string `json:"provider_wei"`
	SettledAt   string `json:"settled_at,omitempty"`

	// Deprecated: the public credit event contains no study or release evidence.
	ID, Kind, ArtifactSHA, Study, AnchorStatus, RecordedAt string `json:"-"`
}

type GovernanceLinks struct {
	VoteURLs          *ZooVoteURLs           `json:"vote_urls,omitempty"`
	ZooDAO            *ZooGovernanceContract `json:"zoo_dao,omitempty"`
	HanzoGovernor     *ZooGovernanceContract `json:"hanzo_governor,omitempty"`
	LuxDAO            *ZooGovernanceContract `json:"lux_dao,omitempty"`
	FamiliesEndpoint  string                 `json:"families_endpoint,omitempty"`
	SpecimensEndpoint string                 `json:"specimens_endpoint,omitempty"`
	ZIPsURL           string                 `json:"zips_url"`
	NetworkURL        string                 `json:"network_url"`
	KeyZIPs           []string               `json:"key_zips"`
}

type ZooChainResponse struct {
	Status       string             `json:"status"`
	Cached       bool               `json:"cached"`
	FetchedAt    string             `json:"fetched_at,omitempty"`
	Detail       string             `json:"detail,omitempty"`
	ZooMainnet   *ChainNetworkState `json:"zoo_mainnet,omitempty"`
	HanzoMainnet *ChainNetworkState `json:"hanzo_mainnet,omitempty"`
	QChain       *QChainState       `json:"qchain,omitempty"`
	Quasar       *QuasarState       `json:"quasar,omitempty"`
	PoAIAnchors  []PoAIAnchor       `json:"poai_anchors"`
	Governance   GovernanceLinks    `json:"governance"`
	// PoAIAnchorsStatus distinguishes observed empty windows from interrupted reads.
	PoAIAnchorsStatus ZooAnchorWindow `json:"-"`
}

type MonetizationSpec struct {
	Network          string  `json:"network"`
	ChainID          int64   `json:"chain_id"`
	Asset            string  `json:"asset"`
	Model            string  `json:"model"`
	CreatorShareBPS  int     `json:"creator_share_bps"`
	ProtocolShareBPS int     `json:"protocol_share_bps"`
	SettlementStatus string  `json:"settlement_status"`
	OnChainAnchor    *string `json:"on_chain_anchor"`
	MarketplaceURL   string  `json:"marketplace_url"`
}

type MemoryBank struct {
	ID               string           `json:"id"`
	Name             string           `json:"name"`
	Description      string           `json:"description"`
	Scope            string           `json:"scope"`
	Kind             string           `json:"kind"`
	CompatibleModels []string         `json:"compatible_models"`
	SchemaVersion    string           `json:"schema_version"`
	EntryCount       int              `json:"entry_count"`
	ArtifactSHA256   string           `json:"artifact_sha256,omitempty"`
	LinkedStudies    []string         `json:"linked_studies"`
	Verified         bool             `json:"verified"`
	Monetization     MonetizationSpec `json:"monetization"`
	PrivacyGuarantee string           `json:"privacy_guarantee"`
}

type ZooMemoryBanksResponse struct {
	Sources    SourceReport `json:"sources"`
	Visibility string       `json:"visibility"`
	Data       []MemoryBank `json:"data"`
	Total      int          `json:"total"`
}

type CommonsArtifact struct {
	ID                 string           `json:"id"`
	Kind               string           `json:"kind"`
	SubKind            string           `json:"sub_kind,omitempty"`
	Name               string           `json:"name"`
	Description        string           `json:"description"`
	Creator            string           `json:"creator"`
	Scope              string           `json:"scope"`
	CompatibleModels   []string         `json:"compatible_models"`
	ParentSHA256       string           `json:"parent_sha256,omitempty"`
	ArtifactSHA256     string           `json:"artifact_sha256,omitempty"`
	VerificationStatus string           `json:"verification_status"`
	SchemaVersion      string           `json:"schema_version,omitempty"`
	EntryCount         int              `json:"entry_count,omitempty"`
	LinkedStudies      []string         `json:"linked_studies"`
	Tags               []string         `json:"tags"`
	Monetization       MonetizationSpec `json:"monetization"`
	PrivacyGuarantee   string           `json:"privacy_guarantee"`
}

type ZooCommonsResponse struct {
	Sources    SourceReport      `json:"sources"`
	Visibility string            `json:"visibility"`
	Data       []CommonsArtifact `json:"data"`
	Total      int               `json:"total"`
	ByKind     map[string]int    `json:"by_kind"`
}

// ZooStreamEvent represents one parsed SSE frame from GET /v1/zoo/stream.
type ZooStreamEvent struct {
	ID    string
	Event string
	Data  json.RawMessage
	Retry int
}

// ZooZAPEvent represents one decoded ZAP v2 0x0013 EventPush frame from /v1/zap or /v1/ws.
type ZooZAPEvent struct {
	Seq        uint64          `json:"seq"`
	Topic      string          `json:"topic"`
	Event      string          `json:"event"`
	Org        string          `json:"org,omitempty"`
	Family     string          `json:"family,omitempty"`
	Species    string          `json:"species,omitempty"`
	Generation string          `json:"generation,omitempty"`
	Visibility string          `json:"visibility,omitempty"`
	Timestamp  string          `json:"timestamp,omitempty"`
	Data       json.RawMessage `json:"data"`
	RawData    string          `json:"-"`
}

// ZooReplayResponse is returned by SubscribeReplay over binary POST /v1/zap.
type ZooReplayResponse struct {
	SubID     uint32
	LatestSeq uint64
	Topic     string
	Events    []ZooZAPEvent
}
