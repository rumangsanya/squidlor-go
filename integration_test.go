//go:build integration

package squidlor

import (
	"context"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"
)

// Live tests against the public API (keyless, anonymous tier).
// Run: go test -tags integration -run TestLive -v
// Set SQUIDLOR_API_KEY to use a key; SQUIDLOR_BASE_URL to override the API.

func liveClient() *Client {
	opts := []Option{}
	if k := os.Getenv("SQUIDLOR_API_KEY"); k != "" {
		opts = append(opts, WithAPIKey(k))
	}
	if u := os.Getenv("SQUIDLOR_BASE_URL"); u != "" {
		opts = append(opts, WithBaseURL(u))
	}
	return New(opts...)
}

func TestLiveHealthAndIndex(t *testing.T) {
	c := liveClient()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	h, err := c.Health(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("health: %+v", h)
	info, err := c.ServiceInfo(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("service: %s %s chains=%v", info.Name, info.Version, info.Chains)
}

func TestLiveFeedValue(t *testing.T) {
	c := liveClient()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	v, err := c.GetValue(ctx, "arc", "BTC/USD")
	if err != nil {
		t.Fatal(err)
	}
	if v.Value == "" {
		t.Fatalf("empty value: %+v", v)
	}
	d, err := v.Decimal()
	if err != nil || d.Sign() <= 0 {
		t.Fatalf("bad decimal %q: %v", v.Value, err)
	}
	t.Logf("BTC/USD on arc = %s (raw %s, decimals %d, healthy %v)",
		v.Value, v.ValueRaw, v.Decimals, v.HealthyCount)
}

func TestLiveListFeedsAndDetail(t *testing.T) {
	c := liveClient()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	list, err := c.ListFeeds(ctx, "arc")
	if err != nil {
		t.Fatal(err)
	}
	if list.Count == 0 || len(list.Feeds) == 0 {
		t.Fatalf("no feeds: %+v", list)
	}
	t.Logf("arc feeds: %d, first %s median %s", list.Count, list.Feeds[0].Pair, list.Feeds[0].Median)
	detail, err := c.GetFeed(ctx, "arc", "BTC_USD")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("BTC/USD detail: median %s, %d sources, mode %s",
		detail.Median, len(detail.Sources), detail.SelectionMode)
}

func TestLivePricesAndDaily(t *testing.T) {
	c := liveClient()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	tick, err := c.GetPrice(ctx, "BTC")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("realtime BTC raw=%s decimals=%d venues=%d", tick.PriceRaw, tick.Decimals, len(tick.Venues))
	cov, err := c.DailyCoverage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, cl := range cov.Classes {
		t.Logf("daily %s: %d rows, %d symbols, %s..%s",
			cl.AssetClass, cl.Rows, cl.SymbolCount, cl.FirstDay, cl.LastDay)
	}
	series, err := c.DailySeries(ctx, "BTC", &DailySeriesOptions{Class: "crypto", Limit: 3})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("daily BTC series count=%d", series.Count)
}

func TestLiveHistoryAuditProviders(t *testing.T) {
	c := liveClient()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	hist, err := c.GetHistory(ctx, "arc", "BTC_USD", &HistoryOptions{Interval: "1h", Limit: 5})
	if err != nil {
		if errors.Is(err, ErrUnavailable) {
			t.Skipf("history store unavailable: %v", err)
		}
		t.Fatal(err)
	}
	t.Logf("history points: %d", hist.Count)
	ohlc, err := c.GetOHLC(ctx, "arc", "BTC_USD", &HistoryOptions{Interval: "1h", Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("ohlc candles: %d", ohlc.Count)
	audit, err := c.GetAudit(ctx, "arc", "BTC_USD", &HistoryOptions{Limit: 3})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("audit rounds: %d", audit.Count)
	provs, err := c.ListProviders(ctx, "arc")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("providers: %d (rounds scanned %d)", len(provs.Providers), provs.RoundsScanned)
	at, err := c.GetPriceAt(ctx, "arc", "BTC_USD",
		strconv.FormatInt(time.Now().Add(-time.Hour).Unix(), 10))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("price 1h ago: median %s observed %s offset %ds", at.Median, at.ObservedAt, at.OffsetSeconds)
}

func TestLiveStream(t *testing.T) {
	c := liveClient()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	n := 0
	err := c.StreamPrices(ctx, &StreamOptions{Symbols: []string{"BTC"}},
		func(tick PriceTick) error {
			n++
			t.Logf("tick %s raw=%s seq=%d", tick.Symbol, tick.PriceRaw, tick.Seq)
			if n >= 2 {
				cancel()
			}
			return nil
		})
	if n == 0 {
		t.Fatalf("no ticks received, err=%v", err)
	}
}
