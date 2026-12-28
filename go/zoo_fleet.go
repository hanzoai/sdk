package hanzo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// AgentReport describes a session. Its job and machine identifiers are declarations.
type AgentReport struct {
	AgentID       string `json:"agent_id"`
	SessionName   string `json:"session_name,omitempty"`
	AgentHarness  string `json:"agent_harness,omitempty"`
	AgentLLM      string `json:"agent_llm,omitempty"`
	MachineID     string `json:"machine_id,omitempty"`
	HardwareClass string `json:"hardware_class,omitempty"`
	GPUBackend    string `json:"gpu_backend,omitempty"`
	TargetModel   string `json:"target_model,omitempty"`
	StudyID       string `json:"study_id,omitempty"`
	Phase         string `json:"phase,omitempty"`
	StepCurrent   int    `json:"step_current,omitempty"`
	StepTotal     int    `json:"step_total,omitempty"`
	LastMetric    string `json:"last_metric,omitempty"`
	JobID         string `json:"job_id,omitempty"`
	ETA           string `json:"eta,omitempty"`
	TTLSeconds    int    `json:"ttl_seconds,omitempty"`
	Status        string `json:"status,omitempty"`

	// Omission leaves autonomy unknown, even on an active heartbeat.
	DeclaredAutonomous *bool `json:"declared_autonomous,omitempty"`
}

// ScientistScope identifies whose reports a ready roster covers. A blank value is unknown.
type ScientistScope string

const (
	ScientistProject    ScientistScope = "project"
	ScientistOwnReports ScientistScope = "own_reports"
)

// ScientistSource records Science availability. Older servers omit it.
type ScientistSource string

const (
	ScientistReady       ScientistSource = "ready"
	ScientistUnavailable ScientistSource = "unavailable"
	ScientistOmitted     ScientistSource = "omitted"
	ScientistUnsupported ScientistSource = "unsupported"
)

// ScientistDeclaration is a private Science declaration. Host and Model describe
// the reporting agent and never identify a worker or a training target.
type ScientistDeclaration struct {
	Source        string `json:"source"`
	AgentID       string `json:"agent_id"`
	Host          string `json:"host"`
	Status        string `json:"status"`
	LastSeen      string `json:"last_seen"`
	ExpiresAt     string `json:"expires_at"`
	Project       string `json:"project"`
	Harness       string `json:"harness,omitempty"`
	Model         string `json:"model,omitempty"`
	ModelRevision string `json:"model_revision,omitempty"`
	StudyID       string `json:"study_id,omitempty"`
	Autonomous    *bool  `json:"autonomous,omitempty"`
}

func (s *ScientistDeclaration) UnmarshalJSON(data []byte) error {
	type declaration ScientistDeclaration
	var row declaration
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&row) != nil || row.Source != "declared" || row.AgentID == "" || row.Host == "" ||
		row.Status == "" || row.LastSeen == "" || row.ExpiresAt == "" || row.Project == "" {
		return errors.New("hanzo: invalid Science declaration")
	}
	*s = ScientistDeclaration(row)
	return nil
}

type AgentHeartbeatIn struct {
	AgentReport
	Org string `json:"org,omitempty"`
}

type AgentHeartbeat struct {
	AgentReport
	Source          string `json:"source"`
	Actor           string `json:"actor,omitempty"`
	LastHeartbeatAt string `json:"last_heartbeat_at"`
	UpdatedAt       string `json:"updated_at"`
}

type AgentHeartbeatOut struct {
	Visibility string         `json:"visibility"`
	Agent      AgentHeartbeat `json:"agent"`
}

type AgentDeleteOut struct {
	Deleted bool   `json:"deleted"`
	AgentID string `json:"agent_id"`
	Status  string `json:"status"`
}

// FleetSummary counts agent declarations. Data and Total on ZooIndexResponse refer to managed work.
type FleetSummary struct {
	ActiveAgents int `json:"active_agents"`
	StaleAgents  int `json:"stale_agents"`
	IdleMachines int `json:"idle_machines"`
	ActiveModels int `json:"active_models"`
	AlertsCount  int `json:"alerts_count"`
}

type FleetAlert struct {
	Kind        string   `json:"kind"`
	Severity    string   `json:"severity"`
	AgentID     string   `json:"agent_id,omitempty"`
	AgentIDs    []string `json:"agent_ids,omitempty"`
	TargetModel string   `json:"target_model,omitempty"`
	MachineID   string   `json:"machine_id,omitempty"`
	Message     string   `json:"message"`
}

func (a AgentHeartbeat) valid() bool {
	return a.Source == "declared" && a.AgentID != "" && a.LastHeartbeatAt != "" && a.UpdatedAt != "" && a.Status != ""
}

// MarshalJSON preserves an explicitly empty fleet separately from legacy
// responses where the roster was never observed. Other indexes omit it.
func (p ZooIndexResponse) MarshalJSON() ([]byte, error) {
	type plain ZooIndexResponse
	if p.Summary == nil {
		return json.Marshal(plain(p))
	}
	var roster *[]ScientistDeclaration
	if p.Scientists != nil {
		roster = &p.Scientists
	}
	return json.Marshal(struct {
		plain
		Agents     []AgentHeartbeat        `json:"agents"`
		Alerts     []FleetAlert            `json:"alerts"`
		Scientists *[]ScientistDeclaration `json:"scientists,omitempty"`
	}{plain(p), p.Agents, p.Alerts, roster})
}

func (p *ZooIndexResponse) checkFleet(q url.Values) error {
	if p.Visibility != "private_included" || q.Get("include_private") == "false" ||
		p.Org == "" || q.Get("org") != "" && q.Get("org") != p.Org ||
		p.GeneratedAt == "" || p.Agents == nil || p.Alerts == nil || p.Summary == nil ||
		q.Get("include_private") != "true" && (p.Total != 0 || len(p.Data) != 0) {
		return errors.New("hanzo: incomplete or unexpected Zoo fleet projection")
	}
	for _, a := range p.Agents {
		if !a.valid() {
			return errors.New("hanzo: invalid Zoo session declaration")
		}
	}
	// A legacy response may omit the new fields. Never infer an empty live roster.
	if (p.ScientistSource == "") != (p.Scientists == nil) || p.ScientistSource != "" && p.Project == "" {
		return errors.New("hanzo: incomplete Science projection")
	}
	if p.ScientistScope != "" && (p.ScientistSource != ScientistReady ||
		p.ScientistScope != ScientistProject && p.ScientistScope != ScientistOwnReports) {
		return errors.New("hanzo: unexpected Science roster scope")
	}
	switch p.ScientistSource {
	case "", ScientistOmitted:
	case ScientistReady, ScientistUnavailable, ScientistUnsupported:
		if q.Get("include_scientists") != "true" {
			return errors.New("hanzo: unexpected private Science projection")
		}
	default:
		return errors.New("hanzo: invalid Science source")
	}
	for _, s := range p.Scientists {
		if p.ScientistSource != ScientistReady || s.Project != p.Project || s.Source != "declared" {
			return errors.New("hanzo: unexpected Science declaration scope")
		}
	}
	return nil
}

var zooAgentID = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9.:_-]{0,127}$")

// Heartbeat records a private declaration for the current IAM subject.
func (z *ZooService) Heartbeat(ctx context.Context, in AgentHeartbeatIn) (*AgentHeartbeatOut, error) {
	if !zooAgentID.MatchString(in.AgentID) || strings.TrimSpace(in.TargetModel) == "" && strings.TrimSpace(in.Phase) == "" {
		return nil, errors.New("hanzo: supply an agent ID and target model or phase")
	}
	out, err := zooPost[AgentHeartbeatOut](ctx, z, "/agents/heartbeat", in)
	if err != nil {
		return nil, err
	}
	if out.Visibility != "private_included" || out.Agent.AgentID != in.AgentID || !out.Agent.valid() {
		return nil, errors.New("hanzo: invalid Zoo heartbeat acknowledgement")
	}
	return out, nil
}

// DeleteAgent deregisters the caller's session. It does not cancel managed work.
func (z *ZooService) DeleteAgent(ctx context.Context, agentID, org string) (*AgentDeleteOut, error) {
	if !zooAgentID.MatchString(agentID) {
		return nil, errors.New("hanzo: invalid Zoo agent ID")
	}
	q := url.Values{}
	setIfNotEmpty(q, "org", org)
	var out AgentDeleteOut
	if err := z.client.doJSON(ctx, http.MethodDelete, "/v1/zoo/agents/"+url.PathEscape(agentID), q, nil, &out); err != nil {
		return nil, err
	}
	if !out.Deleted || out.AgentID != agentID || out.Status != "completed" {
		return nil, errors.New("hanzo: invalid Zoo deletion acknowledgement")
	}
	return &out, nil
}

// JobLink identifies one managed execution by namespace, run and attempt.
type JobLink struct {
	Namespace string `json:"namespace"`
	RunID     string `json:"run_id"`
	Attempt   int    `json:"attempt"`
}
