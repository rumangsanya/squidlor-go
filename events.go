package squidlor

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// GetRandomness returns the randomness contract state and recent requests.
// limit <= 0 uses the server default.
func (c *Client) GetRandomness(ctx context.Context, chain string, limit int) (*RandomnessResponse, error) {
	var out RandomnessResponse
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if err := c.get(ctx, "/v1/"+chainPath(chain)+"/randomness", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListEvents returns registered events and their aggregated outcomes.
func (c *Client) ListEvents(ctx context.Context, chain string) (*EventsListResponse, error) {
	var out EventsListResponse
	if err := c.get(ctx, "/v1/"+chainPath(chain)+"/events", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetEvent returns one event by ID.
func (c *Client) GetEvent(ctx context.Context, chain, eventID string) (*EventSummary, error) {
	if strings.TrimSpace(eventID) == "" {
		return nil, fmt.Errorf("squidlor: eventID is required")
	}
	var out EventSummary
	path := "/v1/" + chainPath(chain) + "/events/" + url.PathEscape(eventID)
	if err := c.get(ctx, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
