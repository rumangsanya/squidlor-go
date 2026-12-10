package squidlor

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New(WithBaseURL(srv.URL), WithMaxRetries(0))
}

func TestGetValue(t *testing.T) {
	var gotPath, gotAuth string
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("X-RateLimit-Limit", "30")
		w.Header().Set("X-RateLimit-Remaining", "29")
		w.Header().Set("X-Squidlor-Tier", "anon")
		fmt.Fprint(w, `{"pair":"BTC/USD","chainId":5042,"value":"48459.3","valueRaw":"4845930000000","decimals":8,"healthyCount":1,"updatedAt":1796900000}`)
	})
	c.apiKey = "sq_live_test"
	v, err := c.GetValue(context.Background(), "arc", "BTC/USD")
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/v1/arc/feeds/BTC_USD/value" {
		t.Errorf("path = %s", gotPath)
	}
	if gotAuth != "Bearer sq_live_test" {
		t.Errorf("auth = %q", gotAuth)
	}
	if v.Value != "48459.3" || v.Decimals != 8 {
		t.Errorf("value = %+v", v)
	}
	d, err := v.Decimal()
	if err != nil || d.FloatString(1) != "48459.3" {
		t.Errorf("decimal = %v, %v", d, err)
	}
	rl := c.LastRateLimit()
	if rl.Limit != 30 || rl.Remaining != 29 || rl.Tier != "anon" {
		t.Errorf("rate limit = %+v", rl)
	}
}

func TestErrorMapping(t *testing.T) {
	cases := []struct {
		status int
		body   string
		target error
	}{
		{404, `{"message":"feed not found"}`, ErrNotFound},
		{429, `{"code":"RATE_LIMITED","message":"slow down","retryAfterSec":7,"tier":"anon"}`, ErrRateLimited},
		{503, `{"pair":"BTC/USD","chainId":5042,"error":"aggregate unavailable"}`, ErrUnavailable},
		{401, `{"code":"INVALID_API_KEY","message":"bad key"}`, ErrUnauthorized},
		{400, `{"code":"INVALID_TIMESTAMP","message":"timestamp is required"}`, ErrBadRequest},
	}
	for _, tc := range cases {
		c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			fmt.Fprint(w, tc.body)
		})
		_, err := c.GetValue(context.Background(), "arc", "BTC_USD")
		if !errors.Is(err, tc.target) {
			t.Errorf("status %d: err = %v, want %v", tc.status, err, tc.target)
		}
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status {
			t.Errorf("status %d: apiErr = %+v", tc.status, apiErr)
		}
	}
}

func TestRetryHonoursRetryAfter(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(429)
			fmt.Fprint(w, `{"code":"RATE_LIMITED","message":"slow down","retryAfterSec":1,"tier":"anon"}`)
			return
		}
		fmt.Fprint(w, `{"status":"ok","service":"aggregator","env":"test"}`)
	}))
	defer srv.Close()
	c := New(WithBaseURL(srv.URL), WithMaxRetries(2))
	start := time.Now()
	h, err := c.Health(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if h.Status != "ok" || calls.Load() != 2 {
		t.Errorf("health = %+v calls = %d", h, calls.Load())
	}
	if elapsed := time.Since(start); elapsed < time.Second {
		t.Errorf("retry did not wait for Retry-After: %v", elapsed)
	}
}

func TestNoRetryOn404(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(404)
		fmt.Fprint(w, `{"message":"nope"}`)
	}))
	defer srv.Close()
	c := New(WithBaseURL(srv.URL), WithMaxRetries(3))
	_, err := c.GetFeed(context.Background(), "arc", "NOPE_USD")
	if !errors.Is(err, ErrNotFound) || calls.Load() != 1 {
		t.Errorf("err = %v calls = %d", err, calls.Load())
	}
}

func TestEndpointsDecode(t *testing.T) {
	responses := map[string]string{
		"/":                                   `{"name":"Squidlor Aggregator API","version":"1.0.0","endpoints":{},"chains":["arc"],"auth":{"required":false,"note":"n","header":"Authorization","queryParam":"apiKey","getKey":"u","limits":{"anonymous":"30/min","free":"300/min","pro":"3000/min","institutional":"unlimited"}},"openapi":"/openapi.json"}`,
		"/health/metering":                    `{"status":"ok","configured":{"keyAuth":true,"rateLimit":true,"usage":true},"keyCache":{"size":1,"hits":2,"misses":0,"lookupFailures":0,"hitRate":1},"rateLimiter":{"configured":true,"healthy":true,"degradedRequests":0},"usage":{"pending":0,"flushed":5,"flushErrors":0},"mongo":"connected"}`,
		"/v1/arc/feeds":                       `{"chainId":5042,"count":1,"feeds":[{"chainId":5042,"pair":"BTC/USD","aggregator":"0xabc","description":"BTC / USD","median":"48459.3","healthyCount":1,"totalSources":1,"freshestUpdatedAt":1796900000}],"cachedAt":"2026-12-10T13:00:00Z"}`,
		"/v1/arc/feeds/BTC_USD":               `{"chainId":5042,"pair":"BTC/USD","aggregator":"0xabc","description":"BTC / USD","decimals":8,"owner":"0xdef","selectionMode":"MEDIAN","minHealthySources":1,"defaultMaxStaleness":3600,"latestRoundId":"42","median":"48459.3","medianRaw":"4845930000000","healthyCount":1,"sources":[{"index":0,"adapter":"0x123","name":"squidlor:BTC/USD","enabled":true,"maxStaleness":3600,"price":"48459.3","priceRaw":"4845930000000","updatedAt":1796900000,"isStale":false}],"cachedAt":"2026-12-10T13:00:00Z"}`,
		"/v1/arc/feeds/AAPL_USD/constituents": `{"chainId":5042,"pair":"AAPL/USD","onChainSquidlor":null,"symbol":"AAPL","liveOffChainMedian":250.5,"contributors":["yahoo"],"sources":[{"name":"yahoo","price":250.5}],"warning":"w","asOf":"2026-12-10T13:00:00Z"}`,
		"/v1/arc/feeds/BTC_USD/history":       `{"chainId":5042,"pair":"BTC/USD","interval":"1h","count":1,"points":[{"ts":"2026-12-10T12:00:00Z","median":"48400.1","medianNum":48400.1,"healthyCount":1}]}`,
		"/v1/arc/feeds/BTC_USD/ohlc":          `{"chainId":5042,"pair":"BTC/USD","interval":"1h","count":1,"candles":[{"t":"2026-12-10T12:00:00Z","open":48400,"high":48500,"low":48300,"close":48459.3,"samples":12}]}`,
		"/v1/arc/feeds/BTC_USD/audit":         `{"chainId":5042,"pair":"BTC/USD","count":1,"rounds":[{"chainId":5042,"pair":"BTC/USD","ts":"2026-12-10T12:00:00Z","decimals":8,"selectionMode":"MEDIAN","median":"48459.3","flagged":false,"sources":[{"index":0,"adapter":"0x123","name":"s","enabled":true,"price":"48459.3","isStale":false,"deviationBps":0}]}]}`,
		"/v1/arc/feeds/BTC_USD/at":            `{"chainId":5042,"pair":"BTC/USD","requestedAt":"2026-12-10T12:40:56Z","observedAt":"2026-12-10T12:40:42Z","offsetSeconds":-14,"median":"48209.2","decimals":8,"healthyCount":1,"flagged":false,"sources":[{"name":"s","price":"48209.2","isStale":false,"deviationBps":0}],"toleranceSeconds":3600,"note":"nearest"}`,
		"/v1/arc/providers":                   `{"chainId":5042,"window":{"from":"2026-11-10T00:00:00Z","to":"2026-12-10T00:00:00Z","days":30},"roundsScanned":200000,"truncated":true,"providers":[{"name":"squidlor:BTC/USD","provider":"squidlor","kind":"oracle","pairs":["BTC/USD"],"samples":28571,"freshRate":1,"staleRate":0,"errorRate":0,"deviation":{"median":0,"p95":0,"max":70},"worst":{"bps":70,"ts":"2026-12-03T09:13:04Z","pair":"BTC/USD","median":56201.9,"price":55809.1},"outlierRate":null,"outlierEligibleSamples":0,"errors":[]}]}`,
		"/v1/arc/providers/squidlor":          `{"chainId":5042,"provider":"squidlor","window":{"from":"2026-11-10T00:00:00Z","to":"2026-12-10T00:00:00Z","days":30},"overall":{"name":"squidlor","provider":"squidlor","kind":"oracle","pairs":["BTC/USD"],"samples":10,"freshRate":1,"staleRate":0,"errorRate":0,"deviation":{"median":0,"p95":null,"max":1},"worst":null,"outlierRate":null,"outlierEligibleSamples":0,"errors":[]},"byPair":[]}`,
		"/v1/arc/randomness":                  `{"chainId":5042,"contract":"0x1","entropy":"0x2","provider":"0x3","owner":"0x4","feeWei":"1000","feeEth":"0.000000000000001","totalRequests":"7","recentRequests":[{"sequenceNumber":"7","requester":"0x5","randomness":"0xabc","randomnessDecimal":"123","requestedAt":1796900000,"fulfilledAt":1796900060,"fulfilled":true}],"cachedAt":"2026-12-10T13:00:00Z"}`,
		"/v1/arc/events":                      `{"chainId":5042,"aggregator":"0x1","resolver":"0x2","mode":"MAJORITY","minHealthy":1,"sourceCount":1,"events":[{"eventId":"ev1","question":"Q?","registeredAt":1796900000,"livenessSeconds":3600,"aggregated":{"outcome":"UNRESOLVED","outcomeCode":0,"resolvedCount":0,"totalEnabled":1},"perSource":[]}],"cachedAt":"2026-12-10T13:00:00Z"}`,
		"/v1/arc/events/ev1":                  `{"eventId":"ev1","question":"Q?","registeredAt":1796900000,"livenessSeconds":3600,"aggregated":{"outcome":"YES","outcomeCode":1,"resolvedCount":1,"totalEnabled":1},"perSource":[],"cachedAt":"2026-12-10T13:00:00Z"}`,
		"/v1/prices":                          `{"count":1,"engineAgeMs":341,"prices":[{"symbol":"BTC","price":48459.3,"priceRaw":"4845930000000","decimals":8,"ts":1796900000000,"seq":9,"venues":{"binance":48460.1}}],"asOf":"2026-12-10T13:00:00Z"}`,
		"/v1/prices/BTC":                      `{"symbol":"BTC","price":48459.3,"priceRaw":"4845930000000","decimals":8,"ts":1796900000000,"seq":9,"venues":{},"ageMs":335,"stale":false,"engineAgeMs":341,"asOf":"2026-12-10T13:00:00Z"}`,
		"/v1/daily/coverage":                  `{"classes":[{"assetClass":"crypto","rows":266640,"symbolCount":211,"firstDay":"2015-07-20","lastDay":"2026-12-10"}],"recentGaps":{"window":"2026-11-10..2026-12-10","missingDays":[]},"snapshotter":{"enabled":true,"scheduled":true,"classes":["crypto"],"equitySymbols":50,"nextRunAt":"2026-12-11T00:00:00Z","lastRun":null},"note":"n"}`,
		"/v1/daily":                           `{"day":"2026-12-10","at":"2026-12-10T00:00:00Z","count":1,"prices":[{"assetClass":"crypto","symbol":"BTC","day":"2026-12-10","price":48459.3,"priceRaw":"4845930000000","decimals":8,"source":"median"}]}`,
		"/v1/daily/BTC":                       `{"symbol":"BTC","assetClass":"crypto","count":1,"from":"2026-12-09","to":"2026-12-10","prices":[{"assetClass":"crypto","symbol":"BTC","day":"2026-12-10","priceRaw":"4845930000000","decimals":8}]}`,
		"/v1/daily/BTC/2026-12-10":            `{"symbol":"BTC","day":"2026-12-10","at":"2026-12-10T00:00:00Z","price":{"assetClass":"crypto","symbol":"BTC","day":"2026-12-10","priceRaw":"4845930000000","decimals":8},"alsoStored":[]}`,
		"/v1/feeds/BTC_USD/value":             `{"pair":"BTC/USD","chainId":5042,"ok":true,"value":"48459.3","valueRaw":"4845930000000","decimals":8,"healthyCount":1,"totalSources":1,"updatedAt":1796900000,"mode":"MEDIAN"}`,
	}
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, ok := responses[r.URL.Path]
		if !ok {
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(404)
			return
		}
		fmt.Fprint(w, body)
	})
	ctx := context.Background()
	checks := []struct {
		name string
		fn   func() error
	}{
		{"ServiceInfo", func() error { _, e := c.ServiceInfo(ctx); return e }},
		{"MeteringHealth", func() error { _, e := c.MeteringHealth(ctx); return e }},
		{"ListFeeds", func() error { _, e := c.ListFeeds(ctx, "arc"); return e }},
		{"GetFeed", func() error { _, e := c.GetFeed(ctx, "arc", "BTC_USD"); return e }},
		{"GetConstituents", func() error { _, e := c.GetConstituents(ctx, "arc", "AAPL_USD"); return e }},
		{"GetHistory", func() error {
			_, e := c.GetHistory(ctx, "arc", "BTC_USD", &HistoryOptions{Interval: "1h", Limit: 5})
			return e
		}},
		{"GetOHLC", func() error { _, e := c.GetOHLC(ctx, "arc", "BTC_USD", &HistoryOptions{Interval: "1h"}); return e }},
		{"GetAudit", func() error {
			f := true
			_, e := c.GetAudit(ctx, "arc", "BTC_USD", &HistoryOptions{Flagged: &f})
			return e
		}},
		{"GetPriceAt", func() error { _, e := c.GetPriceAt(ctx, "arc", "BTC_USD", "1796900000"); return e }},
		{"ListProviders", func() error { _, e := c.ListProviders(ctx, "arc"); return e }},
		{"GetProvider", func() error { _, e := c.GetProvider(ctx, "arc", "squidlor"); return e }},
		{"GetRandomness", func() error { _, e := c.GetRandomness(ctx, "arc", 5); return e }},
		{"ListEvents", func() error { _, e := c.ListEvents(ctx, "arc"); return e }},
		{"GetEvent", func() error { _, e := c.GetEvent(ctx, "arc", "ev1"); return e }},
		{"ListPrices", func() error { _, e := c.ListPrices(ctx, []string{"BTC"}); return e }},
		{"GetPrice", func() error { _, e := c.GetPrice(ctx, "BTC"); return e }},
		{"DailyCoverage", func() error { _, e := c.DailyCoverage(ctx); return e }},
		{"DailyBoard", func() error { _, e := c.DailyBoard(ctx, &DailyBoardOptions{Class: "crypto", Limit: 5}); return e }},
		{"DailySeries", func() error { _, e := c.DailySeries(ctx, "BTC", nil); return e }},
		{"DailyPriceAt", func() error { _, e := c.DailyPriceAt(ctx, "BTC", "2026-12-10", "", ""); return e }},
		{"LegacyGetValue", func() error { _, e := c.LegacyGetValue(ctx, "BTC_USD", 0); return e }},
	}
	for _, ch := range checks {
		if err := ch.fn(); err != nil {
			t.Errorf("%s: %v", ch.name, err)
		}
	}
}

func TestStreamPrices(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/prices/stream" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, ": heartbeat\n\n")
		fmt.Fprint(w, "event: tick\ndata: {\"symbol\":\"BTC\",\"price\":48459.3,\"priceRaw\":\"4845930000000\",\"decimals\":8,\"ts\":1796900000000,\"seq\":1,\"venues\":{}}\n\n")
		fmt.Fprint(w, "data: {\"symbol\":\"ETH\",\"price\":3200.5,\"priceRaw\":\"320050000000\",\"decimals\":8,\"ts\":1796900001000,\"seq\":2,\"venues\":{}}\n\n")
	})
	var got []string
	err := c.StreamPrices(context.Background(), &StreamOptions{Symbols: []string{"BTC", "ETH"}},
		func(tick PriceTick) error {
			got = append(got, tick.Symbol+"="+tick.PriceRaw)
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "BTC=4845930000000,ETH=320050000000" {
		t.Errorf("ticks = %v", got)
	}
}

func TestStreamPricesCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fl := w.(http.Flusher)
		fmt.Fprint(w, "data: {\"symbol\":\"BTC\",\"price\":1,\"priceRaw\":\"100000000\",\"decimals\":8,\"ts\":1,\"seq\":1,\"venues\":{}}\n\n")
		fl.Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()
	c := New(WithBaseURL(srv.URL))
	ctx, cancel := context.WithCancel(context.Background())
	err := c.StreamPrices(ctx, nil, func(tick PriceTick) error {
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

func TestDecimal(t *testing.T) {
	r, err := Decimal("0.00001234")
	if err != nil {
		t.Fatal(err)
	}
	if r.FloatString(8) != "0.00001234" {
		t.Errorf("rat = %s", r.FloatString(8))
	}
	if _, err := Decimal(""); err == nil {
		t.Error("empty decimal should error")
	}
	if _, err := Decimal("not-a-number"); err == nil {
		t.Error("invalid decimal should error")
	}
}
