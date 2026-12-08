-- Finance (task 097): where the company's money sits, what was typed by hand, and the balance checks.
-- Closed days, store expenses and payouts are read where they live, never copied. New, empty tables; nothing v1 reads.
CREATE TABLE public.finance_places (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    name text NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 60),
    kind text NOT NULL CHECK (kind IN ('cash', 'bank')),
    -- Where a closed day's cash goes, and where pay is paid from: one place each.
    gets_days boolean NOT NULL DEFAULT false,
    pays_payouts boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE UNIQUE INDEX finance_places_days ON public.finance_places (tenant_id) WHERE gets_days AND deleted_at IS NULL;
CREATE UNIQUE INDEX finance_places_payouts ON public.finance_places (tenant_id) WHERE pays_payouts AND deleted_at IS NULL;

CREATE TABLE public.finance_checks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    place_id uuid NOT NULL REFERENCES public.finance_places (id),
    at timestamptz NOT NULL DEFAULT now(),
    -- What was really there, and what the app expected then (the counted itself at a place's first check).
    counted bigint NOT NULL CHECK (counted >= 0),
    expected bigint NOT NULL,
    created_by uuid NOT NULL REFERENCES public.users (id)
);
CREATE INDEX finance_checks_place ON public.finance_checks (place_id, at DESC);

-- Typed by hand: spending (from a place), or a move (from and to). Rupiah, never a float.
CREATE TABLE public.finance_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    on_date date NOT NULL,
    amount bigint NOT NULL CHECK (amount > 0),
    from_place uuid NOT NULL REFERENCES public.finance_places (id),
    to_place uuid REFERENCES public.finance_places (id),
    type text CHECK (type IN ('supply', 'rent', 'utilities', 'equipment', 'transport', 'owner', 'other')),
    store_id uuid REFERENCES public.stores (id),
    -- Typed to explain a check's gap: already inside that check's count.
    check_id uuid REFERENCES public.finance_checks (id),
    note text NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    photo_path text,
    created_by uuid NOT NULL REFERENCES public.users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_by uuid REFERENCES public.users (id),
    updated_at timestamptz,
    change_reason text,
    deleted_at timestamptz,
    deleted_reason text,
    -- Spending has a type; a move has a place to go to, and no type.
    CHECK ((to_place IS NULL) = (type IS NOT NULL)),
    CHECK (to_place IS DISTINCT FROM from_place)
);
CREATE INDEX finance_entries_tenant_day ON public.finance_entries (tenant_id, on_date) WHERE deleted_at IS NULL;

-- Go is the only way in: v1's browser carries the Supabase key.
ALTER TABLE public.finance_places ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.finance_checks ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.finance_entries ENABLE ROW LEVEL SECURITY;

-- Every line that moves a place's money, signed (+ in, − out), one row per place: a move is two rows.
-- A closed day puts its counted cash less the morning float (it goes back out next morning) into the days place;
-- store expenses are already out of that cash. A paid payout leaves the payouts place.
-- security_invoker: the view keeps the tables' RLS, so the Supabase key reads nothing through it.
CREATE VIEW public.finance_lines WITH (security_invoker = true) AS
SELECT 'day'::text AS kind, d.id, d.tenant_id, p.id AS place_id, d.date AS on_date,
    (d.closed_at AT TIME ZONE 'UTC') AS at, (d.actual_cash - d.opening_balance)::bigint AS amount, NULL::uuid AS check_id
FROM public.store_daily_summaries d
JOIN public.finance_places p ON p.tenant_id = d.tenant_id AND p.gets_days AND p.deleted_at IS NULL
WHERE d.closed_at IS NOT NULL AND d.actual_cash IS NOT NULL
UNION ALL
SELECT 'payout', o.id, o.tenant_id, p.id, (o.paid_at AT TIME ZONE 'Asia/Jakarta')::date, o.paid_at,
    -round(o.total_pay)::bigint, NULL
FROM public.payroll_payouts o
JOIN public.finance_places p ON p.tenant_id = o.tenant_id AND p.pays_payouts AND p.deleted_at IS NULL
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
