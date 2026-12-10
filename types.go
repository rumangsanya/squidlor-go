package squidlor

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// Decimal parses a decimal string (the API's price representation) into an
// exact rational. Use this instead of float64 for any price arithmetic.
func Decimal(s string) (*big.Rat, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("squidlor: empty decimal")
	}
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, fmt.Errorf("squidlor: invalid decimal %q", s)
	}
	return r, nil
}

// UnixSeconds is a unix-seconds timestamp as returned for chain-sourced
// times (updatedAt, registeredAt, ...). API-produced times are ISO-8601
// strings and are modelled as time.Time or string where noted.
type UnixSeconds int64

// Time converts to time.Time (UTC). Zero stays the zero Time.
func (u UnixSeconds) Time() time.Time {
	if u == 0 {
		return time.Time{}
	}
	return time.Unix(int64(u), 0).UTC()
}

// --- Service / health ---

// ServiceInfo is GET / — the API index.
type ServiceInfo struct {
	Name      string            `json:"name"`
	Version   string            `json:"version"`
	Endpoints map[string]string `json:"endpoints"`
	Chains    []string          `json:"chains"`
	Auth      struct {
		Required   bool   `json:"required"`
		Note       string `json:"note"`
		Header     string `json:"header"`
		QueryParam string `json:"queryParam"`
		GetKey     string `json:"getKey"`
		Limits     struct {
			Anonymous     string `json:"anonymous"`
			Free          string `json:"free"`
			Pro           string `json:"pro"`
			Institutional string `json:"institutional"`
		} `json:"limits"`
	} `json:"auth"`
	OpenAPI string `json:"openapi"`
}

// Health is GET /health.
type Health struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Env     string `json:"env"`
}

// MeteringHealth is GET /health/metering.
type MeteringHealth struct {
	Status     string `json:"status"`
	Configured struct {
		KeyAuth   bool `json:"keyAuth"`
		RateLimit bool `json:"rateLimit"`
		Usage     bool `json:"usage"`
	} `json:"configured"`
	KeyCache struct {
		Size           int     `json:"size"`
		Hits           int     `json:"hits"`
		Misses         int     `json:"misses"`
		LookupFailures int     `json:"lookupFailures"`
		HitRate        float64 `json:"hitRate"`
	} `json:"keyCache"`
	RateLimiter struct {
		Configured       bool `json:"configured"`
		Healthy          bool `json:"healthy"`
		DegradedRequests int  `json:"degradedRequests"`
	} `json:"rateLimiter"`
	Usage struct {
		Pending     int `json:"pending"`
		Flushed     int `json:"flushed"`
		FlushErrors int `json:"flushErrors"`
	} `json:"usage"`
	Mongo string `json:"mongo"` // "connected" | "disconnected"
}

// --- Feeds ---

// FeedSummary is one entry of the feed list.
type FeedSummary struct {
	ChainID           int64       `json:"chainId"`
	Pair              string      `json:"pair"`
	Aggregator        string      `json:"aggregator"`
	Description       string      `json:"description"`
	Median            string      `json:"median,omitempty"` // decimal string
	HealthyCount      *int        `json:"healthyCount,omitempty"`
	TotalSources      int         `json:"totalSources"`
	FreshestUpdatedAt UnixSeconds `json:"freshestUpdatedAt,omitempty"`
	PeekError         string      `json:"peekError,omitempty"`
}

// MedianDecimal parses Median exactly.
func (f FeedSummary) MedianDecimal() (*big.Rat, error) { return Decimal(f.Median) }

// FeedListResponse is GET /v1/{chain}/feeds (and legacy /v1/feeds).
type FeedListResponse struct {
	ChainID  int64         `json:"chainId"`
	Count    int           `json:"count"`
	Feeds    []FeedSummary `json:"feeds"`
	CachedAt time.Time     `json:"cachedAt"`
}

// SourceEntry is one configured source adapter of a feed.
type SourceEntry struct {
	Index        int         `json:"index"`
	Adapter      string      `json:"adapter"`
	Name         string      `json:"name"`
	Enabled      bool        `json:"enabled"`
	MaxStaleness int64       `json:"maxStaleness"`
	Price        string      `json:"price,omitempty"`    // decimal string
	PriceRaw     string      `json:"priceRaw,omitempty"` // integer string, feed decimals
	UpdatedAt    UnixSeconds `json:"updatedAt,omitempty"`
	IsStale      bool        `json:"isStale"`
	Error        string      `json:"error,omitempty"`
}

// FeedDetail is GET /v1/{chain}/feeds/{pair}: full state plus every source.
type FeedDetail struct {
	ChainID             int64         `json:"chainId"`
	Pair                string        `json:"pair"`
	Aggregator          string        `json:"aggregator"`
	Description         string        `json:"description"`
	Decimals            int           `json:"decimals"`
	Owner               string        `json:"owner"`
	SelectionMode       string        `json:"selectionMode"` // MEDIAN | PRIMARY_WITH_FALLBACK
	MinHealthySources   int           `json:"minHealthySources"`
	DefaultMaxStaleness int64         `json:"defaultMaxStaleness"`
	LatestRoundID       string        `json:"latestRoundId"`
	Median              string        `json:"median,omitempty"`
	MedianRaw           string        `json:"medianRaw,omitempty"`
	FreshestUpdatedAt   UnixSeconds   `json:"freshestUpdatedAt,omitempty"`
	HealthyCount        *int          `json:"healthyCount,omitempty"`
	PeekError           string        `json:"peekError,omitempty"`
	Sources             []SourceEntry `json:"sources"`
	CachedAt            time.Time     `json:"cachedAt"`
}

// MedianDecimal parses Median exactly.
func (f FeedDetail) MedianDecimal() (*big.Rat, error) { return Decimal(f.Median) }

// FeedValue is GET /v1/{chain}/feeds/{pair}/value: just the number.
// A 503 (ErrUnavailable) means the aggregate could not be read; it is
// returned as an error, never as a zero value.
type FeedValue struct {
	Pair         string      `json:"pair"`
	ChainID      int64       `json:"chainId"`
	Value        string      `json:"value,omitempty"`    // decimal string
	ValueRaw     string      `json:"valueRaw,omitempty"` // integer string, feed decimals
	Decimals     int         `json:"decimals"`
	HealthyCount *int        `json:"healthyCount,omitempty"`
	UpdatedAt    UnixSeconds `json:"updatedAt,omitempty"`
}

// Decimal parses Value exactly.
func (v FeedValue) Decimal() (*big.Rat, error) { return Decimal(v.Value) }

// Constituent is one off-chain quote leg of an equity feed.
type Constituent struct {
	Name  string       `json:"name"` // yahoo | nasdaq | finnhub | twelvedata
	Price *json.Number `json:"price,omitempty"`
	Error string       `json:"error,omitempty"`
}

// ConstituentsResponse is GET /v1/{chain}/feeds/{pair}/constituents.
type ConstituentsResponse struct {
	ChainID int64  `json:"chainId"`
	Pair    string `json:"pair"`
	// OnChainSquidlor is the on-chain aggregate for comparison; its shape
	// mirrors FeedValue when present and is null otherwise.
	OnChainSquidlor    *FeedValue    `json:"onChainSquidlor"`
	Symbol             string        `json:"symbol"`
	LiveOffChainMedian *json.Number  `json:"liveOffChainMedian,omitempty"`
	Contributors       []string      `json:"contributors"`
	Sources            []Constituent `json:"sources"`
	Warning            string        `json:"warning"`
	AsOf               time.Time     `json:"asOf"`
}

// --- History / OHLC / audit ---

// HistoryPoint is one recorded median observation (or bucket).
type HistoryPoint struct {
	Bucket       string       `json:"bucket,omitempty"`
	TS           string       `json:"ts"` // ISO-8601
	Median       string       `json:"median,omitempty"`
	MedianNum    *json.Number `json:"medianNum,omitempty"`
	HealthyCount *int         `json:"healthyCount,omitempty"`
}

// HistoryResponse is GET /v1/{chain}/feeds/{pair}/history.
type HistoryResponse struct {
	ChainID  int64          `json:"chainId"`
	Pair     string         `json:"pair"`
	Interval string         `json:"interval"`
	Count    int            `json:"count"`
	Points   []HistoryPoint `json:"points"`
}

// OhlcCandle is one OHLC bucket. Values are JSON numbers in the API; they
// are kept as json.Number so no precision is silently lost to float64.
type OhlcCandle struct {
	T       string      `json:"t"` // ISO-8601 bucket start
	Open    json.Number `json:"open"`
	High    json.Number `json:"high"`
	Low     json.Number `json:"low"`
	Close   json.Number `json:"close"`
	Samples int         `json:"samples"`
}

// OhlcResponse is GET /v1/{chain}/feeds/{pair}/ohlc.
type OhlcResponse struct {
	ChainID  int64        `json:"chainId"`
	Pair     string       `json:"pair"`
	Interval string       `json:"interval"` // 1m | 5m | 15m | 1h | 4h | 1d
	Count    int          `json:"count"`
	Candles  []OhlcCandle `json:"candles"`
}

// SourceSample is one source's reading inside an audit round.
type SourceSample struct {
	Index        int          `json:"index"`
	Adapter      string       `json:"adapter"`
	Name         string       `json:"name"`
	Enabled      bool         `json:"enabled"`
	Price        string       `json:"price,omitempty"`
	PriceNum     *json.Number `json:"priceNum,omitempty"`
	UpdatedAt    UnixSeconds  `json:"updatedAt,omitempty"`
	IsStale      bool         `json:"isStale"`
	DeviationBps *float64     `json:"deviationBps,omitempty"`
	Error        string       `json:"error,omitempty"`
}

// AuditRound is one recorded round with per-source deviation analysis.
type AuditRound struct {
	ChainID            int64          `json:"chainId"`
	Pair               string         `json:"pair"`
	TS                 string         `json:"ts"`
	Decimals           int            `json:"decimals"`
	SelectionMode      string         `json:"selectionMode"`
	Median             string         `json:"median,omitempty"`
	MedianNum          *json.Number   `json:"medianNum,omitempty"`
	MedianRaw          string         `json:"medianRaw,omitempty"`
	HealthyCount       *int           `json:"healthyCount,omitempty"`
	FreshestUpdatedAt  UnixSeconds    `json:"freshestUpdatedAt,omitempty"`
	PeekError          string         `json:"peekError,omitempty"`
	MaxAbsDeviationBps *float64       `json:"maxAbsDeviationBps,omitempty"`
	Flagged            bool           `json:"flagged"`
	FlagReasons        []string       `json:"flagReasons,omitempty"`
	Sources            []SourceSample `json:"sources"`
}

// AuditResponse is GET /v1/{chain}/feeds/{pair}/audit.
type AuditResponse struct {
	ChainID int64        `json:"chainId"`
	Pair    string       `json:"pair"`
	Count   int          `json:"count"`
	Rounds  []AuditRound `json:"rounds"`
}

// PriceAtSource is one source reading inside a PriceAt observation.
type PriceAtSource struct {
	Name         string       `json:"name"`
	Price        string       `json:"price,omitempty"`
	PriceNum     *json.Number `json:"priceNum,omitempty"`
	IsStale      bool         `json:"isStale"`
	DeviationBps *float64     `json:"deviationBps,omitempty"`
}

// PriceAtResponse is GET /v1/{chain}/feeds/{pair}/at?timestamp=...:
// the nearest recorded observation to the requested time.
type PriceAtResponse struct {
	ChainID          int64           `json:"chainId"`
	Pair             string          `json:"pair"`
	RequestedAt      time.Time       `json:"requestedAt"`
	ObservedAt       time.Time       `json:"observedAt"`
	OffsetSeconds    int64           `json:"offsetSeconds"`
	Median           string          `json:"median,omitempty"`
	MedianNum        *json.Number    `json:"medianNum,omitempty"`
	Decimals         int             `json:"decimals"`
	HealthyCount     *int            `json:"healthyCount,omitempty"`
	Flagged          bool            `json:"flagged"`
	Sources          []PriceAtSource `json:"sources"`
	ToleranceSeconds int64           `json:"toleranceSeconds"`
	Note             string          `json:"note,omitempty"`
}

// PriceProofResponse is GET /v1/{chain}/feeds/{pair}/at/proof?timestamp=...:
// a Merkle proof for an anchored observation. Anchoring runs per closed
// period, so recent observations return 404 NO_ANCHORED_OBSERVATION.
// The proof payload is preserved verbatim in Raw.
type PriceProofResponse struct {
	ChainID    int64           `json:"chainId"`
	Pair       string          `json:"pair"`
	ObservedAt string          `json:"observedAt,omitempty"`
	Median     string          `json:"median,omitempty"`
	Proof      json.RawMessage `json:"proof,omitempty"`
	Raw        json.RawMessage `json:"-"`
}

// UnmarshalJSON keeps the full payload in Raw.
func (p *PriceProofResponse) UnmarshalJSON(data []byte) error {
	type alias PriceProofResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*p = PriceProofResponse(a)
	p.Raw = append(p.Raw[:0], data...)
	return nil
}

// --- Realtime prices ---

// PriceTick is one realtime median tick (REST list and SSE stream).
// PriceRaw (integer string at Decimals) and Price (JSON number, kept as
// json.Number) describe the same value; prefer PriceRaw for exactness.
type PriceTick struct {
	Symbol        string                 `json:"symbol"`
	Price         json.Number            `json:"price"`
	PriceRaw      string                 `json:"priceRaw"`
	Decimals      int                    `json:"decimals"`
	TS            int64                  `json:"ts"` // unix milliseconds
	Seq           int64                  `json:"seq"`
	Venues        map[string]json.Number `json:"venues"`
	FreshestAgeMs *int64                 `json:"freshestAgeMs,omitempty"`
	// Present on GET /v1/prices/{symbol} only:
	AgeMs       *int64    `json:"ageMs,omitempty"`
	Stale       *bool     `json:"stale,omitempty"`
	EngineAgeMs *int64    `json:"engineAgeMs,omitempty"`
	AsOf        time.Time `json:"asOf,omitempty"`
}

// PriceListResponse is GET /v1/prices.
type PriceListResponse struct {
	Count       int         `json:"count"`
	EngineAgeMs *int64      `json:"engineAgeMs"`
	Prices      []PriceTick `json:"prices"`
	Note        string      `json:"note,omitempty"`
	AsOf        time.Time   `json:"asOf"`
}

// --- Daily book ---

// DailyPrice is one asset's stored price at a UTC day boundary.
type DailyPrice struct {
	AssetClass       string       `json:"assetClass"` // crypto | equity | onchain
	Symbol           string       `json:"symbol"`
	Quote            string       `json:"quote,omitempty"`
	Day              string       `json:"day"` // YYYY-MM-DD
	At               string       `json:"at,omitempty"`
	ObservedAt       string       `json:"observedAt,omitempty"`
	OffsetMs         *int64       `json:"offsetMs,omitempty"`
	Price            *json.Number `json:"price,omitempty"`
	PriceRaw         string       `json:"priceRaw,omitempty"`
	Decimals         *int         `json:"decimals,omitempty"`
	Source           string       `json:"source,omitempty"`
	Contributors     []string     `json:"contributors,omitempty"`
	ContributorCount *int         `json:"contributorCount,omitempty"`
	ChainID          *int64       `json:"chainId,omitempty"`
	Stale            *bool        `json:"stale,omitempty"`
	Session          string       `json:"session,omitempty"`
	SessionInferred  *bool        `json:"sessionInferred,omitempty"`
	Note             string       `json:"note,omitempty"`
}

// DailyCoverageResponse is GET /v1/daily/coverage.
type DailyCoverageResponse struct {
	Classes []struct {
		AssetClass  string `json:"assetClass"`
		Rows        int64  `json:"rows"`
		SymbolCount int    `json:"symbolCount"`
		FirstDay    string `json:"firstDay"`
		LastDay     string `json:"lastDay"`
	} `json:"classes"`
	RecentGaps struct {
		Window      string   `json:"window"`
		MissingDays []string `json:"missingDays"`
	} `json:"recentGaps"`
	Snapshotter struct {
		Enabled       bool     `json:"enabled"`
		Scheduled     bool     `json:"scheduled"`
		Classes       []string `json:"classes"`
		EquitySymbols int      `json:"equitySymbols"`
		NextRunAt     string   `json:"nextRunAt"`
		LastRun       any      `json:"lastRun"`
	} `json:"snapshotter"`
	Note string `json:"note,omitempty"`
}

// DailyBoardResponse is GET /v1/daily: every stored asset at a boundary.
type DailyBoardResponse struct {
	Day    *string      `json:"day"`
	At     time.Time    `json:"at"`
	Count  int          `json:"count"`
	Prices []DailyPrice `json:"prices"`
}

// DailySeriesResponse is GET /v1/daily/{symbol}.
type DailySeriesResponse struct {
	Symbol     string       `json:"symbol"`
	AssetClass string       `json:"assetClass"`
	Count      int          `json:"count"`
	From       string       `json:"from"`
	To         string       `json:"to"`
	Prices     []DailyPrice `json:"prices"`
}

// DailyPriceResponse is GET /v1/daily/{symbol}/{day}.
type DailyPriceResponse struct {
	Symbol     string       `json:"symbol"`
	Day        string       `json:"day"`
	At         time.Time    `json:"at"`
	Price      DailyPrice   `json:"price"`
	AlsoStored []DailyPrice `json:"alsoStored,omitempty"`
}

// --- Providers ---

// ProviderStats aggregates one provider's recorded performance.
type ProviderStats struct {
	Name      string   `json:"name"`
	Provider  string   `json:"provider"`
	Kind      string   `json:"kind"`
	Pairs     []string `json:"pairs"`
	Samples   int64    `json:"samples"`
	FreshRate float64  `json:"freshRate"`
	StaleRate float64  `json:"staleRate"`
	ErrorRate float64  `json:"errorRate"`
	Deviation struct {
		Median *float64 `json:"median"`
		P95    *float64 `json:"p95"`
		Max    *float64 `json:"max"`
	} `json:"deviation"`
	Worst *struct {
		Bps    float64     `json:"bps"`
		TS     string      `json:"ts"`
		Pair   string      `json:"pair"`
		Median json.Number `json:"median"`
		Price  json.Number `json:"price"`
	} `json:"worst"`
	OutlierRate            *float64 `json:"outlierRate"`
	OutlierEligibleSamples int64    `json:"outlierEligibleSamples"`
	Errors                 []string `json:"errors"`
}

// ProvidersResponse is GET /v1/{chain}/providers.
type ProvidersResponse struct {
	ChainID int64 `json:"chainId"`
	Window  struct {
		From time.Time `json:"from"`
		To   time.Time `json:"to"`
		Days int       `json:"days"`
	} `json:"window"`
	RoundsScanned int64           `json:"roundsScanned"`
	Truncated     bool            `json:"truncated"`
	Providers     []ProviderStats `json:"providers"`
}

// ProviderResponse is GET /v1/{chain}/providers/{provider}.
type ProviderResponse struct {
	ChainID  int64  `json:"chainId"`
	Provider string `json:"provider"`
	Window   struct {
		From time.Time `json:"from"`
		To   time.Time `json:"to"`
		Days int       `json:"days"`
	} `json:"window"`
	Overall ProviderStats   `json:"overall"`
	ByPair  []ProviderStats `json:"byPair"`
}

// --- Randomness ---

// RandomnessRequest is one VRF-style randomness request.
type RandomnessRequest struct {
	SequenceNumber    string      `json:"sequenceNumber"`
	Requester         string      `json:"requester"`
	Randomness        string      `json:"randomness,omitempty"`
	RandomnessDecimal string      `json:"randomnessDecimal,omitempty"`
	RequestedAt       UnixSeconds `json:"requestedAt"`
	FulfilledAt       UnixSeconds `json:"fulfilledAt,omitempty"`
	Fulfilled         bool        `json:"fulfilled"`
}

// RandomnessResponse is GET /v1/{chain}/randomness (and legacy).
type RandomnessResponse struct {
	ChainID        int64               `json:"chainId"`
	Contract       string              `json:"contract"`
	Entropy        string              `json:"entropy"`
	Provider       string              `json:"provider"`
	Owner          string              `json:"owner"`
	FeeWei         string              `json:"feeWei"`
	FeeEth         string              `json:"feeEth"`
	TotalRequests  string              `json:"totalRequests"`
	RecentRequests []RandomnessRequest `json:"recentRequests"`
	CachedAt       time.Time           `json:"cachedAt"`
}

// --- Events ---

// PerSourceOutcome is one resolver source's verdict on an event.
type PerSourceOutcome struct {
	SourceIndex int    `json:"sourceIndex"`
	SourceName  string `json:"sourceName"`
	Outcome     string `json:"outcome"` // UNRESOLVED | YES | NO | INVALID
	OutcomeCode int    `json:"outcomeCode"`
	Resolved    bool   `json:"resolved"`
	ResolvedAt  int64  `json:"resolvedAt"`
	Enabled     bool   `json:"enabled"`
	Adapter     string `json:"adapter"`
}

// EventSummary is one registered event and its aggregated outcome.
type EventSummary struct {
	EventID         string      `json:"eventId"`
	Question        string      `json:"question"`
	RegisteredAt    UnixSeconds `json:"registeredAt"`
	LivenessSeconds int64       `json:"livenessSeconds"`
	Aggregated      struct {
		Outcome       string `json:"outcome"`
		OutcomeCode   int    `json:"outcomeCode"`
		ResolvedCount int    `json:"resolvedCount"`
		TotalEnabled  int    `json:"totalEnabled"`
		Error         string `json:"error,omitempty"`
	} `json:"aggregated"`
	PerSource []PerSourceOutcome `json:"perSource"`
	CachedAt  time.Time          `json:"cachedAt,omitempty"` // detail responses only
	ChainID   int64              `json:"chainId,omitempty"`  // legacy detail only
}

// EventsListResponse is GET /v1/{chain}/events (and legacy).
type EventsListResponse struct {
	ChainID     int64          `json:"chainId"`
	Aggregator  string         `json:"aggregator"`
	Resolver    string         `json:"resolver"`
	Mode        string         `json:"mode"` // MAJORITY | UNANIMOUS | PRIMARY_WITH_FALLBACK
	MinHealthy  int            `json:"minHealthy"`
	SourceCount int            `json:"sourceCount"`
	Events      []EventSummary `json:"events"`
	CachedAt    time.Time      `json:"cachedAt"`
}

// LegacyFeedValue is GET /v1/feeds/{pair}/value (deprecated surface).
// Unlike the chain-scoped route it reports ok=false in-band.
type LegacyFeedValue struct {
	Pair         string      `json:"pair"`
	ChainID      int64       `json:"chainId"`
	OK           bool        `json:"ok"`
	Value        string      `json:"value,omitempty"`
	ValueRaw     string      `json:"valueRaw,omitempty"`
	Decimals     int         `json:"decimals"`
	HealthyCount int         `json:"healthyCount"`
	TotalSources int         `json:"totalSources"`
	UpdatedAt    UnixSeconds `json:"updatedAt,omitempty"`
	Mode         string      `json:"mode,omitempty"`
	Error        string      `json:"error,omitempty"`
}
