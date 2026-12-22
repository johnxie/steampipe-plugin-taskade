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
			{Name: "id", Type: proto.ColumnType_STRING, Description: "The unique identifier of the folder. The Home folder has the ID of its workspace."},
			{Name: "name", Type: proto.ColumnType_STRING, Description: "The name of the folder."},
			{Name: "workspace_id", Type: proto.ColumnType_STRING, Description: "The ID of the workspace that contains the folder."},
			{Name: "title", Type: proto.ColumnType_STRING, Description: "The title of the folder, which is its name.", Transform: transform.FromField("Name").NullIfZero()},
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

	err = walkFolders(ctx, client, d.EqualsQualString("workspace_id"), func(f *Folder) (bool, error) {
		d.StreamListItem(ctx, f)
		return d.RowsRemaining(ctx) != 0, nil
	})
	if err != nil {
		logger.Error("taskade_folder.listFolders", "api_error", err)
		return nil, err
	}
	return nil, nil
}

// folderSource holds the requests of walkFolders.
type folderSource interface {
	ListWorkspaces(ctx context.Context) ([]*Workspace, error)
	ListFolders(ctx context.Context, workspaceID string) ([]*Folder, error)
}

// walkFolders visits the folders of one workspace, or of every workspace when
// workspaceID is empty. It stops when visit returns false or an error. It
// skips a workspace that the token owner cannot read.
func walkFolders(ctx context.Context, src folderSource, workspaceID string, visit func(*Folder) (bool, error)) error {
	workspaceIDs := []string{workspaceID}
	if workspaceID == "" {
		workspaces, err := src.ListWorkspaces(ctx)
		if err != nil {
			return err
		}
		workspaceIDs = workspaceIDs[:0]
		for _, w := range workspaces {
			workspaceIDs = append(workspaceIDs, w.ID)
		}
	}

	for _, id := range workspaceIDs {
		folders, err := src.ListFolders(ctx, id)
		if isSkippableError(err) {
			continue
		}
		if err != nil {
			return err
		}
		for _, f := range folders {
			more, err := visit(f)
			if err != nil || !more {
				return err
			}
		}
	}
	return nil
}
