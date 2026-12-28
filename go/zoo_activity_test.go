package hanzo

import (
	"encoding/json"
	"reflect"
	"slices"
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
	for _, key := range []string{"AgentHost", "AgentModel", "AgentModelRevision", "Worker", "Model"} {
		field, ok := attribution.FieldByName(key)
		if !ok || field.Type.Kind() != reflect.String {
			t.Fatalf("missing optional scientific declaration %s", key)
		}
	}
	for _, forbidden := range []string{"Source", "Actor", "LastHeartbeatAt", "UpdatedAt", "Verified", "Autonomous", "ClaimedWorker", "AgentHost", "AgentModelRevision"} {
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
