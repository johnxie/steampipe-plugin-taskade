package taskade

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

//// TABLE DEFINITION

func tableTaskadeProject(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "taskade_project",
		Description: "Taskade projects in each folder.",
		List: &plugin.ListConfig{
			Hydrate:      listProjects,
			KeyColumns:   plugin.OptionalColumns([]string{"folder_id", "workspace_id"}),
			IgnoreConfig: &plugin.IgnoreConfig{ShouldIgnoreErrorFunc: isNotFoundError},
		},
		Get: &plugin.GetConfig{
			KeyColumns: plugin.SingleColumn("id"),
			Hydrate:    getProject,
		},
		Columns: []*plugin.Column{
			{Name: "id", Type: proto.ColumnType_STRING, Description: "The unique identifier of the project.", Transform: transform.FromField("ID")},
			{Name: "name", Type: proto.ColumnType_STRING, Description: "The name of the project.", Transform: transform.FromField("Name")},
			{Name: "completed", Type: proto.ColumnType_BOOL, Description: "True if the project itself is marked complete. It does not track task progress.", Transform: transform.FromField("Completed")},
			{Name: "folder_id", Type: proto.ColumnType_STRING, Description: "The ID of the folder that contains the project. Null when the row comes from a lookup by id.", Transform: transform.FromField("FolderID").NullIfZero()},
			{Name: "workspace_id", Type: proto.ColumnType_STRING, Description: "The ID of the workspace that contains the project. Null when the row comes from a lookup by id or by folder_id alone.", Transform: transform.FromField("WorkspaceID").NullIfZero()},
			{Name: "url", Type: proto.ColumnType_STRING, Description: "The URL of the project in Taskade.", Transform: transform.FromField("ID").Transform(projectURL)},
			{Name: "icon", Type: proto.ColumnType_JSON, Description: "The emoji icon of the project, with type and value. Null when the project has no icon.", Transform: transform.FromField("Icon")},
		},
	}
}

func projectURL(_ context.Context, d *transform.TransformData) (interface{}, error) {
	id, ok := d.Value.(string)
	if !ok || id == "" {
		return nil, nil
	}
	return "https://www.taskade.com/d/" + id, nil
}

//// LIST FUNCTION

func listProjects(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	logger := plugin.Logger(ctx)
	client, err := connect(ctx, d)
	if err != nil {
		logger.Error("taskade_project.listProjects", "connection_error", err)
		return nil, err
	}

	// A folder_id qual needs one request. Otherwise list the folders first.
	type folderRef struct{ folderID, workspaceID string }
	var folders []folderRef
	if folderID := d.EqualsQualString("folder_id"); folderID != "" {
		folders = append(folders, folderRef{folderID: folderID, workspaceID: d.EqualsQualString("workspace_id")})
	} else {
		workspaceIDs, err := workspaceIDsForQuery(ctx, d, client)
		if err != nil {
			logger.Error("taskade_project.listProjects", "api_error", err)
			return nil, err
		}
		for _, workspaceID := range workspaceIDs {
			list, err := call(ctx, d, func(ctx context.Context) ([]*Folder, error) {
				return client.ListFolders(ctx, workspaceID)
			})
			if err != nil {
				if isSkippableError(err) && d.EqualsQualString("workspace_id") == "" {
					logger.Warn("taskade_project.listProjects", "skip_workspace", err, "workspace_id", workspaceID)
					continue
				}
				logger.Error("taskade_project.listProjects", "api_error", err, "workspace_id", workspaceID)
				return nil, err
			}
			for _, f := range list {
				folders = append(folders, folderRef{folderID: f.ID, workspaceID: workspaceID})
			}
		}
	}

	for _, folder := range folders {
		projects, err := call(ctx, d, func(ctx context.Context) ([]*Project, error) {
			return client.ListProjects(ctx, folder.folderID)
		})
		if err != nil {
			// The API answers 403 for a folder where the token owner cannot list projects.
			if isSkippableError(err) && d.EqualsQualString("folder_id") == "" {
				logger.Warn("taskade_project.listProjects", "skip_folder", err, "folder_id", folder.folderID)
				continue
			}
			logger.Error("taskade_project.listProjects", "api_error", err, "folder_id", folder.folderID)
			return nil, err
		}
		for _, p := range projects {
			p.WorkspaceID = folder.workspaceID
			d.StreamListItem(ctx, p)
			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}
	}
	return nil, nil
}

//// HYDRATE FUNCTIONS

func getProject(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	id := d.EqualsQualString("id")
	if id == "" {
		return nil, nil
	}
	client, err := connect(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("taskade_project.getProject", "connection_error", err)
		return nil, err
	}
	project, err := client.GetProject(ctx, id)
	if err != nil {
		plugin.Logger(ctx).Error("taskade_project.getProject", "api_error", err, "id", id)
		return nil, err
	}
	return project, nil
}
