---
organization: johnxie
category: ["saas"]
icon_url: "/images/plugins/johnxie/taskade.svg"
brand_color: "#FF2D60"
display_name: "Taskade"
short_name: "taskade"
description: "Steampipe plugin to query workspaces, folders, projects and tasks from Taskade."
og_description: "Query Taskade with SQL! Open source CLI. No DB required."
og_image: "/images/plugins/johnxie/taskade-social-graphic.png"
engines: ["steampipe", "sqlite", "postgres", "export"]
---

# Taskade + Steampipe

[Taskade](https://www.taskade.com) is an AI-native workspace for projects, tasks, AI agents and automations.

[Steampipe](https://steampipe.io) is an open-source zero-ETL engine to instantly query cloud APIs using SQL.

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

## Documentation

- **[Table definitions & examples →](/plugins/johnxie/taskade/tables)**

## Get started

### Install

Download and install the latest Taskade plugin:

```bash
steampipe plugin install johnxie/taskade
```

### Credentials

| Item        | Description |
| ----------- | ----------- |
| Credentials | Taskade requires a [personal access token](https://www.taskade.com/settings/api) for all requests. |
| Permissions | A token has the same access as the user who creates it. The tables return only the workspaces, folders and projects that this user can open. |
| Radius      | Each connection represents a single Taskade user. |
| Resolution  | 1. `token` in the Steampipe config file (`~/.steampipe/config/taskade.spc`)<br />2. The `TASKADE_API_KEY` environment variable<br />3. The `TASKADE_TOKEN` environment variable |

To create a token, open [Settings > API](https://www.taskade.com/settings/api) in Taskade and create a personal access token. The token starts with `tskdp_`. See the [Taskade API documentation](https://www.taskade.com/api/documentation/v1) for details.

### Configuration

Installing the latest taskade plugin will create a config file (`~/.steampipe/config/taskade.spc`) with a single connection named `taskade`:

```hcl
connection "taskade" {
  plugin = "johnxie/taskade"

  # Your Taskade personal access token. Required.
  # Create one at https://www.taskade.com/settings/api
  # This can also be set with the TASKADE_API_KEY or TASKADE_TOKEN environment variable.
  # token = "tskdp_7Kq9mXv2RtYb4HnLcW8sZpGdFj3uEa6QxB"
}
```

Alternatively, you can set the token with the `TASKADE_API_KEY` environment variable, or with `TASKADE_TOKEN`, which the [Taskade CLI](https://github.com/taskade/cli) uses. The `token` argument in the config file wins over both, and `TASKADE_API_KEY` wins over `TASKADE_TOKEN`.

```sh
export TASKADE_API_KEY=tskdp_7Kq9mXv2RtYb4HnLcW8sZpGdFj3uEa6QxB
```

### Rate limits

The Taskade API allows 30 requests per minute for each user and 40 for each IP address. The rate limiter `taskade_api` lets the plugin send 5 requests at once and then 24 per minute, which is at most 29 in any minute. This leaves little room for other apps that use the same Taskade account. To leave more room, [override this limiter](https://steampipe.io/docs/guides/limiter#viewing-and-overriding-limiters) in your config file.

If the API answers HTTP 429, the plugin waits for the time in the `Retry-After` header and tries again, up to 3 times. If the API answers with a 5xx error, the plugin tries that request again after 2, 4, 8, 16 and 30 seconds, then returns the error.

On a workspace of the Free plan, the API calls of a personal access token also count toward a [daily limit](https://www.taskade.com/docs/getting-started/rest-api-guide#daily-limit-on-the-free-plan) for each person. Read calls stop at 200 calls per day, and the calls to the Taskade MCP server are in the same count. The count starts again at midnight in the time zone of the person. The plugin does not wait for this limit: it returns the error at once, with the reset time.

A query on `taskade_project` with no `folder_id` makes one request for each workspace and for each folder. A query on `taskade_task` makes one request for each 1,000 tasks of each project. A query with both `folder_id` and `workspace_id` makes one more request, to check that the folder is in the workspace. Use `where` clauses to keep the number of requests low.

## Multiple Connections

You can create multiple taskade connections, for example one for each Taskade user:

```hcl
connection "taskade_alice" {
  plugin = "johnxie/taskade"
  token  = "tskdp_..."
}

connection "taskade_bob" {
  plugin = "johnxie/taskade"
  token  = "tskdp_..."
}
```

Then create an [aggregator](https://steampipe.io/docs/managing/connections#using-aggregators) to query them together:

```hcl
connection "taskade_all" {
  plugin      = "johnxie/taskade"
  type        = "aggregator"
  connections = ["taskade_alice", "taskade_bob"]
}
```
