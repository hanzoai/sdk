package hanzo

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ZooService manages the Hanzo Zoo research workspace and its public projections.
// Generation leases fence project updates. Release audits are independent evidence.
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
	q := scopeValues(opts)
	if err := z.client.doJSON(ctx, http.MethodGet, path, q, nil, &out); err != nil {
		return nil, err
	}
	if err := checkZooRuns(out.RecentRuns, out.Visibility, zooVisibility(q)); err != nil {
		return nil, err
	}
	return &out, nil
}

// Generation calls GET /v1/zoo/families/:family/generations/:gen.
func (z *ZooService) Generation(ctx context.Context, family, gen string, opts *ZooScopeOpts) (*ZooGenerationDetailResponse, error) {
	var out ZooGenerationDetailResponse
	path := "/v1/zoo/families/" + url.PathEscape(family) + "/generations/" + url.PathEscape(gen)
	q := scopeValues(opts)
	if opts != nil {
		setIfNotEmpty(q, "track", opts.Track)
	}
	if err := z.client.doJSON(ctx, http.MethodGet, path, q, nil, &out); err != nil {
		return nil, err
	}
	if err := checkZooRuns(out.RecentRuns, out.Visibility, zooVisibility(q)); err != nil {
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
	if err := checkZooRuns(out.RecentRuns, out.Visibility, "private_included"); err != nil {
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
		setIfNotEmpty(q, "tier", opts.Tier)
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
		if opts.ExactModel != nil {
			q.Set("exact_model", strconv.FormatBool(*opts.ExactModel))
		}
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
	if out.Data == nil || out.Total < len(out.Data) {
		return nil, errors.New("hanzo: incomplete Zoo run page")
	}
	if err := checkZooRuns(out.Data, out.Visibility, zooVisibility(q)); err != nil {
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

// Stream opens an event-driven SSE stream to GET /v1/zoo/stream (zero polling).
// Returned channels close automatically when the stream ends or ctx is cancelled.
func (z *ZooService) Stream(ctx context.Context, opts *ZooStreamOpts) (<-chan ZooStreamEvent, <-chan error, error) {
	q := url.Values{}
	if opts != nil {
		addScopeQuery(q, opts.Org, opts.IncludePrivate)
		setIfNotEmpty(q, "species", opts.Species)
		setIfNotEmpty(q, "family", opts.Family)
		setIfNotEmpty(q, "mode", opts.Mode)
	}
	req, err := z.client.newRequest(ctx, http.MethodGet, "/v1/zoo/stream", q, nil, "text/event-stream")
	if err != nil {
		return nil, nil, err
	}
	// Clone client with no overall request timeout so long-lived SSE streams stay open;
	// cancellation is governed purely by ctx.
	streamClient := z.client.zooHTTP()
	streamClient.Timeout = 0

	resp, err := streamClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		return nil, nil, decodeAPIError(resp)
	}

	if !strings.EqualFold(strings.TrimSpace(strings.SplitN(resp.Header.Get("Content-Type"), ";", 2)[0]), "text/event-stream") {
		resp.Body.Close()
		return nil, nil, errors.New("hanzo: expected a Zoo event stream")
	}

	events := make(chan ZooStreamEvent, 16)
	errs := make(chan error, 1)

	go func() {
		defer resp.Body.Close()
		defer close(events)
		defer close(errs)

		if err := readSSE(ctx, resp.Body, events); err != nil && !errors.Is(err, context.Canceled) {
			errs <- err
		}
	}()

	return events, errs, nil
}

// DashboardURL points to the dashboard on this Cloud installation.
func (z *ZooService) DashboardURL() string {
	return z.client.baseURL + "/v1/zoo/dashboard"
}

func readSSE(ctx context.Context, r io.Reader, out chan<- ZooStreamEvent) error {
	br := bufio.NewReader(r)
	var (
		eventName string
		lastID    string
		retry     int
		dataLines []string
	)

	dispatch := func() bool {
		if len(dataLines) == 0 {
			eventName = ""
			return true
		}
		payload := strings.Join(dataLines, "\n")
		evName := eventName
		if evName == "" {
			evName = "message"
		}
		eventName = ""
		dataLines = dataLines[:0]
		if payload == "[DONE]" {
			return false
		}
		ev := ZooStreamEvent{
			ID:    lastID,
			Event: evName,
			Data:  json.RawMessage(payload),
			Retry: retry,
		}
		select {
		case out <- ev:
			return true
		case <-ctx.Done():
			return false
		}
	}

	for {
		line, err := br.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimRight(line, "\r\n")
			if line == "" {
				if !dispatch() {
					return ctx.Err()
				}
			} else if !strings.HasPrefix(line, ":") {
				field, val, hasColon := strings.Cut(line, ":")
				if hasColon && strings.HasPrefix(val, " ") {
					val = val[1:]
				}
				switch field {
				case "event":
					eventName = val
				case "data":
					dataLines = append(dataLines, val)
				case "id":
					if !strings.ContainsRune(val, '\x00') {
						lastID = val
					}
				case "retry":
					if n, parseErr := strconv.Atoi(val); parseErr == nil && n >= 0 {
						retry = n
					}
				}
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				// An incomplete event cannot commit an update.
				return nil
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
	}
}

// Cloud accepts an org-qualified subject and dispatches its canonical topic on
// the org-scoped subscription. Never accept another org or visibility.
func matchesZooTopic(got, want string) bool {
	return got == want || (got == "zoo.public" || got == "zoo.private") && strings.HasSuffix(want, "-"+got)
}

func matchesZooFilter(ev ZooZAPEvent, species, family string) bool {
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
		} else {
			return nil, errors.New("zoo: private stream requires IAM authorization")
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

	hc := z.client.zooHTTP()
	resp, err := hc.Do(req)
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
			if !matchesZooTopic(push.Topic, topic) || push.SubID != subID {
				return nil, errors.New("zoo: unexpected ZAP subscription")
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
			if ack.SubID != subID || out.SubID != 0 {
				return nil, errors.New("zoo: unexpected ZAP acknowledgement")
			}
			out.SubID = ack.SubID
			out.LatestSeq = max(out.LatestSeq, ack.LatestSeq)
		}
	}
	if out.SubID != subID {
		return nil, errors.New("zoo: missing ZAP acknowledgement")
	}
	return out, nil
}

// StreamZAP opens a live binary WebSocket ZAP v2 stream to /v1/ws (zero polling).
// Sends 0x0010 Subscribe, delivers decoded 0x0013 EventPush frames on the events
// channel, and sends 0x0012 Ack for each received sequence. Returned channels
// close automatically when the stream ends or ctx is cancelled.
func (z *ZooService) StreamZAP(ctx context.Context, opts *ZooReplayOpts) (<-chan ZooZAPEvent, <-chan error, error) {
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
		} else {
			return nil, nil, errors.New("zoo: private stream requires IAM authorization")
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

	ack, err := DecodeZAPSubscribeAck(ackResp.Body)
	if err != nil || ack.SubID != subID || ackResp.PromiseID != subPromise {
		_ = ws.close()
		return nil, nil, errors.New("zoo: unexpected ZAP acknowledgement")
	}

	events := make(chan ZooZAPEvent, 16)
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
				errs <- perr
				return
			}
			if resp.Status < 200 || resp.Status >= 300 {
				errs <- apiErrorFromZAP(resp.Status, resp.Body, "")
				return
			}
			if !IsZAPEventPush(resp.Body) {
				continue
			}
			push, derr := DecodeZAPEventPush(resp.Body)
			if derr != nil {
				errs <- derr
				return
			}
			if !matchesZooTopic(push.Topic, topic) || push.SubID != subID {
				errs <- errors.New("zoo: unexpected ZAP subscription")
				return
			}
			ackFrame := BuildZAPRequest(
				ZooZAPMethodAck,
				nextPromise,
				0,
				nil,
				EncodeZAPAck(push.Seq),
			)
			nextPromise++
			if err := ws.writeBinary(ackFrame); err != nil {
				if ctx.Err() == nil {
					errs <- err
				}
				return
			}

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
