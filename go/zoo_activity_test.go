package hanzo

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestZooExplicitPublicationControls(t *testing.T) {
	no := false
	empty := []ZooPublishClaimIn{}
	b, err := json.Marshal(ZooPublishUpdateIn{PublishedClaims: &empty, PublishGateReceipts: &no})
	if err != nil {
		t.Fatal(err)
	}
	var decision map[string]json.RawMessage
	if err := json.Unmarshal(b, &decision); err != nil {
		t.Fatal(err)
	}
	if string(decision["published_claims"]) != "[]" || string(decision["publish_gate_receipts"]) != "false" || decision["published_summary"] != nil || decision["subject_digest"] == nil {
		t.Fatal("an explicit withdrawal must survive encoding separately from omitted decisions")
	}
}

func TestZooReportBoundaries(t *testing.T) {
	in := reflect.TypeFor[AgentHeartbeatIn]()
	attribution := reflect.TypeFor[ScientificAttribution]()
	for _, key := range []string{"CandidateID", "AgentHost", "AgentModel", "AgentModelRevision", "Worker", "Model"} {
		field, ok := attribution.FieldByName(key)
		if !ok || field.Type.Kind() != reflect.String {
			t.Fatalf("missing optional scientific declaration %s", key)
		}
	}
	for _, forbidden := range []string{"CandidateID", "Source", "Actor", "LastHeartbeatAt", "UpdatedAt", "Verified", "Autonomous", "ClaimedWorker", "AgentHost", "AgentModelRevision"} {
		if _, ok := in.FieldByName(forbidden); ok {
			t.Fatalf("server field %s exposed in heartbeat write", forbidden)
		}
	}
	for _, name := range []string{"agent_heartbeat", "agent_deleted", "publication_changed", "revision_saved", "update_posted", "model_updated", "gate_updated"} {
		if !slices.Contains(AllZooStreamEvents, name) {
			t.Fatalf("missing invalidation %s", name)
		}
	}
}

func TestZooCandidateBoundary(t *testing.T) {
	id := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(t.Name())))
	declaration := ScientificAttribution{Source: "run", State: "done", Project: "science", CandidateID: id, Namespace: "gpu", WorkflowID: "q", ExecutionID: "e", Attempt: 1}
	decode := func(d ScientificAttribution) (ScientificAttribution, error) {
		raw, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		var got ScientificAttribution
		err = json.Unmarshal(raw, &got)
		return got, err
	}
	a, err := decode(declaration)
	if err != nil || a != declaration {
		t.Fatal("lost exact candidate attribution")
	}
	runs := []ZooRun{{ID: "r", Attribution: &a}}
	if checkZooRuns(runs, "private_included", "private_included") != nil || checkZooRuns(runs, "public", "public") == nil || checkZooRuns(runs, "private_included", "public") == nil {
		t.Fatal("invalid run scope check")
	}
	for _, bad := range []string{strings.TrimPrefix(id, "sha256:"), strings.ToUpper(id), id[:70], id + "\n", " " + id} {
		d := declaration
		d.CandidateID = bad
		if _, err := decode(d); err == nil || strings.Contains(err.Error(), bad) {
			t.Fatal("malformed candidate accepted or copied to output")
		}
	}
	for _, mutate := range []func(*ScientificAttribution){
		func(d *ScientificAttribution) { d.Source = "experiment" }, func(d *ScientificAttribution) { d.Project = "" },
		func(d *ScientificAttribution) { d.HistoricalImport = true }, func(d *ScientificAttribution) { d.Conflict = true }, func(d *ScientificAttribution) { d.State = "retracted" },
	} {
		d := declaration
		mutate(&d)
		if _, err := decode(d); err == nil {
			t.Fatal("invalid candidate provenance accepted")
		}
	}
	row := ZooIndexRecord{Run: "r", Attribution: &a, Source: "science", Kind: "evaluation"}
	if !row.validCandidate("/evaluations", "private_included") || row.validCandidate("/evaluations", "public") || row.validCandidate("/models/m/lineage", "private_included") {
		t.Fatal("invalid evidence scope")
	}
	row.Source, row.Kind, row.Cites = "compute", "job", []string{"r"}
	row.Job = &QueueEntry{Namespace: "gpu", ID: "q", Run: "e", Attempt: 1}
	if !row.validCandidate("/fleet", "private_included") {
		t.Fatal("lost exact job link")
	}
	row.Job.Attempt++
	if row.validCandidate("/fleet", "private_included") {
		t.Fatal("cross-attempt attribution")
	}
	row.Job.Attempt--
	row.Cites = append(row.Cites, "r")
	if row.validCandidate("/fleet", "private_included") {
		t.Fatal("ambiguous citation")
	}
}
