-- name: ListSupplyItems :many
-- The items with their last count and what came in since, up to until. One item when id is given.
SELECT i.id, i.name, i.unit, i.watched, coalesce(i.market, '')::text AS market, coalesce(i.icon, '')::text AS icon, i.created_at,
    k.id AS check_id, k.at AS checked_at, coalesce(k.counted, 0)::float8 AS counted, coalesce(u.full_name, '')::text AS checked_by, coalesce(u.avatar_url, '')::text AS checked_by_avatar,
    coalesce(b.amount, 0)::float8 AS added
FROM supply_items i
LEFT JOIN LATERAL (
    SELECT c.id, c.at, c.counted, c.created_by FROM supply_checks c
    WHERE c.item_id = i.id AND c.deleted_at IS NULL
    ORDER BY c.at DESC LIMIT 1
) k ON true
LEFT JOIN users u ON u.id = k.created_by
LEFT JOIN LATERAL (
    SELECT sum(e.amount) AS amount FROM supply_entries e
    WHERE e.item_id = i.id AND e.deleted_at IS NULL
        AND (k.at IS NULL OR e.at > k.at) AND e.at <= @until
) b ON true
WHERE i.tenant_id = @tenant_id AND i.deleted_at IS NULL AND (sqlc.narg(id)::uuid IS NULL OR i.id = sqlc.narg(id))
ORDER BY lower(i.name);

-- name: LockSupplyItems :many
-- The items a write is about, held until it is saved, so two counts never both see the same last one.
SELECT id, unit FROM supply_items WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]) AND deleted_at IS NULL ORDER BY id FOR UPDATE;

-- name: ListSupplyCounts :many
-- The last counts of each item, the oldest first, with what was bought since the one before.
SELECT k.item_id, k.at, k.counted::float8 AS counted, coalesce(k.expected, 0)::float8 AS expected, (k.expected IS NULL)::bool AS first,
    coalesce((SELECT sum(e.amount) FROM supply_entries e WHERE e.item_id = k.item_id AND e.deleted_at IS NULL AND e.at > k.before AND e.at <= k.at), 0)::float8 AS bought
FROM supply_items i CROSS JOIN LATERAL (
    SELECT c.item_id, c.at, c.counted, c.expected, lag(c.at) OVER (ORDER BY c.at) AS before FROM supply_checks c
    WHERE c.item_id = i.id AND c.deleted_at IS NULL AND c.at >= @since ORDER BY c.at DESC LIMIT @row_limit
) k
WHERE i.tenant_id = @tenant_id AND i.deleted_at IS NULL AND (sqlc.narg(id)::uuid IS NULL OR i.id = sqlc.narg(id))
ORDER BY k.item_id, k.at;

-- name: SupplyCups :many
-- Cups sold in real stores from the first of these moments up to until, by product and by how many of the
-- moments had passed. They are sorted; v1's times have no zone and are UTC.
SELECT i.product_id, width_bucket(o.created_at, @ats::timestamp[])::int AS passed, sum(i.quantity)::bigint AS cups
FROM stores s
JOIN store_orders o ON o.store_id = s.id AND o.deleted_at IS NULL AND o.created_at >= @from_utc::timestamp AND o.created_at <= @until_utc::timestamp
JOIN store_order_items i ON i.order_id = o.id
WHERE s.tenant_id = @tenant_id AND s.status <> 'fake' AND i.product_id = ANY(@products::uuid[])
GROUP BY i.product_id, passed;

-- name: SupplyFirstDay :one
-- The first day a real store was open.
SELECT min(d.date)::date AS day FROM store_daily_summaries d JOIN stores s ON s.id = d.store_id AND s.status <> 'fake' WHERE d.tenant_id = @tenant_id;

-- name: LastStockCheck :one
-- The last stock check some of whose counts still stand.
SELECT s.at, coalesce(u.full_name, '')::text AS by FROM supply_stock_checks s LEFT JOIN users u ON u.id = s.created_by
WHERE s.tenant_id = @tenant_id AND EXISTS (SELECT 1 FROM supply_checks k WHERE k.stock_check_id = s.id AND k.deleted_at IS NULL)
ORDER BY s.at DESC LIMIT 1;

-- name: CreateStockCheck :one
INSERT INTO supply_stock_checks (tenant_id, at, created_by) VALUES (@tenant_id, @at, @created_by) RETURNING id;

-- name: SupplyLowDays :one
-- 0: nobody set it.
SELECT coalesce((SELECT low_days FROM supply_settings WHERE tenant_id = @tenant_id), 0)::int AS days;

-- name: SaveSupplyLowDays :exec
INSERT INTO supply_settings (tenant_id, low_days, updated_by) VALUES (@tenant_id, @days, @updated_by)
ON CONFLICT (tenant_id) DO UPDATE SET low_days = excluded.low_days, updated_by = excluded.updated_by, updated_at = now();

-- name: GetSupplyRecipe :one
SELECT r.groups, r.updated_at, coalesce(u.full_name, '')::text AS updated_by
FROM supply_recipes r LEFT JOIN users u ON u.id = r.updated_by WHERE r.tenant_id = @tenant_id;

-- name: SaveSupplyRecipe :execrows
-- Only over the one they saw (none: the first), so nobody's change is lost.
INSERT INTO supply_recipes (tenant_id, groups, updated_by) VALUES (@tenant_id, @groups, @updated_by)
ON CONFLICT (tenant_id) DO UPDATE SET groups = excluded.groups, updated_by = excluded.updated_by, updated_at = now()
WHERE date_trunc('second', supply_recipes.updated_at) = @seen::timestamptz;

-- name: CreateSupplyReceipt :one
INSERT INTO supply_receipts (tenant_id, photo, created_by) VALUES (@tenant_id, @photo, @created_by) RETURNING id;

-- name: GetSupplyReceipt :one
SELECT id, tenant_id, photo, status, found, created_by FROM supply_receipts WHERE id = @id;

-- name: SupplyReceiptRead :exec
UPDATE supply_receipts SET status = @status, found = @found WHERE id = @id;

-- name: DeleteOldSupplyReceipts :execrows
-- What was read on them; the photos stay, a purchase may have one as its receipt.
DELETE FROM supply_receipts WHERE created_at < now() - interval '30 days';

-- name: CreateSupplyItem :one
INSERT INTO supply_items (tenant_id, name, unit, watched, market, icon, created_by)
VALUES (@tenant_id, @name, @unit, @watched, sqlc.narg(market), sqlc.narg(icon), @created_by)
RETURNING id;

-- name: SupplyNameTaken :one
SELECT EXISTS (SELECT 1 FROM supply_items WHERE tenant_id = @tenant_id AND deleted_at IS NULL AND lower(name) = lower(@name)
    AND (sqlc.narg(except_id)::uuid IS NULL OR id <> sqlc.narg(except_id)))::bool AS taken;

-- name: UpdateSupplyItem :exec
UPDATE supply_items SET name = @name, unit = @unit, watched = @watched, market = sqlc.narg(market), icon = sqlc.narg(icon),
    updated_by = @updated_by, updated_at = now()
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: SupplyItemUsed :one
SELECT (EXISTS (SELECT 1 FROM supply_entries e WHERE e.item_id = @id) OR EXISTS (SELECT 1 FROM supply_checks c WHERE c.item_id = @id))::bool AS used;

-- name: DeleteSupplyItem :execrows
UPDATE supply_items SET deleted_at = now(), updated_by = @updated_by, updated_at = now()
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: CreateSupplyEntry :one
INSERT INTO supply_entries (tenant_id, item_id, amount, bought_on, at, note, created_by)
VALUES (@tenant_id, @item_id, @amount::float8, @bought_on, @at, @note, @created_by)
RETURNING id;

-- name: SameSupplyPurchase :one
-- The same item, amount and day was saved already.
SELECT EXISTS (SELECT 1 FROM supply_entries e
    WHERE e.tenant_id = @tenant_id AND e.item_id = @item_id AND e.deleted_at IS NULL
        AND e.bought_on = @bought_on AND e.amount = cast(@amount::float8 AS numeric(12, 3)))::bool AS same;

-- name: ListSupplyEntries :many
-- Purchases, newest first. A cost counts only while its spending is there; spending_items: how many purchases
-- it paid, removed ones too. ids: just those.
SELECT e.id, e.item_id, i.name AS item, i.unit, e.amount::float8 AS amount, coalesce(e.amount_before, 0)::float8 AS amount_before, e.bought_on, e.at,
    e.note, e.created_at, e.updated_at, coalesce(c.full_name, '')::text AS created_by, coalesce(u.full_name, '')::text AS updated_by,
    coalesce(e.price, 0)::bigint AS price, f.id AS spending_id, coalesce(f.amount, 0)::bigint AS spending,
    (SELECT count(*) FROM supply_entries o WHERE o.entry_id = f.id)::int AS spending_items
FROM supply_entries e
JOIN supply_items i ON i.id = e.item_id
LEFT JOIN users c ON c.id = e.created_by
LEFT JOIN users u ON u.id = e.updated_by
LEFT JOIN finance_entries f ON f.id = e.entry_id AND f.deleted_at IS NULL
WHERE e.tenant_id = @tenant_id AND e.deleted_at IS NULL
    AND (sqlc.narg(ids)::uuid[] IS NULL OR e.id = ANY(sqlc.narg(ids)::uuid[]))
    AND (NOT @no_price::bool OR (f.id IS NULL AND i.deleted_at IS NULL))
    AND (e.created_at, e.id) < (@cursor_at, @cursor_id::uuid)
ORDER BY e.created_at DESC, e.id DESC
LIMIT @row_limit;

-- name: SupplyStillNoPrice :many
-- Of these purchases, the ones without a price.
SELECT e.id FROM supply_entries e
LEFT JOIN finance_entries f ON f.id = e.entry_id AND f.deleted_at IS NULL
JOIN supply_items i ON i.id = e.item_id AND i.deleted_at IS NULL
WHERE e.tenant_id = @tenant_id AND e.id = ANY(@ids::uuid[]) AND e.deleted_at IS NULL AND f.id IS NULL;

-- name: SupplyPaidFrom :one
-- The pocket Supply was last paid from.
SELECT from_place FROM finance_entries
WHERE tenant_id = $1 AND type = 'supply' AND deleted_at IS NULL AND from_place IS NOT NULL
ORDER BY created_at DESC LIMIT 1;

-- name: ListSupplyHistory :many
-- Purchases and counts, by day and when they count from, newest first: of one item when item_id is given, of
-- some days when from_day is, the latest row_limit when that is.
SELECT l.*, i.name AS item, coalesce(i.icon, '')::text AS icon, i.unit, (i.deleted_at IS NOT NULL)::bool AS removed FROM (
    SELECT e.item_id, 'bought' AS kind, e.id, e.at, e.bought_on AS on_date, e.amount::float8 AS amount, coalesce(e.amount_before, 0)::float8 AS amount_before,
        0::float8 AS expected, false AS first, false AS latest, NULL::uuid AS stock_check_id, e.note, coalesce(c.full_name, '')::text AS created_by,
        coalesce(e.price, 0)::bigint AS price, f.id AS spending_id, coalesce(f.amount, 0)::bigint AS spending,
        (SELECT count(*) FROM supply_entries o WHERE o.entry_id = f.id)::int AS spending_items
    FROM supply_entries e
    LEFT JOIN users c ON c.id = e.created_by
    LEFT JOIN finance_entries f ON f.id = e.entry_id AND f.deleted_at IS NULL
    WHERE e.tenant_id = @tenant_id AND (sqlc.narg(item_id)::uuid IS NULL OR e.item_id = sqlc.narg(item_id)) AND e.deleted_at IS NULL
    UNION ALL
    SELECT k.item_id, 'check', k.id, k.at, (k.at AT TIME ZONE 'Asia/Jakarta')::date, k.counted::float8, 0, coalesce(k.expected, 0)::float8, k.expected IS NULL,
        NOT EXISTS (SELECT 1 FROM supply_checks l WHERE l.item_id = k.item_id AND l.deleted_at IS NULL AND l.at > k.at),
        k.stock_check_id, '', coalesce(c.full_name, ''), 0, NULL, 0, 0
    FROM supply_checks k
    LEFT JOIN users c ON c.id = k.created_by
    WHERE k.tenant_id = @tenant_id AND (sqlc.narg(item_id)::uuid IS NULL OR k.item_id = sqlc.narg(item_id)) AND k.deleted_at IS NULL
) l
JOIN supply_items i ON i.id = l.item_id
WHERE sqlc.narg(from_day)::date IS NULL OR l.on_date BETWEEN sqlc.narg(from_day) AND sqlc.narg(to_day)::date
ORDER BY l.on_date DESC, l.at DESC, l.id DESC
LIMIT sqlc.narg(row_limit)::int;

-- name: GetSupplyEntryForUpdate :one
SELECT e.id, e.item_id, i.name AS item, e.amount::float8 AS amount, e.bought_on, e.at, e.note, f.id AS spending_id, i.unit
FROM supply_entries e
JOIN supply_items i ON i.id = e.item_id
LEFT JOIN finance_entries f ON f.id = e.entry_id AND f.deleted_at IS NULL
WHERE e.id = @id AND e.tenant_id = @tenant_id AND e.deleted_at IS NULL
FOR UPDATE OF e;

-- name: UpdateSupplyEntry :exec
UPDATE supply_entries SET amount = @amount::float8, bought_on = @bought_on, at = @at, note = @note,
    amount_before = CASE WHEN amount <> cast(@amount::float8 AS numeric(12, 3)) THEN amount ELSE amount_before END,
    updated_by = @updated_by, updated_at = now()
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: DeleteSupplyEntry :execrows
-- Soft. Again on a removed one: the same answer. Its spending stays in Finance.
UPDATE supply_entries SET deleted_at = coalesce(deleted_at, now()), updated_by = @updated_by
WHERE id = @id AND tenant_id = @tenant_id;

-- name: SetSupplyCost :exec
UPDATE supply_entries SET entry_id = @entry_id, price = sqlc.narg(price),
    updated_by = CASE WHEN created_at < now() THEN @updated_by::uuid END, updated_at = CASE WHEN created_at < now() THEN now() END
WHERE id = @id AND tenant_id = @tenant_id;

-- name: SupplyPocketGap :one
-- The first count of a pocket on or after on_date, when it still misses at least amount: a purchase paid
-- before it is probably part of that. A pocket's first count misses nothing.
WITH g AS (
    SELECT k.id, k.at, (k.expected - k.counted - coalesce((SELECT sum(e.amount) FROM finance_entries e WHERE e.check_id = k.id AND e.deleted_at IS NULL), 0))::bigint AS room
    FROM finance_checks k
    WHERE k.place_id = @place_id AND k.tenant_id = @tenant_id AND k.deleted_at IS NULL AND (k.at AT TIME ZONE 'Asia/Jakarta')::date >= @on_date::date
        AND EXISTS (SELECT 1 FROM finance_checks f WHERE f.place_id = k.place_id AND f.deleted_at IS NULL AND f.at < k.at)
    ORDER BY k.at LIMIT 1
)
SELECT g.id, g.at, g.room FROM g WHERE g.room >= @amount::bigint;

-- name: SupplySpendingLinked :one
-- A spending made by a purchase that is still there.
SELECT EXISTS (SELECT 1 FROM supply_entries e WHERE e.entry_id = @entry_id AND e.tenant_id = @tenant_id AND e.deleted_at IS NULL)::bool AS linked;

-- name: FollowSupplySpending :exec
-- Before a spending's amount changes in Finance: a purchase that was all of it costs the new amount.
UPDATE supply_entries e SET price = @amount::bigint FROM finance_entries f
WHERE f.id = @entry_id AND f.tenant_id = @tenant_id AND f.deleted_at IS NULL AND e.entry_id = f.id AND e.price = f.amount;

-- name: KeepSupplySpending :exec
-- Before a pocket's count is taken back: what purchases cost stays, on its own.
UPDATE finance_entries f SET check_id = NULL
WHERE f.check_id = @check_id AND f.tenant_id = @tenant_id AND f.deleted_at IS NULL
    AND EXISTS (SELECT 1 FROM supply_entries e WHERE e.entry_id = f.id);

-- name: CreateSupplyCheck :one
INSERT INTO supply_checks (tenant_id, item_id, counted, expected, stock_check_id, at, created_by)
VALUES (@tenant_id, @item_id, @counted::float8, sqlc.narg(expected)::float8, sqlc.narg(stock_check_id), @at, @created_by)
RETURNING id;

-- name: GetSupplyCheck :one
SELECT k.id, k.item_id, i.name AS item,
    NOT EXISTS (SELECT 1 FROM supply_checks l WHERE l.item_id = k.item_id AND l.deleted_at IS NULL AND l.at > k.at)::bool AS latest
FROM supply_checks k JOIN supply_items i ON i.id = k.item_id
WHERE k.id = @id AND k.tenant_id = @tenant_id AND k.deleted_at IS NULL;

-- name: DeleteSupplyCheck :exec
UPDATE supply_checks SET deleted_at = now(), deleted_by = @deleted_by WHERE id = @id AND tenant_id = @tenant_id;

-- name: ListSupplyTenants :many
-- Businesses that keep stock of something.
SELECT DISTINCT tenant_id FROM supply_items WHERE deleted_at IS NULL;

-- name: KeepsSupply :one
SELECT EXISTS (SELECT 1 FROM supply_items WHERE tenant_id = @tenant_id AND deleted_at IS NULL);

-- name: TellSupply :execrows
-- 0 rows: it was told already.
INSERT INTO supply_told (tenant_id, item_id, reason, told_at) VALUES (@tenant_id, @item_id, @reason, @now)
ON CONFLICT (item_id, reason) WHERE ended_at IS NULL DO NOTHING;

-- name: EndSupplyTold :exec
-- low and holiday end when the item was bought since, or counted since and enough is there.
UPDATE supply_told t SET ended_at = @now
WHERE t.tenant_id = @tenant_id AND t.ended_at IS NULL AND t.told_at < @before AND (t.reason = 'low' OR t.reason LIKE 'holiday:%')
    AND (EXISTS (SELECT 1 FROM supply_entries e WHERE e.item_id = t.item_id AND e.deleted_at IS NULL AND e.created_at > t.told_at)
        OR (t.item_id = ANY(@enough::uuid[]) AND EXISTS (SELECT 1 FROM supply_checks k WHERE k.item_id = t.item_id AND k.deleted_at IS NULL AND k.at > t.told_at)));

-- name: EndSupplyMarketTold :exec
-- The market price came back down.
UPDATE supply_told SET ended_at = @now WHERE tenant_id = @tenant_id AND ended_at IS NULL AND reason = 'market';

-- name: SupplyLastPrices :many
-- What one unit cost at each item's last two priced purchases, the newest first.
WITH priced AS (
    SELECT e.item_id, e.id, e.bought_on, row_number() OVER (PARTITION BY e.item_id ORDER BY e.bought_on DESC, e.at DESC, e.id DESC) AS nth,
        (e.price / e.amount)::float8 AS unit_price
    FROM supply_entries e JOIN finance_entries f ON f.id = e.entry_id AND f.deleted_at IS NULL
    WHERE e.tenant_id = @tenant_id AND e.deleted_at IS NULL AND e.price IS NOT NULL
)
SELECT item_id, id, bought_on, unit_price FROM priced WHERE nth <= 2 ORDER BY item_id, nth;

-- name: SaveSupplyPrice :exec
INSERT INTO supply_prices (commodity, province, week, price, fetched_at) VALUES (@commodity, @province, @week, @price, @now)
ON CONFLICT (commodity, province, week) DO UPDATE SET price = excluded.price, fetched_at = excluded.fetched_at;

-- name: ListSupplyPrices :many
-- A commodity's weeks since from_week, newest first.
SELECT week, price, fetched_at FROM supply_prices
WHERE commodity = @commodity AND province = @province AND week >= @from_week ORDER BY week DESC;

-- name: SupplyMarketWatched :one
SELECT EXISTS (SELECT 1 FROM supply_items WHERE market = @commodity::text AND watched AND deleted_at IS NULL)::bool AS watched;
