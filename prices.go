package squidlor

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// ListPrices returns the latest realtime median for each symbol.
// An empty symbols slice returns every tracked symbol.
func (c *Client) ListPrices(ctx context.Context, symbols []string) (*PriceListResponse, error) {
	q := url.Values{}
	if len(symbols) > 0 {
		q.Set("symbols", strings.Join(symbols, ","))
	}
	var out PriceListResponse
	if err := c.get(ctx, "/v1/prices", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPrice returns the latest realtime median for one symbol,
// with age/staleness information.
func (c *Client) GetPrice(ctx context.Context, symbol string) (*PriceTick, error) {
	var out PriceTick
	path := "/v1/prices/" + url.PathEscape(strings.TrimSpace(symbol))
	if err := c.get(ctx, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// StreamOptions filters the realtime price stream.
type StreamOptions struct {
	Symbols []string
	// Events optionally restricts which SSE event types are delivered
	// (passed through to the API's ?events= parameter).
	Events []string
}

// StreamPrices subscribes to the SSE price stream (GET /v1/prices/stream,
// ~1 tick/second) and calls fn for every tick until ctx is cancelled, the
// server closes the stream, or fn returns an error. The API allows at most
// 5 concurrent streams. Reconnection is the caller's job: call again with
// backoff. Context cancellation returns ctx.Err().
func (c *Client) StreamPrices(ctx context.Context, opts *StreamOptions, fn func(PriceTick) error) error {
	q := url.Values{}
	if opts != nil {
		if len(opts.Symbols) > 0 {
			q.Set("symbols", strings.Join(opts.Symbols, ","))
		}
		if len(opts.Events) > 0 {
			q.Set("events", strings.Join(opts.Events, ","))
		}
	}
	u := c.baseURL + "/v1/prices/stream"
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("User-Agent", c.userAgent)
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	// Streams are long-lived: do not apply the per-request timeout.
	hc := *c.httpClient
	hc.Timeout = 0
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	c.recordRateLimit(resp.Header)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body := make([]byte, 0, 4096)
		buf := make([]byte, 4096)
		for len(body) < 8192 {
			n, rerr := resp.Body.Read(buf)
			body = append(body, buf[:n]...)
			if rerr != nil {
				break
			}
		}
		return parseAPIError(resp, body)
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	var data strings.Builder
	flush := func() error {
		if data.Len() == 0 {
			return nil
		}
		payload := data.String()
		data.Reset()
		var tick PriceTick
		dec := json.NewDecoder(strings.NewReader(payload))
		dec.UseNumber()
		if err := dec.Decode(&tick); err != nil {
			return fmt.Errorf("squidlor: decode stream tick: %w", err)
		}
		if tick.Symbol == "" {
			return nil // heartbeat / non-tick event
		}
		return fn(tick)
	}
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case line == "":
			if err := flush(); err != nil {
				return err
			}
		case strings.HasPrefix(line, ":"):
			// SSE comment / heartbeat
		case strings.HasPrefix(line, "data:"):
			if data.Len() > 0 {
				data.WriteByte('\n')
			}
			data.WriteString(strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		default:
			// event:, id:, retry: — not needed for tick delivery
		}
	}
	if err := scanner.Err(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	if err := flush(); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return nil
}
