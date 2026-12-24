package taskade

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

//// TABLE DEFINITION

func tableTaskadeWorkspace(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:        "taskade_workspace",
		Description: "Taskade workspaces that the token owner can access.",
		List: &plugin.ListConfig{
			Hydrate: listWorkspaces,
		},
		Columns: []*plugin.Column{
			{Name: "id", Type: proto.ColumnType_STRING, Description: "The unique identifier of the workspace."},
			{Name: "name", Type: proto.ColumnType_STRING, Description: "The name of the workspace."},
			{Name: "title", Type: proto.ColumnType_STRING, Description: "The title of the workspace, which is its name.", Transform: transform.FromField("Name").NullIfZero()},
		},
	}
}

//// LIST FUNCTION

func listWorkspaces(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	client, err := connect(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("taskade_workspace.listWorkspaces", "connection_error", err)
		return nil, err
	}

	workspaces, err := client.ListWorkspaces(ctx)
	if err != nil {
		plugin.Logger(ctx).Error("taskade_workspace.listWorkspaces", "api_error", err)
		return nil, err
	}

	for _, w := range workspaces {
		d.StreamListItem(ctx, w)
		if d.RowsRemaining(ctx) == 0 {
			return nil, nil
		}
	}
	return nil, nil
}
