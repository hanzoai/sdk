package hanzo

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type recordedReq struct {
	Method string
	Path   string
	Query  map[string]string
	Auth   string
	Org    string
	Body   map[string]any
}

type mockZooInspector struct {
	reqs func() []recordedReq
	subs func() []recordedZapSub
	acks func() []uint64
}

func newMockZooServer(t *testing.T, holdWS bool) (*httptest.Server, mockZooInspector) {
	t.Helper()
	var (
		mu   sync.Mutex
		reqs []recordedReq
	)
	zapRec := &mockZapRecorder{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == ZooZAPEndpoint {
			zapRec.handleHTTP(w, r)
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == ZooZAPWSEndpoint {
			zapRec.handleWS(w, r, holdWS)
			return
		}

		var body map[string]any
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&body)
		}
		q := map[string]string{}
		for k, vals := range r.URL.Query() {
			if len(vals) > 0 {
				q[k] = vals[0]
			}
		}
		mu.Lock()
		reqs = append(reqs, recordedReq{
			Method: r.Method,
			Path:   r.URL.EscapedPath(),
			Query:  q,
			Auth:   r.Header.Get("Authorization"),
			Org:    r.Header.Get("X-Hanzo-Org"),
			Body:   body,
		})
		mu.Unlock()

		if r.URL.Path == "/v1/zoo/stream" {
			if r.URL.Query().Get("org") == "forbidden" {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Request-Id", "req-403")
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]string{"code": "forbidden", "detail": "private scope refused"})
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			fl, _ := w.(http.Flusher)
			_, _ = w.Write([]byte(": keepalive\n\n"))
			_, _ = w.Write([]byte("event: snapshot\ndata: {\"visibility\":\"public\",\"families\":[{\"id\":\"zen\"}]}\n\n"))
			if fl != nil {
				fl.Flush()
			}
			_, _ = w.Write([]byte("id: 11\nevent: generation_updated\ndata: {\"id\":\"zen7\",\"stage\":\"gating\",\"title\":\"Hanzo × Zoo\"}\n\n"))
			_, _ = w.Write([]byte("id: 12\nevent: status_update\ndata: {\"id\":\"upd_1\",\ndata: \"title\":\"12/12 BF16 gate pass\"}\n\n"))
			_, _ = w.Write([]byte("id: 13\nevent: lease_claimed\ndata: {\"family\":\"zen\",\"generation\":\"zen7\",\"track\":\"\",\"mode\":\"exclusive\",\"active\":true,\"holder\":\"agent-1\",\"fencing_token\":1}\n\n"))
			_, _ = w.Write([]byte("id: 14\nevent: lease_renewed\ndata: {\"family\":\"zen\",\"generation\":\"zen7\",\"track\":\"\",\"mode\":\"exclusive\",\"active\":true,\"holder\":\"agent-1\",\"fencing_token\":1}\n\n"))
			_, _ = w.Write([]byte("id: 15\nevent: lease_released\ndata: {\"family\":\"zen\",\"generation\":\"zen7\",\"track\":\"\",\"mode\":\"exclusive\",\"active\":false,\"holder\":\"agent-1\",\"fencing_token\":1}\n\n"))
			_, _ = w.Write([]byte("id: 16\nevent: audit_updated\ndata: {\"family\":\"zen\",\"generation\":\"zen7\",\"artifact_key\":\"ptq1_0:zenlm/zen7-mini-35b-a3b-gguf\",\"status\":\"ready\",\"sha_verified\":true}\n\n"))
			_, _ = w.Write([]byte("id: 17\nevent: audit_confirmed\ndata: {\"family\":\"zen\",\"generation\":\"zen7\",\"artifact_key\":\"ptq1_0:zenlm/zen7-mini-35b-a3b-gguf\",\"status\":\"confirmed\",\"confirmed\":true}\n\n"))
			if fl != nil {
				fl.Flush()
			}
			if holdWS {
				<-r.Context().Done()
			}
			return
		}

		writeJSON := func(status int, v any) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Request-Id", "req-go-zoo")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(v)
		}

		switch r.Method + " " + r.URL.EscapedPath() {
		case "GET /v1/zoo/overview":
			vis := "public"
			if q["include_private"] == "true" {
				vis = "private_included"
			}
			writeJSON(200, map[string]any{
				"visibility":             vis,
				"models":                 map[string]any{"total": 65, "by_family": map[string]int{"Zen 6": 5}},
				"studies_total":          12,
				"runs_total":             439,
				"datasets_total":         62,
				"confirmed_improvements": 9,
				"falsifications":         3,
				"scientific_credit":      12,
				"chain":                  map[string]any{"status": "live", "zoo_chain_id": 200200},
				"realtime": map[string]any{
					"protocol":    "zap",
					"endpoint":    "/v1/zap",
					"ws_endpoint": "/v1/ws",
					"subjects":    map[string]string{"public": "t-hanzo-zoo.public", "private": "t-hanzo-zoo.private"},
				},
			})
		case "GET /v1/zoo/families":
			writeJSON(200, map[string]any{
				"visibility": "public",
				"data":       []map[string]any{{"id": "zen", "species": "zen", "name": "Zen"}},
				"total":      1,
				"summary":    map[string]any{"species_total": 10, "generations_total": 24, "zen_generations_total": 7},
			})
		case "GET /v1/zoo/families/zen":
			writeJSON(200, map[string]any{
				"visibility":        "public",
				"family":            map[string]any{"id": "zen", "species": "zen", "name": "Zen"},
				"experiments_count": 5,
			})
		case "GET /v1/zoo/families/zen/generations/zen7":
			writeJSON(200, map[string]any{
				"visibility": "public",
				"family":     "zen",
				"species":    "zen",
				"generation": map[string]any{"id": "zen7", "stage": "gating"},
			})
		case "PUT /v1/zoo/families/zen/generations/zen7":
			writeJSON(200, map[string]any{
				"visibility": "private_included",
				"family":     "zen",
				"species":    "zen",
				"generation": map[string]any{"id": "zen7", "stage": body["stage"], "owner": body["owner"]},
			})
		case "POST /v1/zoo/families/zen/generations/zen7/updates":
			writeJSON(200, map[string]any{
				"visibility": "private_included",
				"update":     map[string]any{"id": "upd_77", "family": "zen", "generation": "zen7", "kind": body["kind"], "title": body["title"]},
			})
		case "POST /v1/zoo/families/zen/generations/zen7/claim":
			if body["holder"] == "conflict-holder" {
				writeJSON(http.StatusConflict, map[string]string{"code": "lease_conflict", "detail": "already held by agent-1"})
				return
			}
			track, _ := body["track"].(string)
			mode := LeaseModeExclusive
			if track != "" {
				mode = LeaseModeBranch
			}
			writeJSON(200, map[string]any{
				"visibility": "private_included",
				"lease": map[string]any{
					"family":        "zen",
					"species":       "zen",
					"generation":    "zen7",
					"track":         track,
					"mode":          mode,
					"active":        true,
					"holder":        body["holder"],
					"work":          body["work"],
					"node":          body["node"],
					"job_id":        body["job_id"],
					"fencing_token": 7,
					"ttl_seconds":   body["ttl_seconds"],
				},
			})
		case "POST /v1/zoo/families/zen/generations/zen7/renew":
			track, _ := body["track"].(string)
			mode := LeaseModeExclusive
			if track != "" {
				mode = LeaseModeBranch
			}
			writeJSON(200, map[string]any{
				"visibility": "private_included",
				"lease": map[string]any{
					"family":        "zen",
					"species":       "zen",
					"generation":    "zen7",
					"track":         track,
					"mode":          mode,
					"active":        true,
					"holder":        body["holder"],
					"work":          body["work"],
					"job_id":        body["job_id"],
					"fencing_token": body["fencing_token"],
					"ttl_seconds":   body["ttl_seconds"],
				},
			})
		case "POST /v1/zoo/families/zen/generations/zen7/release":
			track, _ := body["track"].(string)
			mode := LeaseModeExclusive
			if track != "" {
				mode = LeaseModeBranch
			}
			writeJSON(200, map[string]any{
				"visibility": "private_included",
				"lease": map[string]any{
					"family":        "zen",
					"species":       "zen",
					"generation":    "zen7",
					"track":         track,
					"mode":          mode,
					"active":        false,
					"holder":        body["holder"],
					"fencing_token": body["fencing_token"],
					"ttl_seconds":   0,
				},
			})
		case "GET /v1/zoo/release-index":
			vis := "public"
			if q["include_private"] == "true" {
				vis = "private_included"
			}
			writeJSON(200, map[string]any{
				"visibility": vis,
				"summary": map[string]any{
					"total_artifacts":     2,
					"confirmed_artifacts": 1,
					"audited_artifacts":   2,
					"ready_artifacts":     1,
					"active_leases":       1,
					"branch_tracks":       1,
				},
				"data": []map[string]any{
					{
						"family":          "zen",
						"family_name":     "Zen",
						"species":         "zen",
						"generation":      "zen7",
						"generation_name": "Zen 7",
						"stage":           "gating",
						"visibility":      "public",
						"audit": map[string]any{
							"family":          "zen",
							"species":         "zen",
							"generation":      "zen7",
							"artifact_key":    "ptq1_0:zenlm/zen7-mini-35b-a3b-gguf",
							"format":          "ptq1_0",
							"hf_repo":         "zenlm/zen7-mini-35b-a3b-GGUF",
							"weight_sha256":   "abc123",
							"hf_sha256_match": true,
							"sha_verified":    true,
							"gates_passed":    12,
							"gates_total":     12,
							"visibility":      "public",
							"status":          "confirmed",
							"confirmed":       true,
						},
						"lease": map[string]any{
							"family":        "zen",
							"generation":    "zen7",
							"mode":          LeaseModeExclusive,
							"active":        true,
							"holder":        "agent-1",
							"fencing_token": 7,
						},
					},
				},
				"by_lineage": []map[string]any{{"family": "zen", "family_name": "Zen", "species": "zen", "entries": []any{}}},
				"total":      1,
			})
		case "POST /v1/zoo/families/zen/generations/zen7/audits":
			if body["format"] == "pq2_0" {
				writeJSON(http.StatusUnprocessableEntity, map[string]string{"code": "unprocessable", "detail": "forbidden 2-bit ternary pretender format"})
				return
			}
			writeJSON(200, map[string]any{
				"visibility": "private_included",
				"audit": map[string]any{
					"family":          "zen",
					"species":         "zen",
					"generation":      "zen7",
					"artifact_key":    "ptq1_0:zenlm/zen7-mini-35b-a3b-gguf",
					"format":          body["format"],
					"hf_repo":         body["hf_repo"],
					"weight_sha256":   body["weight_sha256"],
					"hf_sha256_match": body["hf_sha256_match"],
					"sha_verified":    true,
					"gates_passed":    body["gates_passed"],
					"gates_total":     body["gates_total"],
					"visibility":      "public",
					"status":          "ready",
					"confirmed":       false,
				},
			})
		case "POST /v1/zoo/families/zen/generations/zen7/confirm":
			confirmed, _ := body["confirmed"].(bool)
			status := "ready"
			if confirmed {
				status = "confirmed"
			}
			writeJSON(200, map[string]any{
				"visibility": "private_included",
				"audit": map[string]any{
					"family":           "zen",
					"species":          "zen",
					"generation":       "zen7",
					"artifact_key":     body["artifact_key"],
					"format":           "ptq1_0",
					"hf_repo":          "zenlm/zen7-mini-35b-a3b-GGUF",
					"weight_sha256":    body["weight_sha256"],
					"hf_sha256_match":  true,
					"sha_verified":     true,
					"gates_passed":     12,
					"gates_total":      12,
					"visibility":       "public",
					"status":           status,
					"confirmed":        confirmed,
					"confirmed_by":     "hanzo/z",
					"confirmed_sha256": body["weight_sha256"],
					"confirm_note":     body["note"],
				},
			})
		case "GET /v1/zoo/updates":
			writeJSON(200, map[string]any{
				"visibility": "public",
				"data":       []map[string]any{{"id": "upd_77", "family": "zen", "kind": "gate"}},
				"total":      1,
			})
		case "GET /v1/zoo/models":
			writeJSON(200, map[string]any{
				"visibility": "public",
				"data":       []map[string]any{{"id": "zen6-27b", "family": "Zen 6", "status": "public"}},
				"total":      1,
				"by_family":  map[string]int{"Zen 6": 1},
			})
		case "GET /v1/zoo/models/zenlm%2Fzen7-35b-a3b":
			writeJSON(200, map[string]any{
				"visibility": "public",
				"model":      map[string]any{"id": "zenlm/zen7-35b-a3b", "family": "Zen 7"},
			})
		case "GET /v1/zoo/runs":
			writeJSON(200, map[string]any{
				"visibility":  "public",
				"data":        []map[string]any{{"id": "run_1", "model": "zen7", "benchmark": "mmlu"}},
				"total":       1,
				"next_cursor": "cur_2",
			})
		case "GET /v1/zoo/datasets":
			writeJSON(200, map[string]any{
				"visibility": "public",
				"data":       []map[string]any{{"id": "ds_1", "name": "Zen Bench", "domain": "coding"}},
				"total":      1,
			})
		case "GET /v1/zoo/commons":
			writeJSON(200, map[string]any{
				"visibility": "public",
				"data":       []map[string]any{{"id": "art_1", "kind": "mem", "scope": "zoo.network"}},
				"total":      1,
				"by_kind":    map[string]int{"mem": 1},
			})
		case "GET /v1/zoo/commons/art_1":
			writeJSON(200, map[string]any{"id": "art_1", "kind": "mem", "scope": "zoo.network"})
		case "GET /v1/zoo/memory-banks":
			writeJSON(200, map[string]any{
				"visibility": "public",
				"data":       []map[string]any{{"id": "mb_1", "kind": "mem_episodic", "scope": "zoo.network"}},
				"total":      1,
			})
		case "GET /v1/zoo/memory-banks/mb_1":
			writeJSON(200, map[string]any{"id": "mb_1", "kind": "mem_episodic", "scope": "zoo.network"})
		case "GET /v1/zoo/federated":
			writeJSON(200, map[string]any{
				"visibility":     "public",
				"mode":           "spec_and_reference",
				"total_rounds":   0,
				"governance_url": "https://zips.zoo.ngo",
			})
		case "GET /v1/zoo/chain":
			writeJSON(200, map[string]any{
				"status":      "live",
				"cached":      true,
				"zoo_mainnet": map[string]any{"chain_id": 200200, "height": 500, "has_quorum": true},
			})
		case "GET /v1/zoo/health":
			writeJSON(200, map[string]any{
				"ok":        true,
				"subsystem": "zoo",
				"upstreams": map[string]any{
					"research": map[string]any{"status": "ready"},
					"models":   map[string]any{"status": "ready"},
					"chain":    map[string]any{"status": "ready"},
				},
			})
		default:
			writeJSON(404, map[string]string{"code": "not_found", "detail": "unknown route"})
		}
	}))
	return srv, mockZooInspector{
		reqs: func() []recordedReq {
			mu.Lock()
			defer mu.Unlock()
			out := make([]recordedReq, len(reqs))
			copy(out, reqs)
			return out
		},
		subs: zapRec.getSubs,
		acks: zapRec.getAcks,
	}
}

func boolPtr(v bool) *bool { return &v }

func TestZooFamilyActivityPreservesUnknownAndIdle(t *testing.T) {
	for _, value := range []string{"null", "0", "3"} {
		raw := []byte(`{"summary":{"active_runs":` + value + `},"data":[{"readiness":{"active_runs":` + value + `}}]}`)
		var out ZooFamiliesResponse
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		for _, n := range []*int{out.Summary.ActiveRuns, out.Data[0].Readiness.ActiveRuns} {
			got, err := json.Marshal(n)
			if err != nil || string(got) != value {
				t.Fatalf("active_runs got %s, want %s", got, value)
			}
		}
	}
}

func TestZooAuditReportIsNotAProof(t *testing.T) {
	var result WeightAudit
	if err := json.Unmarshal([]byte(`{"reported":{"gates_passed":12,"hf_sha256_match":true},"status":"pending"}`), &result); err != nil {
		t.Fatal(err)
	}
	if result.Reported == nil || result.Reported.GatesPassed != 12 || result.GatesPassed != 0 || result.HFSHA256Match || result.SHAVerified || result.Confirmed || result.EvidenceDigest != "" {
		t.Fatal("the decoder promoted a declaration to verified evidence")
	}
	for _, v := range []any{RecordAuditRequest{}, ConfirmAuditRequest{Confirmed: false}} {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatal(err)
		}
		if _, report := v.(RecordAuditRequest); report {
			if body["hf_revision"] == nil || body["confirmed"] != nil || body["sha_verified"] != nil || body["certified"] != nil {
				t.Fatal("invalid audit input contract")
			}
		} else if body["confirmed"] != false || body["evidence_digest"] == nil {
			t.Fatal("revocation must carry an explicit decision and evidence digest")
		}
	}
}

func TestZooCatalogAndDashboardURL(t *testing.T) {
	srv, insp := newMockZooServer(t, false)
	defer srv.Close()
	getReqs := insp.reqs

	client := NewClient(WithBaseURL(srv.URL), WithAPIKey("sk-test"), WithOrg("hanzo"))
	ctx := context.Background()

	if len(AllSpecies) != 10 {
		t.Fatalf("expected 10 species, got %d", len(AllSpecies))
	}
	if got, want := client.Zoo.DashboardURL(), srv.URL+"/v1/zoo/dashboard"; got != want {
		t.Fatalf("DashboardURL() = %q, want %q", got, want)
	}

	ov, err := client.Zoo.Overview(ctx, &ZooScopeOpts{Org: "hanzo", IncludePrivate: boolPtr(true)})
	if err != nil || ov.Visibility != "private_included" || ov.Models.Total != 65 {
		t.Fatalf("Overview failed: %+v, err=%v", ov, err)
	}

	fams, err := client.Zoo.Families(ctx, &ZooFamiliesOpts{Species: SpeciesZen, Q: "ternary", Org: "hanzo"})
	if err != nil || fams.Summary.SpeciesTotal != 10 {
		t.Fatalf("Families failed: %+v, err=%v", fams, err)
	}

	fam, err := client.Zoo.Family(ctx, SpeciesZen, &ZooScopeOpts{IncludePrivate: boolPtr(false)})
	if err != nil || fam.Family.ID != "zen" || fam.Experiments != 5 {
		t.Fatalf("Family failed: %+v, err=%v", fam, err)
	}

	gen, err := client.Zoo.Generation(ctx, SpeciesZen, "zen7", nil)
	if err != nil || gen.Generation.ID != "zen7" {
		t.Fatalf("Generation failed: %+v, err=%v", gen, err)
	}

	updGen, err := client.Zoo.UpdateGeneration(ctx, SpeciesZen, "zen7", UpdateGenerationRequest{
		Stage:        "qualifying",
		Owner:        "zen-release",
		FencingToken: 7,
		Holder:       "agent-1",
	})
	if err != nil || updGen.Generation.Stage != "qualifying" {
		t.Fatalf("UpdateGeneration failed: %+v, err=%v", updGen, err)
	}

	posted, err := client.Zoo.PostUpdate(ctx, SpeciesZen, "zen7", PostUpdateRequest{
		Kind:  "gate",
		Title: "12/12 pass",
	})
	if err != nil || posted.Update.ID != "upd_77" {
		t.Fatalf("PostUpdate failed: %+v, err=%v", posted, err)
	}

	ups, err := client.Zoo.Updates(ctx, &ZooUpdatesOpts{Species: SpeciesZen, Generation: "zen7", Kind: "gate", Limit: 10})
	if err != nil || ups.Total != 1 {
		t.Fatalf("Updates failed: %+v, err=%v", ups, err)
	}

	models, err := client.Zoo.Models(ctx, &ZooModelsOpts{Family: "Zen 6", Status: "public", Q: "27b"})
	if err != nil || models.Total != 1 || models.ByFamily["Zen 6"] != 1 {
		t.Fatalf("Models failed: %+v, err=%v", models, err)
	}

	model, err := client.Zoo.Model(ctx, "zenlm/zen7-35b-a3b", nil)
	if err != nil || model.Model.ID != "zenlm/zen7-35b-a3b" {
		t.Fatalf("Model failed: %+v, err=%v", model, err)
	}

	runs, err := client.Zoo.Runs(ctx, &ZooRunsOpts{Study: "s1", System: "zen7", Benchmark: "mmlu", Limit: 25, Cursor: "cur_1"})
	if err != nil || runs.NextCursor != "cur_2" {
		t.Fatalf("Runs failed: %+v, err=%v", runs, err)
	}

	datasets, err := client.Zoo.Datasets(ctx, &ZooDatasetsOpts{Org: "hanzo"})
	if err != nil || datasets.Total != 1 {
		t.Fatalf("Datasets failed: %+v, err=%v", datasets, err)
	}

	commons, err := client.Zoo.Commons(ctx, &ZooCommonsOpts{Kind: "mem", Scope: "zoo.network", Q: "skills"})
	if err != nil || commons.ByKind["mem"] != 1 {
		t.Fatalf("Commons failed: %+v, err=%v", commons, err)
	}
	art, err := client.Zoo.CommonsArtifact(ctx, "art_1", nil)
	if err != nil || art.ID != "art_1" {
		t.Fatalf("CommonsArtifact failed: %+v, err=%v", art, err)
	}

	banks, err := client.Zoo.MemoryBanks(ctx, &ZooMemoryBanksOpts{Kind: "mem_episodic", Scope: "zoo.network"})
	if err != nil || banks.Total != 1 {
		t.Fatalf("MemoryBanks failed: %+v, err=%v", banks, err)
	}
	bank, err := client.Zoo.MemoryBank(ctx, "mb_1", nil)
	if err != nil || bank.ID != "mb_1" {
		t.Fatalf("MemoryBank failed: %+v, err=%v", bank, err)
	}

	fed, err := client.Zoo.Federated(ctx, &ZooScopeOpts{Org: "hanzo"})
	if err != nil || fed.Mode != "spec_and_reference" {
		t.Fatalf("Federated failed: %+v, err=%v", fed, err)
	}

	ch, err := client.Zoo.Chain(ctx)
	if err != nil || ch.ZooMainnet == nil || ch.ZooMainnet.ChainID != 200200 {
		t.Fatalf("Chain failed: %+v, err=%v", ch, err)
	}

	h, err := client.Zoo.Health(ctx)
	if err != nil || !h.OK || h.Subsystem != "zoo" {
		t.Fatalf("Health failed: %+v, err=%v", h, err)
	}

	reqs := getReqs()
	if len(reqs) != 18 {
		t.Fatalf("expected 18 HTTP calls, got %d", len(reqs))
	}
	if reqs[4].Body["fencing_token"] != float64(7) || reqs[4].Body["holder"] != "agent-1" || reqs[4].Body["bf16_gates_passed"] != nil {
		t.Fatal("generation metadata must carry the lease and exclude gate counts")
	}
	if reqs[0].Auth != "Bearer sk-test" || reqs[0].Org != "hanzo" {
		t.Fatalf("missing auth/org headers: %+v", reqs[0])
	}
}

func TestZooStreamSSEAndCancellation(t *testing.T) {
	srv, _ := newMockZooServer(t, false)
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithToken("tok-1"))
	eventsCh, errsCh, err := client.Zoo.Stream(context.Background(), &ZooStreamOpts{
		Org:            "hanzo",
		IncludePrivate: boolPtr(false),
		Species:        SpeciesZen,
	})
	if err != nil {
		t.Fatalf("Stream open failed: %v", err)
	}

	var got []ZooStreamEvent
	for ev := range eventsCh {
		got = append(got, ev)
	}
	if streamErr := <-errsCh; streamErr != nil {
		t.Fatalf("unexpected stream error: %v", streamErr)
	}
	if len(got) != 8 {
		t.Fatalf("expected 8 SSE events, got %d: %+v", len(got), got)
	}
	if got[0].Event != ZooEventSnapshot || got[1].ID != "11" || got[1].Event != ZooEventGenerationUpdated || got[2].ID != "12" || got[2].Event != ZooEventStatusUpdate {
		t.Fatalf("unexpected SSE frames: %+v", got)
	}
	for i, want := range AllZooStreamEvents[:len(got)] {
		if got[i].Event != want {
			t.Fatalf("SSE event[%d] = %q, want %q", i, got[i].Event, want)
		}
	}

	var upd map[string]any
	if err := json.Unmarshal(got[2].Data, &upd); err != nil || upd["title"] != "12/12 BF16 gate pass" {
		t.Fatalf("multiline SSE data parse failed: %s, err=%v", string(got[2].Data), err)
	}

	// Non-2xx returns structured *APIError.
	_, _, err = client.Zoo.Stream(context.Background(), &ZooStreamOpts{Org: "forbidden"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusForbidden || apiErr.Code != "forbidden" {
		t.Fatalf("expected 403 APIError, got %v", err)
	}

	// Context cancellation closes live stream cleanly under -race.
	holdSrv, _ := newMockZooServer(t, true)
	defer holdSrv.Close()
	holdClient := NewClient(WithBaseURL(holdSrv.URL))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	evCh, errCh, err := holdClient.Zoo.Stream(ctx, nil)
	if err != nil {
		t.Fatalf("hold Stream open failed: %v", err)
	}
	select {
	case ev := <-evCh:
		if ev.Event != "snapshot" {
			t.Fatalf("expected snapshot first, got %+v", ev)
		}
		cancel()
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for initial SSE snapshot")
	}
	for range evCh {
	}
	if streamErr := <-errCh; streamErr != nil {
		t.Fatalf("expected nil error on ctx cancel, got %v", streamErr)
	}
}

func TestZooZAPReplayAndLiveWSStream(t *testing.T) {
	srv, insp := newMockZooServer(t, false)
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithToken("tok-1"))
	ctx := context.Background()

	// 1. RealtimeConfig & Overview realtime metadata
	cfg := client.Zoo.RealtimeConfig("acme")
	if cfg.Protocol != ZooZAPProtocol || cfg.Endpoint != srv.URL+"/v1/zap" || cfg.WSEndpoint != strings.Replace(srv.URL, "http://", "ws://", 1)+"/v1/ws" ||
		cfg.Subjects.Public != "t-acme-zoo.public" || cfg.Subjects.Private != "t-acme-zoo.private" {
		t.Fatalf("unexpected RealtimeConfig: %+v", cfg)
	}
	ov, err := client.Zoo.Overview(ctx, nil)
	if err != nil || ov.Realtime == nil || ov.Realtime.Protocol != "zap" || ov.Realtime.Endpoint != "/v1/zap" || ov.Realtime.WSEndpoint != "/v1/ws" {
		t.Fatalf("unexpected Overview realtime: %+v err=%v", ov, err)
	}

	// 2. Binary POST /v1/zap SubscribeReplay (public topic, empty Cap)
	replay, err := client.Zoo.SubscribeReplay(ctx, &ZooReplayOpts{
		Org:     "hanzo",
		Cursor:  10,
		Species: SpeciesZen,
	})
	if err != nil {
		t.Fatalf("SubscribeReplay failed: %v", err)
	}
	if replay.SubID != 1 || replay.Topic != "t-hanzo-zoo.public" || replay.LatestSeq != 18 || len(replay.Events) != 7 {
		t.Fatalf("unexpected replay: %+v", replay)
	}
	if replay.Events[0].Seq != 11 || replay.Events[0].Topic != "t-hanzo-zoo.public" || replay.Events[0].Event != ZooEventGenerationUpdated {
		t.Fatalf("unexpected first replay event: %+v", replay.Events[0])
	}
	subs := insp.subs()
	if len(subs) == 0 || subs[len(subs)-1].Transport != "http" || subs[len(subs)-1].Cap != "" || subs[len(subs)-1].Cursor != 10 {
		t.Fatalf("unexpected public http subscribe: %+v", subs)
	}

	// 3. Private SubscribeReplay attaches bearer in Cap
	privReplay, err := client.Zoo.SubscribeReplay(ctx, &ZooReplayOpts{
		Org:            "hanzo",
		IncludePrivate: boolPtr(true),
		Cursor:         16,
	})
	if err != nil || privReplay.Topic != "t-hanzo-zoo.private" || len(privReplay.Events) != 2 || privReplay.Events[0].Visibility != "private" {
		t.Fatalf("private SubscribeReplay failed: %+v err=%v", privReplay, err)
	}
	subs = insp.subs()
	if subs[len(subs)-1].Cap != "tok-1" {
		t.Fatalf("expected bearer token in Cap, got %q", subs[len(subs)-1].Cap)
	}

	// 4. Forbidden SubscribeReplay returns *APIError
	_, err = client.Zoo.SubscribeReplay(ctx, &ZooReplayOpts{Org: "forbidden"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusForbidden || apiErr.Code != "forbidden" {
		t.Fatalf("expected 403 APIError, got %v", err)
	}

	// 5. Live binary WebSocket /v1/ws Stream: 0x0010 Subscribe -> 0x0013 EventPush -> 0x0012 Ack
	eventsCh, errsCh, err := client.Zoo.StreamZAP(ctx, &ZooReplayOpts{
		Org:            "hanzo",
		IncludePrivate: boolPtr(false),
		Cursor:         10,
		Species:        SpeciesZen,
	})
	if err != nil {
		t.Fatalf("Stream open failed: %v", err)
	}

	var got []ZooZAPEvent
	for ev := range eventsCh {
		got = append(got, ev)
	}
	if streamErr := <-errsCh; streamErr != nil {
		t.Fatalf("unexpected stream error: %v", streamErr)
	}
	if len(got) != 7 {
		t.Fatalf("expected 7 WS events, got %d: %+v", len(got), got)
	}
	if got[0].Seq != 11 || got[0].Topic != "t-hanzo-zoo.public" || got[0].Event != ZooEventGenerationUpdated ||
		got[1].Seq != 12 || got[1].Event != ZooEventStatusUpdate {
		t.Fatalf("unexpected WS events: %+v", got)
	}
	var upd map[string]any
	if err := json.Unmarshal(got[1].Data, &upd); err != nil || upd["title"] != "12/12 BF16 gate pass" {
		t.Fatalf("WS event data parse failed: %s, err=%v", string(got[1].Data), err)
	}
	acks := insp.acks()
	if len(acks) != 8 || acks[0] != 11 || acks[7] != 18 {
		t.Fatalf("expected 8 WS 0x0012 acks [11..18], got %v", acks)
	}

	// 6. Private live WS stream passes bearer token in Cap
	privCh, privErrCh, err := client.Zoo.StreamZAP(ctx, &ZooReplayOpts{
		Org:            "hanzo",
		IncludePrivate: boolPtr(true),
		Cursor:         16,
	})
	if err != nil {
		t.Fatalf("private Stream open failed: %v", err)
	}
	var privGot []ZooZAPEvent
	for ev := range privCh {
		privGot = append(privGot, ev)
	}
	if streamErr := <-privErrCh; streamErr != nil {
		t.Fatalf("private stream error: %v", streamErr)
	}
	if len(privGot) != 2 || privGot[0].Visibility != "private" {
		t.Fatalf("unexpected private WS events: %+v", privGot)
	}

	// 7. Non-2xx WS SubscribeAck returns structured *APIError
	_, _, err = client.Zoo.StreamZAP(ctx, &ZooReplayOpts{Org: "forbidden"})
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusForbidden || apiErr.Code != "forbidden" {
		t.Fatalf("expected 403 APIError on WS subscribe, got %v", err)
	}

	// 8. Context cancellation closes live binary WS stream cleanly under -race
	holdSrv, _ := newMockZooServer(t, true)
	defer holdSrv.Close()
	holdClient := NewClient(WithBaseURL(holdSrv.URL))

	cancelCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	evCh, errCh, err := holdClient.Zoo.StreamZAP(cancelCtx, nil)
	if err != nil {
		t.Fatalf("hold Stream open failed: %v", err)
	}
	select {
	case ev := <-evCh:
		if ev.Event != ZooEventGenerationUpdated {
			t.Fatalf("expected generation_updated first, got %+v", ev)
		}
		cancel()
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for initial WS event")
	}
	for range evCh {
	}
	if streamErr := <-errCh; streamErr != nil {
		t.Fatalf("expected nil error on ctx cancel, got %v", streamErr)
	}
}

func TestZooLeasesAndReleaseAuditMatrix(t *testing.T) {
	srv, insp := newMockZooServer(t, false)
	defer srv.Close()
	getReqs := insp.reqs

	client := NewClient(WithBaseURL(srv.URL), WithAPIKey("sk-test"), WithOrg("hanzo"))
	ctx := context.Background()

	claimed, err := client.Zoo.Claim(ctx, SpeciesZen, "zen7", ClaimLeaseRequest{
		Holder:     "agent-1",
		Work:       "ptq1-qat",
		Node:       "dgx-1",
		JobID:      "job-99",
		TTLSeconds: 1800,
		Track:      "exp/ptq1",
		Org:        "hanzo",
	})
	if err != nil || !claimed.Lease.Active || claimed.Lease.Mode != LeaseModeBranch || claimed.Lease.FencingToken != 7 {
		t.Fatalf("Claim failed: %+v, err=%v", claimed, err)
	}

	_, err = client.Zoo.Claim(ctx, SpeciesZen, "zen7", ClaimLeaseRequest{Holder: "conflict-holder"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusConflict || apiErr.Code != "lease_conflict" {
		t.Fatalf("expected 409 lease_conflict, got %v", err)
	}

	renewed, err := client.Zoo.Renew(ctx, SpeciesZen, "zen7", RenewLeaseRequest{
		Holder:       "agent-1",
		FencingToken: 7,
		TTLSeconds:   3600,
		Work:         "hanzo-gate-12/12",
		JobID:        "job-99",
		Track:        "exp/ptq1",
		Org:          "hanzo",
	})
	if err != nil || !renewed.Lease.Active || renewed.Lease.TTLSeconds != 3600 {
		t.Fatalf("Renew failed: %+v, err=%v", renewed, err)
	}

	released, err := client.Zoo.Release(ctx, SpeciesZen, "zen7", ReleaseLeaseRequest{
		Holder:       "agent-1",
		FencingToken: 7,
		Track:        "exp/ptq1",
		Org:          "hanzo",
	})
	if err != nil || released.Lease.Active {
		t.Fatalf("Release failed: %+v, err=%v", released, err)
	}

	idx, err := client.Zoo.ReleaseIndex(ctx, &ZooReleaseIndexOpts{
		Species:        SpeciesZen,
		Family:         SpeciesZen,
		Status:         "confirmed",
		Confirmed:      boolPtr(true),
		Org:            "hanzo",
		IncludePrivate: boolPtr(true),
	})
	if err != nil || idx.Visibility != "private_included" || idx.Summary.ConfirmedArtifacts != 1 || len(idx.Data) != 1 || idx.Data[0].Lease == nil {
		t.Fatalf("ReleaseIndex failed: %+v, err=%v", idx, err)
	}

	recorded, err := client.Zoo.RecordAudit(ctx, SpeciesZen, "zen7", RecordAuditRequest{
		Org:           "hanzo",
		Format:        "ptq1_0",
		HFRepo:        "zenlm/zen7-mini-35b-a3b-GGUF",
		WeightSHA256:  "abc123",
		HFSHA256Match: true,
		GatesPassed:   12,
		GatesTotal:    12,
		Checks: WeightAuditChecks{
			Identity: AuditCheck{Status: "pass", MeasuredSHA256: "abc123"},
		},
	})
	if err != nil || recorded.Audit.Status != "ready" || !recorded.Audit.SHAVerified {
		t.Fatalf("RecordAudit failed: %+v, err=%v", recorded, err)
	}

	_, err = client.Zoo.RecordAudit(ctx, SpeciesZen, "zen7", RecordAuditRequest{
		Format:       "pq2_0",
		HFRepo:       "zenlm/zen7-mini-35b-a3b-GGUF",
		WeightSHA256: "abc123",
	})
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for forbidden pretender format, got %v", err)
	}

	confirmed, err := client.Zoo.ConfirmAudit(ctx, SpeciesZen, "zen7", ConfirmAuditRequest{
		Org:          "hanzo",
		ArtifactKey:  "ptq1_0:zenlm/zen7-mini-35b-a3b-gguf",
		WeightSHA256: "abc123",
		Confirmed:    true,
		Note:         "12/12 gate verified",
	})
	if err != nil || !confirmed.Audit.Confirmed || confirmed.Audit.Status != "confirmed" || confirmed.Audit.ConfirmNote != "12/12 gate verified" {
		t.Fatalf("ConfirmAudit failed: %+v, err=%v", confirmed, err)
	}

	reqs := getReqs()
	if len(reqs) != 8 {
		t.Fatalf("expected 8 HTTP calls, got %d", len(reqs))
	}
	if reqs[4].Query["confirmed"] != "true" || reqs[4].Query["include_private"] != "true" || reqs[4].Query["species"] != "zen" {
		t.Fatalf("unexpected ReleaseIndex query: %+v", reqs[4].Query)
	}
}
