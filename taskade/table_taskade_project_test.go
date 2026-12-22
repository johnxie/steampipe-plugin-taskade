package taskade

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// twoWorkspaces has a folder that answers 403 and two folders with one name.
var twoWorkspaces = map[string]route{
	"/workspaces":            {body: `{"ok":true,"items":[{"id":"wA","name":"Alpha"},{"id":"wB","name":"Beta"}]}`},
	"/workspaces/wA/folders": {body: `{"ok":true,"items":[{"id":"wA","name":"Home"},{"id":"fPrivate","name":"Private"},{"id":"fSales","name":"Sales"}]}`},
	"/workspaces/wB/folders": {body: `{"ok":true,"items":[{"id":"wB","name":"Home"}]}`},
	"/workspaces/wX/folders": {status: 403, body: `{"ok":false,"message":"Forbidden","code":"FORBIDDEN","statusMessage":"Forbidden"}`},
	"/folders/wA/projects":   {body: `{"ok":true,"items":[{"id":"p1","name":"Roadmap","icon":null,"completed":false}]}`},
	"/folders/fPrivate/projects": {status: 403,
		body: `{"ok":false,"message":"Forbidden","code":"FORBIDDEN","statusMessage":"Forbidden"}`},
	"/folders/fSales/projects": {body: `{"ok":true,"items":[{"id":"p2","name":"Leads","icon":null,"completed":true},{"id":"p3","name":"Deals","icon":null,"completed":false}]}`},
	"/folders/wB/projects":     {body: `{"ok":true,"items":[{"id":"p4","name":"Plan","icon":null,"completed":false}]}`},
	"/folders/fBroken/projects": {status: 500,
		body: `{"ok":false,"message":"Server error","code":"INTERNAL_SERVER_ERROR","statusMessage":"Internal Server Error"}`},
}

func paths(requests []*http.Request) string {
	var out []string
	for _, r := range requests {
		out = append(out, r.URL.Path)
	}
	return strings.Join(out, " ")
}

func TestWalkProjects(t *testing.T) {
	cases := []struct {
		name                  string
		workspaceID, folderID string
		limit                 int
		want                  string // project:folder:workspace
		requests              string
	}{
		{
			name: "all projects, one workspace at a time, without the folder that answers 403",
			want: "p1:wA:wA p2:fSales:wA p3:fSales:wA p4:wB:wB",
			requests: "/workspaces /workspaces/wA/folders /folders/wA/projects /folders/fPrivate/projects /folders/fSales/projects " +
				"/workspaces/wB/folders /folders/wB/projects",
		},
		{
			name:     "a limit of 1 needs 3 requests",
			limit:    1,
			want:     "p1:wA:wA",
			requests: "/workspaces /workspaces/wA/folders /folders/wA/projects",
		},
		{
			name:     "a folder alone needs 1 request",
			folderID: "fSales",
			want:     "p2:fSales: p3:fSales:",
			requests: "/folders/fSales/projects",
		},
		{
			name:     "a folder that answers 403 has no rows",
			folderID: "fPrivate",
			requests: "/folders/fPrivate/projects",
		},
		{
			name:        "a workspace that answers 403 has no rows",
			workspaceID: "wX",
			requests:    "/workspaces/wX/folders",
		},
		{
			name:        "a folder in its workspace",
			workspaceID: "wA",
			folderID:    "fSales",
			want:        "p2:fSales:wA p3:fSales:wA",
			requests:    "/workspaces/wA/folders /folders/fSales/projects",
		},
		{
			name:        "a folder in another workspace has no rows",
			workspaceID: "wB",
			folderID:    "fSales",
			requests:    "/workspaces/wB/folders",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, requests := newTestServer(t, twoWorkspaces)
			var got []string
			err := walkProjects(context.Background(), client, c.workspaceID, c.folderID, func(p *Project) bool {
				got = append(got, p.ID+":"+p.FolderID+":"+p.WorkspaceID)
				return len(got) != c.limit
			})
			if err != nil {
				t.Fatal(err)
			}
			if s := strings.Join(got, " "); s != c.want {
				t.Errorf("projects = %q, want %q", s, c.want)
			}
			if s := paths(*requests); s != c.requests {
				t.Errorf("requests = %q, want %q", s, c.requests)
			}
		})
	}
}

func TestWalkProjectsReturnsAServerError(t *testing.T) {
	client, _ := newTestServer(t, twoWorkspaces)
	err := walkProjects(context.Background(), client, "", "fBroken", func(*Project) bool { return true })
	if apiStatus(err) != http.StatusInternalServerError {
		t.Fatalf("err=%v", err)
	}
}

func TestWalkProjectsReturnsA403OfTheWorkspaceList(t *testing.T) {
	client, _ := newTestServer(t, map[string]route{
		"/workspaces": {status: 403, body: `{"ok":false,"message":"Forbidden","code":"FORBIDDEN","statusMessage":"Forbidden"}`},
	})
	err := walkProjects(context.Background(), client, "", "", func(*Project) bool { return true })
	if apiStatus(err) != http.StatusForbidden {
		t.Fatalf("err=%v", err)
	}
}

func TestFindProject(t *testing.T) {
	cases := []struct {
		workspaceID, folderID, id string
		want                      string
	}{
		{"", "fSales", "p3", "fSales:"},
		{"wA", "", "p3", "fSales:wA"},
		{"wA", "fSales", "p3", "fSales:wA"},
		{"", "fSales", "p1", ""},
		{"wB", "", "p3", ""},
		{"wB", "fSales", "p3", ""},
		{"", "fPrivate", "p3", ""},
	}
	for _, c := range cases {
		client, _ := newTestServer(t, twoWorkspaces)
		p, err := findProject(context.Background(), client, c.workspaceID, c.folderID, c.id)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if p != nil {
			got = p.FolderID + ":" + p.WorkspaceID
		}
		if got != c.want {
			t.Errorf("%+v: got %q", c, got)
		}
	}
}
