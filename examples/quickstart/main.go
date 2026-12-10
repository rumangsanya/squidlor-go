// Quickstart: read live Squidlor feeds without an API key.
//
//	go run ./examples/quickstart
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	squidlor "github.com/rumangsanya/squidlor-go"
)

func main() {
	opts := []squidlor.Option{}
	if k := os.Getenv("SQUIDLOR_API_KEY"); k != "" {
		opts = append(opts, squidlor.WithAPIKey(k))
	}
	c := squidlor.New(opts...)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// One feed value, as an exact decimal string.
	v, err := c.GetValue(ctx, "arc", "BTC/USD")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("BTC/USD on arc: %s (raw %s, %d decimals)\n", v.Value, v.ValueRaw, v.Decimals)

	// Every feed on the chain.
	feeds, err := c.ListFeeds(ctx, "arc")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\n%d feeds on arc (chainId %d):\n", feeds.Count, feeds.ChainID)
	for _, f := range feeds.Feeds {
		fmt.Printf("  %-12s median=%s sources=%d\n", f.Pair, f.Median, f.TotalSources)
	}

	// Realtime median across venues.
	tick, err := c.GetPrice(ctx, "ETH")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nETH realtime: raw=%s decimals=%d venues=%d\n",
		tick.PriceRaw, tick.Decimals, len(tick.Venues))

	rl := c.LastRateLimit()
	fmt.Printf("\nrate limit: tier=%s remaining=%d/%d\n", rl.Tier, rl.Remaining, rl.Limit)
}
