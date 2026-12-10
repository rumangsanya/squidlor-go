package squidlor

import (
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Sentinel errors matched by APIError.Is, so callers can write
// errors.Is(err, squidlor.ErrNotFound) instead of checking status codes.
var (
	ErrNotFound     = errors.New("squidlor: not found")
	ErrRateLimited  = errors.New("squidlor: rate limited")
	ErrUnavailable  = errors.New("squidlor: aggregate unavailable")
	ErrUnauthorized = errors.New("squidlor: invalid API key")
	ErrBadRequest   = errors.New("squidlor: bad request")
)

// APIError is a non-2xx response from the Squidlor Aggregator API.
// The API returns JSON bodies of the form {"code": "...", "message": "..."}
// (code is present on coded errors such as RATE_LIMITED / INVALID_API_KEY /
// INVALID_TIMESTAMP / NO_ANCHORED_OBSERVATION).
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	// RetryAfter is how long the server asked us to wait, from the
	// Retry-After header or the retryAfterSec body field. Zero if absent.
	RetryAfter time.Duration
	// Tier is the caller's rate-limit tier, when the server reported it.
	Tier string
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("squidlor: HTTP %d %s: %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("squidlor: HTTP %d: %s", e.StatusCode, e.Message)
}

// Is maps status codes onto the package sentinel errors.
func (e *APIError) Is(target error) bool {
	switch target {
	case ErrNotFound:
		return e.StatusCode == http.StatusNotFound
	case ErrRateLimited:
		return e.StatusCode == http.StatusTooManyRequests
	case ErrUnavailable:
		return e.StatusCode == http.StatusServiceUnavailable
	case ErrUnauthorized:
		return e.StatusCode == http.StatusUnauthorized || e.StatusCode == http.StatusForbidden
	case ErrBadRequest:
		return e.StatusCode == http.StatusBadRequest
	}
	return false
}

// retryable reports whether the request is worth retrying: rate limits and
// transient server errors. A 503 from /value means the aggregate could not
// be read right now; it is retryable but must never be treated as zero.
func (e *APIError) retryable() bool {
	return e.StatusCode == http.StatusTooManyRequests || e.StatusCode >= 500
}
