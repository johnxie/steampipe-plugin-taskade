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
| Resolution  | 1. `token` in the Steampipe config file (`~/.steampipe/config/taskade.spc`)<br />2. The `TASKADE_API_KEY` environment variable |

To create a token, open [Settings > API](https://www.taskade.com/settings/api) in Taskade and create a personal access token. The token starts with `tskdp_`. See the [Taskade API documentation](https://www.taskade.com/api/documentation/v1) for details.

### Configuration

Installing the latest taskade plugin will create a config file (`~/.steampipe/config/taskade.spc`) with a single connection named `taskade`:

```hcl
connection "taskade" {
  plugin = "johnxie/taskade"

  # Your Taskade personal access token. Required.
  # Create one at https://www.taskade.com/settings/api
  # This can also be set with the TASKADE_API_KEY environment variable.
  # token = "tskdp_your_token_here"
}
```

Alternatively, you can set the token with the `TASKADE_API_KEY` environment variable. The `token` argument in the config file wins over the environment variable.

```sh
export TASKADE_API_KEY=tskdp_your_token_here
```

### Rate limits

The Taskade API allows 30 requests per minute for each user and 40 for each IP address. The plugin sends at most 24 requests per minute, through the rate limiter `taskade_api`. This leaves room for other apps that use the same Taskade account.

If the API answers HTTP 429, the plugin waits for the time in the `Retry-After` header and tries again, up to 3 times. If the API answers with a 5xx error, the plugin tries again after 2, 4, 8, 16 and 30 seconds.

A query on `taskade_project` with no `folder_id` makes one request for each workspace and for each folder. A query on `taskade_task` makes one request for each 1,000 tasks of each project. Use `where` clauses to keep the number of requests low.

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
