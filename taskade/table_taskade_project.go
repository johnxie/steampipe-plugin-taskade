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
			// The project endpoint returns no folder. With a folder_id or a
			// workspace_id, getProject finds the project in the folder lists.
			KeyColumns: plugin.KeyColumnSlice{
				{Name: "id", Require: plugin.Required},
				{Name: "folder_id", Require: plugin.Optional},
				{Name: "workspace_id", Require: plugin.Optional},
			},
			Hydrate: getProject,
		},
		Columns: []*plugin.Column{
			{Name: "id", Type: proto.ColumnType_STRING, Description: "The unique identifier of the project."},
			{Name: "name", Type: proto.ColumnType_STRING, Description: "The name of the project."},
			{Name: "completed", Type: proto.ColumnType_BOOL, Description: "True if the project itself is marked complete. It does not track task progress.", Transform: transform.FromField("Completed")},
			{Name: "folder_id", Type: proto.ColumnType_STRING, Description: "The ID of the folder that contains the project. Null when the query filters on id alone."},
			{Name: "workspace_id", Type: proto.ColumnType_STRING, Description: "The ID of the workspace that contains the project. Null when the query filters on id or folder_id and not on workspace_id."},
			{Name: "url", Type: proto.ColumnType_STRING, Description: "The URL of the project in Taskade.", Transform: transform.FromField("ID").Transform(projectURL)},
			{Name: "icon", Type: proto.ColumnType_JSON, Description: "The emoji icon of the project, with type and value. Null when the project has no icon."},
			{Name: "title", Type: proto.ColumnType_STRING, Description: "The title of the project, which is its name.", Transform: transform.FromField("Name").NullIfZero()},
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

	err = walkProjects(ctx, client, d.EqualsQualString("workspace_id"), d.EqualsQualString("folder_id"), func(p *Project) bool {
		d.StreamListItem(ctx, p)
		return d.RowsRemaining(ctx) != 0
	})
	if err != nil {
		logger.Error("taskade_project.listProjects", "api_error", err)
		return nil, err
	}
	return nil, nil
}

// projectSource holds the requests of walkProjects.
type projectSource interface {
	folderSource
	ListProjects(ctx context.Context, folderID string) ([]*Project, error)
}

// walkProjects passes each project to emit until emit returns false. An empty
// workspaceID or folderID means every one. It reads the projects of one
// workspace before the folders of the next, and skips a folder that the token
// owner cannot read.
func walkProjects(ctx context.Context, src projectSource, workspaceID string, folderID string, emit func(*Project) bool) error {
	visit := func(f *Folder) (bool, error) {
		if folderID != "" && f.ID != folderID {
			return true, nil
		}
		projects, err := src.ListProjects(ctx, f.ID)
		if isSkippableError(err) {
			return true, nil
		}
		if err != nil {
			return false, err
		}
		for _, p := range projects {
			p.WorkspaceID = f.WorkspaceID
			if !emit(p) {
				return false, nil
			}
		}
		return true, nil
	}

	// A folder ID alone needs one request. With a workspace ID too, the folder
	// must be in the folder list of that workspace.
	if folderID != "" && workspaceID == "" {
		_, err := visit(&Folder{ID: folderID})
		return err
	}
	return walkFolders(ctx, src, workspaceID, visit)
}

//// HYDRATE FUNCTIONS

func getProject(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	logger := plugin.Logger(ctx)
	client, err := connect(ctx, d)
	if err != nil {
		logger.Error("taskade_project.getProject", "connection_error", err)
		return nil, err
	}
	id := d.EqualsQualString("id")
	if id == "" {
		return nil, nil
	}

	workspaceID, folderID := d.EqualsQualString("workspace_id"), d.EqualsQualString("folder_id")
	var project *Project
	if workspaceID == "" && folderID == "" {
		project, err = client.GetProject(ctx, id)
	} else {
		project, err = findProject(ctx, client, workspaceID, folderID, id)
	}
	if err != nil {
		logger.Error("taskade_project.getProject", "api_error", err, "id", id)
		return nil, err
	}
	if project == nil {
		return nil, nil
	}
	return project, nil
}

// findProject returns the project with this ID in the folder or workspace, or
// nil when it is not there.
func findProject(ctx context.Context, src projectSource, workspaceID string, folderID string, id string) (*Project, error) {
	var found *Project
	err := walkProjects(ctx, src, workspaceID, folderID, func(p *Project) bool {
		if p.ID == id {
			found = p
		}
		return found == nil
	})
	return found, err
}
