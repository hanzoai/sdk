package hanzo

// ZooGateSpec — The backend defines gate identity, order and mandatory checks.
type ZooGateSpec struct {
	Version     string `json:"version"`
	ReceiptKey  string `json:"receipt_key"`
	Required    bool   `json:"required"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ZooGateResult struct {
	Gate             string   `json:"gate"`
	Name             string   `json:"name"`
	Description      string   `json:"description,omitempty"`
	Status           string   `json:"status"`
	Verified         bool     `json:"verified"`
	RunID            string   `json:"run_id,omitempty"`
	BindingSHA256    string   `json:"binding_sha256,omitempty"`
	ReportSHA256     string   `json:"report_sha256,omitempty"`
	ProvenanceSHA256 string   `json:"provenance_sha256,omitempty"`
	Score            *float64 `json:"score,omitempty"`
	ReceiptRef       string   `json:"receipt_ref,omitempty"`
	Detail           string   `json:"detail,omitempty"`
	UpdatedAt        string   `json:"updated_at,omitempty"`
}

// ZooModelFormat — Certification belongs to this precise artifact and runtime revision.
type ZooModelFormat struct {
	Format                 string          `json:"format"`
	Label                  string          `json:"label"`
	Role                   string          `json:"role"`
	RequiredForCert        bool            `json:"required_for_cert"`
	HFRepo                 string          `json:"hf_repo,omitempty"`
	CheckpointSHA256       string          `json:"checkpoint_sha256,omitempty"`
	ArtifactRevision       string          `json:"artifact_revision,omitempty"`
	ConfigSHA256           string          `json:"config_sha256,omitempty"`
	TokenizerSHA256        string          `json:"tokenizer_sha256,omitempty"`
	RuntimeSHA256          string          `json:"runtime_sha256,omitempty"`
	ParentCheckpointSHA256 string          `json:"parent_checkpoint_sha256,omitempty"`
	GateVersion            string          `json:"gate_version,omitempty"`
	GateBinary             string          `json:"gate_binary,omitempty"`
	HardwareClass          string          `json:"hardware_class,omitempty"`
	GatesPassed            int             `json:"gates_passed"`
	GatesTotal             int             `json:"gates_total"`
	Certified              bool            `json:"certified"`
	Gates                  []ZooGateResult `json:"gates"`
	UpdatedAt              string          `json:"updated_at,omitempty"`
}

type ZooGatesSummary struct {
	SubjectDigest      string `json:"subject_digest,omitempty"`
	PublicationAllowed bool   `json:"publication_allowed"`
	MasterPassed       int    `json:"master_passed"`
	MasterTotal        int    `json:"master_total"`
	QuantPassed        int    `json:"quant_passed"`
	QuantTotal         int    `json:"quant_total"`
	FormatsCertified   int    `json:"formats_certified"`
	FormatsTotal       int    `json:"formats_total"`
	PairedCertified    bool   `json:"paired_certified"`
}

type ZooModelProvenance struct {
	Foundation     string   `json:"foundation,omitempty"`
	License        string   `json:"license,omitempty"`
	HFRepos        []string `json:"hf_repos,omitempty"`
	GatePolicy     string   `json:"gate_policy"`
	HardwareClass  string   `json:"hardware_class,omitempty"`
	SharedWeights  bool     `json:"shared_weights,omitempty"`
	SharedBaseSlug string   `json:"shared_base_slug,omitempty"`
}

type ZooGenerationSummary struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Kind            string   `json:"kind"`
	Generation      int      `json:"generation,omitempty"`
	Visibility      string   `json:"visibility"`
	Status          string   `json:"status"`
	Availability    string   `json:"availability"`
	Description     string   `json:"description,omitempty"`
	ModelsTotal     int      `json:"models_total"`
	ModelsCertified int      `json:"models_certified"`
	FormatsTotal    int      `json:"formats_total"`
	FormatsPassed   int      `json:"formats_passed"`
	GatesPassed     int      `json:"gates_passed"`
	GatesTotal      int      `json:"gates_total"`
	OpenBlockers    int      `json:"open_blockers"`
	Blockers        []string `json:"blockers,omitempty"`
	ETA             string   `json:"eta,omitempty"`
}

type ZooGenerationsOut struct {
	Visibility  string                 `json:"visibility"`
	Core        []ZooGenerationSummary `json:"core"`
	Specialists []ZooGenerationSummary `json:"specialists"`
	Total       int                    `json:"total"`
}

type ZooUpdateEntry struct {
	ID         string `json:"id"`
	Family     string `json:"family,omitempty"`
	ModelSlug  string `json:"model_slug,omitempty"`
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	Message    string `json:"message"`
	Actor      string `json:"actor"`
	ReceiptRef string `json:"receipt_ref,omitempty"`
	Visibility string `json:"visibility"`
	CreatedAt  string `json:"created_at"`
}

type ZooGenerationDetailOut struct {
	Visibility string               `json:"visibility"`
	Generation ZooGenerationSummary `json:"generation"`
	Models     []ZooModel           `json:"models"`
	Updates    []ZooUpdateEntry     `json:"updates,omitempty"`
}

type ZooKPIs struct {
	CoreModelsTotal       int `json:"core_models_total"`
	CoreGenerations       int `json:"core_generations"`
	DualFormatCertified   int `json:"dual_format_certified"`
	SpecialistModelsTotal int `json:"specialist_models_total"`
	SpecialistFamilies    int `json:"specialist_families"`
	GlobalSpeciesTotal    int `json:"global_species_total"`
	OpenBlockers          int `json:"open_blockers"`
	ActiveJobs            int `json:"active_jobs"`
	ObservedScienceModels int `json:"observed_science_models"`
	RecentUpdatesCount    int `json:"recent_updates_count"`
}

type ZooGPUSummary struct {
	Status       string   `json:"status"`
	ActiveJobs   int      `json:"active_jobs"`
	QueuedJobs   int      `json:"queued_jobs"`
	HardwareSets []string `json:"hardware_classes"`
}

// ZooRealtimeSubjects names the invalidation channels advertised by Cloud.
type ZooRealtimeSubjects struct {
	Public  string `json:"public"`
	Private string `json:"private"`
}

// ZooRealtime advertises the native ZAP service alongside the application SSE stream.
type ZooRealtime struct {
	Protocol   string              `json:"protocol"`
	Endpoint   string              `json:"endpoint"`
	WSEndpoint string              `json:"ws_endpoint"`
	Subjects   ZooRealtimeSubjects `json:"subjects"`
}

// ZooHomeOut describes GET /v1/zoo. Use gate_specs when rendering a certification matrix.
type ZooHomeOut struct {
	Realtime      *ZooRealtime           `json:"realtime,omitempty"`
	Visibility    string                 `json:"visibility"`
	GeneratedAt   string                 `json:"generated_at"`
	DashboardURL  string                 `json:"dashboard_url"`
	StreamURL     string                 `json:"stream_url"`
	GatePolicy    string                 `json:"gate_policy"`
	GateSpecs     []ZooGateSpec          `json:"gate_specs"`
	KPIs          ZooKPIs                `json:"kpis"`
	Generations   []ZooGenerationSummary `json:"generations"`
	Specialists   []ZooGenerationSummary `json:"specialists"`
	RecentUpdates []ZooUpdateEntry       `json:"recent_updates"`
	GPU           ZooGPUSummary          `json:"gpu"`
}

type ZooUpdatePostIn struct {
	Action        string `json:"action,omitempty"`
	SubjectID     string `json:"subject_id,omitempty"`
	SubjectDigest string `json:"subject_digest,omitempty"`
	Family        string `json:"family,omitempty"`
	ModelSlug     string `json:"model_slug,omitempty"`
	Kind          string `json:"kind,omitempty"`
	Title         string `json:"title,omitempty"`
	Message       string `json:"message,omitempty"`
	ReceiptRef    string `json:"receipt_ref,omitempty"`
	Visibility    string `json:"visibility,omitempty"`
}

// ZooStatusUpdateIn — Omitted fields remain unchanged. Empty blockers clears the current list.
type ZooStatusUpdateIn struct {
	JobLink *JobLink `json:"job_link,omitempty"`

	Status        string    `json:"status,omitempty"`
	Owner         string    `json:"owner,omitempty"`
	ETA           string    `json:"eta,omitempty"`
	Blockers      *[]string `json:"blockers,omitempty"`
	ActiveJobID   *string   `json:"active_job_id,omitempty"`
	HardwareClass string    `json:"hardware_class,omitempty"`
	Notes         *string   `json:"notes,omitempty"`
	Summary       string    `json:"summary,omitempty"`
}

type ZooGatePatch struct {
	Gate       string   `json:"gate"`
	Status     string   `json:"status"`
	Score      *float64 `json:"score,omitempty"`
	ReceiptRef string   `json:"receipt_ref,omitempty"`
	Detail     string   `json:"detail,omitempty"`
}

// ZooGateUpdateIn — A scoped observation. Only verified Science receipts can support a pass.
type ZooGateUpdateIn struct {
	Format                 string         `json:"format"`
	Label                  string         `json:"label,omitempty"`
	Role                   string         `json:"role,omitempty"`
	GateBinary             string         `json:"gate_binary,omitempty"`
	CheckpointSHA256       string         `json:"checkpoint_sha256,omitempty"`
	ArtifactRevision       string         `json:"artifact_revision,omitempty"`
	ConfigSHA256           string         `json:"config_sha256,omitempty"`
	TokenizerSHA256        string         `json:"tokenizer_sha256,omitempty"`
	RuntimeSHA256          string         `json:"runtime_sha256,omitempty"`
	ParentCheckpointSHA256 string         `json:"parent_checkpoint_sha256,omitempty"`
	GateVersion            string         `json:"gate_version,omitempty"`
	HardwareClass          string         `json:"hardware_class,omitempty"`
	HFRepo                 string         `json:"hf_repo,omitempty"`
	Gates                  []ZooGatePatch `json:"gates"`
	Note                   string         `json:"note,omitempty"`
}

type ZooGovernanceContract struct {
	ChainID       int64  `json:"chain_id"`
	DAOSafe       string `json:"dao_safe,omitempty"`
	NetworkParams string `json:"network_params,omitempty"`
	VoteURL       string `json:"vote_url"`
	ProposalsURL  string `json:"proposals_url,omitempty"`
}

type ZooVoteURLs struct {
	Zoo   string `json:"zoo"`
	Hanzo string `json:"hanzo"`
	Lux   string `json:"lux"`
}

type ZooBaseModelRef struct {
	ID                   string `json:"id"`
	Name                 string `json:"name"`
	Architecture         string `json:"architecture,omitempty"`
	Status               string `json:"status"`
	License              string `json:"license,omitempty"`
	ParameterCount       *int64 `json:"parameter_count"`
	ActiveParameterCount *int64 `json:"active_parameter_count"`
	ParameterLabel       string `json:"parameter_label,omitempty"`
	SpecimenEndpoint     string `json:"specimen_endpoint"`
}

type ZooFamilyGovernance struct {
	DAOSafe           string                 `json:"dao_safe,omitempty"`
	NetworkParams     string                 `json:"network_params,omitempty"`
	VoteURL           string                 `json:"vote_url"`
	ChainID           int64                  `json:"chain_id"`
	ProposalsEndpoint string                 `json:"proposals_endpoint"`
	Specs             []string               `json:"specs"`
	ZooDAO            *ZooGovernanceContract `json:"zoo_dao,omitempty"`
	HanzoGovernor     *ZooGovernanceContract `json:"hanzo_governor,omitempty"`
}

type ZooEvolutionSummary struct {
	Finetune     int `json:"finetune"`
	Adapter      int `json:"adapter"`
	Merge        int `json:"merge"`
	Quantized    int `json:"quantized"`
	VerifiedRuns int `json:"verified_runs"`
}

type ZooSpecimenWeights struct {
	ArtifactSHA256 string `json:"artifact_sha256,omitempty"`
	ContentSHA256  string `json:"content_sha256,omitempty"`
	Format         string `json:"format,omitempty"`
	Precision      string `json:"precision,omitempty"`
	SizeBytes      *int64 `json:"size_bytes,omitempty"`
	URI            string `json:"uri,omitempty"`
}

type ZooSpecimenParent struct {
	ParentID string `json:"parent_id"`
	Kind     string `json:"kind"`
	Relation string `json:"relation"`
}

type ZooLineagePolicy struct {
	LicenseCompatible     bool   `json:"license_compatible"`
	DecontaminationStatus string `json:"decontamination_status"`
	DerivationAllowed     bool   `json:"derivation_allowed"`
}

type ZooSpecimenGovernance struct {
	DAOSafe           string                 `json:"dao_safe,omitempty"`
	NetworkParams     string                 `json:"network_params,omitempty"`
	VoteURL           string                 `json:"vote_url"`
	ChainID           int64                  `json:"chain_id"`
	ProposalsEndpoint string                 `json:"proposals_endpoint"`
	PoAIAnchor        string                 `json:"poai_anchor,omitempty"`
	ZooDAO            *ZooGovernanceContract `json:"zoo_dao,omitempty"`
	HanzoGovernor     *ZooGovernanceContract `json:"hanzo_governor,omitempty"`
}

type ZooSpecimenOut struct {
	ID                   string                    `json:"id"`
	Name                 string                    `json:"name"`
	Family               string                    `json:"family"`
	FamilyID             string                    `json:"family_id"`
	Architecture         string                    `json:"architecture,omitempty"`
	Status               string                    `json:"status"`
	License              string                    `json:"license,omitempty"`
	ParameterCount       *int64                    `json:"parameter_count"`
	ActiveParameterCount *int64                    `json:"active_parameter_count"`
	ParameterLabel       string                    `json:"parameter_label,omitempty"`
	Weights              ZooSpecimenWeights        `json:"weights"`
	DatasetTags          []string                  `json:"dataset_tags"`
	Parents              []ZooSpecimenParent       `json:"parents"`
	DerivationRelation   string                    `json:"derivation_relation"`
	LineagePolicy        ZooLineagePolicy          `json:"lineage_policy"`
	Governance           ZooSpecimenGovernance     `json:"governance"`
	Benchmarks           map[string]BenchmarkScore `json:"benchmarks"`
	RecentRuns           []RunRef                  `json:"recent_runs"`
	SharedMemoryBanks    []MemoryBankRef           `json:"shared_memory_banks,omitempty"`
	Visibility           string                    `json:"visibility"`
}

type ZooLineageEdge struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Relation string `json:"relation"`
	Kind     string `json:"kind"`
}

type ZooAncestorNode struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Kind           string   `json:"kind"`
	Relation       string   `json:"relation"`
	Depth          int      `json:"depth"`
	DirectParentOf []string `json:"direct_parent_of"`
	License        string   `json:"license,omitempty"`
	ParameterCount *int64   `json:"parameter_count"`
	DatasetTags    []string `json:"dataset_tags"`
	ArtifactSHA256 string   `json:"artifact_sha256,omitempty"`
}

type ZooLineageSummary struct {
	TransitiveLicenses    []string `json:"transitive_licenses"`
	LicenseCompatible     bool     `json:"license_compatible"`
	DecontaminationStatus string   `json:"decontamination_status"`
	CycleDetected         bool     `json:"cycle_detected"`
	TotalAncestors        int      `json:"total_ancestors"`
}

type ZooAncestorsOut struct {
	SpecimenID         string            `json:"specimen_id"`
	Visibility         string            `json:"visibility"`
	Ancestors          []ZooAncestorNode `json:"ancestors"`
	Edges              []ZooLineageEdge  `json:"edges"`
	RootBaseModels     []string          `json:"root_base_models"`
	PretrainingCorpora []string          `json:"pretraining_corpora"`
	MergedParents      []string          `json:"merged_parents"`
	MaxDepth           int               `json:"max_depth"`
	LineageSummary     ZooLineageSummary `json:"lineage_summary"`
}

type ZooDescendantNode struct {
	ID             string             `json:"id"`
	Name           string             `json:"name"`
	Family         string             `json:"family"`
	Relation       string             `json:"relation"`
	Depth          int                `json:"depth"`
	ParentID       string             `json:"parent_id"`
	License        string             `json:"license,omitempty"`
	ParameterCount *int64             `json:"parameter_count"`
	Weights        ZooSpecimenWeights `json:"weights"`
	DatasetTags    []string           `json:"dataset_tags"`
}

type ZooRelationCounts struct {
	Finetune  int `json:"finetune"`
	Adapter   int `json:"adapter"`
	Merge     int `json:"merge"`
	Quantized int `json:"quantized"`
}

type ZooDescendantsOut struct {
	SpecimenID       string              `json:"specimen_id"`
	RelationFilter   string              `json:"relation_filter,omitempty"`
	Visibility       string              `json:"visibility"`
	Descendants      []ZooDescendantNode `json:"descendants"`
	Edges            []ZooLineageEdge    `json:"edges"`
	CountsByRelation ZooRelationCounts   `json:"counts_by_relation"`
	Total            int                 `json:"total"`
}

type Activity struct {
	Running    int `json:"running"`
	Queued     int `json:"queued"`
	Stalled    int `json:"stalled"`
	Unknown    int `json:"unknown"`
	Unassigned int `json:"unassigned,omitempty"`
}

type EvidenceCounts struct {
	Runs       int `json:"runs"`
	Complete   int `json:"complete"`
	Incomplete int `json:"incomplete"`
	Provenance int `json:"provenance"`
	Qualified  int `json:"qualified"`
}

// SourceReport — A missing source is distinct from a successful read returning zero records.
type SourceReport struct {
	Claims       string `json:"claims,omitempty"`
	Scope        string `json:"scope,omitempty"`
	Fleet        string `json:"fleet,omitempty"`
	Network      string `json:"network,omitempty"`
	References   string `json:"references,omitempty"`
	Registry     string `json:"registry,omitempty"`
	Project      string `json:"project,omitempty"`
	Queue        string `json:"queue,omitempty"`
	Catalog      string `json:"catalog,omitempty"`
	Research     string `json:"research"`
	Releases     string `json:"releases,omitempty"`
	ReleaseCheck string `json:"release_check,omitempty"`
}

type DashboardFamily struct {
	Activity      *Activity      `json:"activity,omitempty"`
	Family        string         `json:"family"`
	Focus         string         `json:"focus"`
	Documentation string         `json:"documentation,omitempty"`
	Models        int            `json:"models"`
	Repositories  int            `json:"repositories"`
	Listed        int            `json:"listed"`
	WithWeights   int            `json:"with_weights"`
	WithRuns      int            `json:"with_runs"`
	Evidence      EvidenceCounts `json:"evidence"`
	LastUpdated   string         `json:"last_updated,omitempty"`
}

type ProjectModel struct {
	Model     string `json:"model"`
	Family    string `json:"family"`
	Phase     string `json:"phase"`
	Digest    string `json:"digest"`
	Recorded  string `json:"recorded"`
	Revisions int    `json:"revisions"`
}

type DashboardOut struct {
	GateSpecs      []ZooGateSpec     `json:"gate_specs"`
	ProjectModels  []ProjectModel    `json:"project_models,omitempty"`
	Activity       *Activity         `json:"activity,omitempty"`
	Visibility     string            `json:"visibility"`
	AsOf           string            `json:"as_of"`
	Sources        SourceReport      `json:"sources"`
	Families       []DashboardFamily `json:"families"`
	Data           []ZooModel        `json:"data"`
	Total          int               `json:"total"`
	RunsTotal      int               `json:"runs_total"`
	UnassignedRuns int               `json:"unassigned_runs"`
}

type Recount struct {
	Model       string  `json:"model"`
	Date        string  `json:"evaluated_at"`
	Panel       string  `json:"panel_sha256"`
	Protocol    string  `json:"protocol_sha256"`
	Artifact    string  `json:"artifact_sha256"`
	Items       int     `json:"items"`
	Families    int     `json:"families"`
	Passes      int     `json:"passes"`
	Invalid     int     `json:"invalid"`
	Timeouts    int     `json:"timeouts"`
	Abstentions int     `json:"abstentions"`
	Points      float64 `json:"points"`
}

type Review struct {
	Repository          string   `json:"repository"`
	Revision            string   `json:"revision"`
	ManifestFiles       int      `json:"manifest_files"`
	IndexedShards       int      `json:"indexed_shards"`
	Bytes               int64    `json:"weight_bytes"`
	Layers              int      `json:"layers"`
	Context             int      `json:"configured_context"`
	Bits                int      `json:"bits,omitempty"`
	Group               int      `json:"group_size,omitempty"`
	Missing             []string `json:"missing_card_links"`
	Receipt             string   `json:"receipt"`
	Digest              string   `json:"receipt_file_sha256"`
	EvaluatedRepository string   `json:"evaluated_repository"`
	SEI                 *Recount `json:"sei,omitempty"`
}

type Release struct {
	Review      *Review  `json:"review,omitempty"`
	Repository  string   `json:"repository"`
	Revision    string   `json:"revision"`
	Updated     string   `json:"updated"`
	Task        string   `json:"task,omitempty"`
	License     string   `json:"license,omitempty"`
	Formats     []string `json:"formats"`
	Weights     int      `json:"weight_files"`
	Adapters    int      `json:"adapter_files"`
	Checksums   bool     `json:"checksum_manifest"`
	Evaluations int      `json:"evaluation_files"`
}

// RevisionIn — A private model revision referencing an existing checkpoint or experiment.
type RevisionIn struct {
	JobLink *JobLink `json:"job_link,omitempty"`

	Org            string `json:"org,omitempty"`
	Model          string `json:"model"`
	Family         string `json:"family"`
	Phase          string `json:"phase"`
	Summary        string `json:"summary"`
	Parent         string `json:"parent,omitempty"`
	BaseRepository string `json:"base_repository,omitempty"`
	BaseRevision   string `json:"base_revision,omitempty"`
	Checkpoint     string `json:"checkpoint_sha256,omitempty"`
	Format         string `json:"format,omitempty"`
	Run            string `json:"run_id,omitempty"`
	Job            string `json:"job_id,omitempty"`
	Visibility     string `json:"visibility,omitempty"`
}

type Revision struct {
	Digest   string     `json:"digest"`
	Card     RevisionIn `json:"card"`
	Recorded string     `json:"recorded"`
}

type RevisionsOut struct {
	Data  []Revision `json:"data"`
	Total int        `json:"total"`
	Page  int        `json:"page"`
	Pages int        `json:"pages"`
}
