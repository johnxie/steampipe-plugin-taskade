package taskade

import (
	"context"
	"testing"
)

func TestPluginTables(t *testing.T) {
	p := Plugin(context.Background())
	want := []string{"taskade_folder", "taskade_project", "taskade_task", "taskade_workspace"}
	if len(p.TableMap) != len(want) {
		t.Fatalf("got %d tables, want %d", len(p.TableMap), len(want))
	}
	for _, name := range want {
		table, ok := p.TableMap[name]
		if !ok {
			t.Fatalf("missing table %s", name)
		}
		if table.Name != name || table.Description == "" {
			t.Errorf("%s: bad name or empty description", name)
		}
		columns := map[string]bool{}
		for _, c := range table.Columns {
			if c.Description == "" {
				t.Errorf("%s.%s has no description", name, c.Name)
			}
			columns[c.Name] = true
		}
		if !columns["title"] {
			t.Errorf("%s has no title column", name)
		}
		if table.List == nil || table.List.Hydrate == nil {
			t.Errorf("%s has no list function", name)
			continue
		}
		for _, k := range table.List.KeyColumns {
			if !columns[k.Name] {
				t.Errorf("%s: list key column %s is not a column", name, k.Name)
			}
		}
		if table.Get != nil {
			for _, k := range table.Get.KeyColumns {
				if !columns[k.Name] {
					t.Errorf("%s: get key column %s is not a column", name, k.Name)
				}
			}
		}
	}
}

func TestTaskTableNeedsProjectID(t *testing.T) {
	table := Plugin(context.Background()).TableMap["taskade_task"]
	keys := table.List.KeyColumns
	if len(keys) != 1 || keys[0].Name != "project_id" || keys[0].Require != "required" {
		t.Fatalf("taskade_task must require project_id, got %+v", keys)
	}
}

func TestRateLimiterIsValid(t *testing.T) {
	p := Plugin(context.Background())
	if len(p.RateLimiters) != 1 {
		t.Fatalf("got %d rate limiters", len(p.RateLimiters))
	}
	if errs := p.RateLimiters[0].Validate(); len(errs) > 0 {
		t.Fatalf("rate limiter is not valid: %v", errs)
	}
}

func TestResolveToken(t *testing.T) {
	inConfig := "config"
	cases := []struct {
		config        *string
		apiKey, token string
		want          string
	}{
		{&inConfig, "key", "token", "config"},
		{nil, "key", "token", "key"},
		{nil, "", " token ", "token"},
		{nil, "", "", ""},
	}
	for _, c := range cases {
		t.Setenv("TASKADE_API_KEY", c.apiKey)
		t.Setenv("TASKADE_TOKEN", c.token)
		if got := resolveToken(taskadeConfig{Token: c.config}); got != c.want {
			t.Errorf("%+v: got %q", c, got)
		}
	}
}
