---
title: "Steampipe Table: taskade_project - Query Taskade Projects using SQL"
description: "Allows users to query Taskade projects, with their folder, workspace, completion flag, icon and URL."
---

# Table: taskade_project - Query Taskade Projects using SQL

A Taskade project is a document of tasks and notes. It can open as a list, board, table, calendar or mind map. Each project is in one folder of a workspace.

## Table Usage Guide

The `taskade_project` table lists the projects in each folder that the token owner can access. Use the project ID to list its tasks in `taskade_task`.

**Important Notes**
- Add `where folder_id = '...'` to read one folder with one request. Add `where workspace_id = '...'` to read the folders of one workspace. Without these, the table makes one request for each workspace and one request for each folder.
- Add `where id = '...'` to get one project with one request. The API returns no folder there, so `folder_id` and `workspace_id` are null. Add `folder_id` or `workspace_id` to the `where` or join clause, and the table finds the project in the project lists of that folder or workspace.
- `workspace_id` is null when the query filters on `folder_id` and not on `workspace_id`.
- The table skips a folder where the token owner cannot list projects. A query for that `folder_id` returns no rows.
- The Taskade API also returns archived projects in this list and has no archived flag.
- `completed` is true when the project itself is marked complete. It does not track task progress.

## Examples

### Basic info
List all projects with their folder and URL.

```sql+postgres
select
  id,
  name,
  folder_id,
  workspace_id,
  url
from
  taskade_project;
```

```sql+sqlite
select
  id,
  name,
  folder_id,
  workspace_id,
  url
from
  taskade_project;
```

### List the projects of one folder
Read the projects of a single folder with one request.

```sql+postgres
select
  id,
  name,
  completed
from
  taskade_project
where
  folder_id = '8kq2vbn5xj3mlp7w';
```

```sql+sqlite
select
  id,
  name,
  completed
from
  taskade_project
where
  folder_id = '8kq2vbn5xj3mlp7w';
```

### Get a project by ID
Look up one project from the ID in its URL.

```sql+postgres
select
  id,
  name,
  completed,
  url
from
  taskade_project
where
  id = 'Xa9kLm2Pq7RtVb4N';
```

```sql+sqlite
select
  id,
  name,
  completed,
  url
from
  taskade_project
where
  id = 'Xa9kLm2Pq7RtVb4N';
```

### Get a project with its folder and workspace
Add the workspace ID to find the folder that holds the project.

```sql+postgres
select
  id,
  name,
  folder_id,
  workspace_id
from
  taskade_project
where
  id = 'Xa9kLm2Pq7RtVb4N'
  and workspace_id = '8kq2vbn5xj3mlp7w';
```

```sql+sqlite
select
  id,
  name,
  folder_id,
  workspace_id
from
  taskade_project
where
  id = 'Xa9kLm2Pq7RtVb4N'
  and workspace_id = '8kq2vbn5xj3mlp7w';
```

### List the projects that are marked complete
Find finished projects to review or archive.

```sql+postgres
select
  name,
  folder_id,
  url
from
  taskade_project
where
  completed;
```

```sql+sqlite
select
  name,
  folder_id,
  url
from
  taskade_project
where
  completed = 1;
```

### Show the emoji icon of each project
Read the icon value from the JSON column.

```sql+postgres
select
  name,
  icon ->> 'value' as emoji
from
  taskade_project
where
  icon is not null;
```

```sql+sqlite
select
  name,
  json_extract(icon, '$.value') as emoji
from
  taskade_project
where
  icon is not null;
```
