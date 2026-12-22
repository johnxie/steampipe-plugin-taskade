---
title: "Steampipe Table: taskade_workspace - Query Taskade Workspaces using SQL"
description: "Allows users to query Taskade workspaces, the top level that holds folders, projects, agents and automations."
---

# Table: taskade_workspace - Query Taskade Workspaces using SQL

A Taskade workspace is the top level of a Taskade account. It holds folders, and the folders hold projects. A user can be a member of more than one workspace.

## Table Usage Guide

The `taskade_workspace` table lists the workspaces that the token owner can access. Use it as the starting point to find folders and projects.

## Examples

### Basic info
List the workspaces that the token owner can access.

```sql+postgres
select
  id,
  name
from
  taskade_workspace;
```

```sql+sqlite
select
  id,
  name
from
  taskade_workspace;
```

### Find a workspace by name
Find the ID of a workspace from part of its name.

```sql+postgres
select
  id,
  name
from
  taskade_workspace
where
  name ilike '%marketing%';
```

```sql+sqlite
select
  id,
  name
from
  taskade_workspace
where
  name like '%marketing%';
```

### Count the folders in each workspace
See how each workspace is organized.

```sql+postgres
select
  w.id,
  w.name as workspace,
  count(f.id) as folders
from
  taskade_workspace as w
  left join taskade_folder as f on f.workspace_id = w.id
group by
  w.id,
  w.name
order by
  folders desc;
```

```sql+sqlite
select
  w.id,
  w.name as workspace,
  count(f.id) as folders
from
  taskade_workspace as w
  left join taskade_folder as f on f.workspace_id = w.id
group by
  w.id,
  w.name
order by
  folders desc;
```

### Count the projects in each workspace
Find the workspaces with the most projects.

```sql+postgres
select
  w.id,
  w.name as workspace,
  count(p.id) as projects
from
  taskade_workspace as w
  left join taskade_project as p on p.workspace_id = w.id
group by
  w.id,
  w.name
order by
  projects desc;
```

```sql+sqlite
select
  w.id,
  w.name as workspace,
  count(p.id) as projects
from
  taskade_workspace as w
  left join taskade_project as p on p.workspace_id = w.id
group by
  w.id,
  w.name
order by
  projects desc;
```
