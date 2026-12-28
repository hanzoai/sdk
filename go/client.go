// Package hanzo provides a typed, zero-dependency Go client for the Hanzo Cloud
// API, including Hanzo Zoo.
package hanzo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const DefaultBaseURL = "https://api.hanzo.ai"

// Client is the root Hanzo Go SDK client.
type Client struct {
	baseURL    string
	apiKey     string
	org        string
	httpClient *http.Client

	// Zoo manages catalog and research operations with application SSE and native ZAP.
	Zoo *ZooService
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the root API endpoint (default: HANZO_BASE_URL or https://api.hanzo.ai).
func WithBaseURL(raw string) Option {
	return func(c *Client) {
		if trimmed := strings.TrimRight(strings.TrimSpace(raw), "/"); trimmed != "" {
			c.baseURL = trimmed
		}
	}
}

// WithAPIKey sets the Bearer credential sent on API requests.
func WithAPIKey(key string) Option {
	return func(c *Client) {
		c.apiKey = strings.TrimSpace(key)
	}
}

// WithToken is an alias for WithAPIKey for IAM OAuth access tokens.
func WithToken(token string) Option {
	return WithAPIKey(token)
}

// WithOrg sets the default X-Hanzo-Org header on requests.
func WithOrg(org string) Option {
	return func(c *Client) {
		c.org = strings.TrimSpace(org)
	}
}

// WithHTTPClient supplies a custom *http.Client (useful for testing or custom TLS).
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// NewClient constructs a Hanzo Client using environment defaults (HANZO_BASE_URL,
// HANZO_API_KEY, HANZO_ORG_ID) overridden by any explicit Options.
func NewClient(opts ...Option) *Client {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("HANZO_BASE_URL")), "/")
	if base == "" {
		base = DefaultBaseURL
	}
	base = strings.TrimSuffix(base, "/v1")

	c := &Client{
		baseURL:    base,
		apiKey:     strings.TrimSpace(os.Getenv("HANZO_API_KEY")),
		org:        strings.TrimSpace(os.Getenv("HANZO_ORG_ID")),
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	c.Zoo = &ZooService{client: c}
	return c
}

// BaseURL returns the normalized API root URL without trailing slash.
func (c *Client) BaseURL() string {
	return c.baseURL
}

// APIError is returned for non-2xx HTTP responses from the Hanzo API.
type APIError struct {
	Status    int
	Code      string
	Message   string
	RequestID string
}

func (e *APIError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "hanzo: HTTP %d", e.Status)
	if e.Code != "" {
		b.WriteString(" ")
		b.WriteString(e.Code)
	}
	if e.Message != "" {
		b.WriteString(": ")
		b.WriteString(e.Message)
	}
	if e.RequestID != "" {
		fmt.Fprintf(&b, " (request %s)", e.RequestID)
	}
	return b.String()
}

func (c *Client) newRequest(ctx context.Context, method, path string, query url.Values, body any, accept string) (*http.Request, error) {
	for _, part := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		if part == "" || part == "." || part == ".." {
			return nil, fmt.Errorf("hanzo: expected a Zoo identifier")
		}
	}
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("hanzo: marshal request body: %w", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, reader)
	if err != nil {
		return nil, err
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	if c.org != "" {
		req.Header.Set("X-Hanzo-Org", c.org)
	}
	return req, nil
}

func decodeAPIError(resp *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	apiErr := &APIError{
		Status:    resp.StatusCode,
		RequestID: resp.Header.Get("X-Request-Id"),
	}
	var env struct {
		Code    string `json:"code"`
		Error   string `json:"error"`
		Detail  string `json:"detail"`
		Message string `json:"message"`
	}
	if len(raw) > 0 && json.Unmarshal(raw, &env) == nil {
		apiErr.Code = env.Code
		if apiErr.Code == "" {
			apiErr.Code = env.Error
		}
		apiErr.Message = env.Detail
		if apiErr.Message == "" {
			apiErr.Message = env.Message
		}
	}
	if apiErr.Message == "" {
		if trimmed := strings.TrimSpace(string(raw)); trimmed != "" {
			apiErr.Message = trimmed
		} else {
			apiErr.Message = http.StatusText(resp.StatusCode)
		}
	}
	return apiErr
}

// Keep Zoo credentials, project scope and evidence on the configured origin.
func (c *Client) zooHTTP() http.Client {
	hc := *c.httpClient
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	hc.Jar = nil
	return hc
}

func (c *Client) doJSON(ctx context.Context, method, path string, query url.Values, body any, out any) error {
	req, err := c.newRequest(ctx, method, path, query, body, "application/json")
	if err != nil {
		return err
	}
	hc := c.zooHTTP()
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return decodeAPIError(resp)
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	record := bytes.TrimSpace(raw)
	if len(record) < 3 || record[0] != '{' || record[len(record)-1] != '}' || len(bytes.TrimSpace(record[1:len(record)-1])) == 0 {
		return fmt.Errorf("hanzo: expected a Zoo JSON record")
	}
	return json.Unmarshal(record, out)
}
