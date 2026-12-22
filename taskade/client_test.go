package taskade

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testToken = "tskdp_test_token"

// newTestServer serves fixed JSON bodies by path and records each request.
func newTestServer(t *testing.T, routes map[string]struct {
	status int
	body   string
}) (*Client, *[]*http.Request) {
	t.Helper()
	var requests []*http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Clone(context.Background()))
		route, ok := routes[r.URL.EscapedPath()]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"ok":false,"message":"Not found","code":"NOT_FOUND","statusMessage":"Not Found"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if route.status != 0 {
			w.WriteHeader(route.status)
		}
		_, _ = w.Write([]byte(route.body))
	}))
	t.Cleanup(srv.Close)
	return NewClient(testToken, srv.URL), &requests
}

type route = struct {
	status int
	body   string
}

func TestListWorkspacesSendsTokenAndSkipsNullItems(t *testing.T) {
	client, requests := newTestServer(t, map[string]route{
		"/workspaces": {body: `{"ok":true,"items":[{"id":"w1","name":"Team"},null]}`},
	})

	workspaces, err := client.ListWorkspaces(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(workspaces) != 1 || workspaces[0].ID != "w1" || workspaces[0].Name != "Team" {
		t.Fatalf("unexpected workspaces: %+v", workspaces)
	}
	r := (*requests)[0]
	if got := r.Header.Get("Authorization"); got != "Bearer "+testToken {
		t.Errorf("Authorization header = %q", got)
	}
	if got := r.Header.Get("User-Agent"); got != userAgent {
		t.Errorf("User-Agent header = %q", got)
	}
}

func TestListFoldersSetsWorkspaceID(t *testing.T) {
	client, _ := newTestServer(t, map[string]route{
		"/workspaces/w1/folders": {body: `{"ok":true,"items":[{"id":"w1","name":"Home"},{"id":"f2","name":"Sales"}]}`},
	})

	folders, err := client.ListFolders(context.Background(), "w1")
	if err != nil {
		t.Fatal(err)
	}
	if len(folders) != 2 || folders[0].Name != "Home" || folders[1].WorkspaceID != "w1" {
		t.Fatalf("unexpected folders: %+v", folders)
	}
}

func TestListProjectsDecodesIconAndSetsFolderID(t *testing.T) {
	client, _ := newTestServer(t, map[string]route{
		"/folders/f2/projects": {body: `{"ok":true,"items":[{"id":"p1","name":"Roadmap","icon":{"type":"emoji","value":"🚀"},"completed":true},{"id":"p2","name":"Notes","icon":null,"completed":false}]}`},
	})

	projects, err := client.ListProjects(context.Background(), "f2")
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 2 {
		t.Fatalf("got %d projects", len(projects))
	}
	p1, p2 := projects[0], projects[1]
	if p1.Icon == nil || p1.Icon.Value != "🚀" || !p1.Completed || p1.FolderID != "f2" {
		t.Errorf("unexpected first project: %+v", p1)
	}
	if p2.Icon != nil || p2.Completed {
		t.Errorf("unexpected second project: %+v", p2)
	}
}

func TestListTasksSendsPageParamsAndDecodesCursor(t *testing.T) {
	client, requests := newTestServer(t, map[string]route{
		"/projects/p1/tasks": {body: `{"ok":true,"items":[{"id":"root","text":"Roadmap","completed":false},{"id":"t1","text":"Ship","parentId":"root","completed":true}],"hasMore":true,"nextCursor":"t1"}`},
	})

	page, err := client.ListTasks(context.Background(), "p1", 2, "t0")
	if err != nil {
		t.Fatal(err)
	}
	if !page.HasMore || page.NextCursor == nil || *page.NextCursor != "t1" {
		t.Errorf("unexpected cursor: hasMore=%v next=%v", page.HasMore, page.NextCursor)
	}
	if len(page.Items) != 2 || page.Items[1].ParentID != "root" || !page.Items[1].Completed || page.Items[1].ProjectID != "p1" {
		t.Errorf("unexpected tasks: %+v %+v", page.Items[0], page.Items[1])
	}
	q := (*requests)[0].URL.Query()
	if q.Get("limit") != "2" || q.Get("after") != "t0" {
		t.Errorf("unexpected query: %s", (*requests)[0].URL.RawQuery)
	}
}

func TestListTasksLastPageHasNullCursor(t *testing.T) {
	client, requests := newTestServer(t, map[string]route{
		"/projects/p1/tasks": {body: `{"ok":true,"items":[],"hasMore":false,"nextCursor":null}`},
	})

	page, err := client.ListTasks(context.Background(), "p1", maxTaskPageSize, "")
	if err != nil {
		t.Fatal(err)
	}
	if page.HasMore || page.NextCursor != nil {
		t.Errorf("unexpected cursor: %+v", page)
	}
	if (*requests)[0].URL.Query().Has("after") {
		t.Error("the first page must not send after")
	}
}

func TestGetTaskEscapesPathAndSetsProjectID(t *testing.T) {
	client, requests := newTestServer(t, map[string]route{
		"/projects/p%2F1/tasks/t%201": {body: `{"ok":true,"item":{"id":"t 1","text":"x","completed":false}}`},
	})

	task, err := client.GetTask(context.Background(), "p/1", "t 1")
	if err != nil {
		t.Fatal(err)
	}
	if task.ProjectID != "p/1" || task.ID != "t 1" {
		t.Errorf("unexpected task: %+v", task)
	}
	if got := (*requests)[0].URL.EscapedPath(); got != "/projects/p%2F1/tasks/t%201" {
		t.Errorf("path = %q", got)
	}
}

func TestAPIErrorCarriesStatusCodeAndMessage(t *testing.T) {
	client, _ := newTestServer(t, map[string]route{
		"/projects/missing": {status: 404, body: `{"ok":false,"message":"Document not found","code":"NOT_FOUND","statusMessage":"Not Found"}`},
	})

	_, err := client.GetProject(context.Background(), "missing")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}
	if apiErr.StatusCode != 404 || apiErr.Code != "NOT_FOUND" || apiErr.Message != "Document not found" {
		t.Errorf("unexpected error: %+v", apiErr)
	}
	if strings.Contains(err.Error(), testToken) {
		t.Error("the error text must not hold the token")
	}
	if !isNotFoundError(context.Background(), nil, nil, err) {
		t.Error("404 must be a not found error")
	}
}

func TestOKFalseIsAnError(t *testing.T) {
	client, _ := newTestServer(t, map[string]route{
		"/workspaces": {body: `{"ok":false,"message":"Forbidden","code":"FORBIDDEN","statusMessage":"Forbidden"}`},
	})

	if _, err := client.ListWorkspaces(context.Background()); err == nil {
		t.Fatal("expected an error for ok false")
	}
}

func TestErrorWithoutJSONBodyUsesStatusText(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("<html>bad gateway</html>"))
	}))
	t.Cleanup(srv.Close)

	_, err := NewClient(testToken, srv.URL).ListWorkspaces(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 502 || apiErr.Message != "Bad Gateway" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestErrorPredicates(t *testing.T) {
	cases := []struct {
		status    int
		retry     bool
		skippable bool
	}{
		{400, false, false},
		{401, false, false},
		{403, false, true},
		{404, false, true},
		{429, false, false},
		{500, true, false},
		{503, true, false},
	}
	for _, c := range cases {
		err := &APIError{StatusCode: c.status}
		if got := isRetryableError(err); got != c.retry {
			t.Errorf("status %d: retry = %v, want %v", c.status, got, c.retry)
		}
		if got := isSkippableError(err); got != c.skippable {
			t.Errorf("status %d: skippable = %v, want %v", c.status, got, c.skippable)
		}
	}
	if isSkippableError(errors.New("network down")) {
		t.Error("a network error must not be skipped")
	}
}

func TestPageTasksFollowsCursorToTheLastPage(t *testing.T) {
	cursor := func(s string) *string { return &s }
	pages := map[string]*TaskPage{
		"":  {Items: []*Task{{ID: "a"}, {ID: "b"}}, HasMore: true, NextCursor: cursor("b")},
		"b": {Items: []*Task{{ID: "c"}, {ID: "d"}}, HasMore: true, NextCursor: cursor("d")},
		"d": {Items: []*Task{{ID: "e"}}, HasMore: false, NextCursor: nil},
	}
	var afters, ids []string
	err := pageTasks(func(after string) (*TaskPage, error) {
		afters = append(afters, after)
		return pages[after], nil
	}, func(t *Task) bool {
		ids = append(ids, t.ID)
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(afters, ",") != ",b,d" || strings.Join(ids, ",") != "a,b,c,d,e" {
		t.Fatalf("afters=%v ids=%v", afters, ids)
	}
}

func TestPageTasksStopsWhenEmitSaysSo(t *testing.T) {
	calls := 0
	err := pageTasks(func(after string) (*TaskPage, error) {
		calls++
		next := "z"
		return &TaskPage{Items: []*Task{{ID: "a"}, {ID: "b"}}, HasMore: true, NextCursor: &next}, nil
	}, func(t *Task) bool { return t.ID != "a" })
	if err != nil || calls != 1 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}

func TestPageTasksStopsOnARepeatedCursor(t *testing.T) {
	calls := 0
	same := "same"
	err := pageTasks(func(after string) (*TaskPage, error) {
		calls++
		return &TaskPage{Items: []*Task{{ID: "a"}}, HasMore: true, NextCursor: &same}, nil
	}, func(*Task) bool { return true })
	if err != nil || calls != 2 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}

func TestPageTasksReturnsTheFetchError(t *testing.T) {
	want := &APIError{StatusCode: 500}
	err := pageTasks(func(string) (*TaskPage, error) { return nil, want }, func(*Task) bool { return true })
	if !errors.Is(err, want) {
		t.Fatalf("err=%v", err)
	}
}

// rateLimitedServer answers 429 for the first n requests, then 200.
func rateLimitedServer(t *testing.T, n int, header http.Header) (*Client, *int, *[]time.Duration) {
	t.Helper()
	count := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		if count <= n {
			for k, v := range header {
				w.Header()[k] = v
			}
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"ok":false,"message":"Too Many Requests","code":"TOO_MANY_REQUESTS","statusMessage":"Too Many Requests"}`))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true,"items":[{"id":"w1","name":"Team"}]}`))
	}))
	t.Cleanup(srv.Close)
	client := NewClient(testToken, srv.URL)
	var waits []time.Duration
	client.sleep = func(ctx context.Context, d time.Duration) error {
		waits = append(waits, d)
		return ctx.Err()
	}
	return client, &count, &waits
}

func TestRateLimitWaitsForRetryAfterThenSucceeds(t *testing.T) {
	client, count, waits := rateLimitedServer(t, 2, http.Header{"Retry-After": {"7"}})

	workspaces, err := client.ListWorkspaces(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(workspaces) != 1 || *count != 3 {
		t.Fatalf("workspaces=%d requests=%d", len(workspaces), *count)
	}
	if len(*waits) != 2 || (*waits)[0] != 8*time.Second {
		t.Fatalf("waits=%v", *waits)
	}
}

func TestRateLimitGivesUpAfterThreeRetries(t *testing.T) {
	client, count, waits := rateLimitedServer(t, 10, http.Header{"Ratelimit-Reset": {"30"}})

	_, err := client.ListWorkspaces(context.Background())
	if apiStatus(err) != http.StatusTooManyRequests {
		t.Fatalf("err=%v", err)
	}
	if *count != 4 || len(*waits) != 3 || (*waits)[0] != 31*time.Second {
		t.Fatalf("requests=%d waits=%v", *count, *waits)
	}
}

func TestDailyLimitReturnsAtOnce(t *testing.T) {
	client, requests := newTestServer(t, map[string]route{
		"/workspaces/w1/folders": {status: 429, body: `{"ok":false,"code":"TOO_MANY_REQUESTS","statusMessage":"Too Many Requests","featureId":"mcp.call.limit.daily","message":"You reached the daily limit"}`},
	})
	client.sleep = func(context.Context, time.Duration) error {
		t.Error("the client must not wait for the daily limit")
		return nil
	}

	_, err := client.ListFolders(context.Background(), "w1")
	if apiStatus(err) != http.StatusTooManyRequests || !strings.Contains(err.Error(), "You reached the daily limit") {
		t.Fatalf("err=%v", err)
	}
	if len(*requests) != 1 {
		t.Fatalf("got %d requests", len(*requests))
	}
}

func TestRateLimitStopsWhenTheQueryIsCancelled(t *testing.T) {
	client, count, _ := rateLimitedServer(t, 10, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.ListWorkspaces(ctx)
	if err == nil || *count > 1 {
		t.Fatalf("err=%v requests=%d", err, *count)
	}
}

func TestRetryAfter(t *testing.T) {
	cases := []struct {
		header http.Header
		want   time.Duration
	}{
		{http.Header{"Retry-After": {"5"}}, 6 * time.Second},
		{http.Header{"Retry-After": {"500"}}, maxRetryAfter},
		{http.Header{"Ratelimit-Reset": {"12"}}, 13 * time.Second},
		{http.Header{"Retry-After": {"soon"}}, defaultRetryAfter},
		{http.Header{}, defaultRetryAfter},
	}
	for _, c := range cases {
		if got := retryAfter(c.header); got != c.want {
			t.Errorf("retryAfter(%v) = %v, want %v", c.header, got, c.want)
		}
	}
}
