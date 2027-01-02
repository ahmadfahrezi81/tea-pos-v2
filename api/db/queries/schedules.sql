-- name: ListScheduleSettings :many
-- What every business changed, for the worker.
SELECT * FROM schedule_settings;

-- name: TenantScheduleSettings :many
SELECT * FROM schedule_settings WHERE tenant_id = @tenant_id;

-- name: SaveScheduleSettings :exec
INSERT INTO schedule_settings (tenant_id, schedule, is_on, from_minute, until_minute, every_minutes, updated_by)
VALUES (@tenant_id, @schedule, @is_on, @from_minute, @until_minute, @every_minutes, @updated_by)
ON CONFLICT (tenant_id, schedule) DO UPDATE SET is_on = excluded.is_on, from_minute = excluded.from_minute,
    until_minute = excluded.until_minute, every_minutes = excluded.every_minutes, updated_by = excluded.updated_by, updated_at = now();

-- name: ListTenantIDs :many
SELECT id FROM tenants ORDER BY created_at, id;

-- name: StartScheduleRun :one
-- No row: it ran already, runs now, or failed 3 times. One left unfinished for 10 minutes lost its worker.
INSERT INTO schedule_runs AS r (tenant_id, schedule, due_at, started_at) VALUES (@tenant_id, @schedule, @due_at, @now)
ON CONFLICT (tenant_id, schedule, due_at) DO UPDATE SET started_at = excluded.started_at, finished_at = NULL, tries = r.tries + 1
WHERE NOT r.ok AND r.tries < 3 AND (r.finished_at IS NOT NULL OR r.started_at < excluded.started_at - interval '10 minutes')
RETURNING id;

-- name: FinishScheduleRun :exec
UPDATE schedule_runs SET finished_at = @now, ok = @ok, sent = @sent, names = @names::text[] WHERE id = @id;

-- name: SaveSystemRun :exec
INSERT INTO schedule_runs (schedule, due_at, started_at, finished_at, ok) VALUES (@schedule, @started_at, @started_at, @finished_at, @ok);

-- name: LastScheduleRuns :many
-- The newest run of each: this business's, or the system's.
SELECT r.* FROM unnest(@schedules::text[]) AS s (name)
CROSS JOIN LATERAL (
    SELECT * FROM schedule_runs r WHERE r.schedule = s.name AND (r.tenant_id = @tenant_id::uuid OR r.tenant_id IS NULL)
    ORDER BY r.started_at DESC LIMIT 1
) r;

-- name: ListScheduleRuns :many
SELECT * FROM schedule_runs r WHERE r.schedule = @schedule AND (r.tenant_id = @tenant_id::uuid OR r.tenant_id IS NULL)
ORDER BY r.started_at DESC LIMIT 50;

-- name: ListBackupRuns :many
SELECT at, ok FROM backup_runs ORDER BY at DESC LIMIT 50;

-- name: DeleteOldScheduleRuns :execrows
DELETE FROM schedule_runs WHERE started_at < now() - interval '30 days';

-- name: LastChatEvents :many
-- When each kind of the app's own messages was last sent, a deleted one too.
SELECT e.name::text AS event, m.created_at FROM unnest(@events::text[]) AS e (name)
CROSS JOIN LATERAL (
    SELECT created_at FROM chat_messages m WHERE m.tenant_id = @tenant_id AND m.event_type = e.name
    ORDER BY m.created_at DESC LIMIT 1
) m;
