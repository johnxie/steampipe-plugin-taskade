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

// tokenEnvVars are read in this order. The Taskade MCP server uses
// TASKADE_API_KEY. The Taskade CLI and GitHub Action use TASKADE_TOKEN.
var tokenEnvVars = []string{"TASKADE_API_KEY", "TASKADE_TOKEN"}

// connect returns a client for one hydrate call. Call it before you read the
// quals: it returns an error for a qual that still holds a list.
func connect(ctx context.Context, d *plugin.QueryData) (*queryClient, error) {
	if err := checkListQuals(d.EqualsQuals); err != nil {
		return nil, err
	}
	client, err := connectionClient(ctx, d)
	if err != nil {
		return nil, err
	}
	// The SDK waits for the rate limiter once before it calls a get function.
	return &queryClient{client: client, d: d, paid: d.FetchType == "get"}, nil
}

// checkListQuals finds the queries that the SDK cannot split. For one IN list
// it calls the hydrate function for each value. With an IN list on two key
// columns it passes both lists on.
func checkListQuals(quals plugin.KeyColumnEqualsQualMap) error {
	for _, qual := range quals {
		if qual.GetListValue() != nil {
			return errors.New("an IN list works on one key column at a time: use = for the other key columns")
		}
	}
	return nil
}

// connectionClient returns the client of the connection. The token is checked
// once per connection: the client stays in the connection cache.
func connectionClient(ctx context.Context, d *plugin.QueryData) (*Client, error) {
	cacheKey := "taskade"
	if cached, ok := d.ConnectionCache.Get(ctx, cacheKey); ok {
		return cached.(*Client), nil
	}

	token := resolveToken(GetConfig(d.Connection))
	if token == "" {
		return nil, errors.New("token must be set in the connection config or in the " + strings.Join(tokenEnvVars, " or ") + " environment variable")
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

// resolveToken returns the token of the config file, or the first environment
// variable that is set.
func resolveToken(config taskadeConfig) string {
	if config.Token != nil {
		return strings.TrimSpace(*config.Token)
	}
	for _, name := range tokenEnvVars {
		if token := strings.TrimSpace(os.Getenv(name)); token != "" {
			return token
		}
	}
	return ""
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

// isSkippableError is true for a workspace or folder that the token cannot read
// (403) or that is gone (404). It has no rows.
func isSkippableError(err error) bool {
	status := apiStatus(err)
	return status == http.StatusForbidden || status == http.StatusNotFound
}

// queryClient sends the requests of one hydrate call. Each request takes one
// token of the rate limiter and has its own retries, so no list or get config
// of this plugin sets a RetryConfig: a second retry around the first one
// multiplies the requests.
type queryClient struct {
	client *Client
	d      *plugin.QueryData
	// paid is true while the wait of the SDK still covers the next request.
	paid bool
}

func (q *queryClient) ListWorkspaces(ctx context.Context) ([]*Workspace, error) {
	return call(ctx, q, q.client.ListWorkspaces)
}

func (q *queryClient) ListFolders(ctx context.Context, workspaceID string) ([]*Folder, error) {
	return call(ctx, q, func(ctx context.Context) ([]*Folder, error) {
		return q.client.ListFolders(ctx, workspaceID)
	})
}

func (q *queryClient) ListProjects(ctx context.Context, folderID string) ([]*Project, error) {
	return call(ctx, q, func(ctx context.Context) ([]*Project, error) {
		return q.client.ListProjects(ctx, folderID)
	})
}

func (q *queryClient) GetProject(ctx context.Context, projectID string) (*Project, error) {
	return call(ctx, q, func(ctx context.Context) (*Project, error) {
		return q.client.GetProject(ctx, projectID)
	})
}

func (q *queryClient) ListTasks(ctx context.Context, projectID string, limit int64, after string) (*TaskPage, error) {
	return call(ctx, q, func(ctx context.Context) (*TaskPage, error) {
		return q.client.ListTasks(ctx, projectID, limit, after)
	})
}

func (q *queryClient) GetTask(ctx context.Context, projectID string, taskID string) (*Task, error) {
	return call(ctx, q, func(ctx context.Context) (*Task, error) {
		return q.client.GetTask(ctx, projectID, taskID)
	})
}

// call runs one API request with the rate limiter and the retry config.
func call[T any](ctx context.Context, q *queryClient, fn func(context.Context) (T, error)) (T, error) {
	if q.paid {
		q.paid = false
	} else {
		q.d.WaitForListRateLimit(ctx)
	}
	res, err := plugin.RetryHydrate(ctx, q.d, nil, func(ctx context.Context, _ *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
		return fn(ctx)
	}, retryConfig())
	if err != nil {
		plugin.Logger(ctx).Warn("taskade.call", "api_error", err)
		var zero T
		return zero, err
	}
	return res.(T), nil
}
