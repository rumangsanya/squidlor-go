package squidlor

import "context"

// ServiceInfo returns GET / — the API index (chains, auth, limits).
func (c *Client) ServiceInfo(ctx context.Context) (*ServiceInfo, error) {
	var out ServiceInfo
	if err := c.get(ctx, "/", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Health returns GET /health.
func (c *Client) Health(ctx context.Context) (*Health, error) {
	var out Health
	if err := c.get(ctx, "/health", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MeteringHealth returns GET /health/metering.
func (c *Client) MeteringHealth(ctx context.Context) (*MeteringHealth, error) {
	var out MeteringHealth
	if err := c.get(ctx, "/health/metering", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListFeeds returns every feed on a chain with its summary state.
// chain is a slug ("arc") or a numeric chain ID as a string.
func (c *Client) ListFeeds(ctx context.Context, chain string) (*FeedListResponse, error) {
	var out FeedListResponse
	if err := c.get(ctx, "/v1/"+chainPath(chain)+"/feeds", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetFeed returns the full state of one feed, including every source.
// pair may be "BTC/USD" or "BTC_USD".
func (c *Client) GetFeed(ctx context.Context, chain, pair string) (*FeedDetail, error) {
	var out FeedDetail
	path := "/v1/" + chainPath(chain) + "/feeds/" + pairPath(pair)
	if err := c.get(ctx, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetValue returns just the current aggregate value of a feed.
// If the aggregate cannot be read the API returns 503 and this returns an
// error matching ErrUnavailable — never a zero value.
func (c *Client) GetValue(ctx context.Context, chain, pair string) (*FeedValue, error) {
	var out FeedValue
	path := "/v1/" + chainPath(chain) + "/feeds/" + pairPath(pair) + "/value"
	if err := c.get(ctx, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetConstituents returns the off-chain quote legs behind an equity feed.
func (c *Client) GetConstituents(ctx context.Context, chain, pair string) (*ConstituentsResponse, error) {
	var out ConstituentsResponse
	path := "/v1/" + chainPath(chain) + "/feeds/" + pairPath(pair) + "/constituents"
	if err := c.get(ctx, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
