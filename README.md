# squidlor-go

Go client for the [Squidlor Aggregator API](https://api.squidlor.com/aggregator) —
a public read layer over the Squidlor on-chain price oracle contracts
(AggregatorV3Interface-compatible feeds, randomness, and event outcomes).

- **Keyless by default.** The API works without a key (anonymous tier:
  30 requests/minute per IP, 30-day history lookback). A free key from
  [build.squidlor.com](https://build.squidlor.com) raises the limit to
  300/minute.
- **Decimal strings end to end.** Prices are never silently converted to
  `float64`. Helpers parse them into exact `math/big.Rat` values.
- **Stdlib only.** No third-party dependencies.
- Typed structs for every endpoint, `context.Context` everywhere, retries
  on 429/5xx that honour `Retry-After`, and sentinel errors
  (`ErrNotFound`, `ErrRateLimited`, `ErrUnavailable`, …).

## Install

```sh
go get github.com/rumangsanya/squidlor-go
```

Requires Go 1.23+.

## Quickstart

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	squidlor "github.com/rumangsanya/squidlor-go"
)

func main() {
	c := squidlor.New() // keyless; or squidlor.WithAPIKey(os.Getenv("SQUIDLOR_API_KEY"))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	v, err := c.GetValue(ctx, "arc", "BTC/USD")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("BTC/USD on arc: %s (raw %s, %d decimals)\n", v.Value, v.ValueRaw, v.Decimals)

	feeds, err := c.ListFeeds(ctx, "arc")
	if err != nil {
		log.Fatal(err)
	}
	for _, f := range feeds.Feeds {
		fmt.Printf("%-12s median=%s sources=%d\n", f.Pair, f.Median, f.TotalSources)
	}
}
```

Runnable examples live in [`examples/`](examples/):

```sh
go run ./examples/quickstart   # feed values, feed list, realtime price
go run ./examples/stream       # SSE realtime ticks for ~10 seconds
```

Both run against the live API with no key. Set `SQUIDLOR_API_KEY` to use one.

## Realtime stream (SSE)

```go
err := c.StreamPrices(ctx, &squidlor.StreamOptions{Symbols: []string{"BTC", "ETH"}},
	func(tick squidlor.PriceTick) error {
		fmt.Println(tick.Symbol, tick.PriceRaw, tick.Decimals)
		return nil
	})
```

~1 tick/second, at most 5 concurrent streams per the API. Cancelling the
context stops the stream and returns `ctx.Err()`. Reconnection is the
caller's job — call again with backoff.

## Errors

Non-2xx responses return `*squidlor.APIError` (status, code, message,
retry-after, tier) and match sentinel errors with `errors.Is`:

```go
v, err := c.GetValue(ctx, "arc", "BTC/USD")
if errors.Is(err, squidlor.ErrUnavailable) {
	// 503: the aggregate could not be read right now.
	// Treat as "unknown", never as zero.
}
```

## Endpoint coverage

| API endpoint | Method |
|---|---|
| `GET /` | `ServiceInfo` |
| `GET /health` | `Health` |
| `GET /health/metering` | `MeteringHealth` |
| `GET /v1/{chain}/feeds` | `ListFeeds` |
| `GET /v1/{chain}/feeds/{pair}` | `GetFeed` |
| `GET /v1/{chain}/feeds/{pair}/value` | `GetValue` |
| `GET /v1/{chain}/feeds/{pair}/constituents` | `GetConstituents` |
| `GET /v1/{chain}/feeds/{pair}/history` | `GetHistory` |
| `GET /v1/{chain}/feeds/{pair}/ohlc` | `GetOHLC` |
| `GET /v1/{chain}/feeds/{pair}/audit` | `GetAudit` |
| `GET /v1/{chain}/feeds/{pair}/at` | `GetPriceAt` |
| `GET /v1/{chain}/feeds/{pair}/at/proof` | `GetPriceProof` |
| `GET /v1/{chain}/providers` | `ListProviders` |
| `GET /v1/{chain}/providers/{provider}` | `GetProvider` |
| `GET /v1/{chain}/randomness` | `GetRandomness` |
| `GET /v1/{chain}/events` | `ListEvents` |
| `GET /v1/{chain}/events/{eventId}` | `GetEvent` |
| `GET /v1/prices` | `ListPrices` |
| `GET /v1/prices/{symbol}` | `GetPrice` |
| `GET /v1/prices/stream` (SSE) | `StreamPrices` |
| `GET /v1/daily/coverage` | `DailyCoverage` |
| `GET /v1/daily` | `DailyBoard` |
| `GET /v1/daily/{symbol}` | `DailySeries` |
| `GET /v1/daily/{symbol}/{day}` | `DailyPriceAt` |
| `GET /v1/feeds`, `/v1/feeds/{pair}`, `/v1/feeds/{pair}/value` (legacy) | `LegacyListFeeds`, `LegacyGetFeed`, `LegacyGetValue` |
| `GET /v1/randomness`, `/v1/events`, `/v1/events/{eventId}` (legacy) | `LegacyGetRandomness`, `LegacyListEvents`, `LegacyGetEvent` |

Chains are addressed by slug (`"arc"`) or numeric chain ID as a string.
Pairs accept `"BTC/USD"` or `"BTC_USD"`.

## Notes

- **Polling:** live reads are memoised server-side for ~10 seconds. Polling
  faster than every 10–30 seconds only burns rate-limit budget. For
  realtime prices use `StreamPrices`.
- **Rate limits:** anonymous 30/min per IP, free key 300/min. The client
  retries 429/5xx (default 3 retries, `WithMaxRetries`) honouring
  `Retry-After`, and exposes the last seen state via `LastRateLimit()`.
- **History** (`/history`, `/ohlc`, `/audit`) needs the deployment's
  history store and returns 503 without it; anonymous/free lookback is
  clamped to 30 days.
- **Proofs:** `/at/proof` only serves anchored (closed) periods; recent
  observations return 404 `NO_ANCHORED_OBSERVATION`. The proof payload is
  preserved verbatim in `PriceProofResponse.Raw`.
- This is a read API. Do not use HTTP responses as input to on-chain
  logic — read the aggregator contract directly for that.

## Tests

```sh
go test ./...                                        # unit tests (mock server)
go test -tags integration -run TestLive -v .         # live API, keyless
```

## License

MIT — see [LICENSE](LICENSE).
