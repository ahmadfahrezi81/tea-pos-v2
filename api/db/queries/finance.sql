-- name: ListFinancePlaces :many
-- The pockets with their last check and balance: the last count plus every line since (lines explaining
-- a check are inside its count); before the first count, 0 at its start plus every line since.
SELECT p.id, p.name, p.kind, c.at AS checked_at,
    (coalesce(c.counted, 0) + coalesce((SELECT sum(l.amount) FROM finance_lines l
        WHERE l.place_id = p.id AND l.check_id IS NULL AND l.at > coalesce(c.at, p.starts_at)), 0))::bigint AS balance
FROM finance_places p
LEFT JOIN LATERAL (SELECT k.at, k.counted FROM finance_checks k WHERE k.place_id = p.id AND k.deleted_at IS NULL ORDER BY k.at DESC LIMIT 1) c ON true
WHERE p.tenant_id = @tenant_id AND p.deleted_at IS NULL
ORDER BY array_position(ARRAY['cash', 'bank', 'savings'], p.kind);

-- name: FinanceTotalsAt :many
-- The money in every pocket at each time: today's balance less what moved since (lines, and each check's
-- gap: what was counted over what was expected). ok is false before the last pocket's start.
-- What moved since the earliest time is read once, then summed per time.
WITH counted AS MATERIALIZED (
    SELECT p.id, p.starts_at AS first_at,
        coalesce(c.counted, 0) + coalesce((SELECT sum(l.amount) FROM finance_lines l
            WHERE l.place_id = p.id AND l.check_id IS NULL AND l.at > coalesce(c.at, p.starts_at)), 0) AS balance
    FROM finance_places p
    LEFT JOIN LATERAL (SELECT k.at, k.counted FROM finance_checks k WHERE k.place_id = p.id AND k.deleted_at IS NULL ORDER BY k.at DESC LIMIT 1) c ON true
    WHERE p.tenant_id = @tenant_id AND p.deleted_at IS NULL
), whole AS (
    SELECT coalesce(sum(balance), 0) AS balance, max(first_at) AS first_at, count(*) AS places FROM counted
), moved AS MATERIALIZED (
    SELECT l.at, l.amount FROM finance_lines l JOIN counted c ON c.id = l.place_id
    WHERE l.check_id IS NULL AND l.at > @since::timestamptz
    UNION ALL
    SELECT k.at, k.counted - k.expected FROM finance_checks k JOIN counted c ON c.id = k.place_id
    WHERE k.deleted_at IS NULL AND k.at > @since::timestamptz
)
SELECT t.at::timestamptz AS at, (w.places > 0 AND w.first_at <= t.at)::bool AS ok,
    (w.balance - coalesce((SELECT sum(m.amount) FROM moved m WHERE m.at > t.at), 0))::bigint AS total
FROM unnest(@ats::timestamptz[]) AS t(at)
CROSS JOIN whole w
ORDER BY t.at;

-- name: EnsureFinancePlaces :exec
-- The cash, the bank and savings, made once.
INSERT INTO finance_places (tenant_id, kind)
SELECT @tenant_id, k FROM unnest(ARRAY['cash', 'bank', 'savings']) AS k
ON CONFLICT (tenant_id, kind) WHERE deleted_at IS NULL DO NOTHING;

-- name: RenameFinancePlace :execrows
UPDATE finance_places SET name = @name
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: FinancePlaceExpected :one
-- What a place should hold now, and its last check's time (none: its first count sets where it starts).
SELECT p.id, c.at AS checked_at,
    (coalesce(c.counted, 0) + coalesce((SELECT sum(l.amount) FROM finance_lines l
        WHERE l.place_id = p.id AND l.check_id IS NULL AND l.at > coalesce(c.at, p.starts_at)), 0))::bigint AS expected
FROM finance_places p
LEFT JOIN LATERAL (SELECT k.at, k.counted FROM finance_checks k WHERE k.place_id = p.id AND k.deleted_at IS NULL ORDER BY k.at DESC LIMIT 1) c ON true
WHERE p.id = @id AND p.tenant_id = @tenant_id AND p.deleted_at IS NULL;

-- name: CreateFinanceCheck :one
INSERT INTO finance_checks (tenant_id, place_id, counted, expected, created_by)
VALUES (@tenant_id, @place_id, @counted, @expected, @created_by)
RETURNING id;

-- name: GetFinanceCheck :one
-- A check as its page shows it: what was explained there, and whether it is its pocket's latest
-- (only the latest can be removed: each later check keeps what it expected).
SELECT k.id, k.place_id, p.kind AS place_kind, coalesce(p.name, '')::text AS place_name, k.at, k.counted, k.expected,
    coalesce((SELECT sum(e.amount) FROM finance_entries e WHERE e.check_id = k.id AND e.deleted_at IS NULL), 0)::bigint AS explained,
    NOT EXISTS (SELECT 1 FROM finance_checks k0 WHERE k0.place_id = k.place_id AND k0.deleted_at IS NULL AND k0.at < k.at)::bool AS first,
    NOT EXISTS (SELECT 1 FROM finance_checks k1 WHERE k1.place_id = k.place_id AND k1.deleted_at IS NULL AND k1.at > k.at)::bool AS latest,
    coalesce(u.full_name, '')::text AS created_by_name
FROM finance_checks k
JOIN finance_places p ON p.id = k.place_id AND p.deleted_at IS NULL
LEFT JOIN users u ON u.id = k.created_by
WHERE k.id = @id AND k.tenant_id = @tenant_id AND k.deleted_at IS NULL;

-- name: DeleteFinanceCheck :execrows
-- Soft, and only a pocket's latest check.
UPDATE finance_checks k SET deleted_at = now(), deleted_by = @deleted_by
WHERE k.id = @id AND k.tenant_id = @tenant_id AND k.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM finance_checks k1 WHERE k1.place_id = k.place_id AND k1.deleted_at IS NULL AND k1.at > k.at);

-- name: DeleteFinanceCheckEntries :exec
-- What explained a removed check goes with it.
UPDATE finance_entries SET deleted_at = now(), updated_by = @updated_by
WHERE check_id = @check_id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: FinanceMonthTotals :many
-- Each month from from_day to to_day (whole months): sales in, and what no one recorded (each check's gap
-- less what was explained there; a pocket's first count only sets where it starts).
SELECT m.month::date AS month, coalesce(s.sales, 0)::bigint AS sales, coalesce(n.not_recorded, 0)::bigint AS not_recorded
FROM generate_series(@from_day::date, @to_day::date, interval '1 month') AS m(month)
LEFT JOIN (
    SELECT date_trunc('month', d.date)::date AS month, sum(d.total_sales) AS sales
    FROM store_daily_summaries d
    WHERE d.tenant_id = @tenant_id AND d.date BETWEEN @from_day AND @to_day
    GROUP BY 1
) s ON s.month = m.month::date
LEFT JOIN (
    SELECT date_trunc('month', k.at AT TIME ZONE 'Asia/Jakarta')::date AS month,
        sum(k.expected - k.counted - coalesce((SELECT sum(e.amount) FROM finance_entries e
            WHERE e.check_id = k.id AND e.deleted_at IS NULL), 0)) AS not_recorded
    FROM finance_checks k
    WHERE k.tenant_id = @tenant_id AND k.deleted_at IS NULL
        AND k.at >= (sqlc.arg(from_day)::date)::timestamp AT TIME ZONE 'Asia/Jakarta'
        AND k.at < (sqlc.arg(to_day)::date + 1)::timestamp AT TIME ZONE 'Asia/Jakarta'
        AND EXISTS (SELECT 1 FROM finance_checks k0 WHERE k0.place_id = k.place_id AND k0.deleted_at IS NULL AND k0.at < k.at)
    GROUP BY 1
) n ON n.month = m.month::date
ORDER BY 1;

-- name: FinanceMonthOut :many
-- Each month's money out by type: store expenses (from the days), pay (paid payouts), and what was typed
-- (owner: for ourselves, kept apart by the caller).
SELECT date_trunc('month', d.date)::date AS month, 'store'::text AS type, sum(x.amount)::bigint AS amount
FROM store_expenses x
JOIN store_daily_summaries d ON d.id = x.daily_summary_id
WHERE x.tenant_id = @tenant_id AND d.tenant_id = @tenant_id AND d.date BETWEEN @from_day AND @to_day AND x.deleted_at IS NULL
GROUP BY 1
UNION ALL
SELECT date_trunc('month', o.paid_at AT TIME ZONE 'Asia/Jakarta')::date, 'pay', sum(payout_pay(o.id))::bigint
FROM payroll_payouts o
WHERE o.tenant_id = @tenant_id AND o.status = 'paid'
    AND o.paid_at >= (sqlc.arg(from_day)::date)::timestamp AT TIME ZONE 'Asia/Jakarta'
    AND o.paid_at < (sqlc.arg(to_day)::date + 1)::timestamp AT TIME ZONE 'Asia/Jakarta'
GROUP BY 1
UNION ALL
SELECT date_trunc('month', e.on_date)::date, e.type, sum(e.amount)::bigint
FROM finance_entries e
WHERE e.tenant_id = @tenant_id AND e.deleted_at IS NULL AND e.type IS NOT NULL AND e.to_place IS NULL
    AND e.on_date BETWEEN @from_day AND @to_day
GROUP BY 1, 2;

-- name: ListFinanceLines :many
-- A month's lines, newest first, one row each (a move once): days, payouts, typed entries, checks.
-- amount is positive; kind says which way. A pocket's first count is type opening, its amount what was counted.
SELECT * FROM (
    SELECT 'day'::text AS kind, d.id, d.date AS on_date, (d.closed_at AT TIME ZONE 'UTC')::timestamptz AS at,
        (d.actual_cash - d.opening_balance)::bigint AS amount, ''::text AS type,
        coalesce(s.name, '')::text AS label, ''::text AS note, d.store_id AS ref_id, NULL::date AS ref_date,
        NULL::uuid AS to_id, ''::text AS title, 0::bigint AS was, false AS edited
    FROM store_daily_summaries d
    LEFT JOIN stores s ON s.id = d.store_id
    WHERE d.tenant_id = @tenant_id AND d.date BETWEEN @from_day AND @to_day
        AND d.closed_at IS NOT NULL AND d.actual_cash IS NOT NULL
    UNION ALL
    SELECT 'payout', o.id, (o.paid_at AT TIME ZONE 'Asia/Jakarta')::date, o.paid_at,
        payout_pay(o.id), 'pay', coalesce(u.full_name, '')::text, coalesce(o.notes, '')::text, o.user_id, o.start_date, NULL, '', 0, false
    FROM payroll_payouts o
    LEFT JOIN users u ON u.id = o.user_id
    WHERE o.tenant_id = @tenant_id AND o.status = 'paid'
        AND o.paid_at >= (sqlc.arg(from_day)::date)::timestamp AT TIME ZONE 'Asia/Jakarta'
        AND o.paid_at < (sqlc.arg(to_day)::date + 1)::timestamp AT TIME ZONE 'Asia/Jakarta'
    UNION ALL
    SELECT CASE WHEN e.from_place IS NULL THEN 'in' WHEN e.to_place IS NULL THEN 'spending' ELSE 'move' END,
        e.id, e.on_date, e.created_at, e.amount, coalesce(e.type, ''), coalesce(s.name, ''), e.note,
        coalesce(e.from_place, e.to_place), NULL, e.to_place, coalesce(e.title, ''), coalesce(e.amount_before, 0), e.updated_at IS NOT NULL
    FROM finance_entries e
    LEFT JOIN stores s ON s.id = e.store_id
    WHERE e.tenant_id = @tenant_id AND e.deleted_at IS NULL AND e.on_date BETWEEN @from_day AND @to_day
    UNION ALL
    SELECT 'check', k.id, (k.at AT TIME ZONE 'Asia/Jakarta')::date, k.at,
        CASE WHEN f.first THEN k.counted ELSE (k.expected - k.counted - coalesce((SELECT sum(e.amount) FROM finance_entries e
            WHERE e.check_id = k.id AND e.deleted_at IS NULL), 0)) END::bigint,
        CASE WHEN f.first THEN 'opening' ELSE '' END, '', '', k.place_id, NULL, NULL, '', 0, false
    FROM finance_checks k
    CROSS JOIN LATERAL (SELECT NOT EXISTS (SELECT 1 FROM finance_checks k0 WHERE k0.place_id = k.place_id AND k0.deleted_at IS NULL AND k0.at < k.at) AS first) f
    WHERE k.tenant_id = @tenant_id AND k.deleted_at IS NULL
        AND k.at >= (sqlc.arg(from_day)::date)::timestamp AT TIME ZONE 'Asia/Jakarta'
        AND k.at < (sqlc.arg(to_day)::date + 1)::timestamp AT TIME ZONE 'Asia/Jakarta'
) l
ORDER BY l.at DESC
LIMIT 500;

-- name: GetFinanceEntry :one
SELECT e.id, e.on_date, e.amount, e.from_place, e.to_place, e.type, coalesce(e.title, '')::text AS title, e.store_id, e.check_id, e.note, e.photo_path,
    coalesce(c.full_name, '')::text AS created_by_name, e.created_at,
    coalesce(u.full_name, '')::text AS updated_by_name, e.updated_at, coalesce(e.change_reason, '')::text AS change_reason,
    coalesce(e.amount_before, 0)::bigint AS amount_before
FROM finance_entries e
LEFT JOIN users c ON c.id = e.created_by
LEFT JOIN users u ON u.id = e.updated_by
WHERE e.id = @id AND e.tenant_id = @tenant_id AND e.deleted_at IS NULL;

-- name: FinanceExplainRoom :one
-- An entry that explains a check: its pocket, and what the check's gap leaves for it beside the others.
SELECT e.from_place, (k.expected - k.counted - coalesce((SELECT sum(o.amount) FROM finance_entries o
    WHERE o.check_id = k.id AND o.id <> e.id AND o.deleted_at IS NULL), 0))::bigint AS room
FROM finance_entries e
JOIN finance_checks k ON k.id = e.check_id AND k.deleted_at IS NULL
WHERE e.id = @id AND e.tenant_id = @tenant_id AND e.deleted_at IS NULL;

-- name: FinanceTargetsOK :one
-- The places (those given) and the store (if any) are the tenant's.
SELECT coalesce(
    (SELECT count(*) FROM finance_places p WHERE p.tenant_id = @tenant_id AND p.deleted_at IS NULL
        AND p.id IN (sqlc.narg(from_place)::uuid, sqlc.narg(to_place)::uuid))
        = (sqlc.narg(from_place)::uuid IS NOT NULL)::int + (sqlc.narg(to_place)::uuid IS NOT NULL)::int
    AND (sqlc.narg(store_id)::uuid IS NULL OR EXISTS (
        SELECT 1 FROM stores s WHERE s.id = sqlc.narg(store_id) AND s.tenant_id = @tenant_id)), false)::bool AS ok;

-- name: CreateFinanceEntry :one
INSERT INTO finance_entries (tenant_id, on_date, amount, from_place, to_place, type, title, store_id, check_id, note, photo_path, created_by)
VALUES (@tenant_id, @on_date, @amount, sqlc.narg(from_place), sqlc.narg(to_place), sqlc.narg(type), sqlc.narg(title), sqlc.narg(store_id),
    sqlc.narg(check_id), @note, sqlc.narg(photo_path), @created_by)
RETURNING id;

-- name: UpdateFinanceEntry :execrows
-- A typed entry changed by an admin; a new amount keeps the old one beside it. A check's explanation keeps its check.
UPDATE finance_entries
SET on_date = @on_date, amount = @amount, from_place = sqlc.narg(from_place), to_place = sqlc.narg(to_place), type = sqlc.narg(type), title = sqlc.narg(title),
    store_id = sqlc.narg(store_id), note = @note, photo_path = sqlc.narg(photo_path),
    amount_before = CASE WHEN amount <> @amount THEN amount ELSE amount_before END,
    updated_by = @updated_by, updated_at = now()
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: DeleteFinanceEntry :execrows
-- Soft. Again on a removed entry: the same answer.
UPDATE finance_entries
SET deleted_at = coalesce(deleted_at, now()), updated_by = @updated_by
WHERE id = @id AND tenant_id = @tenant_id;
