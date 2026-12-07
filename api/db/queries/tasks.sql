-- name: ListTasksDue :many
-- The tasks due on a day, a store's once per store (every store's on each open one, never a demo or closed store), with that day's tick.
-- A one-off shows on its day, and on today until ticked. Not everyone: mine, and my stores'.
SELECT t.id, t.title, t.details, t.assignee_id, coalesce(a.full_name, '')::text AS assignee_name, coalesce(a.avatar_url, '')::text AS assignee_avatar,
    s.id AS store_id, coalesce(s.name, '')::text AS store_name, t.every_store, t.at, t.repeat, t.weekdays, t.starts_on,
    k.id AS tick_id, k.done_at, coalesce(d.full_name, '')::text AS done_by_name
FROM tasks t
LEFT JOIN stores s ON s.tenant_id = t.tenant_id AND s.deleted_at IS NULL
    AND (s.id = t.store_id OR (t.every_store AND s.status = 'active'))
LEFT JOIN users a ON a.id = t.assignee_id
LEFT JOIN task_ticks k ON k.task_id = t.id AND k.on_date = @day
    AND k.store_id IS NOT DISTINCT FROM s.id
LEFT JOIN users d ON d.id = k.done_by
WHERE t.tenant_id = @tenant_id AND t.deleted_at IS NULL
    AND task_due(t.repeat, t.weekdays, t.starts_on, @day::date)
    AND (t.assignee_id IS NOT NULL OR s.id IS NOT NULL)
    AND (t.repeat <> 'none' OR t.starts_on = @day OR (@day = @today::date AND NOT EXISTS (
        SELECT 1 FROM task_ticks e WHERE e.task_id = t.id AND e.on_date < @day
            AND e.store_id IS NOT DISTINCT FROM s.id)))
    AND (@everyone::bool OR t.assignee_id = @user_id OR (t.assignee_id IS NULL AND EXISTS (
        SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = s.id AND sa.user_id = @user_id)))
ORDER BY t.at NULLS LAST, t.title, s.name;

-- name: CountTaskDays :many
-- Per day from from_day to to_day: people's tasks due and ticked, as ListTasksDue counts them.
SELECT d.day::date AS day, count(*)::int AS due, count(k.id)::int AS done
FROM generate_series(@from_day::date, @to_day::date, interval '1 day') AS d(day)
JOIN tasks t ON t.tenant_id = @tenant_id AND t.deleted_at IS NULL AND t.assignee_id IS NOT NULL
    AND task_due(t.repeat, t.weekdays, t.starts_on, d.day::date)
    AND (t.repeat <> 'none' OR t.starts_on = d.day::date OR (d.day::date = @today::date AND NOT EXISTS (
        SELECT 1 FROM task_ticks e WHERE e.task_id = t.id AND e.on_date < @today::date)))
LEFT JOIN task_ticks k ON k.task_id = t.id AND k.on_date = d.day::date
GROUP BY d.day
ORDER BY d.day;

-- name: ListTasks :many
-- Every task, for changing them in the backoffice.
SELECT t.id, t.title, t.details, t.assignee_id, coalesce(a.full_name, '')::text AS assignee_name, coalesce(a.avatar_url, '')::text AS assignee_avatar,
    t.store_id, coalesce(s.name, '')::text AS store_name, t.every_store, t.at, t.repeat, t.weekdays, t.starts_on
FROM tasks t
LEFT JOIN users a ON a.id = t.assignee_id
LEFT JOIN stores s ON s.id = t.store_id
WHERE t.tenant_id = @tenant_id AND t.deleted_at IS NULL
ORDER BY t.title;

-- name: GetTask :one
SELECT t.id, t.title, t.details, t.assignee_id, coalesce(a.full_name, '')::text AS assignee_name, coalesce(a.avatar_url, '')::text AS assignee_avatar,
    t.store_id, coalesce(s.name, '')::text AS store_name, t.every_store, t.at, t.repeat, t.weekdays, t.starts_on
FROM tasks t
LEFT JOIN users a ON a.id = t.assignee_id
LEFT JOIN stores s ON s.id = t.store_id
WHERE t.id = @id AND t.tenant_id = @tenant_id AND t.deleted_at IS NULL;

-- name: GetTaskForTick :one
-- Whether a task can be ticked on day by user, on store's list for a store's task.
SELECT t.assignee_id,
    task_due(t.repeat, t.weekdays, t.starts_on, @day::date) AS due,
    EXISTS (SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = @store_id AND sa.user_id = @user_id) AS works_there,
    coalesce(t.assignee_id IS NULL AND (t.store_id = @store_id OR (t.every_store AND EXISTS (
        SELECT 1 FROM stores s WHERE s.id = @store_id AND s.tenant_id = t.tenant_id AND s.status = 'active' AND s.deleted_at IS NULL))), false)::bool AS on_store
FROM tasks t
WHERE t.id = @id AND t.tenant_id = @tenant_id AND t.deleted_at IS NULL;

-- name: TaskTargetsOK :one
-- The person (if any) is in the tenant, and the store (if any) is the tenant's.
SELECT coalesce((sqlc.narg(assignee_id)::uuid IS NULL OR EXISTS (
        SELECT 1 FROM user_tenant_assignments m WHERE m.tenant_id = @tenant_id AND m.user_id = sqlc.narg(assignee_id)))
    AND (sqlc.narg(store_id)::uuid IS NULL OR EXISTS (
        SELECT 1 FROM stores s WHERE s.id = sqlc.narg(store_id) AND s.tenant_id = @tenant_id AND s.deleted_at IS NULL)), false)::bool
    AS ok;

-- name: CreateTask :one
INSERT INTO tasks (tenant_id, title, details, assignee_id, store_id, every_store, starts_on, at, repeat, weekdays, created_by)
VALUES (@tenant_id, @title, @details, sqlc.narg(assignee_id), sqlc.narg(store_id), @every_store, @starts_on, sqlc.narg(at), @repeat, @weekdays, @created_by)
RETURNING id;

-- name: UpdateTask :execrows
UPDATE tasks
SET title = @title, details = @details, assignee_id = sqlc.narg(assignee_id), store_id = sqlc.narg(store_id),
    every_store = @every_store, starts_on = @starts_on, at = sqlc.narg(at), repeat = @repeat, weekdays = @weekdays,
    updated_at = now()
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: DeleteTask :execrows
-- Soft: off every list, its ticks kept. Again on a deleted task: the same answer.
UPDATE tasks SET deleted_at = coalesce(deleted_at, now()), updated_at = now()
WHERE id = @id AND tenant_id = @tenant_id;

-- name: TickTask :one
-- Once per task, store and day: ticking again keeps the first tick.
INSERT INTO task_ticks (tenant_id, task_id, store_id, on_date, done_by)
VALUES (@tenant_id, @task_id, sqlc.narg(store_id), @on_date, @done_by)
ON CONFLICT (task_id, store_id, on_date) DO UPDATE SET done_at = task_ticks.done_at
RETURNING id;

-- name: GetTick :one
SELECT k.task_id, k.store_id, k.on_date FROM task_ticks k
WHERE k.id = @id AND k.tenant_id = @tenant_id;

-- name: DeleteTick :execrows
DELETE FROM task_ticks WHERE id = @id AND tenant_id = @tenant_id;
