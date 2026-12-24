package taskade

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	// Keep this version equal to the release tag.
	pluginVersion  = "0.0.1"
	userAgent      = "steampipe-plugin-taskade/" + pluginVersion
	defaultBaseURL = "https://www.taskade.com/api/v1"

	// maxTaskPageSize is the largest page that GET /projects/{projectId}/tasks allows.
	maxTaskPageSize = 1000

	// After a 429 the API blocks the user for up to 60 seconds and sends
	// Retry-After. The client waits that long, then tries again.
	maxRateLimitRetries = 3
	defaultRetryAfter   = 60 * time.Second
	maxRetryAfter       = 120 * time.Second

	// dailyLimitFeatureID marks a 429 for the daily limit of the Free plan. It
	// lasts until midnight in the time zone of the user, so a retry cannot help.
	dailyLimitFeatureID = "mcp.call.limit.daily"
)

// Client calls the Taskade REST API v1.
// Spec: https://www.taskade.com/api/documentation/v1/json
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
	// sleep waits for d or until ctx ends. Tests replace it.
	sleep func(ctx context.Context, d time.Duration) error
	// onRateLimit, when set, is called before each wait after a 429.
	onRateLimit func(ctx context.Context, path string, wait time.Duration)
}

func NewClient(token string, baseURL string) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Client{
		baseURL:    baseURL,
		token:      token,
		httpClient: &http.Client{Timeout: 60 * time.Second},
		sleep:      sleepContext,
	}
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// retryAfter reads the wait time of a 429 response from Retry-After, then
// RateLimit-Reset (both in seconds).
func retryAfter(h http.Header) time.Duration {
	for _, name := range []string{"Retry-After", "RateLimit-Reset"} {
		if s, err := strconv.Atoi(h.Get(name)); err == nil && s >= 0 {
			wait := time.Duration(s)*time.Second + time.Second
			if wait > maxRetryAfter {
				wait = maxRetryAfter
			}
			return wait
		}
	}
	return defaultRetryAfter
}

// APIError is a response with a status code other than 2xx, or with "ok": false.
type APIError struct {
	Method     string
	Path       string
	StatusCode int
	Code       string
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("taskade api %s %s: HTTP %d %s: %s", e.Method, e.Path, e.StatusCode, e.Code, e.Message)
}

type Workspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Folder struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	WorkspaceID string `json:"-"`
}

type ProjectIcon struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type Project struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Icon        *ProjectIcon `json:"icon"`
	Completed   bool         `json:"completed"`
	FolderID    string       `json:"-"`
	WorkspaceID string       `json:"-"`
}

type Task struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	ParentID  string `json:"parentId"`
	Completed bool   `json:"completed"`
	ProjectID string `json:"-"`
}

type TaskPage struct {
	Items      []*Task `json:"items"`
	HasMore    bool    `json:"hasMore"`
	NextCursor *string `json:"nextCursor"`
}

type errorBody struct {
	OK            *bool  `json:"ok"`
	Message       string `json:"message"`
	Code          string `json:"code"`
	StatusMessage string `json:"statusMessage"`
	FeatureID     string `json:"featureId"`
}

func (c *Client) get(ctx context.Context, path string, query url.Values, out interface{}) error {
	fullURL := c.baseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	for attempt := 0; ; attempt++ {
		status, header, body, err := c.do(ctx, fullURL)
		if err != nil {
			return err
		}
		var envelope errorBody
		_ = json.Unmarshal(body, &envelope)
		if status == http.StatusTooManyRequests && envelope.FeatureID != dailyLimitFeatureID && attempt < maxRateLimitRetries {
			wait := retryAfter(header)
			if c.onRateLimit != nil {
				c.onRateLimit(ctx, path, wait)
			}
			if err := c.sleep(ctx, wait); err != nil {
				return err
			}
			continue
		}

		if status < 200 || status > 299 || (envelope.OK != nil && !*envelope.OK) {
			apiErr := &APIError{
				Method:     http.MethodGet,
				Path:       path,
				StatusCode: status,
				Code:       envelope.Code,
				Message:    envelope.Message,
			}
			if apiErr.Message == "" {
				apiErr.Message = envelope.StatusMessage
			}
			if apiErr.Message == "" {
				apiErr.Message = http.StatusText(status)
			}
			return apiErr
		}

		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("taskade api %s %s: decode response: %w", http.MethodGet, path, err)
		}
		return nil
	}
}

func (c *Client) do(ctx context.Context, fullURL string) (int, http.Header, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return 0, nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return 0, nil, nil, err
	}
	return resp.StatusCode, resp.Header, body, nil
}

// ListWorkspaces calls GET /workspaces.
func (c *Client) ListWorkspaces(ctx context.Context) ([]*Workspace, error) {
	var res struct {
		Items []*Workspace `json:"items"`
	}
	if err := c.get(ctx, "/workspaces", nil, &res); err != nil {
		return nil, err
	}
	return compact(res.Items), nil
}

// ListFolders calls GET /workspaces/{workspaceId}/folders.
// The list includes the "Home" folder, which has the workspace ID.
func (c *Client) ListFolders(ctx context.Context, workspaceID string) ([]*Folder, error) {
	var res struct {
		Items []*Folder `json:"items"`
	}
	if err := c.get(ctx, "/workspaces/"+url.PathEscape(workspaceID)+"/folders", nil, &res); err != nil {
		return nil, err
	}
	folders := compact(res.Items)
	for _, f := range folders {
		f.WorkspaceID = workspaceID
	}
	return folders, nil
}

// ListProjects calls GET /folders/{folderId}/projects.
func (c *Client) ListProjects(ctx context.Context, folderID string) ([]*Project, error) {
	var res struct {
		Items []*Project `json:"items"`
	}
	if err := c.get(ctx, "/folders/"+url.PathEscape(folderID)+"/projects", nil, &res); err != nil {
		return nil, err
	}
	projects := compact(res.Items)
	for _, p := range projects {
		p.FolderID = folderID
	}
	return projects, nil
}

// GetProject calls GET /projects/{projectId}.
func (c *Client) GetProject(ctx context.Context, projectID string) (*Project, error) {
	var res struct {
		Item *Project `json:"item"`
	}
	if err := c.get(ctx, "/projects/"+url.PathEscape(projectID), nil, &res); err != nil {
		return nil, err
	}
	return res.Item, nil
}

// ListTasks calls GET /projects/{projectId}/tasks for one page.
// Pass the NextCursor of the last page as after.
func (c *Client) ListTasks(ctx context.Context, projectID string, limit int64, after string) (*TaskPage, error) {
	query := url.Values{}
	query.Set("limit", strconv.FormatInt(limit, 10))
	if after != "" {
		query.Set("after", after)
	}
	var page TaskPage
	if err := c.get(ctx, "/projects/"+url.PathEscape(projectID)+"/tasks", query, &page); err != nil {
		return nil, err
	}
	page.Items = compact(page.Items)
	for _, t := range page.Items {
		t.ProjectID = projectID
	}
	return &page, nil
}

// GetTask calls GET /projects/{projectId}/tasks/{taskId}.
func (c *Client) GetTask(ctx context.Context, projectID string, taskID string) (*Task, error) {
	var res struct {
		Item *Task `json:"item"`
	}
	path := "/projects/" + url.PathEscape(projectID) + "/tasks/" + url.PathEscape(taskID)
	if err := c.get(ctx, path, nil, &res); err != nil {
		return nil, err
	}
	if res.Item != nil {
		res.Item.ProjectID = projectID
	}
	return res.Item, nil
}

// compact removes nil items. The API marks list items as nullable.
func compact[T any](items []*T) []*T {
	out := make([]*T, 0, len(items))
	for _, item := range items {
		if item != nil {
			out = append(out, item)
		}
	}
	return out
}
