package main

import (
	"github.com/johnxie/steampipe-plugin-taskade/taskade"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

func main() {
	plugin.Serve(&plugin.ServeOpts{
		PluginFunc: taskade.Plugin})
}
