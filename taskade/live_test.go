//go:build live

package taskade

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestLiveTaskPaging reads one project with a page size of 2 and checks that
// the cursor walk returns the same tasks as one large page.
//
//	TASKADE_API_KEY=... TASKADE_TEST_PROJECT_ID=... go test -tags live -run TestLive ./taskade
func TestLiveTaskPaging(t *testing.T) {
	token := os.Getenv("TASKADE_API_KEY")
	projectID := os.Getenv("TASKADE_TEST_PROJECT_ID")
	if token == "" || projectID == "" {
		t.Skip("set TASKADE_API_KEY and TASKADE_TEST_PROJECT_ID")
	}
	client := NewClient(token, "")
	ctx := context.Background()

	// Stay under the API rate limit: one request every 2 seconds.
	fetch := func(size int64) func(string) (*TaskPage, error) {
		return func(after string) (*TaskPage, error) {
			time.Sleep(2 * time.Second)
			return client.ListTasks(ctx, projectID, size, after)
		}
	}
	collect := func(size int64) ([]string, int) {
		var ids []string
		pages := 0
		f := fetch(size)
		err := pageTasks(func(after string) (*TaskPage, error) {
			pages++
			return f(after)
		}, func(task *Task) bool {
			ids = append(ids, task.ID)
			return true
		})
		if err != nil {
			t.Fatal(err)
		}
		return ids, pages
	}

	all, _ := collect(maxTaskPageSize)
	paged, pages := collect(2)
	t.Logf("tasks=%d pages_with_size_2=%d", len(all), pages)
	if len(all) < 3 {
		t.Fatalf("the test project needs at least 3 tasks, has %d", len(all))
	}
	if len(paged) != len(all) {
		t.Fatalf("paged walk returned %d tasks, one page returned %d", len(paged), len(all))
	}
	for i := range all {
		if all[i] != paged[i] {
			t.Fatalf("task %d differs: %s vs %s", i, all[i], paged[i])
		}
	}
}
