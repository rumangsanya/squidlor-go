// Stream: subscribe to realtime price ticks over SSE for ~10 seconds.
//
//	go run ./examples/stream
package main

import (
	"context"
	"errors"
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
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := c.StreamPrices(ctx, &squidlor.StreamOptions{Symbols: []string{"BTC", "ETH"}},
		func(tick squidlor.PriceTick) error {
			fmt.Printf("%s raw=%s decimals=%d seq=%d venues=%d\n",
				tick.Symbol, tick.PriceRaw, tick.Decimals, tick.Seq, len(tick.Venues))
			return nil
		})
	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		log.Fatal(err)
	}
}
