-- The owner's Developer cards (task 123), in their Notifications (task 138): what the morning and weekly checks read.

-- name: DeveloperTenants :many
-- Where the app's own news goes (new people, backups, usage): every business but the test tenants.
SELECT id, owner_id::uuid AS owner_id FROM tenants WHERE owner_id IS NOT NULL AND slug NOT LIKE 'test-%';

-- name: DaysLeftOpen :many
-- Days of the past week still open after their date ended.
SELECT d.id, d.tenant_id, d.date, s.name AS store, coalesce(u.full_name, '')::text AS opened_by,
    t.owner_id::uuid AS owner_id
FROM store_daily_summaries d
JOIN stores s ON s.id = d.store_id
JOIN tenants t ON t.id = d.tenant_id AND t.owner_id IS NOT NULL
LEFT JOIN users u ON u.id = d.opened_by
WHERE d.closed_at IS NULL AND d.date < sqlc.arg(today)::date AND d.date >= sqlc.arg(since)::date
  AND s.deleted_at IS NULL;

-- name: DayTotalsOff :many
-- Closed days of the past week whose saved orders or cups differ from their orders (task 122).
SELECT d.id, d.tenant_id, d.date, s.name AS store, d.total_orders AS saved_orders, d.total_cups AS saved_cups,
    o.orders, o.cups, t.owner_id::uuid AS owner_id
FROM store_daily_summaries d
JOIN stores s ON s.id = d.store_id
JOIN tenants t ON t.id = d.tenant_id AND t.owner_id IS NOT NULL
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

-- name: OldDeveloperChannels :many
-- Developer channels not yet emptied into their owner's Notifications (task 138): never closed,
-- or an older build posted there since.
SELECT c.id, c.tenant_id, t.owner_id::uuid AS owner_id
FROM chat_channels c
JOIN tenants t ON t.id = c.tenant_id AND t.owner_id IS NOT NULL
WHERE c.kind = 'owner' AND (c.archived_at IS NULL OR EXISTS (
    SELECT 1 FROM chat_messages m WHERE m.channel_id = c.id AND m.deleted_at IS NULL
      AND m.created_at > coalesce(c.cleared_at, '-infinity')));

-- name: MergedReadMark :one
-- How far someone has read two channels about to become one: just before the first message still
-- unread in either, else the later mark. Nothing unread is lost; a read message may show as new.
WITH marks AS (
    SELECT c.id, greatest(coalesce(r.last_read_at, '-infinity'), coalesce(c.cleared_at, '-infinity')) AS at
    FROM chat_channels c
    LEFT JOIN chat_reads r ON r.channel_id = c.id AND r.user_id = @user_id
    WHERE c.id IN (@from_id::uuid, @to_id::uuid)
)
SELECT coalesce(
    (SELECT min(m.created_at) - interval '1 microsecond' FROM chat_messages m JOIN marks k ON k.id = m.channel_id
        WHERE m.deleted_at IS NULL AND m.created_at > k.at),
    (SELECT max(at) FROM marks))::timestamptz AS at;

-- name: MoveChatMessages :execrows
-- One channel's messages into another, but a card the other already has; changed_at brings them
-- to phones that hold newer ones.
UPDATE chat_messages m SET channel_id = @to_id, changed_at = now()
FROM chat_channels c
WHERE c.id = @from_id::uuid AND m.channel_id = c.id AND m.deleted_at IS NULL
  AND m.created_at > coalesce(c.cleared_at, '-infinity')
  AND NOT EXISTS (SELECT 1 FROM chat_messages d WHERE d.channel_id = @to_id AND d.event_key = m.event_key);

-- name: HideMovedCopies :exec
-- The cards the other channel already had.
UPDATE chat_messages m SET deleted_at = now()
WHERE m.channel_id = @from_id AND m.deleted_at IS NULL
  AND EXISTS (SELECT 1 FROM chat_messages d WHERE d.channel_id = @to_id AND d.event_key = m.event_key);

-- name: CloseChatChannel :exec
UPDATE chat_channels SET archived_at = coalesce(archived_at, now()), last_message_id = NULL, last_message_at = NULL
WHERE id = @id;

-- name: RefreshChatChannelLast :exec
-- A channel's last message, found again.
UPDATE chat_channels c SET last_message_id = m.id, last_message_at = m.created_at
FROM (SELECT id, created_at FROM chat_messages
    WHERE channel_id = @id AND deleted_at IS NULL AND NOT in_thread
    ORDER BY created_at DESC, id DESC LIMIT 1) m
WHERE c.id = @id;

-- name: SetChatReadMark :exec
INSERT INTO chat_reads (user_id, channel_id, last_read_at) VALUES (@user_id, @channel_id, @at)
ON CONFLICT (user_id, channel_id) DO UPDATE SET last_read_at = excluded.last_read_at, updated_at = now();
