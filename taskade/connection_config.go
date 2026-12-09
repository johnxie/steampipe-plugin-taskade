package taskade

import (
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

type taskadeConfig struct {
	Token *string `hcl:"token"`
}

func ConfigInstance() interface{} {
	return &taskadeConfig{}
}

// GetConfig retrieves and casts the connection config from query data.
func GetConfig(connection *plugin.Connection) taskadeConfig {
	if connection == nil || connection.GetConfig() == nil {
		return taskadeConfig{}
	}
	config, _ := connection.GetConfig().(taskadeConfig)
	return config
}
