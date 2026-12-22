---
title: "Steampipe Table: taskade_task - Query Taskade Tasks using SQL"
description: "Allows users to query the tasks and subtasks of a Taskade project, with their text, parent task and completion state."
---

# Table: taskade_task - Query Taskade Tasks using SQL

A Taskade task is one item in a project. A task can have subtasks, so the tasks of a project form a tree. Each task has text and a completion state.

## Table Usage Guide

The `taskade_task` table lists all tasks of one project, subtasks included. Use `parent_id` to follow the tree.

**Important Notes**
- You must specify `project_id` in a `where` or join clause (`where project_id = '...'`, `join taskade_project p on t.project_id = p.id`) to query this table.
- The first row of each project is the root task. It holds the project title and has no `parent_id`. Add `where parent_id is not null` to skip it.
- The table reads up to 1,000 tasks for each request and follows the page cursor to the last page.

## Examples

### Basic info
List the tasks of one project.

```sql+postgres
select
  id,
  text,
  parent_id,
  completed
from
  taskade_task
where
  project_id = 'Xa9kLm2Pq7RtVb4N';
```

```sql+sqlite
select
  id,
  text,
  parent_id,
  completed
from
  taskade_task
where
  project_id = 'Xa9kLm2Pq7RtVb4N';
```

### List the open tasks of a project
Skip the root task and the completed tasks.

```sql+postgres
select
  id,
  text
from
  taskade_task
where
  project_id = 'Xa9kLm2Pq7RtVb4N'
  and parent_id is not null
  and not completed;
```

```sql+sqlite
select
  id,
  text
from
  taskade_task
where
  project_id = 'Xa9kLm2Pq7RtVb4N'
  and parent_id is not null
  and completed = 0;
```

### List the subtasks of a task
Find the direct children of one task.

```sql+postgres
select
  id,
  text,
  completed
from
  taskade_task
where
  project_id = 'Xa9kLm2Pq7RtVb4N'
  and parent_id = '7de84ff2-4a2d-4b4a-b89a-54d94a98f5cd';
```

```sql+sqlite
select
  id,
  text,
  completed
from
  taskade_task
where
  project_id = 'Xa9kLm2Pq7RtVb4N'
  and parent_id = '7de84ff2-4a2d-4b4a-b89a-54d94a98f5cd';
```

### Show the progress of each project in a folder
Count the open and completed tasks of each project.

```sql+postgres
select
  p.id,
  p.name as project,
  count(*) filter (where not t.completed) as open_tasks,
  count(*) filter (where t.completed) as completed_tasks
from
  taskade_project as p
  join taskade_task as t on t.project_id = p.id
where
  p.folder_id = '8kq2vbn5xj3mlp7w'
  and t.parent_id is not null
group by
  p.id,
  p.name
order by
  open_tasks desc;
```

```sql+sqlite
select
  p.id,
  p.name as project,
  sum(case when t.completed = 0 then 1 else 0 end) as open_tasks,
  sum(case when t.completed = 1 then 1 else 0 end) as completed_tasks
from
  taskade_project as p
  join taskade_task as t on t.project_id = p.id
where
  p.folder_id = '8kq2vbn5xj3mlp7w'
  and t.parent_id is not null
group by
  p.id,
  p.name
order by
  open_tasks desc;
```

### Search the tasks of a project
Find tasks that mention a word.

```sql+postgres
select
  id,
  text,
  completed
from
  taskade_task
where
  project_id = 'Xa9kLm2Pq7RtVb4N'
  and text ilike '%invoice%';
```

```sql+sqlite
select
  id,
  text,
  completed
from
  taskade_task
where
  project_id = 'Xa9kLm2Pq7RtVb4N'
  and text like '%invoice%';
```
