package hanzo

import (
	"context"
	"errors"
	"net/url"
	"strconv"
)

// ZooIndexOpts filters one IAM-visible page. Use History with Fleet, and View
// or Axis with Benchmarks. Models is a comma-separated comparison set.
type ZooIndexOpts struct {
	TargetModel       string
	MachineID         string
	Phase             string
	History           *bool
	IncludeScientists *bool
	Status            string
	Since             string
	Org               string
	IncludePrivate    *bool
	Model             string
	Models            string
	View              string
	Benchmark         string
	Domain            string
	Track             string
	Metric            string
	Axis              string
	Limit             int
	Cursor            string
}

// ScientificAttribution — Science declarations about authorship. A declared worker carries no scheduler authority.
type ScientificAttribution struct {
	// CandidateID identifies the evaluated candidate on a private Science run. It conveys no lineage or approval.
	CandidateID        string `json:"candidate_id,omitempty"`
	Source             string `json:"source"`
	Provenance         string `json:"provenance"`
	Schema             string `json:"schema,omitempty"`
	Project            string `json:"project,omitempty"`
	System             string `json:"system,omitempty"`
	Subject            string `json:"subject,omitempty"`
	Model              string `json:"model,omitempty"`
	AgentID            string `json:"agent_id,omitempty"`
	AgentModel         string `json:"agent_model,omitempty"`
	AgentHost          string `json:"agent_host,omitempty"`
	AgentModelRevision string `json:"agent_model_revision,omitempty"`
	AgentHarness       string `json:"agent_harness,omitempty"`
	MCPClient          string `json:"mcp_client,omitempty"`
	Worker             string `json:"worker,omitempty"`
	Namespace          string `json:"namespace,omitempty"`
	WorkflowID         string `json:"workflow_id,omitempty"`
	ExecutionID        string `json:"execution_id,omitempty"`
	Attempt            int    `json:"attempt,omitempty"`
	RecordedAt         string `json:"recorded_at,omitempty"`
	ReceivedAt         string `json:"received_at,omitempty"`
	Seq                int64  `json:"seq,omitempty"`
	State              string `json:"state"`
	HistoricalImport   bool   `json:"historical_import,omitempty"`
	Scored             *bool  `json:"scored,omitempty"`
	Autonomous         *bool  `json:"autonomous,omitempty"`
	Conflict           bool   `json:"conflict,omitempty"`
}

// QueueEntry — Use claimed_worker for the assigned machine. Target is a request and agent fields are declarations.
type QueueEntry struct {
	Namespace        string `json:"namespace"`
	ID               string `json:"job_id"`
	Run              string `json:"run_id"`
	Type             string `json:"type"`
	State            string `json:"state"`
	Attempt          int    `json:"attempt"`
	Started          string `json:"started,omitempty"`
	Closed           string `json:"closed,omitempty"`
	Heartbeat        string `json:"heartbeat,omitempty"`
	HeartbeatState   string `json:"heartbeat_state"`
	LeaseExpiry      string `json:"lease_expiry,omitempty"`
	Worker           string `json:"claimed_worker,omitempty"`
	WorkerName       string `json:"worker_name,omitempty"`
	WorkerObservedAt string `json:"worker_observed_at,omitempty"`
	Claim            string `json:"claim,omitempty"`
	Target           string `json:"target,omitempty"`
	Model            string `json:"model,omitempty"`
	Agent            string `json:"agent,omitempty"`
	AgentModel       string `json:"agent_model,omitempty"`
	Harness          string `json:"harness,omitempty"`
	DeclaredTrigger  string `json:"declared_trigger,omitempty"`
	Trigger          string `json:"trigger,omitempty"`
	Schedule         string `json:"schedule_id,omitempty"`
	NotBefore        string `json:"not_before,omitempty"`
}

// ActivityWorker — Registered capacity. A busy worker alone does not identify the job.
type ActivityWorker struct {
	TaskClaimMode string   `json:"task_claim_mode,omitempty"`
	ID            string   `json:"id"`
	Hostname      string   `json:"hostname,omitempty"`
	State         string   `json:"state"`
	Heartbeat     string   `json:"heartbeat,omitempty"`
	Version       string   `json:"version,omitempty"`
	Busy          bool     `json:"busy"`
	BusyKnown     bool     `json:"busy_known"`
	Capabilities  []string `json:"capabilities"`
	GPUs          []string `json:"gpus"`
}

// ZooIndexRecord — A single observation. Missing numeric values indicate missing evidence.
type ZooIndexRecord struct {
	Attribution      *ScientificAttribution `json:"attribution,omitempty"`
	Job              *QueueEntry            `json:"job,omitempty"`
	Worker           *ActivityWorker        `json:"worker,omitempty"`
	System           string                 `json:"system,omitempty"`
	Protocol         string                 `json:"protocol_sha256,omitempty"`
	Panel            string                 `json:"panel_sha256,omitempty"`
	Release          string                 `json:"release_status,omitempty"`
	AssessedAt       string                 `json:"assessed_at,omitempty"`
	ID               string                 `json:"id"`
	Kind             string                 `json:"kind"`
	Source           string                 `json:"source"`
	Status           string                 `json:"status,omitempty"`
	Title            string                 `json:"title,omitempty"`
	Model            string                 `json:"model,omitempty"`
	Family           string                 `json:"family,omitempty"`
	Revision         string                 `json:"revision,omitempty"`
	Repository       string                 `json:"repository,omitempty"`
	License          string                 `json:"license,omitempty"`
	Format           string                 `json:"format,omitempty"`
	Checkpoint       string                 `json:"checkpoint_sha256,omitempty"`
	Digest           string                 `json:"digest,omitempty"`
	Parent           string                 `json:"parent,omitempty"`
	Relation         string                 `json:"relation,omitempty"`
	Cites            []string               `json:"cites,omitempty"`
	Recorded         string                 `json:"recorded,omitempty"`
	Run              string                 `json:"run_id,omitempty"`
	Receipt          string                 `json:"receipt_sha256,omitempty"`
	Benchmark        string                 `json:"benchmark,omitempty"`
	Split            string                 `json:"split,omitempty"`
	Domain           string                 `json:"domain,omitempty"`
	Track            string                 `json:"track,omitempty"`
	Cohort           string                 `json:"cohort,omitempty"`
	Metric           string                 `json:"metric,omitempty"`
	Unit             string                 `json:"unit,omitempty"`
	Direction        string                 `json:"direction,omitempty"`
	Value            *float64               `json:"value,omitempty"`
	Lo               *float64               `json:"lo,omitempty"`
	Hi               *float64               `json:"hi,omitempty"`
	N                *int                   `json:"n,omitempty"`
	Of               *int                   `json:"of,omitempty"`
	LatencyMS        *float64               `json:"latency_ms,omitempty"`
	CostUSD          *float64               `json:"cost_usd,omitempty"`
	MemoryBytes      *float64               `json:"memory_bytes,omitempty"`
	ActiveParameters *float64               `json:"active_parameters,omitempty"`
	EnergyJ          *float64               `json:"energy_j,omitempty"`
	Rank             *int                   `json:"rank,omitempty"`
	Frontier         *bool                  `json:"frontier,omitempty"`
	Chain            *ChainNetworkState     `json:"chain,omitempty"`
}

// ZooIndexResponse — Check sources and history_truncated before interpreting an empty page.
type ZooIndexResponse struct {
	// The fleet endpoint keeps agent declarations separate from managed evidence.
	GeneratedAt     string                 `json:"generated_at,omitempty"`
	Org             string                 `json:"org,omitempty"`
	Project         string                 `json:"project,omitempty"`
	ScientistSource ScientistSource        `json:"scientist_source,omitempty"`
	ScientistScope  ScientistScope         `json:"scientist_scope,omitempty"`
	Scientists      []ScientistDeclaration `json:"scientists,omitempty"`
	Agents          []AgentHeartbeat       `json:"agents,omitempty"`
	Alerts          []FleetAlert           `json:"alerts,omitempty"`
	Summary         *FleetSummary          `json:"summary,omitempty"`
	Leases          []GenerationLease      `json:"leases,omitempty"`

	ObservedAt       string           `json:"observed_at,omitempty"`
	HistoryTruncated bool             `json:"history_truncated,omitempty"`
	Visibility       string           `json:"visibility"`
	Sources          SourceReport     `json:"sources"`
	Data             []ZooIndexRecord `json:"data"`
	Total            int              `json:"total"`
	NextCursor       string           `json:"next_cursor,omitempty"`
}

func zooVisibility(q url.Values) string {
	if q.Get("include_private") == "true" {
		return "private_included"
	}
	return "public"
}

func (z *ZooService) readIndex(ctx context.Context, path string, q url.Values) (*ZooIndexResponse, error) {
	out, err := zooRead[ZooIndexResponse](ctx, z, path, q)
	if err != nil {
		return nil, err
	}
	if path == "/fleet" {
		if err := out.checkFleet(q); err != nil {
			return nil, err
		}
	} else if out.Visibility != zooVisibility(q) || out.Agents != nil || out.Leases != nil || out.Alerts != nil || out.Summary != nil ||
		out.Project != "" || out.ScientistScope != "" || out.ScientistSource != "" || out.Scientists != nil {
		return nil, errors.New("hanzo: unexpected Zoo index scope")
	}
	if out.Sources.Research == "" || out.Data == nil || out.Total < len(out.Data) {
		return nil, errors.New("hanzo: incomplete Zoo index")
	}
	for _, row := range out.Data {
		if row.ID == "" || row.Source == "" || row.Kind == "" {
			return nil, errors.New("hanzo: missing Zoo evidence identity")
		}
		if !row.validCandidate(path, out.Visibility) {
			return nil, errZooCandidate
		}
		if out.Visibility == "public" && (row.Attribution != nil || row.Job != nil || row.Worker != nil) {
			return nil, errors.New("hanzo: unexpected private Zoo data")
		}
	}
	return out, nil
}

func zooIndexQuery(path string, opts *ZooIndexOpts) url.Values {
	q := url.Values{}
	if opts != nil {
		addScopeQuery(q, opts.Org, opts.IncludePrivate)
		setIfNotEmpty(q, "status", opts.Status)
		setIfNotEmpty(q, "since", opts.Since)
		setIfNotEmpty(q, "model", opts.Model)
		if path == "/fleet" {
			if opts.IncludeScientists != nil {
				q.Set("include_scientists", strconv.FormatBool(*opts.IncludeScientists))
			}
			setIfNotEmpty(q, "target_model", opts.TargetModel)
			setIfNotEmpty(q, "machine_id", opts.MachineID)
			setIfNotEmpty(q, "phase", opts.Phase)
		}
		setIfNotEmpty(q, "models", opts.Models)
		setIfNotEmpty(q, "view", opts.View)
		setIfNotEmpty(q, "benchmark", opts.Benchmark)
		setIfNotEmpty(q, "domain", opts.Domain)
		setIfNotEmpty(q, "track", opts.Track)
		setIfNotEmpty(q, "metric", opts.Metric)
		setIfNotEmpty(q, "axis", opts.Axis)
		setIfNotEmpty(q, "cursor", opts.Cursor)
		if opts.History != nil {
			q.Set("history", strconv.FormatBool(*opts.History))
		}
		if opts.Limit != 0 {
			q.Set("limit", strconv.Itoa(opts.Limit))
		}
	}
	return q
}

func (z *ZooService) index(ctx context.Context, path string, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.readIndex(ctx, path, zooIndexQuery(path, opts))
}

// Hypotheses reads GET /v1/zoo/hypotheses.
func (z *ZooService) Hypotheses(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/hypotheses", opts)
}

// Experiments reads GET /v1/zoo/experiments.
func (z *ZooService) Experiments(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/experiments", opts)
}

// Evaluations reads GET /v1/zoo/evaluations.
func (z *ZooService) Evaluations(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/evaluations", opts)
}

// Benchmarks reads GET /v1/zoo/benchmarks.
func (z *ZooService) Benchmarks(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/benchmarks", opts)
}

// Papers reads GET /v1/zoo/papers.
func (z *ZooService) Papers(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/papers", opts)
}

// Claims reads GET /v1/zoo/claims.
func (z *ZooService) Claims(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/claims", opts)
}

// Replications reads GET /v1/zoo/replications.
func (z *ZooService) Replications(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/replications", opts)
}

// Fleet returns private IAM session reports. IncludeScientists adds Science
// declarations independently of IncludePrivate, which requests managed execution.
func (z *ZooService) Fleet(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/fleet", opts)
}

// Optimizations reads GET /v1/zoo/optimizations.
func (z *ZooService) Optimizations(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/optimizations", opts)
}

// Releases reads GET /v1/zoo/releases.
func (z *ZooService) Releases(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/releases", opts)
}

// Receipts reads GET /v1/zoo/receipts.
func (z *ZooService) Receipts(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/receipts", opts)
}

// Network reads GET /v1/zoo/network.
func (z *ZooService) Network(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/network", opts)
}

// Contributions reads GET /v1/zoo/contributions.
func (z *ZooService) Contributions(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/contributions", opts)
}

// Challenges reads GET /v1/zoo/challenges.
func (z *ZooService) Challenges(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/challenges", opts)
}

// Verifications reads GET /v1/zoo/verifications.
func (z *ZooService) Verifications(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/verifications", opts)
}

// Rewards reads GET /v1/zoo/rewards.
func (z *ZooService) Rewards(ctx context.Context, opts *ZooIndexOpts) (*ZooIndexResponse, error) {
	return z.index(ctx, "/rewards", opts)
}

// Artifacts reads GET /v1/zoo/models/{id}/artifacts.
func (z *ZooService) Artifacts(ctx context.Context, id string, opts *ZooScopeOpts) (*ZooIndexResponse, error) {
	return z.readIndex(ctx, "/models/"+url.PathEscape(id)+"/artifacts", scopeValues(opts))
}

// Lineage reads GET /v1/zoo/models/{id}/lineage.
func (z *ZooService) Lineage(ctx context.Context, id string, opts *ZooScopeOpts) (*ZooIndexResponse, error) {
	return z.readIndex(ctx, "/models/"+url.PathEscape(id)+"/lineage", scopeValues(opts))
}
