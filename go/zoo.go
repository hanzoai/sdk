package hanzo

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ZooService provides typed access to all 24 /v1/zoo/* REST endpoints
// (including atomic generation leases and the Release Audit Matrix),
// unified binary ZAP v2 realtime (/v1/zap + /v1/ws), and the dashboard URL.
type ZooService struct {
	client *Client
}

func addScopeQuery(q url.Values, org string, includePrivate *bool) {
	if s := strings.TrimSpace(org); s != "" {
		q.Set("org", s)
	}
	if includePrivate != nil {
		q.Set("include_private", strconv.FormatBool(*includePrivate))
	}
}

func setIfNotEmpty(q url.Values, key, val string) {
	if s := strings.TrimSpace(val); s != "" {
		q.Set(key, s)
	}
}

func scopeValues(opts *ZooScopeOpts) url.Values {
	q := url.Values{}
	if opts != nil {
		addScopeQuery(q, opts.Org, opts.IncludePrivate)
	}
	return q
}

// Overview calls GET /v1/zoo/overview.
func (z *ZooService) Overview(ctx context.Context, opts *ZooScopeOpts) (*ZooOverviewResponse, error) {
	var out ZooOverviewResponse
	if err := z.client.doJSON(ctx, http.MethodGet, "/v1/zoo/overview", scopeValues(opts), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Families calls GET /v1/zoo/families.
func (z *ZooService) Families(ctx context.Context, opts *ZooFamiliesOpts) (*ZooFamiliesResponse, error) {
	q := url.Values{}
	if opts != nil {
		addScopeQuery(q, opts.Org, opts.IncludePrivate)
		setIfNotEmpty(q, "species", opts.Species)
		setIfNotEmpty(q, "family", opts.Family)
		setIfNotEmpty(q, "q", opts.Q)
	}
	var out ZooFamiliesResponse
	if err := z.client.doJSON(ctx, http.MethodGet, "/v1/zoo/families", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Family calls GET /v1/zoo/families/:family.
func (z *ZooService) Family(ctx context.Context, family string, opts *ZooScopeOpts) (*ZooFamilyDetailResponse, error) {
	var out ZooFamilyDetailResponse
	path := "/v1/zoo/families/" + url.PathEscape(family)
	if err := z.client.doJSON(ctx, http.MethodGet, path, scopeValues(opts), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Generation calls GET /v1/zoo/families/:family/generations/:gen.
func (z *ZooService) Generation(ctx context.Context, family, gen string, opts *ZooScopeOpts) (*ZooGenerationDetailResponse, error) {
	var out ZooGenerationDetailResponse
	path := "/v1/zoo/families/" + url.PathEscape(family) + "/generations/" + url.PathEscape(gen)
	if err := z.client.doJSON(ctx, http.MethodGet, path, scopeValues(opts), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateGeneration calls PUT /v1/zoo/families/:family/generations/:gen.
func (z *ZooService) UpdateGeneration(ctx context.Context, family, gen string, body UpdateGenerationRequest) (*ZooGenerationDetailResponse, error) {
	var out ZooGenerationDetailResponse
	path := "/v1/zoo/families/" + url.PathEscape(family) + "/generations/" + url.PathEscape(gen)
	if err := z.client.doJSON(ctx, http.MethodPut, path, nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PostUpdate calls POST /v1/zoo/families/:family/generations/:gen/updates.
func (z *ZooService) PostUpdate(ctx context.Context, family, gen string, body PostUpdateRequest) (*ZooPostUpdateResponse, error) {
	var out ZooPostUpdateResponse
	path := "/v1/zoo/families/" + url.PathEscape(family) + "/generations/" + url.PathEscape(gen) + "/updates"
	if err := z.client.doJSON(ctx, http.MethodPost, path, nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Claim calls POST /v1/zoo/families/:family/generations/:gen/claim.
func (z *ZooService) Claim(ctx context.Context, family, gen string, body ClaimLeaseRequest) (*ZooLeaseResponse, error) {
	var out ZooLeaseResponse
	path := "/v1/zoo/families/" + url.PathEscape(family) + "/generations/" + url.PathEscape(gen) + "/claim"
	if err := z.client.doJSON(ctx, http.MethodPost, path, nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Renew calls POST /v1/zoo/families/:family/generations/:gen/renew.
func (z *ZooService) Renew(ctx context.Context, family, gen string, body RenewLeaseRequest) (*ZooLeaseResponse, error) {
	var out ZooLeaseResponse
	path := "/v1/zoo/families/" + url.PathEscape(family) + "/generations/" + url.PathEscape(gen) + "/renew"
	if err := z.client.doJSON(ctx, http.MethodPost, path, nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Release calls POST /v1/zoo/families/:family/generations/:gen/release.
func (z *ZooService) Release(ctx context.Context, family, gen string, body ReleaseLeaseRequest) (*ZooLeaseResponse, error) {
	var out ZooLeaseResponse
	path := "/v1/zoo/families/" + url.PathEscape(family) + "/generations/" + url.PathEscape(gen) + "/release"
	if err := z.client.doJSON(ctx, http.MethodPost, path, nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ReleaseIndex calls GET /v1/zoo/release-index.
func (z *ZooService) ReleaseIndex(ctx context.Context, opts *ZooReleaseIndexOpts) (*ZooReleaseIndexResponse, error) {
	q := url.Values{}
	if opts != nil {
		addScopeQuery(q, opts.Org, opts.IncludePrivate)
		setIfNotEmpty(q, "species", opts.Species)
		setIfNotEmpty(q, "family", opts.Family)
		setIfNotEmpty(q, "status", opts.Status)
		if opts.Confirmed != nil {
			q.Set("confirmed", strconv.FormatBool(*opts.Confirmed))
		}
	}
	var out ZooReleaseIndexResponse
	if err := z.client.doJSON(ctx, http.MethodGet, "/v1/zoo/release-index", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RecordAudit calls POST /v1/zoo/families/:family/generations/:gen/audits.
func (z *ZooService) RecordAudit(ctx context.Context, family, gen string, body RecordAuditRequest) (*ZooWeightAuditResponse, error) {
	var out ZooWeightAuditResponse
	path := "/v1/zoo/families/" + url.PathEscape(family) + "/generations/" + url.PathEscape(gen) + "/audits"
	if err := z.client.doJSON(ctx, http.MethodPost, path, nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ConfirmAudit calls POST /v1/zoo/families/:family/generations/:gen/confirm.
func (z *ZooService) ConfirmAudit(ctx context.Context, family, gen string, body ConfirmAuditRequest) (*ZooWeightAuditResponse, error) {
	var out ZooWeightAuditResponse
	path := "/v1/zoo/families/" + url.PathEscape(family) + "/generations/" + url.PathEscape(gen) + "/confirm"
	if err := z.client.doJSON(ctx, http.MethodPost, path, nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Updates calls GET /v1/zoo/updates.
func (z *ZooService) Updates(ctx context.Context, opts *ZooUpdatesOpts) (*ZooUpdatesResponse, error) {
	q := url.Values{}
	if opts != nil {
		addScopeQuery(q, opts.Org, opts.IncludePrivate)
		setIfNotEmpty(q, "species", opts.Species)
		setIfNotEmpty(q, "family", opts.Family)
		setIfNotEmpty(q, "generation", opts.Generation)
		setIfNotEmpty(q, "kind", opts.Kind)
		if opts.Limit > 0 {
			q.Set("limit", strconv.Itoa(opts.Limit))
		}
	}
	var out ZooUpdatesResponse
	if err := z.client.doJSON(ctx, http.MethodGet, "/v1/zoo/updates", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Models calls GET /v1/zoo/models.
func (z *ZooService) Models(ctx context.Context, opts *ZooModelsOpts) (*ZooModelsResponse, error) {
	q := url.Values{}
	if opts != nil {
		addScopeQuery(q, opts.Org, opts.IncludePrivate)
		setIfNotEmpty(q, "family", opts.Family)
		setIfNotEmpty(q, "status", opts.Status)
		setIfNotEmpty(q, "q", opts.Q)
	}
	var out ZooModelsResponse
	if err := z.client.doJSON(ctx, http.MethodGet, "/v1/zoo/models", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Model calls GET /v1/zoo/models/:id.
func (z *ZooService) Model(ctx context.Context, id string, opts *ZooScopeOpts) (*ZooModelDetailResponse, error) {
	var out ZooModelDetailResponse
	path := "/v1/zoo/models/" + url.PathEscape(id)
	if err := z.client.doJSON(ctx, http.MethodGet, path, scopeValues(opts), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Runs calls GET /v1/zoo/runs.
func (z *ZooService) Runs(ctx context.Context, opts *ZooRunsOpts) (*ZooRunsResponse, error) {
	q := url.Values{}
	if opts != nil {
		addScopeQuery(q, opts.Org, opts.IncludePrivate)
		setIfNotEmpty(q, "study", opts.Study)
		setIfNotEmpty(q, "system", opts.System)
		model := opts.Model
		if model == "" {
			model = opts.System
		}
		setIfNotEmpty(q, "model", model)
		setIfNotEmpty(q, "domain", opts.Domain)
		setIfNotEmpty(q, "benchmark", opts.Benchmark)
		setIfNotEmpty(q, "scientist", opts.Scientist)
		setIfNotEmpty(q, "outcome", opts.Outcome)
		setIfNotEmpty(q, "q", opts.Q)
		if opts.Limit > 0 {
			q.Set("limit", strconv.Itoa(opts.Limit))
		}
		setIfNotEmpty(q, "cursor", opts.Cursor)
	}
	var out ZooRunsResponse
	if err := z.client.doJSON(ctx, http.MethodGet, "/v1/zoo/runs", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Datasets calls GET /v1/zoo/datasets.
func (z *ZooService) Datasets(ctx context.Context, opts *ZooDatasetsOpts) (*ZooDatasetsResponse, error) {
	q := url.Values{}
	if opts != nil {
		addScopeQuery(q, opts.Org, opts.IncludePrivate)
		setIfNotEmpty(q, "domain", opts.Domain)
		setIfNotEmpty(q, "q", opts.Q)
	}
	var out ZooDatasetsResponse
	if err := z.client.doJSON(ctx, http.MethodGet, "/v1/zoo/datasets", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Commons calls GET /v1/zoo/commons.
func (z *ZooService) Commons(ctx context.Context, opts *ZooCommonsOpts) (*ZooCommonsResponse, error) {
	q := url.Values{}
	if opts != nil {
		addScopeQuery(q, opts.Org, opts.IncludePrivate)
		setIfNotEmpty(q, "kind", opts.Kind)
		setIfNotEmpty(q, "scope", opts.Scope)
		setIfNotEmpty(q, "compatible_model", opts.CompatibleModel)
		setIfNotEmpty(q, "q", opts.Q)
	}
	var out ZooCommonsResponse
	if err := z.client.doJSON(ctx, http.MethodGet, "/v1/zoo/commons", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CommonsArtifact calls GET /v1/zoo/commons/:id.
func (z *ZooService) CommonsArtifact(ctx context.Context, id string, opts *ZooScopeOpts) (*CommonsArtifact, error) {
	var out CommonsArtifact
	path := "/v1/zoo/commons/" + url.PathEscape(id)
	if err := z.client.doJSON(ctx, http.MethodGet, path, scopeValues(opts), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MemoryBanks calls GET /v1/zoo/memory-banks.
func (z *ZooService) MemoryBanks(ctx context.Context, opts *ZooMemoryBanksOpts) (*ZooMemoryBanksResponse, error) {
	q := url.Values{}
	if opts != nil {
		addScopeQuery(q, opts.Org, opts.IncludePrivate)
		setIfNotEmpty(q, "kind", opts.Kind)
		setIfNotEmpty(q, "scope", opts.Scope)
		setIfNotEmpty(q, "compatible_model", opts.CompatibleModel)
		setIfNotEmpty(q, "q", opts.Q)
	}
	var out ZooMemoryBanksResponse
	if err := z.client.doJSON(ctx, http.MethodGet, "/v1/zoo/memory-banks", q, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MemoryBank calls GET /v1/zoo/memory-banks/:id.
func (z *ZooService) MemoryBank(ctx context.Context, id string, opts *ZooScopeOpts) (*MemoryBank, error) {
	var out MemoryBank
	path := "/v1/zoo/memory-banks/" + url.PathEscape(id)
	if err := z.client.doJSON(ctx, http.MethodGet, path, scopeValues(opts), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Federated calls GET /v1/zoo/federated.
func (z *ZooService) Federated(ctx context.Context, opts *ZooScopeOpts) (*ZooFederatedResponse, error) {
	var out ZooFederatedResponse
	if err := z.client.doJSON(ctx, http.MethodGet, "/v1/zoo/federated", scopeValues(opts), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Chain calls GET /v1/zoo/chain.
func (z *ZooService) Chain(ctx context.Context) (*ZooChainResponse, error) {
	var out ZooChainResponse
	if err := z.client.doJSON(ctx, http.MethodGet, "/v1/zoo/chain", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Health calls GET /v1/zoo/health.
func (z *ZooService) Health(ctx context.Context) (*ZooHealthResponse, error) {
	var out ZooHealthResponse
	if err := z.client.doJSON(ctx, http.MethodGet, "/v1/zoo/health", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func matchesZooFilter(ev ZooStreamEvent, species, family string) bool {
	if s := strings.TrimSpace(species); s != "" && ev.Species != "" && !strings.EqualFold(ev.Species, s) {
		return false
	}
	if f := strings.TrimSpace(family); f != "" && ev.Family != "" && !strings.EqualFold(ev.Family, f) {
		return false
	}
	return true
}

func (z *ZooService) resolvedOrg(org string) string {
	if s := strings.TrimSpace(org); s != "" {
		return s
	}
	if s := strings.TrimSpace(z.client.org); s != "" {
		return s
	}
	return ZooZAPDefaultOrg
}

// RealtimeConfig returns canonical ZAP v2 endpoints and public/private subjects
// for the configured API base and target organization.
func (z *ZooService) RealtimeConfig(org string) ZooRealtimeConfig {
	base := strings.TrimRight(z.client.baseURL, "/")
	resolved := z.resolvedOrg(org)
	return ZooRealtimeConfig{
		Protocol:   ZooZAPProtocol,
		Endpoint:   base + ZooZAPEndpoint,
		WSEndpoint: toWSBase(base) + ZooZAPWSEndpoint,
		Subjects:   ZooRealtimeSubjectsFor(resolved),
	}
}

// SubscribeReplay replays missed Zoo events from Cursor over binary POST /v1/zap
// (Content-Type: application/x-zap) using ZAP v2 opcode 0x0010 Subscribe.
func (z *ZooService) SubscribeReplay(ctx context.Context, opts *ZooReplayOpts) (*ZooReplayResponse, error) {
	var (
		org            string
		includePrivate bool
		cursor         uint64
		species        string
		family         string
	)
	if opts != nil {
		org = opts.Org
		if opts.IncludePrivate != nil {
			includePrivate = *opts.IncludePrivate
		}
		cursor = opts.Cursor
		species = opts.Species
		family = opts.Family
	}

	cfg := z.RealtimeConfig(org)
	topic := cfg.Subjects.Public
	var capBytes []byte
	if includePrivate {
		topic = cfg.Subjects.Private
		if tok := stripBearerPrefix(z.client.apiKey); tok != "" {
			capBytes = []byte(tok)
		}
	}

	const (
		subID     uint32 = 1
		promiseID uint32 = 1
	)
	reqBody := BuildZAPRequest(
		ZooZAPMethodSubscribe,
		promiseID,
		0,
		capBytes,
		EncodeZAPSubscribe(subID, cursor, topic),
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.Endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", ZooZAPContentType)
	req.Header.Set("Accept", ZooZAPContentType)

	resp, err := z.client.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	reqID := resp.Header.Get("X-Request-Id")
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, decodeAPIError(resp)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	frames, err := ParseZAPFrames(raw)
	if err != nil {
		return nil, err
	}

	out := &ZooReplayResponse{
		SubID: subID,
		Topic: topic,
	}
	for _, frame := range frames {
		if frame.Status < 200 || frame.Status >= 300 {
			return nil, apiErrorFromZAP(frame.Status, frame.Body, reqID)
		}
		if IsZAPEventPush(frame.Body) {
			push, perr := DecodeZAPEventPush(frame.Body)
			if perr != nil {
				return nil, perr
			}
			ev := decodeZooStreamEvent(push)
			if matchesZooFilter(ev, species, family) {
				out.Events = append(out.Events, ev)
			}
			if push.Seq > out.LatestSeq {
				out.LatestSeq = push.Seq
			}
		} else if frame.PromiseID == promiseID && len(frame.Body) >= 13 {
			ack, aerr := DecodeZAPSubscribeAck(frame.Body)
			if aerr != nil {
				return nil, aerr
			}
			out.SubID = ack.SubID
			out.LatestSeq = ack.LatestSeq
		}
	}
	return out, nil
}

// Stream opens a live binary WebSocket ZAP v2 stream to /v1/ws (zero polling).
// Sends 0x0010 Subscribe, delivers decoded 0x0013 EventPush frames on the events
// channel, and sends 0x0012 Ack for each received sequence. Returned channels
// close automatically when the stream ends or ctx is cancelled.
func (z *ZooService) Stream(ctx context.Context, opts *ZooStreamOpts) (<-chan ZooStreamEvent, <-chan error, error) {
	var (
		org            string
		includePrivate bool
		cursor         uint64
		species        string
		family         string
	)
	if opts != nil {
		org = opts.Org
		if opts.IncludePrivate != nil {
			includePrivate = *opts.IncludePrivate
		}
		cursor = opts.Cursor
		species = opts.Species
		family = opts.Family
	}

	cfg := z.RealtimeConfig(org)
	topic := cfg.Subjects.Public
	var capBytes []byte
	if includePrivate {
		topic = cfg.Subjects.Private
		if tok := stripBearerPrefix(z.client.apiKey); tok != "" {
			capBytes = []byte(tok)
		}
	}

	ws, err := dialZapWS(ctx, cfg.WSEndpoint)
	if err != nil {
		return nil, nil, err
	}

	const (
		subID      uint32 = 1
		subPromise uint32 = 1
	)
	subReq := BuildZAPRequest(
		ZooZAPMethodSubscribe,
		subPromise,
		0,
		capBytes,
		EncodeZAPSubscribe(subID, cursor, topic),
	)
	if err := ws.writeBinary(subReq); err != nil {
		_ = ws.close()
		return nil, nil, err
	}

	firstRaw, err := ws.readBinary()
	if err != nil {
		_ = ws.close()
		return nil, nil, err
	}
	ackResp, err := ParseZAPResponse(firstRaw)
	if err != nil {
		_ = ws.close()
		return nil, nil, err
	}
	if ackResp.Status < 200 || ackResp.Status >= 300 {
		_ = ws.close()
		return nil, nil, apiErrorFromZAP(ackResp.Status, ackResp.Body, "")
	}

	events := make(chan ZooStreamEvent, 16)
	errs := make(chan error, 1)
	done := make(chan struct{})

	go func() {
		select {
		case <-ctx.Done():
			_ = ws.close()
		case <-done:
		}
	}()

	go func() {
		defer close(done)
		defer func() { _ = ws.close() }()
		defer close(events)
		defer close(errs)

		var nextPromise uint32 = 2
		for {
			raw, rerr := ws.readBinary()
			if rerr != nil {
				if errors.Is(rerr, io.EOF) || ctx.Err() != nil {
					return
				}
				errs <- rerr
				return
			}
			resp, perr := ParseZAPResponse(raw)
			if perr != nil {
				continue
			}
			if !IsZAPEventPush(resp.Body) {
				continue
			}
			push, derr := DecodeZAPEventPush(resp.Body)
			if derr != nil {
				continue
			}
			ackFrame := BuildZAPRequest(
				ZooZAPMethodAck,
				nextPromise,
				0,
				nil,
				EncodeZAPAck(push.Seq),
			)
			nextPromise++
			_ = ws.writeBinary(ackFrame)

			ev := decodeZooStreamEvent(push)
			if !matchesZooFilter(ev, species, family) {
				continue
			}
			select {
			case events <- ev:
			case <-ctx.Done():
				return
			}
		}
	}()

	return events, errs, nil
}

// DashboardURL returns the canonical browser URL for the Global AI Zoo Dashboard.
func (z *ZooService) DashboardURL() string {
	return z.client.baseURL + "/v1/zoo/dashboard"
}
