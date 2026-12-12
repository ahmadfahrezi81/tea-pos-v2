-- Finance read payroll_payouts.total_pay, which nothing wrote (0 everywhere). From now on paying a payout keeps
-- what was really sent there (often rounded up); before that, a payout's pay is its approved commissions plus
-- approved claims, as v1 and v2's pay screens sum them (task 104). v1 never reads total_pay.
CREATE FUNCTION public.payout_pay(payout_id uuid) RETURNS bigint
    LANGUAGE sql STABLE
    AS $$
    SELECT CASE WHEN o.total_pay > 0 THEN round(o.total_pay)::bigint ELSE round(
        coalesce((SELECT sum(c.total_commission) FROM public.payroll_commissions c
            WHERE c.payout_id = o.id AND c.status = 'approved'), 0)
        + coalesce((SELECT sum(l.amount) FROM public.payroll_claims l
            WHERE l.payout_id = o.id AND l.status = 'approved'), 0))::bigint END
    FROM public.payroll_payouts o WHERE o.id = payout_pay.payout_id
$$;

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
WHERE e.deleted_at IS NULL
UNION ALL
SELECT 'move', e.id, e.tenant_id, e.to_place, e.on_date, e.created_at, e.amount, NULL
FROM public.finance_entries e
WHERE e.deleted_at IS NULL AND e.to_place IS NOT NULL;
