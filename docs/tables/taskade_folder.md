---
title: "Steampipe Table: taskade_folder - Query Taskade Folders using SQL"
description: "Allows users to query Taskade folders, the groups of projects inside a workspace, including the Home folder."
---

# Table: taskade_folder - Query Taskade Folders using SQL

A Taskade folder groups projects inside a workspace. Each workspace has a Home folder for the projects at its top level. The Home folder has the same ID as its workspace.

## Table Usage Guide

The `taskade_folder` table lists the folders of each workspace that the token owner can access. Use the folder ID to list the projects of one folder in `taskade_project`.

**Important Notes**
- Add `where workspace_id = '...'` to read one workspace. Without it, the table makes one request for the workspace list and one request for each workspace.
- The table skips a workspace that the token owner cannot open. A query for that `workspace_id` returns no rows.

## Examples

### Basic info
List all folders and the workspace of each.

```sql+postgres
select
  id,
  name,
  workspace_id
from
  taskade_folder;
```

```sql+sqlite
select
  id,
  name,
  workspace_id
from
  taskade_folder;
```

### List the folders of one workspace
Read the folders of a single workspace with one request.

```sql+postgres
select
  id,
  name
from
  taskade_folder
where
  workspace_id = '8kq2vbn5xj3mlp7w';
```

```sql+sqlite
select
  id,
  name
from
  taskade_folder
where
  workspace_id = '8kq2vbn5xj3mlp7w';
```

### List the folders other than Home
The Home folder has the ID of its workspace.

```sql+postgres
select
  id,
  name,
  workspace_id
from
  taskade_folder
where
  id <> workspace_id;
```

```sql+sqlite
select
  id,
  name,
  workspace_id
from
  taskade_folder
where
  id <> workspace_id;
```

### Count the projects in each folder
Find the folders with the most projects. Each workspace has a Home folder, so the ID tells them apart.

```sql+postgres
select
  f.id,
  f.name as folder,
  count(p.id) as projects
from
  taskade_folder as f
  left join taskade_project as p on p.folder_id = f.id
group by
  f.id,
  f.name
order by
  projects desc;
```

```sql+sqlite
select
  f.id,
  f.name as folder,
  count(p.id) as projects
from
  taskade_folder as f
  left join taskade_project as p on p.folder_id = f.id
group by
  f.id,
  f.name
order by
  projects desc;
```
