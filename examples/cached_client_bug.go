package examples

import "context"

// APIClient is built once at startup and cached in a package-level var so
// every later call reuses the same instance — a normal, common pattern for
// an HTTP client wrapper. The bug: it also stores the context.Context that
// was live when it was constructed.
type APIClient struct {
	baseURL string
	ctx     context.Context // BUG: outlives every individual request
}

// apiClient is the process-wide singleton, built once in Init and reused
// for the lifetime of the process.
var apiClient *APIClient

// Init is called exactly once at process startup.
func Init(ctx context.Context, baseURL string) {
	apiClient = &APIClient{baseURL: baseURL, ctx: ctx}
}

// FetchOrder derives a per-call context from the client's stored context —
// but that stored context belongs to whatever request/goroutine called
// Init, which may have already returned or been canceled long ago. Every
// "per request" cancellation/deadline/value here is actually inherited
// from that first startup context, not from the caller of FetchOrder.
func (c *APIClient) FetchOrder(orderID string) (string, error) {
	reqCtx, cancel := context.WithCancel(c.ctx)
	defer cancel()
	<-reqCtx.Done()
	return "", reqCtx.Err()
}
