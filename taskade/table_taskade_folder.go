package taskade

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

//// TABLE DEFINITION

func tableTaskadeFolder(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "taskade_folder",
		Description: "Taskade folders in each workspace, including the Home folder.",
		List: &plugin.ListConfig{
			Hydrate:      listFolders,
			KeyColumns:   plugin.OptionalColumns([]string{"workspace_id"}),
			IgnoreConfig: &plugin.IgnoreConfig{ShouldIgnoreErrorFunc: isNotFoundError},
		},
		Columns: []*plugin.Column{
			{Name: "id", Type: proto.ColumnType_STRING, Description: "The unique identifier of the folder. The Home folder has the ID of its workspace.", Transform: transform.FromField("ID")},
			{Name: "name", Type: proto.ColumnType_STRING, Description: "The name of the folder.", Transform: transform.FromField("Name")},
			{Name: "workspace_id", Type: proto.ColumnType_STRING, Description: "The ID of the workspace that contains the folder.", Transform: transform.FromField("WorkspaceID")},
		},
	}
}

//// LIST FUNCTION

func listFolders(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	logger := plugin.Logger(ctx)
	client, err := connect(ctx, d)
	if err != nil {
		logger.Error("taskade_folder.listFolders", "connection_error", err)
		return nil, err
	}

	workspaceIDs, err := workspaceIDsForQuery(ctx, d, client)
	if err != nil {
		logger.Error("taskade_folder.listFolders", "api_error", err)
		return nil, err
	}

	for _, workspaceID := range workspaceIDs {
		folders, err := call(ctx, d, func(ctx context.Context) ([]*Folder, error) {
			return client.ListFolders(ctx, workspaceID)
		})
		if err != nil {
			if isSkippableError(err) && d.EqualsQualString("workspace_id") == "" {
				logger.Warn("taskade_folder.listFolders", "skip_workspace", err, "workspace_id", workspaceID)
				continue
			}
			logger.Error("taskade_folder.listFolders", "api_error", err, "workspace_id", workspaceID)
			return nil, err
		}
		for _, f := range folders {
			d.StreamListItem(ctx, f)
			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}
	}
	return nil, nil
}

// workspaceIDsForQuery returns the workspace_id qual, or every workspace ID.
func workspaceIDsForQuery(ctx context.Context, d *plugin.QueryData, client *Client) ([]string, error) {
	if id := d.EqualsQualString("workspace_id"); id != "" {
		return []string{id}, nil
	}
	workspaces, err := call(ctx, d, client.ListWorkspaces)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(workspaces))
	for _, w := range workspaces {
		ids = append(ids, w.ID)
	}
	return ids, nil
}
