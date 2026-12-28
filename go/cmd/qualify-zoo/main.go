// Command qualify-zoo checks anonymous reads against a running Cloud installation.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"reflect"
	"slices"
	"time"

	"github.com/hanzoai/sdk/go"
)

func catalog(visibility string, total int, models []hanzo.ZooModel) error {
	if visibility != "public" || total == 0 || len(models) != total {
		return errors.New("incomplete public catalog")
	}
	ids := make(map[string]bool)
	for _, model := range models {
		if model.ID == "" || ids[model.ID] {
			return errors.New("missing or duplicate model identity")
		}
		ids[model.ID] = true
		if model.ID == "zen8" || model.FamilySlug == "zen8" || model.Family == "Zen 8" {
			marker := hanzo.ZooModel{
				ID: "zen8", Name: "Zen 8", Family: "Zen 8", FamilySlug: "zen8", Generation: 8,
				Visibility: "private", Status: "private_research", Availability: "Private research",
			}
			if len(model.RecentRuns) != 0 || len(model.Benchmarks) != 0 {
				return errors.New("restricted evidence in research marker")
			}
			model.RecentRuns, model.Benchmarks = nil, nil
			if !reflect.DeepEqual(marker, model) {
				return errors.New("invalid public research marker")
			}
		}
		if model.ActiveJobID != "" || model.JobLink != nil || model.Publication != nil || len(model.Blockers) > 0 || model.Notes != "" {
			return errors.New("restricted data in public response")
		}
	}
	return nil
}

func checkIndexes(ctx context.Context, app *hanzo.ZooService, id string) error {
	runs, err := app.Runs(ctx, &hanzo.ZooRunsOpts{Limit: 1})
	if err != nil {
		return fmt.Errorf("runs: %w", err)
	}
	if runs.Visibility != "public" || runs.Data == nil || len(runs.Data) > 1 || runs.Sources.Research == "" {
		return errors.New("invalid public run page")
	}
	for _, run := range runs.Data {
		if run.Attribution != nil {
			return errors.New("private attribution in public runs")
		}
	}
	limited := &hanzo.ZooIndexOpts{Limit: 1}
	for _, read := range []func(context.Context, *hanzo.ZooIndexOpts) (*hanzo.ZooIndexResponse, error){
		app.Experiments, app.Evaluations, app.Benchmarks, app.Releases, app.Receipts,
	} {
		page, err := read(ctx, limited)
		if err != nil {
			return err
		}
		if page.Visibility != "public" || len(page.Data) > 1 {
			return errors.New("invalid public index page")
		}
	}
	frontier, err := app.Benchmarks(ctx, &hanzo.ZooIndexOpts{Limit: 1, View: "pareto", Axis: "memory"})
	if err != nil {
		return err
	}
	if frontier.Visibility != "public" || len(frontier.Data) > 1 {
		return errors.New("invalid frontier page")
	}
	for _, read := range []func(context.Context, string, *hanzo.ZooScopeOpts) (*hanzo.ZooIndexResponse, error){
		app.Lineage, app.Artifacts,
	} {
		page, err := read(ctx, id, nil)
		if err != nil {
			return err
		}
		if page.Visibility != "public" {
			return errors.New("invalid model index scope")
		}
	}
	yes := true
	_, runErr := app.Runs(ctx, &hanzo.ZooRunsOpts{IncludePrivate: &yes})
	_, expErr := app.Experiments(ctx, &hanzo.ZooIndexOpts{IncludePrivate: &yes})
	_, reportsErr := app.Fleet(ctx, nil)
	_, fleetErr := app.Fleet(ctx, &hanzo.ZooIndexOpts{IncludePrivate: &yes, History: &yes})
	_, releaseErr := app.ReleaseIndex(ctx, &hanzo.ZooReleaseIndexOpts{IncludePrivate: &yes})
	_, branchErr := app.Generation(ctx, "zen", "zen7", &hanzo.ZooScopeOpts{IncludePrivate: &yes, Track: "branch"})
	_, approvalErr := app.PublicationEligibility(ctx, id)
	for i, err := range []error{runErr, expErr, reportsErr, fleetErr, releaseErr, branchErr, approvalErr} {
		path := []string{"runs", "experiments", "agent reports", "fleet", "release-index", "generation track", "publication review"}[i]
		var response *hanzo.APIError
		if err == nil {
			return fmt.Errorf("%s permitted anonymous private access", path)
		}
		if !errors.As(err, &response) {
			return fmt.Errorf("%s private check failed: %w", path, err)
		}
		if response.Status != 401 && response.Status != 403 {
			return fmt.Errorf("%s private check HTTP %d", path, response.Status)
		}
	}
	return nil
}

func check(ctx context.Context, app *hanzo.ZooService) error {
	home, err := app.Home(ctx, nil)
	if err != nil {
		return fmt.Errorf("home: %w", err)
	}
	if home.Visibility != "public" || len(home.GateSpecs) == 0 {
		return errors.New("missing public gate policy")
	}
	overview, err := app.Overview(ctx, nil)
	if err != nil {
		return fmt.Errorf("overview: %w", err)
	}
	if overview.Visibility != "public" || home.StreamURL != "/v1/zoo/stream" || !reflect.DeepEqual(home.Realtime, overview.Realtime) {
		return errors.New("inconsistent Zoo event metadata")
	}
	if rt := home.Realtime; rt != nil && (rt.Protocol != "zap" || rt.Endpoint != "/v1/zap" || rt.WSEndpoint != "/v1/ws" ||
		rt.Subjects.Public == "" || rt.Subjects.Private == "" || rt.Subjects.Public == rt.Subjects.Private) {
		return errors.New("invalid Zoo event channels")
	}
	gates := make(map[string]bool)
	for _, spec := range home.GateSpecs {
		if spec.ID == "" || spec.Version == "" || spec.Name == "" || spec.ReceiptKey == "" || gates[spec.ID] {
			return errors.New("missing or duplicate gate definition")
		}
		gates[spec.ID] = true
	}
	families, err := app.Families(ctx, nil)
	if err != nil {
		return fmt.Errorf("families: %w", err)
	}
	if families.Visibility != "public" || families.Total == 0 || len(families.Data) != families.Total || families.Summary.ActiveRuns != nil {
		return errors.New("invalid public family summary")
	}
	weights, certified := 0, 0
	for _, f := range families.Data {
		if f.Readiness.ActiveRuns != nil {
			return errors.New("public view must leave managed activity unknown")
		}
		weights += f.Readiness.PublicWeights
		certified += f.Readiness.CertifiedModels
	}
	if weights != families.Summary.PublicWeights || certified != families.Summary.CertifiedDual12 {
		return errors.New("inconsistent family totals")
	}
	releases, err := app.ReleaseIndex(ctx, nil)
	if err != nil {
		return fmt.Errorf("release index: %w", err)
	}
	if releases.Visibility != "public" || len(releases.Data) != releases.Total || releases.Summary.TotalArtifacts != releases.Total || releases.Summary.ActiveLeases != 0 || releases.Summary.BranchTracks != 0 || releases.Summary.AuditedArtifacts != 0 {
		return errors.New("invalid public release summary")
	}
	releaseRows := append([]hanzo.ReleaseIndexEntry(nil), releases.Data...)
	for _, group := range releases.ByLineage {
		releaseRows = append(releaseRows, group.Entries...)
	}
	if len(releaseRows) != 2*releases.Total {
		return errors.New("inconsistent release grouping")
	}
	for _, row := range releaseRows {
		a := row.Audit
		if row.Visibility != "public" || row.Generation == "zen8" || row.Lease != nil || len(row.Leases) != 0 || a.Visibility != "public" || a.Reported != nil || a.Confirmed || a.EvidenceDigest != "" || a.UpdatedBy != "" || a.ConfirmedBy != "" || a.HFRevision == "" {
			return errors.New("invalid public release record")
		}
	}
	generations, err := app.Generations(ctx, nil)
	if err != nil {
		return fmt.Errorf("generations: %w", err)
	}
	if generations.Visibility != "public" {
		return errors.New("unexpected generation scope")
	}
	core := map[string]hanzo.ZooGenerationSummary{}
	for _, g := range generations.Core {
		core[g.ID] = g
	}
	for i := 1; i <= 8; i++ {
		if core[fmt.Sprintf("zen%d", i)].Generation != i {
			return errors.New("missing core generation")
		}
	}
	held := core["zen8"]
	if held.Status != "private_research" || held.ModelsTotal != 0 || len(held.Blockers) > 0 {
		return errors.New("invalid private projection")
	}
	rows, err := app.Models(ctx, nil)
	if err != nil {
		return fmt.Errorf("models: %w", err)
	}
	if err = catalog(rows.Visibility, rows.Total, rows.Data); err != nil {
		return err
	}
	board, err := app.Portfolio(ctx, nil)
	if err != nil {
		return fmt.Errorf("portfolio: %w", err)
	}
	if err = catalog(board.Visibility, board.Total, board.Data); err != nil {
		return err
	}
	if !slices.Equal(home.GateSpecs, board.GateSpecs) || len(board.ProjectModels) != 0 {
		return errors.New("portfolio policy mismatch")
	}
	idx := slices.IndexFunc(rows.Data, func(m hanzo.ZooModel) bool { return len(m.Formats) > 0 })
	if idx == -1 {
		return errors.New("no models with format evidence")
	}
	id := rows.Data[idx].ID
	evidence, err := app.Gates(ctx, id, nil)
	if err != nil {
		return fmt.Errorf("gates: %w", err)
	}
	if evidence.Visibility != "public" || evidence.Model.ID != id || !slices.Equal(home.GateSpecs, evidence.GateSpecs) {
		return errors.New("gate response mismatch")
	}
	for _, format := range evidence.Model.Formats {
		verified := make(map[string]bool)
		for _, g := range format.Gates {
			if g.ReceiptRef != "" || g.RunID != "" {
				return errors.New("private gate evidence in public scope")
			}
			verified[g.Gate] = g.Status == "pass" && g.Verified
		}
		if format.Certified {
			for _, spec := range home.GateSpecs {
				if spec.Required && !verified[spec.ID] {
					return errors.New("missing gate proof")
				}
			}
		}
	}
	if err := checkIndexes(ctx, app, id); err != nil {
		return fmt.Errorf("research indexes: %w", err)
	}
	stream, stop := context.WithTimeout(ctx, 20*time.Second)
	defer stop()
	events, _, err := app.Stream(stream, nil)
	if err != nil {
		return fmt.Errorf("stream: %w", err)
	}
	frame := <-events
	stop()
	var snapshot struct {
		Visibility string `json:"visibility"`
	}
	if frame.Event != "snapshot" || json.Unmarshal(frame.Data, &snapshot) != nil || snapshot.Visibility != "public" {
		return errors.New("missing public SSE snapshot")
	}
	health, err := app.Health(ctx)
	if err != nil {
		return fmt.Errorf("health: %w", err)
	}
	fmt.Printf("Zoo public reads and private denials passed with %d catalog rows, %d portfolio rows and %d gate definitions. Healthy %t\n", rows.Total, board.Total, len(gates), health.OK)
	if !health.OK || health.Subsystem != "zoo" {
		return errors.New("Zoo is degraded")
	}
	return nil
}

func main() {
	base := flag.String("base", hanzo.DefaultBaseURL, "Cloud API base URL")
	flag.Parse()
	// Never inherit local credentials during public qualification.
	c := hanzo.NewClient(hanzo.WithBaseURL(*base), hanzo.WithToken(""), hanzo.WithOrg(""))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if err := check(ctx, c.Zoo); err != nil {
		var apiErr *hanzo.APIError
		if errors.As(err, &apiErr) {
			fmt.Fprintf(os.Stderr, "Zoo rejected the request (HTTP %d)\n", apiErr.Status)
		} else {
			fmt.Fprintln(os.Stderr, "Zoo qualification failed:", err)
		}
		os.Exit(1)
	}
}
