# Taskade Plugin for Steampipe

Use SQL to query workspaces, folders, projects and tasks from [Taskade](https://www.taskade.com).

- **[Get started →](https://hub.steampipe.io/plugins/johnxie/taskade)**
- Documentation: [Table definitions & examples](https://hub.steampipe.io/plugins/johnxie/taskade/tables)
- Community: [Join #steampipe on Slack →](https://turbot.com/community/join)
- Get involved: [Issues](https://github.com/johnxie/steampipe-plugin-taskade/issues)

## Quick start

### Install

Download and install the latest Taskade plugin:

```bash
steampipe plugin install johnxie/taskade
```

Configure your [credentials](https://hub.steampipe.io/plugins/johnxie/taskade#credentials) and [config file](https://hub.steampipe.io/plugins/johnxie/taskade#configuration).

Configure your token in `~/.steampipe/config/taskade.spc`:

```hcl
connection "taskade" {
  plugin = "johnxie/taskade"

  # Your Taskade personal access token
  token = "tskdp_7Kq9mXv2RtYb4HnLcW8sZpGdFj3uEa6QxB"
}
```

Or through an environment variable:

```sh
export TASKADE_API_KEY=tskdp_7Kq9mXv2RtYb4HnLcW8sZpGdFj3uEa6QxB
```

Run steampipe:

```shell
steampipe query
```

List the projects in your Taskade workspaces:

```sql
select
  name,
  folder_id,
  url
from
  taskade_project;
```

```
+-----------------+------------------+--------------------------------------------+
| name            | folder_id        | url                                        |
+-----------------+------------------+--------------------------------------------+
| Product Roadmap | 8kq2vbn5xj3mlp7w | https://www.taskade.com/d/Xa9kLm2Pq7RtVb4N |
| Support Tickets | 8kq2vbn5xj3mlp7w | https://www.taskade.com/d/Hc3nWq8Zt5YpKd2M |
| Launch Plan     | r4tw9zkq1hv6nb2c | https://www.taskade.com/d/Jm6vBx1Ns4QeLr8T |
+-----------------+------------------+--------------------------------------------+
```

## Developing

Prerequisites:

- [Steampipe](https://steampipe.io/downloads)
- [Golang](https://golang.org/doc/install)

Clone:

```sh
git clone https://github.com/johnxie/steampipe-plugin-taskade.git
cd steampipe-plugin-taskade
```

Build, which automatically installs the new version to your `~/.steampipe/plugins` directory:

```
make
```

Configure the plugin:

```
cp config/* ~/.steampipe/config
vi ~/.steampipe/config/taskade.spc
```

Try it!

```
steampipe query
> .inspect taskade
```

Run the tests:

```
go vet ./...
go test ./...
```

A live test reads one project page by page. It needs a token and the ID of a project with at least 3 tasks:

```
TASKADE_API_KEY=tskdp_... TASKADE_TEST_PROJECT_ID=... go test -tags live -run TestLive ./taskade
```

Further reading:

- [Writing plugins](https://steampipe.io/docs/develop/writing-plugins)
- [Writing your first table](https://steampipe.io/docs/develop/writing-your-first-table)

## Open Source & Contributing

This repository is published under the [Apache 2.0](https://www.apache.org/licenses/LICENSE-2.0) license. Please see the Steampipe [code of conduct](https://github.com/turbot/.github/blob/main/CODE_OF_CONDUCT.md). Issues and pull requests are welcome.
