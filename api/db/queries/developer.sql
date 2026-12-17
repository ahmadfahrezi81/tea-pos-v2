-- The owner's Developer channel (task 123): what the morning and weekly checks read.

-- name: DeveloperTenants :many
-- Where the app's own news goes (new people, backups, usage): every business but the test tenants.
SELECT id FROM tenants WHERE owner_id IS NOT NULL AND slug NOT LIKE 'test-%';

-- name: DaysLeftOpen :many
-- Days of the past week still open after their date ended.
SELECT d.id, d.tenant_id, d.date, s.name AS store, coalesce(u.full_name, '')::text AS opened_by
FROM store_daily_summaries d
JOIN stores s ON s.id = d.store_id
LEFT JOIN users u ON u.id = d.opened_by
WHERE d.closed_at IS NULL AND d.date < sqlc.arg(today)::date AND d.date >= sqlc.arg(since)::date
  AND s.deleted_at IS NULL;

-- name: DayTotalsOff :many
-- Closed days of the past week whose saved orders or cups differ from their orders (task 122).
SELECT d.id, d.tenant_id, d.date, s.name AS store, d.total_orders AS saved_orders, d.total_cups AS saved_cups,
    o.orders, o.cups
FROM store_daily_summaries d
JOIN stores s ON s.id = d.store_id
CROSS JOIN LATERAL (
    SELECT count(DISTINCT x.id)::int AS orders, coalesce(sum(i.quantity), 0)::int AS cups
    FROM store_orders x LEFT JOIN store_order_items i ON i.order_id = x.id
    WHERE x.daily_summary_id = d.id AND x.deleted_at IS NULL
) o
WHERE d.closed_at IS NOT NULL AND d.date >= sqlc.arg(since)::date
  AND (d.total_orders <> o.orders OR d.total_cups <> o.cups);

-- name: LastBackup :one
-- The newest nightly backup's result, written by ops/backup.
SELECT at, ok, step FROM backup_runs ORDER BY at DESC LIMIT 1;

-- name: LastGoodBackup :one
SELECT coalesce(max(at), '-infinity')::timestamptz AS at FROM backup_runs WHERE ok;

-- name: SupabaseUsage :one
-- The database's size and the files' in Storage, in bytes.
SELECT pg_database_size(current_database())::bigint AS db,
    coalesce((SELECT sum((metadata->>'size')::bigint) FROM storage.objects), 0)::bigint AS files;

-- name: UserForDeveloper :one
SELECT full_name, email FROM users WHERE id = @id;
