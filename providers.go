package squidlor

import (
	"context"
	"net/url"
	"strings"
)

// ListProviders returns aggregated provider performance on a chain.
func (c *Client) ListProviders(ctx context.Context, chain string) (*ProvidersResponse, error) {
	var out ProvidersResponse
	if err := c.get(ctx, "/v1/"+chainPath(chain)+"/providers", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetProvider returns one provider's overall and per-pair performance.
func (c *Client) GetProvider(ctx context.Context, chain, provider string) (*ProviderResponse, error) {
	var out ProviderResponse
	path := "/v1/" + chainPath(chain) + "/providers/" + url.PathEscape(strings.TrimSpace(provider))
	if err := c.get(ctx, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
