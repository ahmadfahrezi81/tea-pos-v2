-- name: LockFixDay :one
-- The day held while it is fixed, so a sale or a close waits for the recount.
SELECT d.id, d.store_id, d.date, (d.closed_at IS NOT NULL)::bool AS closed, d.opening_balance, d.actual_cash
FROM store_daily_summaries d
WHERE d.id = @id AND d.tenant_id = @tenant_id
FOR UPDATE;

-- name: SetOpeningBalance :exec
UPDATE store_daily_summaries SET opening_balance = @amount WHERE id = @id AND tenant_id = @tenant_id;

-- name: SetActualCash :exec
UPDATE store_daily_summaries SET actual_cash = @amount WHERE id = @id AND tenant_id = @tenant_id;

-- name: RecountDay :exec
-- After a fix the day's totals are counted again from its rows, as closing does; the gap follows.
WITH t AS (
    SELECT
        (SELECT COALESCE(sum(o.total_amount), 0) FROM store_orders o
            WHERE o.daily_summary_id = @id AND o.tenant_id = @tenant_id AND o.deleted_at IS NULL)::int AS sales,
        (SELECT count(*) FROM store_orders o
            WHERE o.daily_summary_id = @id AND o.tenant_id = @tenant_id AND o.deleted_at IS NULL)::int AS orders,
        (SELECT COALESCE(sum(i.quantity), 0) FROM store_order_items i JOIN store_orders o ON o.id = i.order_id
            WHERE o.daily_summary_id = @id AND o.tenant_id = @tenant_id AND o.deleted_at IS NULL)::int AS cups,
        (SELECT COALESCE(sum(e.amount), 0) FROM store_expenses e
            WHERE e.daily_summary_id = @id AND e.tenant_id = @tenant_id AND e.deleted_at IS NULL)::int AS expenses
)
UPDATE store_daily_summaries d SET
    total_sales = t.sales, total_orders = t.orders, total_cups = t.cups, total_expenses = t.expenses,
    expected_cash = d.opening_balance + t.sales - t.expenses,
    variance = CASE WHEN d.actual_cash IS NULL THEN d.variance ELSE d.actual_cash - (d.opening_balance + t.sales - t.expenses) END
FROM t
WHERE d.id = @id AND d.tenant_id = @tenant_id;

-- name: RecountDayCommissions :exec
-- Each person's cups on the day counted again, as closing does, unless their pay for it was sent.
WITH sold AS (
    SELECT s.user_id, count(DISTINCT o.id)::int AS orders, COALESCE(sum(i.quantity), 0)::int AS cups
    FROM store_sessions s
    JOIN store_orders o ON o.user_id = s.user_id AND o.store_id = s.store_id AND o.tenant_id = s.tenant_id
        AND o.created_at >= s.started_at AT TIME ZONE 'UTC'
        AND o.created_at < COALESCE(s.ended_at, now()) AT TIME ZONE 'UTC'
        AND o.deleted_at IS NULL
    LEFT JOIN store_order_items i ON i.order_id = o.id
    WHERE s.daily_summary_id = @day_id AND s.tenant_id = @tenant_id
    GROUP BY s.user_id
)
UPDATE payroll_commissions pc SET
    total_cups = COALESCE(sold.cups, 0), total_orders = COALESCE(sold.orders, 0),
    total_commission = COALESCE(sold.cups, 0) * pc.rate_per_cup
FROM payroll_commissions c
LEFT JOIN sold ON sold.user_id = c.user_id
WHERE pc.id = c.id AND c.daily_summary_id = @day_id AND c.tenant_id = @tenant_id
    AND NOT EXISTS (SELECT 1 FROM payroll_payouts p
        WHERE p.tenant_id = c.tenant_id AND p.user_id = c.user_id
            AND p.start_date <= c.date AND p.end_date >= c.date AND p.status <> 'pending');

-- name: DayPaySent :one
-- Whether anyone's pay covering the day was sent already: their commission stays as paid.
SELECT EXISTS (SELECT 1 FROM payroll_commissions c
    JOIN payroll_payouts p ON p.tenant_id = c.tenant_id AND p.user_id = c.user_id
        AND p.start_date <= c.date AND p.end_date >= c.date AND p.status <> 'pending'
    WHERE c.daily_summary_id = @day_id AND c.tenant_id = @tenant_id)::bool;

-- name: GetFixExpense :one
SELECT id, daily_summary_id, type, amount FROM store_expenses
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: UpdateExpense :exec
UPDATE store_expenses SET type = @type, amount = @amount WHERE id = @id AND tenant_id = @tenant_id;

-- name: DeleteExpense :exec
UPDATE store_expenses SET deleted_at = now(), deleted_by = @deleted_by
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: GetFixOrder :one
SELECT o.id, o.daily_summary_id, o.store_id, o.total_amount, o.created_at, st.name AS store_name
FROM store_orders o
JOIN stores st ON st.id = o.store_id
WHERE o.id = @id AND o.tenant_id = @tenant_id AND o.deleted_at IS NULL;

-- name: ListFixOrderItems :many
SELECT i.id, i.product_id, COALESCE(p.name, '')::text AS name, i.quantity, i.unit_price
FROM store_order_items i
LEFT JOIN tenant_products p ON p.id = i.product_id
WHERE i.order_id = @order_id
ORDER BY i.created_at, i.id;

-- name: SetOrderItemQuantity :exec
UPDATE store_order_items SET quantity = @quantity, total_price = unit_price * @quantity
WHERE id = @id AND order_id = @order_id;

-- name: RemoveOrderItem :exec
-- A line taken out of an order; the day's log keeps the order as it was.
DELETE FROM store_order_items WHERE id = @id AND order_id = @order_id;

-- name: SetOrderTotal :one
UPDATE store_orders o SET total_amount = (SELECT COALESCE(sum(i.total_price), 0) FROM store_order_items i WHERE i.order_id = o.id)
WHERE o.id = @id AND o.tenant_id = @tenant_id
RETURNING o.total_amount;

-- name: DeleteOrder :exec
UPDATE store_orders SET deleted_at = now(), deleted_by = @deleted_by
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;
