-- Task 122: every closed day agrees with its orders, so a store's Orders and Analytics show the
-- same orders and cups. Fixes what v1 left (orders with no day, orders gone from closed days).
-- Counted cash, expected cash and variance stay as they were: they are what was in the drawer.
-- Running it twice changes nothing.

-- 1. A closed day for each store and local date (UTC+7) whose orders have no day.
INSERT INTO public.store_daily_summaries (store_id, tenant_id, opened_by, closed_by, date, created_at, closed_at, notes)
SELECT o.store_id, o.tenant_id,
    (array_agg(o.user_id ORDER BY o.created_at))[1],
    (array_agg(o.user_id ORDER BY o.created_at))[1],
    (o.created_at + interval '7 hours')::date,
    min(o.created_at), max(o.created_at),
    'Added by task 122: orders with no day'
FROM public.store_orders o
WHERE o.daily_summary_id IS NULL AND o.deleted_at IS NULL
GROUP BY o.store_id, o.tenant_id, (o.created_at + interval '7 hours')::date
ON CONFLICT (store_id, date) DO NOTHING;

-- 2. Each such order joins its store's day of that date.
UPDATE public.store_orders o SET daily_summary_id = d.id
FROM public.store_daily_summaries d
WHERE o.daily_summary_id IS NULL AND o.deleted_at IS NULL
  AND d.store_id = o.store_id AND d.date = (o.created_at + interval '7 hours')::date;

-- 3. Every closed day's orders, cups and sales counted again from its orders.
WITH counted AS (
    SELECT d.id,
        (SELECT count(*) FROM public.store_orders o WHERE o.daily_summary_id = d.id AND o.deleted_at IS NULL)::int AS orders,
        (SELECT coalesce(sum(i.quantity), 0) FROM public.store_order_items i JOIN public.store_orders o ON o.id = i.order_id
            WHERE o.daily_summary_id = d.id AND o.deleted_at IS NULL)::int AS cups,
        (SELECT coalesce(sum(o.total_amount), 0) FROM public.store_orders o WHERE o.daily_summary_id = d.id AND o.deleted_at IS NULL)::int AS sales
    FROM public.store_daily_summaries d
    WHERE d.closed_at IS NOT NULL
)
UPDATE public.store_daily_summaries d
SET total_orders = c.orders, total_cups = c.cups, total_sales = c.sales
FROM counted c
WHERE c.id = d.id AND (d.total_orders, d.total_cups, d.total_sales) IS DISTINCT FROM (c.orders, c.cups, c.sales);
