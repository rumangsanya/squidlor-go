package squidlor

import (
	"context"
	"net/url"
	"strconv"
	"strings"
)

// DailyCoverage returns what the daily price store holds, per asset class.
func (c *Client) DailyCoverage(ctx context.Context) (*DailyCoverageResponse, error) {
	var out DailyCoverageResponse
	if err := c.get(ctx, "/v1/daily/coverage", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DailyBoardOptions filters the daily board.
type DailyBoardOptions struct {
	Day     string // YYYY-MM-DD; empty = latest stored day
	Class   string // crypto | equity | onchain
	Chain   string // for onchain rows
	Symbols []string
	Limit   int
}

// DailyBoard returns every stored asset at one UTC day boundary.
func (c *Client) DailyBoard(ctx context.Context, opts *DailyBoardOptions) (*DailyBoardResponse, error) {
	q := url.Values{}
	if opts != nil {
		if opts.Day != "" {
			q.Set("day", opts.Day)
		}
		if opts.Class != "" {
			q.Set("class", opts.Class)
		}
		if opts.Chain != "" {
			q.Set("chain", opts.Chain)
		}
		if len(opts.Symbols) > 0 {
			q.Set("symbols", strings.Join(opts.Symbols, ","))
		}
		if opts.Limit > 0 {
			q.Set("limit", strconv.Itoa(opts.Limit))
		}
	}
	var out DailyBoardResponse
	if err := c.get(ctx, "/v1/daily", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DailySeriesOptions filters a symbol's daily series.
type DailySeriesOptions struct {
	Class string // crypto | equity | onchain
	Chain string
	From  string // YYYY-MM-DD
	To    string // YYYY-MM-DD
	Limit int
}

// DailySeries returns the stored daily series for one symbol.
func (c *Client) DailySeries(ctx context.Context, symbol string, opts *DailySeriesOptions) (*DailySeriesResponse, error) {
	q := url.Values{}
	if opts != nil {
		if opts.Class != "" {
			q.Set("class", opts.Class)
		}
		if opts.Chain != "" {
			q.Set("chain", opts.Chain)
		}
		if opts.From != "" {
			q.Set("from", opts.From)
		}
		if opts.To != "" {
			q.Set("to", opts.To)
		}
		if opts.Limit > 0 {
			q.Set("limit", strconv.Itoa(opts.Limit))
		}
	}
	var out DailySeriesResponse
	path := "/v1/daily/" + url.PathEscape(strings.TrimSpace(symbol))
	if err := c.get(ctx, path, q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DailyPriceAt returns the stored snapshot for one symbol on one day
// (YYYY-MM-DD). class/chain may be empty.
func (c *Client) DailyPriceAt(ctx context.Context, symbol, day, class, chain string) (*DailyPriceResponse, error) {
	q := url.Values{}
	if class != "" {
		q.Set("class", class)
	}
	if chain != "" {
		q.Set("chain", chain)
	}
	var out DailyPriceResponse
	path := "/v1/daily/" + url.PathEscape(strings.TrimSpace(symbol)) + "/" + url.PathEscape(day)
	if err := c.get(ctx, path, q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
