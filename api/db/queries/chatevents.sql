-- name: EnsureChatChannel :one
-- One channel of a tenant (General, VIP, a store's, someone's Inbox), made if missing. No row for a demo store: it has none.
WITH made AS (
    INSERT INTO chat_channels (tenant_id, kind, store_id, user_id)
    SELECT @tenant_id, @kind, sqlc.narg(store_id)::uuid, sqlc.narg(user_id)::uuid
    WHERE NOT EXISTS (
        SELECT 1 FROM chat_channels c
        WHERE c.tenant_id = @tenant_id AND c.kind = @kind
            AND c.store_id IS NOT DISTINCT FROM sqlc.narg(store_id)::uuid
            AND c.user_id IS NOT DISTINCT FROM sqlc.narg(user_id)::uuid
    ) AND NOT EXISTS (SELECT 1 FROM stores s WHERE s.id = sqlc.narg(store_id)::uuid AND s.status = 'fake')
    ON CONFLICT DO NOTHING
    RETURNING id
)
SELECT id FROM made
UNION ALL
SELECT c.id FROM chat_channels c
WHERE c.tenant_id = @tenant_id AND c.kind = @kind
    AND c.store_id IS NOT DISTINCT FROM sqlc.narg(store_id)::uuid
    AND c.user_id IS NOT DISTINCT FROM sqlc.narg(user_id)::uuid
    AND NOT EXISTS (SELECT 1 FROM stores s WHERE s.id = c.store_id AND s.status = 'fake')
LIMIT 1;

-- name: InsertChatEvent :one
-- The app's own message; with a key, posted once per channel (no row the second time).
INSERT INTO chat_messages (tenant_id, channel_id, author_type, event_type, body, metadata, event_key, mention_everyone)
VALUES (@tenant_id, @channel_id, 'system', @event_type, @body, @metadata, sqlc.narg(event_key), @mention_everyone)
ON CONFLICT (channel_id, event_key) WHERE event_key IS NOT NULL DO NOTHING
RETURNING id, created_at;

-- name: StoreDayTotals :many
-- Every store day from from_date to to_date, its cups and sales from its orders (a day still open
-- has no totals written yet), for the nightly summary.
SELECT d.id, d.tenant_id, d.store_id, d.date,
    COALESCE((SELECT sum(i.quantity) FROM store_orders o JOIN store_order_items i ON i.order_id = o.id
        WHERE o.daily_summary_id = d.id AND o.deleted_at IS NULL), 0)::bigint AS cups,
    COALESCE((SELECT sum(o.total_amount) FROM store_orders o WHERE o.daily_summary_id = d.id AND o.deleted_at IS NULL), 0)::bigint AS sales
FROM store_daily_summaries d
WHERE d.date BETWEEN @from_date::date AND @to_date::date
ORDER BY d.store_id, d.date;

-- name: ListPayTenants :many
-- Every tenant and its pay schedule, for the pay total.
SELECT id, pay_frequency FROM tenants;

-- name: ListChatTenants :many
-- Tenants that use chat (General exists): where a release is announced.
SELECT DISTINCT tenant_id FROM chat_channels WHERE kind = 'general';

-- name: PayoutTotal :one
-- What a payout paid: what was sent, else its approved commissions and claims.
SELECT payout_pay(@payout_id::uuid)::bigint AS total;

-- name: ActiveStoresForWeather :many
-- Every active store, with its place, for today's weather card (task 081).
SELECT st.id, st.tenant_id, COALESCE(st.latitude, 0)::float8 AS lat, COALESCE(st.longitude, 0)::float8 AS lng,
    (st.latitude IS NOT NULL AND st.longitude IS NOT NULL)::bool AS placed
FROM stores st
WHERE st.status = 'active';

-- name: ChatEventByKey :one
-- The app's message posted once in a channel under this key (today's weather card).
SELECT id, metadata FROM chat_messages
WHERE channel_id = @channel_id AND event_key = @event_key AND deleted_at IS NULL;

-- name: UpdateChatEvent :exec
-- The app's message changed in place (task 081): its numbers and English text; live updates bring it.
UPDATE chat_messages SET metadata = @metadata, body = @body, changed_at = now() WHERE id = @id;

-- name: InsertChatThreadEvent :one
-- The app's line in one of its message's threads (task 081); its first message changes too.
-- Stamped by the clock, not the transaction: two lines of one change keep their order.
WITH line AS (
    INSERT INTO chat_messages (tenant_id, channel_id, author_type, event_type, body, metadata, thread_root_id, in_thread, created_at)
    VALUES (@tenant_id, @channel_id, 'system', @event_type, @body, @metadata, @root_id, true, clock_timestamp())
    RETURNING id
), touched AS (
    UPDATE chat_messages SET changed_at = now() WHERE id = @root_id
)
SELECT id FROM line;

-- name: UserName :one
SELECT full_name FROM users WHERE id = @id;

-- name: LinkDays :many
-- Shared days, as the day screen shows them (task 078): the store, who opened it and when, and its
-- numbers from the orders so far (a day still open has no totals written yet).
SELECT d.id, d.store_id, st.name AS store_name, d.date, (d.closed_at IS NOT NULL)::bool AS closed,
    coalesce(op.full_name, '')::text AS opened_by, (d.created_at AT TIME ZONE 'UTC')::timestamptz AS opened_at,
    d.opening_balance::bigint AS opening, COALESCE(d.actual_cash, 0)::bigint AS counted,
    COALESCE((SELECT sum(i.quantity) FROM store_orders o JOIN store_order_items i ON i.order_id = o.id
        WHERE o.daily_summary_id = d.id AND o.deleted_at IS NULL), 0)::bigint AS cups,
    COALESCE((SELECT count(*) FROM store_orders o WHERE o.daily_summary_id = d.id AND o.deleted_at IS NULL), 0)::bigint AS orders,
    COALESCE((SELECT sum(o.total_amount) FROM store_orders o WHERE o.daily_summary_id = d.id AND o.deleted_at IS NULL), 0)::bigint AS sales,
    COALESCE((SELECT sum(e.amount) FROM store_expenses e WHERE e.daily_summary_id = d.id AND e.deleted_at IS NULL), 0)::bigint AS expenses
FROM store_daily_summaries d
JOIN stores st ON st.id = d.store_id
LEFT JOIN users op ON op.id = d.opened_by
WHERE d.id = ANY(@ids::uuid[]) AND d.tenant_id = @tenant_id;

-- name: LinkPayouts :many
-- Shared payouts, as the payslip shows them: the person, the period, what it pays, its state.
SELECT p.id, p.user_id, u.full_name, p.start_date, p.end_date, p.status, p.paid_at,
    coalesce(payer.full_name, '')::text AS paid_by, coalesce(p.payment_proof_url, '')::text AS receipt,
    COALESCE((SELECT sum(pc.total_commission) FROM payroll_commissions pc WHERE pc.payout_id = p.id AND pc.status = 'approved'), 0)::bigint AS commissions,
    COALESCE((SELECT sum(pc.total_orders) FROM payroll_commissions pc WHERE pc.payout_id = p.id AND pc.status = 'approved'), 0)::bigint AS orders,
    COALESCE((SELECT sum(pc.total_cups) FROM payroll_commissions pc WHERE pc.payout_id = p.id AND pc.status = 'approved'), 0)::bigint AS cups,
    COALESCE((SELECT sum(cl.amount) FROM payroll_claims cl WHERE cl.payout_id = p.id AND cl.status = 'approved'), 0)::bigint AS claims
FROM payroll_payouts p
JOIN users u ON u.id = p.user_id
LEFT JOIN users payer ON payer.id = p.paid_by
WHERE p.id = ANY(@ids::uuid[]) AND p.tenant_id = @tenant_id;

-- name: RainHours :many
-- A cell's hours for the rain card (task 078): the proof under "rain likely".
SELECT hour::int AS hour, weather_code, precipitation_probability::float8 AS chance, temperature::float8 AS temperature
FROM weather_hours
WHERE cell = @cell AND date = @date::date AND hour = ANY(@hours::smallint[])
ORDER BY hour;
