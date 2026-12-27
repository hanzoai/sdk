package hanzo

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

type ZooDescendantsOpts struct {
	ZooScopeOpts
	Relation string
}

type ZooRevisionOpts struct {
	Org   string
	Model string
	Page  int
}

func zooRead[T any](ctx context.Context, z *ZooService, path string, query url.Values) (*T, error) {
	var result T
	if err := z.client.doJSON(ctx, http.MethodGet, "/v1/zoo"+path, query, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func zooPost[T any](ctx context.Context, z *ZooService, path string, body any) (*T, error) {
	var result T
	if err := z.client.doJSON(ctx, http.MethodPost, "/v1/zoo"+path, nil, body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Home returns the release policy, gate definitions and portfolio summary.
func (z *ZooService) Home(ctx context.Context, opts *ZooScopeOpts) (*ZooHomeOut, error) {
	return zooRead[ZooHomeOut](ctx, z, "", scopeValues(opts))
}

func (z *ZooService) Portfolio(ctx context.Context, opts *ZooScopeOpts) (*DashboardOut, error) {
	return zooRead[DashboardOut](ctx, z, "/portfolio", scopeValues(opts))
}

func (z *ZooService) Generations(ctx context.Context, opts *ZooScopeOpts) (*ZooGenerationsOut, error) {
	return zooRead[ZooGenerationsOut](ctx, z, "/generations", scopeValues(opts))
}

func (z *ZooService) GenerationDetail(ctx context.Context, gen string, opts *ZooScopeOpts) (*ZooGenerationDetailOut, error) {
	return zooRead[ZooGenerationDetailOut](ctx, z, "/generations/"+url.PathEscape(gen), scopeValues(opts))
}

func (z *ZooService) Specimen(ctx context.Context, id string, opts *ZooScopeOpts) (*ZooSpecimenOut, error) {
	return zooRead[ZooSpecimenOut](ctx, z, "/specimens/"+url.PathEscape(id), scopeValues(opts))
}

func (z *ZooService) Ancestors(ctx context.Context, id string, opts *ZooScopeOpts) (*ZooAncestorsOut, error) {
	return zooRead[ZooAncestorsOut](ctx, z, "/specimens/"+url.PathEscape(id)+"/ancestors", scopeValues(opts))
}

func (z *ZooService) Descendants(ctx context.Context, id string, opts *ZooDescendantsOpts) (*ZooDescendantsOut, error) {
	q := url.Values{}
	if opts != nil {
		q = scopeValues(&opts.ZooScopeOpts)
		setIfNotEmpty(q, "relation", opts.Relation)
	}
	return zooRead[ZooDescendantsOut](ctx, z, "/specimens/"+url.PathEscape(id)+"/descendants", q)
}

// Gates returns definitions and revision-bound evidence for a single model.
func (z *ZooService) Gates(ctx context.Context, id string, opts *ZooScopeOpts) (*ZooModelDetailResponse, error) {
	return zooRead[ZooModelDetailResponse](ctx, z, "/models/"+url.PathEscape(id)+"/gates", scopeValues(opts))
}

// UpdateModel records workflow changes. Only the server derives qualification.
func (z *ZooService) UpdateModel(ctx context.Context, id string, body ZooStatusUpdateIn) (*ZooModelDetailResponse, error) {
	return zooPost[ZooModelDetailResponse](ctx, z, "/models/"+url.PathEscape(id)+"/status", body)
}

// UpdateGate attaches an observation. Inspect the returned verification state.
func (z *ZooService) UpdateGate(ctx context.Context, id string, body ZooGateUpdateIn) (*ZooModelDetailResponse, error) {
	return zooPost[ZooModelDetailResponse](ctx, z, "/models/"+url.PathEscape(id)+"/gates", body)
}

// CreateUpdate records a private update or an explicit review decision.
func (z *ZooService) CreateUpdate(ctx context.Context, body ZooUpdatePostIn) (*ZooUpdateEntry, error) {
	if body.Visibility != "" && body.Visibility != "private" {
		return nil, fmt.Errorf("hanzo: review is required for public export")
	}
	body.Visibility = "private"
	return zooPost[ZooUpdateEntry](ctx, z, "/updates", body)
}

func (z *ZooService) Revisions(ctx context.Context, opts *ZooRevisionOpts) (*RevisionsOut, error) {
	q := url.Values{}
	if opts != nil {
		setIfNotEmpty(q, "org", opts.Org)
		setIfNotEmpty(q, "model", opts.Model)
		if opts.Page > 0 {
			q.Set("page", strconv.Itoa(opts.Page))
		}
	}
	return zooRead[RevisionsOut](ctx, z, "/revisions", q)
}

// AddRevision links an immutable private model revision to existing evidence.
func (z *ZooService) AddRevision(ctx context.Context, body RevisionIn) (*Revision, error) {
	if body.Visibility != "" && body.Visibility != "private" {
		return nil, fmt.Errorf("hanzo: model revisions are private")
	}
	body.Visibility = "private"
	return zooPost[Revision](ctx, z, "/revisions", body)
}
