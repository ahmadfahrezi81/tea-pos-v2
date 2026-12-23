-- The fake users staging's end-to-end tests sign in as, through the test sign-in.
-- Run before every e2e run; safe to run again. Touches only test- tenants, never real data.
-- Ids: 0000e2e0-...-T where T is the tenant's letter.

INSERT INTO public.tenants (id, name, slug) VALUES
    ('0000e2e0-0000-0000-0000-00000000000a', 'Test A', 'test-a'),
    ('0000e2e0-0000-0000-0000-00000000000b', 'Test B', 'test-b')
ON CONFLICT (id) DO NOTHING;

INSERT INTO public.stores (id, tenant_id, name, status) VALUES
    ('0000e2e0-0000-0000-0010-00000000000a', '0000e2e0-0000-0000-0000-00000000000a', 'Test A Central', 'active'),
    ('0000e2e0-0000-0000-0011-00000000000a', '0000e2e0-0000-0000-0000-00000000000a', 'Test A North', 'active'),
    ('0000e2e0-0000-0000-0010-00000000000b', '0000e2e0-0000-0000-0000-00000000000b', 'Test B Central', 'active'),
    ('0000e2e0-0000-0000-0011-00000000000b', '0000e2e0-0000-0000-0000-00000000000b', 'Test B North', 'active')
ON CONFLICT (id) DO NOTHING;

INSERT INTO auth.users (id, email) VALUES
    ('0000e2e0-0000-0000-0001-00000000000a', 'seller@test-a.test'),
    ('0000e2e0-0000-0000-0002-00000000000a', 'admin@test-a.test'),
    ('0000e2e0-0000-0000-0003-00000000000a', 'inactive@test-a.test'),
    ('0000e2e0-0000-0000-0001-00000000000b', 'seller@test-b.test'),
    ('0000e2e0-0000-0000-0002-00000000000b', 'admin@test-b.test')
ON CONFLICT (id) DO NOTHING;

INSERT INTO public.users (id, email, full_name, role, status) VALUES
    ('0000e2e0-0000-0000-0001-00000000000a', 'seller@test-a.test', 'Test Seller A', 'USER', 'active'),
    ('0000e2e0-0000-0000-0002-00000000000a', 'admin@test-a.test', 'Test Admin A', 'ADMIN', 'active'),
    ('0000e2e0-0000-0000-0003-00000000000a', 'inactive@test-a.test', 'Test Inactive A', 'USER', 'inactive'),
    ('0000e2e0-0000-0000-0001-00000000000b', 'seller@test-b.test', 'Test Seller B', 'USER', 'active'),
    ('0000e2e0-0000-0000-0002-00000000000b', 'admin@test-b.test', 'Test Admin B', 'ADMIN', 'active')
ON CONFLICT (id) DO NOTHING;

INSERT INTO public.user_tenant_assignments (tenant_id, user_id) VALUES
    ('0000e2e0-0000-0000-0000-00000000000a', '0000e2e0-0000-0000-0001-00000000000a'),
    ('0000e2e0-0000-0000-0000-00000000000a', '0000e2e0-0000-0000-0002-00000000000a'),
    ('0000e2e0-0000-0000-0000-00000000000a', '0000e2e0-0000-0000-0003-00000000000a'),
    ('0000e2e0-0000-0000-0000-00000000000b', '0000e2e0-0000-0000-0001-00000000000b'),
    ('0000e2e0-0000-0000-0000-00000000000b', '0000e2e0-0000-0000-0002-00000000000b')
ON CONFLICT (tenant_id, user_id) DO NOTHING;

-- Seller A works at Central (default) only; Seller B at B Central.
INSERT INTO public.user_store_assignments (user_id, store_id, is_default) VALUES
    ('0000e2e0-0000-0000-0001-00000000000a', '0000e2e0-0000-0000-0010-00000000000a', true),
    ('0000e2e0-0000-0000-0001-00000000000b', '0000e2e0-0000-0000-0010-00000000000b', true)
ON CONFLICT (user_id, store_id) DO NOTHING;

-- Test A's last 60 days of closed days (and today open), so the Store tab has something to
-- show. New days are added as days pass; their totals come from their orders, below.
INSERT INTO public.store_daily_summaries (store_id, tenant_id, opened_by, date, created_at, closed_at)
SELECT s.id, '0000e2e0-0000-0000-0000-00000000000a', '0000e2e0-0000-0000-0001-00000000000a', d::date,
    -- Opened 08:00 and closed 22:00 WIB, held as UTC like the old app's; today stays open.
    d + interval '1 hour',
    CASE WHEN d::date < (now() AT TIME ZONE 'Asia/Jakarta')::date THEN d + interval '15 hours' END
FROM (VALUES ('0000e2e0-0000-0000-0010-00000000000a'::uuid), ('0000e2e0-0000-0000-0011-00000000000a'::uuid)) AS s (id),
    generate_series((now() AT TIME ZONE 'Asia/Jakarta')::date - 60, (now() AT TIME ZONE 'Asia/Jakarta')::date, interval '1 day') AS d
ON CONFLICT (store_id, date) DO UPDATE SET created_at = EXCLUDED.created_at, closed_at = EXCLUDED.closed_at;

-- Two products and every one of those days' orders (made up, the same ids every run): 20 a day at
-- Central, 11 to 17 at North.
INSERT INTO public.tenant_products (id, tenant_id, name, price, status) VALUES
    ('0000e2e0-0000-0000-00e1-00000000000a', '0000e2e0-0000-0000-0000-00000000000a', 'Test Tea', 8000, 'active'),
    ('0000e2e0-0000-0000-00e2-00000000000a', '0000e2e0-0000-0000-0000-00000000000a', 'Test Milk Tea', 10000, 'active')
ON CONFLICT (id) DO NOTHING;

INSERT INTO public.store_orders (id, store_id, user_id, total_amount, tenant_id, daily_summary_id, created_at)
SELECT md5('e2e-order-' || s.key || d.date || '-' || n)::uuid, d.store_id, '0000e2e0-0000-0000-0001-00000000000a',
    CASE WHEN n % 3 = 0 THEN 10000 ELSE 8000 * (1 + n % 2) END, '0000e2e0-0000-0000-0000-00000000000a', d.id,
    -- From 08:25 WIB, every 25 minutes; created_at holds UTC.
    d.date + interval '1 hour' + n * interval '25 minutes'
FROM (VALUES ('0000e2e0-0000-0000-0010-00000000000a'::uuid, ''), ('0000e2e0-0000-0000-0011-00000000000a'::uuid, 'north-')) AS s (id, key)
JOIN public.store_daily_summaries d ON d.store_id = s.id AND d.date >= (now() AT TIME ZONE 'Asia/Jakarta')::date - 60,
    LATERAL generate_series(1, CASE s.key WHEN '' THEN 20 ELSE 11 + extract(doy FROM d.date)::int % 7 END) AS n
ON CONFLICT (id) DO NOTHING;

INSERT INTO public.store_order_items (id, order_id, product_id, quantity, unit_price, total_price, tenant_id)
SELECT md5('e2e-item-' || o.id)::uuid, o.id,
    CASE WHEN o.total_amount = 10000 THEN '0000e2e0-0000-0000-00e2-00000000000a'::uuid ELSE '0000e2e0-0000-0000-00e1-00000000000a'::uuid END,
    CASE WHEN o.total_amount = 10000 THEN 1 ELSE o.total_amount / 8000 END,
    CASE WHEN o.total_amount = 10000 THEN 10000 ELSE 8000 END, o.total_amount, o.tenant_id
FROM public.store_orders o
WHERE o.tenant_id = '0000e2e0-0000-0000-0000-00000000000a'
    -- Only the seed's own orders: the seller test's already have their items.
    AND NOT EXISTS (SELECT 1 FROM public.store_order_items x WHERE x.order_id = o.id)
ON CONFLICT (id) DO NOTHING;

-- Each day's totals from its orders, so every screen and tool shows the same numbers. The cash
-- counted matches, except on the days the seller test closed: it counts Rp 0.
UPDATE public.store_daily_summaries d
SET total_sales = t.sales, total_orders = t.orders, total_cups = t.cups, expected_cash = t.expected,
    actual_cash = CASE WHEN d.variance < 0 THEN 0 ELSE t.expected END,
    variance = CASE WHEN d.variance < 0 THEN -t.expected ELSE 0 END
FROM (
    SELECT s.id, o.sales, o.orders, o.cups, (s.opening_balance + o.sales - s.total_expenses)::int AS expected
    FROM public.store_daily_summaries s,
        LATERAL (SELECT coalesce(sum(x.total_amount), 0) AS sales, count(*) AS orders,
            coalesce(sum((SELECT sum(i.quantity) FROM public.store_order_items i WHERE i.order_id = x.id)), 0) AS cups
            FROM public.store_orders x WHERE x.daily_summary_id = s.id AND x.deleted_at IS NULL) AS o
    WHERE s.tenant_id = '0000e2e0-0000-0000-0000-00000000000a'
) AS t
WHERE d.id = t.id AND (d.total_sales, d.total_orders, d.total_cups, d.expected_cash) IS DISTINCT FROM (t.sales, t.orders, t.cups, t.expected);

-- A run that stopped halfway leaves a session on: the seller test starts with nobody selling.
UPDATE public.store_sessions SET status = 'ended', ended_at = now()
WHERE tenant_id = '0000e2e0-0000-0000-0000-00000000000a' AND status = 'active';

-- Chat (not read from the old role): Test Admin A a chat admin, Test Seller A a member, and one group
-- the Assistant's e2e posts go into, so they never pile up in General or a store's chat.
INSERT INTO public.user_app_access (tenant_id, user_id, app, access) VALUES
    ('0000e2e0-0000-0000-0000-00000000000a', '0000e2e0-0000-0000-0002-00000000000a', 'chat', 'admin'),
    ('0000e2e0-0000-0000-0000-00000000000a', '0000e2e0-0000-0000-0002-00000000000a', 'finance', 'admin'),
    ('0000e2e0-0000-0000-0000-00000000000a', '0000e2e0-0000-0000-0001-00000000000a', 'chat', 'member')
ON CONFLICT (tenant_id, user_id, app) DO NOTHING;

INSERT INTO public.chat_channels (id, tenant_id, kind, name, created_by) VALUES
    ('0000e2e0-0000-0000-00c1-00000000000a', '0000e2e0-0000-0000-0000-00000000000a', 'group', 'Test Assistant', '0000e2e0-0000-0000-0002-00000000000a')
ON CONFLICT (id) DO NOTHING;

INSERT INTO public.chat_channel_members (channel_id, user_id, added_by) VALUES
    ('0000e2e0-0000-0000-00c1-00000000000a', '0000e2e0-0000-0000-0002-00000000000a', '0000e2e0-0000-0000-0002-00000000000a'),
    ('0000e2e0-0000-0000-00c1-00000000000a', '0000e2e0-0000-0000-0001-00000000000a', '0000e2e0-0000-0000-0002-00000000000a')
ON CONFLICT DO NOTHING;

-- Pay: Test Seller A earns 500 a cup, so a closed day's commission has an amount; a claim type,
-- and today's claim waiting in their current payout (once a closed day has made one).
INSERT INTO public.payroll_commission_configs (id, tenant_id, name, slug, rate_per_cup) VALUES
    ('0000e2e0-0000-0000-00c2-00000000000a', '0000e2e0-0000-0000-0000-00000000000a', 'Test Seller', 'TEST_SELLER', 500)
ON CONFLICT (id) DO NOTHING;

INSERT INTO public.payroll_user_info (tenant_id, user_id, commission_config_id) VALUES
    ('0000e2e0-0000-0000-0000-00000000000a', '0000e2e0-0000-0000-0001-00000000000a', '0000e2e0-0000-0000-00c2-00000000000a')
ON CONFLICT (tenant_id, user_id) DO UPDATE SET commission_config_id = EXCLUDED.commission_config_id;

INSERT INTO public.payroll_claim_configs (id, tenant_id, name, slug, frequency, amount) VALUES
    ('0000e2e0-0000-0000-00c3-00000000000a', '0000e2e0-0000-0000-0000-00000000000a', 'Test Transport', 'test_transport', 'daily', 15000)
ON CONFLICT (id) DO NOTHING;

INSERT INTO public.payroll_user_claim_assignments (tenant_id, user_id, claim_config_id)
SELECT '0000e2e0-0000-0000-0000-00000000000a', '0000e2e0-0000-0000-0001-00000000000a', '0000e2e0-0000-0000-00c3-00000000000a'
WHERE NOT EXISTS (SELECT 1 FROM public.payroll_user_claim_assignments
    WHERE user_id = '0000e2e0-0000-0000-0001-00000000000a' AND claim_config_id = '0000e2e0-0000-0000-00c3-00000000000a');

-- One a day at most (a daily claim's unique index): a decided one stays decided.
INSERT INTO public.payroll_claims (tenant_id, user_id, claim_config_id, frequency, amount, date, notes, payout_id)
SELECT p.tenant_id, p.user_id, '0000e2e0-0000-0000-00c3-00000000000a', 'daily', 15000, (now() AT TIME ZONE 'Asia/Jakarta')::date, 'Test claim', p.id
FROM public.payroll_payouts p
WHERE p.tenant_id = '0000e2e0-0000-0000-0000-00000000000a' AND p.user_id = '0000e2e0-0000-0000-0001-00000000000a' AND p.status = 'pending'
    AND (now() AT TIME ZONE 'Asia/Jakarta')::date BETWEEN p.start_date AND p.end_date
ON CONFLICT DO NOTHING;
