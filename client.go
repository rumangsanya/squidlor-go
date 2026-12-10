// Package squidlor is a Go client for the Squidlor Aggregator API
// (https://api.squidlor.com/aggregator), a public read layer over the
// Squidlor on-chain price oracle contracts.
//
// The API works without a key (anonymous tier: 30 requests/minute per IP).
// A free key from https://build.squidlor.com raises the limit to 300/minute.
//
// Prices are decimal strings end to end. This package never converts a
// price to float64 for you; use the Decimal helpers (math/big) when you
// need arithmetic, and treat a 503 / ErrUnavailable as "unknown right now",
// never as zero.
//
// Live reads are memoised server-side for ~10 seconds, so polling faster
// than every 10-30 seconds only burns rate-limit budget.
package squidlor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultBaseURL is the public Squidlor Aggregator API.
const DefaultBaseURL = "https://api.squidlor.com/aggregator"

// RateLimit is the rate-limit state reported by the most recent response
// (X-RateLimit-* and X-Squidlor-Tier headers).
type RateLimit struct {
	Limit     int
	Remaining int
	Reset     time.Time
	Tier      string
	// KeyUnverified is true when a presented key could not be verified and
	// the request fell back to anonymous limits.
	KeyUnverified bool
}

// Client talks to the Squidlor Aggregator API. It is safe for concurrent use.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	userAgent  string
	maxRetries int
	retryBase  time.Duration

	mu        sync.Mutex
	rateLimit RateLimit
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the API base URL (e.g. for tests or a self-hosted
// deployment).
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") }
}

// WithAPIKey sets the optional Squidlor API key (sq_live_...), sent as a
// Bearer token. Without a key the anonymous tier applies.
func WithAPIKey(key string) Option {
	return func(c *Client) { c.apiKey = key }
}

// WithHTTPClient supplies a custom http.Client (proxies, instrumentation).
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.httpClient = h }
}

// WithTimeout sets a per-request timeout on the default HTTP client.
// Ignored when WithHTTPClient is also used after it.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.httpClient.Timeout = d }
}

// WithMaxRetries sets how many times a retryable failure (429 or 5xx) is
// retried. Default 3. Set 0 to disable retries. Retry-After is honoured.
func WithMaxRetries(n int) Option {
	return func(c *Client) { c.maxRetries = n }
}

// WithUserAgent overrides the User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}

// New creates a Client. With no options it targets the public API keylessly.
func New(opts ...Option) *Client {
	c := &Client{
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		userAgent:  "squidlor-go/0.1.0",
		maxRetries: 3,
		retryBase:  500 * time.Millisecond,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// LastRateLimit returns the rate-limit state from the most recent response.
func (c *Client) LastRateLimit() RateLimit {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.rateLimit
}

func (c *Client) recordRateLimit(h http.Header) {
	rl := RateLimit{Tier: h.Get("X-Squidlor-Tier")}
	rl.Limit, _ = strconv.Atoi(h.Get("X-RateLimit-Limit"))
	rl.Remaining, _ = strconv.Atoi(h.Get("X-RateLimit-Remaining"))
	if reset := h.Get("X-RateLimit-Reset"); reset != "" {
		if secs, err := strconv.ParseInt(reset, 10, 64); err == nil {
			rl.Reset = time.Unix(secs, 0)
		} else if t, err := time.Parse(time.RFC3339, reset); err == nil {
			rl.Reset = t
		}
	}
	rl.KeyUnverified = strings.EqualFold(h.Get("X-Squidlor-Key-Unverified"), "true")
	c.mu.Lock()
	c.rateLimit = rl
	c.mu.Unlock()
}

// get performs a GET with retries and decodes the JSON body into out.
func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	var lastErr error
	for attempt := 0; ; attempt++ {
		err := c.getOnce(ctx, path, query, out)
		if err == nil {
			return nil
		}
		lastErr = err
		apiErr, ok := err.(*APIError)
		if !ok || !apiErr.retryable() || attempt >= c.maxRetries {
			return lastErr
		}
		wait := apiErr.RetryAfter
		if wait <= 0 {
			wait = c.retryBase << attempt // 0.5s, 1s, 2s, ...
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

func (c *Client) getOnce(ctx context.Context, path string, query url.Values, out any) error {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	c.recordRateLimit(resp.Header)

	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp, body)
	}
	if out == nil {
		return nil
	}
	dec := json.NewDecoder(strings.NewReader(string(body)))
	dec.UseNumber()
	if err := dec.Decode(out); err != nil {
		return fmt.Errorf("squidlor: decode %s: %w", path, err)
	}
	return nil
}

func parseAPIError(resp *http.Response, body []byte) *APIError {
	e := &APIError{StatusCode: resp.StatusCode}
	var payload struct {
		Code          string `json:"code"`
		Message       string `json:"message"`
		Error         string `json:"error"`
		RetryAfterSec int    `json:"retryAfterSec"`
		Tier          string `json:"tier"`
	}
	if err := json.Unmarshal(body, &payload); err == nil {
		e.Code = payload.Code
		e.Message = payload.Message
		if e.Message == "" {
			e.Message = payload.Error
		}
		e.Tier = payload.Tier
		if payload.RetryAfterSec > 0 {
			e.RetryAfter = time.Duration(payload.RetryAfterSec) * time.Second
		}
	}
	if e.Message == "" {
		e.Message = strings.TrimSpace(string(body))
		if len(e.Message) > 200 {
			e.Message = e.Message[:200]
		}
	}
	if e.RetryAfter == 0 {
		if ra := resp.Header.Get("Retry-After"); ra != "" {
			if secs, err := strconv.Atoi(ra); err == nil {
				e.RetryAfter = time.Duration(secs) * time.Second
			} else if t, err := http.ParseTime(ra); err == nil {
				e.RetryAfter = time.Until(t)
			}
		}
	}
	return e
}

// pairPath normalises a pair for use in a URL path: "BTC/USD" and "BTC_USD"
// are both accepted; the API wants the underscore form.
func pairPath(pair string) string {
	return url.PathEscape(strings.ReplaceAll(strings.TrimSpace(pair), "/", "_"))
}

func chainPath(chain string) string {
	return url.PathEscape(strings.TrimSpace(chain))
}
