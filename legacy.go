package squidlor

import (
	"context"
	"net/url"
	"strconv"
)

// Legacy routes (/v1/feeds, /v1/randomness, /v1/events with ?chainId=) are
// deprecated by the API in favour of the chain-scoped routes, but remain
// mounted. They are provided here for completeness; new code should use
// the chain-scoped methods. chainID 0 omits the parameter and uses the
// server's configured default chain.

func legacyQuery(chainID int64) url.Values {
	q := url.Values{}
	if chainID != 0 {
		q.Set("chainId", strconv.FormatInt(chainID, 10))
	}
	return q
}

// LegacyListFeeds is GET /v1/feeds?chainId= (deprecated).
func (c *Client) LegacyListFeeds(ctx context.Context, chainID int64) (*FeedListResponse, error) {
	var out FeedListResponse
	if err := c.get(ctx, "/v1/feeds", legacyQuery(chainID), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LegacyGetFeed is GET /v1/feeds/{pair}?chainId= (deprecated).
func (c *Client) LegacyGetFeed(ctx context.Context, pair string, chainID int64) (*FeedDetail, error) {
	var out FeedDetail
	if err := c.get(ctx, "/v1/feeds/"+pairPath(pair), legacyQuery(chainID), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LegacyGetValue is GET /v1/feeds/{pair}/value?chainId= (deprecated).
// Check OK: failures are reported in-band on this surface.
func (c *Client) LegacyGetValue(ctx context.Context, pair string, chainID int64) (*LegacyFeedValue, error) {
	var out LegacyFeedValue
	if err := c.get(ctx, "/v1/feeds/"+pairPath(pair)+"/value", legacyQuery(chainID), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LegacyGetRandomness is GET /v1/randomness?chainId= (deprecated).
func (c *Client) LegacyGetRandomness(ctx context.Context, chainID int64, limit int) (*RandomnessResponse, error) {
	q := legacyQuery(chainID)
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var out RandomnessResponse
	if err := c.get(ctx, "/v1/randomness", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LegacyListEvents is GET /v1/events?chainId= (deprecated).
func (c *Client) LegacyListEvents(ctx context.Context, chainID int64) (*EventsListResponse, error) {
	var out EventsListResponse
	if err := c.get(ctx, "/v1/events", legacyQuery(chainID), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LegacyGetEvent is GET /v1/events/{eventId}?chainId= (deprecated).
func (c *Client) LegacyGetEvent(ctx context.Context, eventID string, chainID int64) (*EventSummary, error) {
	var out EventSummary
	path := "/v1/events/" + url.PathEscape(eventID)
	if err := c.get(ctx, path, legacyQuery(chainID), &out); err != nil {
		return nil, err
	}
	return &out, nil
}
