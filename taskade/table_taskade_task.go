package taskade

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

//// TABLE DEFINITION

func tableTaskadeTask(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "taskade_task",
		Description: "Tasks in a Taskade project, including subtasks.",
		List: &plugin.ListConfig{
			Hydrate:      listTasks,
			KeyColumns:   plugin.SingleColumn("project_id"),
			IgnoreConfig: &plugin.IgnoreConfig{ShouldIgnoreErrorFunc: isNotFoundError},
		},
		Get: &plugin.GetConfig{
			KeyColumns: plugin.AllColumns([]string{"project_id", "id"}),
			Hydrate:    getTask,
		},
		Columns: []*plugin.Column{
			{Name: "id", Type: proto.ColumnType_STRING, Description: "The unique identifier of the task.", Transform: transform.FromField("ID")},
			{Name: "project_id", Type: proto.ColumnType_STRING, Description: "The ID of the project that contains the task.", Transform: transform.FromField("ProjectID")},
			{Name: "text", Type: proto.ColumnType_STRING, Description: "The text of the task.", Transform: transform.FromField("Text")},
			{Name: "parent_id", Type: proto.ColumnType_STRING, Description: "The ID of the parent task. Null for the root task, which holds the project title.", Transform: transform.FromField("ParentID").NullIfZero()},
			{Name: "completed", Type: proto.ColumnType_BOOL, Description: "True if the task is complete.", Transform: transform.FromField("Completed")},
		},
	}
}

//// LIST FUNCTION

func listTasks(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	logger := plugin.Logger(ctx)
	projectID := d.EqualsQualString("project_id")
	if projectID == "" {
		return nil, nil
	}
	client, err := connect(ctx, d)
	if err != nil {
		logger.Error("taskade_task.listTasks", "connection_error", err)
		return nil, err
	}

	pageSize := int64(maxTaskPageSize)
	if limit := d.QueryContext.Limit; limit != nil && *limit > 0 && *limit < pageSize {
		pageSize = *limit
	}

	err = pageTasks(
		func(after string) (*TaskPage, error) {
			return call(ctx, d, func(ctx context.Context) (*TaskPage, error) {
				return client.ListTasks(ctx, projectID, pageSize, after)
			})
		},
		func(t *Task) bool {
			d.StreamListItem(ctx, t)
			return d.RowsRemaining(ctx) != 0
		},
	)
	if err != nil {
		logger.Error("taskade_task.listTasks", "api_error", err, "project_id", projectID)
		return nil, err
	}
	return nil, nil
}

// pageTasks fetches pages and follows nextCursor until the last page, or
// until emit returns false (the query has enough rows or was cancelled).
func pageTasks(fetch func(after string) (*TaskPage, error), emit func(*Task) bool) error {
	after := ""
	for {
		page, err := fetch(after)
		if err != nil {
			return err
		}
		for _, t := range page.Items {
			if !emit(t) {
				return nil
			}
		}
		if !page.HasMore || page.NextCursor == nil || *page.NextCursor == "" || *page.NextCursor == after {
			return nil
		}
		after = *page.NextCursor
	}
}

//// HYDRATE FUNCTIONS

func getTask(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	projectID := d.EqualsQualString("project_id")
	id := d.EqualsQualString("id")
	if projectID == "" || id == "" {
		return nil, nil
	}
	client, err := connect(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("taskade_task.getTask", "connection_error", err)
		return nil, err
	}
	task, err := client.GetTask(ctx, projectID, id)
	if err != nil {
		plugin.Logger(ctx).Error("taskade_task.getTask", "api_error", err, "project_id", projectID, "id", id)
		return nil, err
	}
	return task, nil
}
