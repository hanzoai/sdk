package hanzo

import (
	"encoding/json"
	"testing"
	"time"
)

func TestZooScientistOptIn(t *testing.T) {
	yes, no := true, false
	for _, c := range []struct {
		value *bool
		raw   string
	}{{nil, ""}, {&yes, "true"}, {&no, "false"}} {
		opts := &ZooIndexOpts{IncludeScientists: c.value}
		q := zooIndexQuery("/fleet", opts)
		if q.Get("include_scientists") != c.raw || q.Has("include_private") ||
			zooIndexQuery("/benchmarks", opts).Has("include_scientists") {
			t.Fatal("scientist opt-in escaped fleet or changed queue scope")
		}
		msg, err := json.Marshal(AgentHeartbeatIn{AgentReport: AgentReport{DeclaredAutonomous: c.value}})
		var fields map[string]json.RawMessage
		if err != nil || json.Unmarshal(msg, &fields) != nil || string(fields["declared_autonomous"]) != c.raw ||
			fields["verified"] != nil || fields["autonomous"] != nil {
			t.Fatal("invalid private heartbeat declaration")
		}
	}
}

func TestZooScientistScope(t *testing.T) {
	now := time.Now().UTC()
	yes, no := true, false
	request := zooIndexQuery("/fleet", &ZooIndexOpts{IncludeScientists: &yes})
	legacy := ZooIndexResponse{Visibility: "private_included", Org: "org", GeneratedAt: now.Format(time.RFC3339),
		Agents: []AgentHeartbeat{}, Alerts: []FleetAlert{}, Summary: &FleetSummary{}}
	if legacy.checkFleet(request) != nil {
		t.Fatal("legacy private response rejected")
	}
	p := legacy
	p.Project = "lab"
	p.Scientists = []ScientistDeclaration{}
	for _, src := range []ScientistSource{ScientistOmitted, ScientistUnavailable, ScientistUnsupported, ScientistReady} {
		p.ScientistSource = src
		msg, err := json.Marshal(p)
		var empty ZooIndexResponse
		if err != nil || json.Unmarshal(msg, &empty) != nil || empty.ScientistSource != src || empty.Scientists == nil || empty.checkFleet(request) != nil {
			t.Fatalf("source %s rejected", src)
		}
	}
	row := ScientistDeclaration{Source: "declared", AgentID: "session", Host: "controller", Project: p.Project,
		Status: "active", LastSeen: p.GeneratedAt, ExpiresAt: now.Add(time.Minute).Format(time.RFC3339), Autonomous: &no}
	p.ScientistScope = ScientistOwnReports
	p.Scientists = []ScientistDeclaration{row}
	data, err := json.Marshal(p)
	var read ZooIndexResponse
	if err != nil || json.Unmarshal(data, &read) != nil || read.checkFleet(request) != nil || read.ScientistScope != ScientistOwnReports || len(read.Scientists) != 1 ||
		read.Scientists[0].Autonomous == nil || *read.Scientists[0].Autonomous || read.Summary.ActiveAgents != 0 || read.Total != 0 {
		t.Fatal("lost independent science declaration")
	}
	if read.checkFleet(nil) == nil || read.checkFleet(zooIndexQuery("/fleet", &ZooIndexOpts{IncludePrivate: &yes})) == nil {
		t.Fatal("implicit private scientist disclosure")
	}
	for _, change := range []func(*ZooIndexResponse){
		func(p *ZooIndexResponse) { p.Visibility = "public" }, func(p *ZooIndexResponse) { p.Project = "other" },
		func(p *ZooIndexResponse) { p.ScientistScope = "org" },
		func(p *ZooIndexResponse) { p.ScientistSource = ScientistUnavailable }, func(p *ZooIndexResponse) { p.ScientistSource = "verified" },
	} {
		x := read
		change(&x)
		if x.checkFleet(request) == nil {
			t.Fatal("unscoped scientist response")
		}
	}
	data, err = json.Marshal(row)
	var fields map[string]any
	if err != nil || json.Unmarshal(data, &fields) != nil {
		t.Fatal("invalid scientist encoding")
	}
	for _, key := range []string{"verified", "worker", "target_model", "candidate_id", "source", "autonomous"} {
		prev := fields[key]
		fields[key] = "verified"
		data, err = json.Marshal(fields)
		if err != nil || json.Unmarshal(data, new(ScientistDeclaration)) == nil {
			t.Fatalf("accepted %s", key)
		}
		if prev != nil {
			fields[key] = prev
		} else {
			delete(fields, key)
		}
	}
}
