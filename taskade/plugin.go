package taskade

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
	"github.com/turbot/steampipe-plugin-sdk/v6/rate_limiter"
)

const pluginName = "steampipe-plugin-taskade"

// Plugin creates the Taskade plugin.
func Plugin(ctx context.Context) *plugin.Plugin {
	p := &plugin.Plugin{
		Name:             pluginName,
		DefaultTransform: transform.FromGo().NullIfZero(),
		DefaultGetConfig: &plugin.GetConfig{
			IgnoreConfig: &plugin.IgnoreConfig{ShouldIgnoreErrorFunc: isNotFoundError},
		},
		ConnectionConfigSchema: &plugin.ConnectionConfigSchema{
			NewInstance: ConfigInstance,
		},
		// The Taskade API allows 30 requests per minute for each user and 40
		// for each IP address. This limiter allows a burst of 5 and then 24 per
		// minute, so at most 29 in any minute. Users can override it by name
		// in a .spc file.
		RateLimiters: []*rate_limiter.Definition{
			{
				Name:       "taskade_api",
				FillRate:   0.4,
				BucketSize: 5,
			},
		},
		TableMap: map[string]*plugin.Table{
			"taskade_folder":    tableTaskadeFolder(ctx),
			"taskade_project":   tableTaskadeProject(ctx),
			"taskade_task":      tableTaskadeTask(ctx),
			"taskade_workspace": tableTaskadeWorkspace(ctx),
		},
	}

	return p
}
