package squidlor

import (
	"context"
	"net/url"
	"strconv"
)

// HistoryOptions filters history/OHLC/audit queries. From/To accept
// ISO-8601 or unix timestamps as strings, per the API. Anonymous and free
// tiers are clamped to a 30-day lookback on history and OHLC.
type HistoryOptions struct {
	From     string
	To       string
	Interval string // 1m | 5m | 15m | 1h | 4h | 1d (history/ohlc)
	Limit    int
	// Audit only:
	Source  string
	Flagged *bool
}

func (o *HistoryOptions) query() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.From != "" {
		q.Set("from", o.From)
	}
	if o.To != "" {
		q.Set("to", o.To)
	}
	if o.Interval != "" {
		q.Set("interval", o.Interval)
	}
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Source != "" {
		q.Set("source", o.Source)
	}
	if o.Flagged != nil {
		q.Set("flagged", strconv.FormatBool(*o.Flagged))
	}
	return q
}

// GetHistory returns the recorded median series for a feed.
// Requires the deployment's history store; 503 (ErrUnavailable) without it.
func (c *Client) GetHistory(ctx context.Context, chain, pair string, opts *HistoryOptions) (*HistoryResponse, error) {
	var out HistoryResponse
	path := "/v1/" + chainPath(chain) + "/feeds/" + pairPath(pair) + "/history"
	if err := c.get(ctx, path, opts.query(), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetOHLC returns OHLC candles for a feed.
func (c *Client) GetOHLC(ctx context.Context, chain, pair string, opts *HistoryOptions) (*OhlcResponse, error) {
	var out OhlcResponse
	path := "/v1/" + chainPath(chain) + "/feeds/" + pairPath(pair) + "/ohlc"
	if err := c.get(ctx, path, opts.query(), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetAudit returns per-source audit rounds (deviation bps, flagged rounds).
func (c *Client) GetAudit(ctx context.Context, chain, pair string, opts *HistoryOptions) (*AuditResponse, error) {
	var out AuditResponse
	path := "/v1/" + chainPath(chain) + "/feeds/" + pairPath(pair) + "/audit"
	if err := c.get(ctx, path, opts.query(), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPriceAt returns the recorded observation nearest to a timestamp
// (unix seconds, unix milliseconds, or ISO-8601 — passed through as given).
func (c *Client) GetPriceAt(ctx context.Context, chain, pair, timestamp string) (*PriceAtResponse, error) {
	var out PriceAtResponse
	q := url.Values{"timestamp": {timestamp}}
	path := "/v1/" + chainPath(chain) + "/feeds/" + pairPath(pair) + "/at"
	if err := c.get(ctx, path, q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPriceProof returns the Merkle proof for an anchored observation near
// a timestamp. Recent periods are not anchored yet and return 404 with
// code NO_ANCHORED_OBSERVATION.
func (c *Client) GetPriceProof(ctx context.Context, chain, pair, timestamp string) (*PriceProofResponse, error) {
	var out PriceProofResponse
	q := url.Values{"timestamp": {timestamp}}
	path := "/v1/" + chainPath(chain) + "/feeds/" + pairPath(pair) + "/at/proof"
	if err := c.get(ctx, path, q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
