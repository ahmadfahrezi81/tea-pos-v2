-- Finance pockets (task 104): a third pocket, Savings; every pocket counts from 0 until its first count;
-- money in from outside (the owner topping up). Finance's own tables only: v1 never reads them.
ALTER TABLE public.finance_places DROP CONSTRAINT finance_places_kind_check,
    ADD CONSTRAINT finance_places_kind_check CHECK (kind IN ('cash', 'bank', 'savings'));

-- Before its first count a pocket starts at 0 here: the first of the month it was made (December 2026 for
-- the first ones), so a month's days and pay show at once.
ALTER TABLE public.finance_places ADD COLUMN starts_at timestamptz;
UPDATE public.finance_places SET starts_at = '2026-12-01 00:00:00+07' WHERE starts_at IS NULL;
ALTER TABLE public.finance_places
    ALTER COLUMN starts_at SET DEFAULT (date_trunc('month', now() AT TIME ZONE 'Asia/Jakarta') AT TIME ZONE 'Asia/Jakarta'),
    ALTER COLUMN starts_at SET NOT NULL;
-- Savings beside the first pockets, from the same day, so the months before it still add up.
INSERT INTO public.finance_places (tenant_id, kind, starts_at)
SELECT DISTINCT tenant_id, 'savings', '2026-12-01 00:00:00+07'::timestamptz FROM public.finance_places
WHERE deleted_at IS NULL
ON CONFLICT (tenant_id, kind) WHERE deleted_at IS NULL DO NOTHING;

-- Spending leaves a place (a type); a move goes between two (no type); money in comes from outside into a
-- place, with where from as its type (owner or other).
ALTER TABLE public.finance_entries ALTER COLUMN from_place DROP NOT NULL,
    DROP CONSTRAINT finance_entries_check,
    DROP CONSTRAINT finance_entries_check1,
    ADD CONSTRAINT finance_entries_shape CHECK (
        (from_place IS NOT NULL AND to_place IS NULL AND type IS NOT NULL)
        OR (from_place IS NOT NULL AND to_place IS NOT NULL AND type IS NULL AND to_place <> from_place)
        OR (from_place IS NULL AND to_place IS NOT NULL AND type IN ('owner', 'other')));

-- Spending of type other may have its own name ("Gas for the motorbike").
ALTER TABLE public.finance_entries ADD COLUMN title text CHECK (char_length(title) <= 60);
-- What the amount was before its latest change, shown beside the new one.
ALTER TABLE public.finance_entries ADD COLUMN amount_before bigint;

CREATE OR REPLACE VIEW public.finance_lines WITH (security_invoker = true) AS
SELECT 'day'::text AS kind, d.id, d.tenant_id, p.id AS place_id, d.date AS on_date,
    (d.closed_at AT TIME ZONE 'UTC') AS at, (d.actual_cash - d.opening_balance)::bigint AS amount, NULL::uuid AS check_id
FROM public.store_daily_summaries d
JOIN public.finance_places p ON p.tenant_id = d.tenant_id AND p.kind = 'cash' AND p.deleted_at IS NULL
WHERE d.closed_at IS NOT NULL AND d.actual_cash IS NOT NULL
UNION ALL
SELECT 'payout', o.id, o.tenant_id, p.id, (o.paid_at AT TIME ZONE 'Asia/Jakarta')::date, o.paid_at,
    -public.payout_pay(o.id), NULL
FROM public.payroll_payouts o
JOIN public.finance_places p ON p.tenant_id = o.tenant_id AND p.kind = 'bank' AND p.deleted_at IS NULL
WHERE o.status = 'paid' AND o.paid_at IS NOT NULL
UNION ALL
SELECT CASE WHEN e.to_place IS NULL THEN 'spending' ELSE 'move' END, e.id, e.tenant_id, e.from_place, e.on_date,
    e.created_at, -e.amount, e.check_id
FROM public.finance_entries e
WHERE e.deleted_at IS NULL AND e.from_place IS NOT NULL
UNION ALL
SELECT CASE WHEN e.from_place IS NULL THEN 'in' ELSE 'move' END, e.id, e.tenant_id, e.to_place, e.on_date,
    e.created_at, e.amount, NULL
FROM public.finance_entries e
WHERE e.deleted_at IS NULL AND e.to_place IS NOT NULL;
