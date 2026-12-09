package taskade

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

const tokenEnvVar = "TASKADE_API_KEY"

// connect returns a client for the connection. The token is checked once per
// connection: the client is kept in the connection cache after the first call.
func connect(ctx context.Context, d *plugin.QueryData) (*Client, error) {
	cacheKey := "taskade"
	if cached, ok := d.ConnectionCache.Get(ctx, cacheKey); ok {
		return cached.(*Client), nil
	}

	// The config file wins over the environment variable.
	token := os.Getenv(tokenEnvVar)
	config := GetConfig(d.Connection)
	if config.Token != nil {
		token = *config.Token
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("token must be set in the connection config or in the " + tokenEnvVar + " environment variable")
	}

	client := NewClient(token, "")
	client.onRateLimit = func(ctx context.Context, path string, wait time.Duration) {
		plugin.Logger(ctx).Warn("taskade.rateLimit", "path", path, "wait", wait.String())
	}
	if err := d.ConnectionCache.Set(ctx, cacheKey, client); err != nil {
		plugin.Logger(ctx).Warn("taskade.connect", "cache_set_error", err)
	}
	return client, nil
}

func retryConfig() *plugin.RetryConfig {
	// The client itself waits out a 429. This config retries a 5xx error
	// after 2, 4, 8, 16 and 30 seconds.
	return &plugin.RetryConfig{
		ShouldRetryErrorFunc: shouldRetryError,
		MaxAttempts:          5,
		BackoffAlgorithm:     "Exponential",
		RetryInterval:        2000,
		CappedDuration:       30000,
	}
}

func apiStatus(err error) int {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode
	}
	return 0
}

// isRetryableError is true for a server error (5xx). Every call of this
// plugin is a GET, so a retry has no side effect. A 429 is not retried here:
// the client already waited for Retry-After and tried again.
func isRetryableError(err error) bool {
	return apiStatus(err) >= 500
}

func shouldRetryError(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData, err error) bool {
	if isRetryableError(err) {
		plugin.Logger(ctx).Warn("taskade.shouldRetryError", "retry_error", err)
		return true
	}
	return false
}

func isNotFoundError(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData, err error) bool {
	return apiStatus(err) == http.StatusNotFound
}

// isSkippableError is true for a folder or project that the token cannot read
// (403) or that is gone (404). A list over many parents skips such a parent.
func isSkippableError(err error) bool {
	status := apiStatus(err)
	return status == http.StatusForbidden || status == http.StatusNotFound
}

// call runs one API request with the list rate limiter and the retry config.
// List functions call it for each request, so each page is counted and retried
// on its own.
func call[T any](ctx context.Context, d *plugin.QueryData, fn func(context.Context) (T, error)) (T, error) {
	d.WaitForListRateLimit(ctx)
	res, err := plugin.RetryHydrate(ctx, d, nil, func(ctx context.Context, _ *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
		return fn(ctx)
	}, retryConfig())
	if err != nil {
		var zero T
		return zero, err
	}
	return res.(T), nil
}
