package hanzo

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

var (
	errZooCandidate     = errors.New("hanzo: invalid private Science candidate binding")
	zooCandidateID      = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	zooCandidateProject = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.+_-]{0,127}$`)
)

// UnmarshalJSON distinguishes an absent candidate from a malformed claim.
// Reject empty and null IDs without echoing private response data.
func (a *ScientificAttribution) UnmarshalJSON(b []byte) error {
	type plain ScientificAttribution
	var x struct {
		plain
		Candidate json.RawMessage `json:"candidate_id"`
	}
	if err := json.Unmarshal(b, &x); err != nil {
		return errZooCandidate
	}
	if x.Candidate != nil {
		if json.Unmarshal(x.Candidate, &x.CandidateID) != nil || !zooCandidateID.MatchString(x.CandidateID) ||
			x.Source != "run" || !zooCandidateProject.MatchString(x.Project) || strings.Contains(x.Project, "..") ||
			x.HistoricalImport || x.Conflict || x.State == "" || x.State == "retracted" {
			return errZooCandidate
		}
	}
	*a = ScientificAttribution(x.plain)
	return nil
}

func checkZooRuns(runs []ZooRun, visibility, expected string) error {
	if visibility != expected {
		return errors.New("hanzo: unexpected Zoo run scope")
	}
	for _, run := range runs {
		if run.ID == "" || (visibility != "private_included" && run.Attribution != nil) {
			return errors.New("hanzo: invalid Zoo run record")
		}
	}
	return nil
}

// A ledger run and a scheduler execution have different identifiers. An exact
// job link requires one citation and the entire execution/attempt identity.
func (r *ZooIndexRecord) validCandidate(path, visibility string) bool {
	a := r.Attribution
	if a == nil || a.CandidateID == "" {
		return true
	}
	if visibility != "private_included" || r.Run == "" || r.Worker != nil {
		return false
	}
	j := r.Job
	switch path {
	case "/evaluations", "/receipts", "/optimizations", "/benchmarks":
		return r.Source == "science" && j == nil
	case "/fleet":
		return r.Source == "compute" && r.Kind == "job" && j != nil && len(r.Cites) == 1 && r.Cites[0] == r.Run &&
			a.Namespace != "" && a.Namespace == j.Namespace && a.WorkflowID != "" && a.WorkflowID == j.ID &&
			a.ExecutionID != "" && a.ExecutionID == j.Run && a.Attempt > 0 && a.Attempt == j.Attempt &&
			(a.Worker == "" || j.Worker == "" || a.Worker == j.Worker)
	}
	return false
}
