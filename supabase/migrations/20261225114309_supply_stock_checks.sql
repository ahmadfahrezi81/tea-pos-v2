-- The stock check (task 158): every item adjusted at once, on Mondays. The app works out by itself how much a
-- cup takes, so an item no longer says it, nor when to buy or to check. No item exists yet.
CREATE TABLE IF NOT EXISTS public.supply_stock_checks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    at timestamptz NOT NULL,
    created_by uuid NOT NULL REFERENCES public.users (id),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS supply_stock_checks_tenant ON public.supply_stock_checks (tenant_id, at DESC);

ALTER TABLE public.supply_items
    DROP COLUMN IF EXISTS cups_each,
    DROP COLUMN IF EXISTS cover_days,
    DROP COLUMN IF EXISTS check_every;

-- Thrown away is an adjustment down, and a higher count is never a purchase: an entry is always a purchase,
-- and never explains a count. The cups between two counts are added up when they are needed.
ALTER TABLE public.supply_checks
    ADD COLUMN IF NOT EXISTS stock_check_id uuid REFERENCES public.supply_stock_checks (id),
    DROP COLUMN IF EXISTS cups,
    DROP COLUMN IF EXISTS used;
CREATE INDEX IF NOT EXISTS supply_checks_stock_check ON public.supply_checks (stock_check_id) WHERE stock_check_id IS NOT NULL;
ALTER TABLE public.supply_entries
    DROP COLUMN IF EXISTS kind,
    DROP COLUMN IF EXISTS check_id;

-- The recipe as people wrote it, and how the model read it: per item what a cup takes of what one holds.
CREATE TABLE IF NOT EXISTS public.supply_recipes (
    tenant_id uuid PRIMARY KEY REFERENCES public.tenants (id),
    body text NOT NULL CHECK (char_length(body) <= 4000),
    status text NOT NULL DEFAULT 'reading' CHECK (status IN ('reading', 'done', 'failed')),
    understood jsonb NOT NULL DEFAULT '[]',
    updated_by uuid NOT NULL REFERENCES public.users (id),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- A receipt's photo and what the model read on it, to fill in a purchase; a log, gone after 30 days.
CREATE TABLE IF NOT EXISTS public.supply_receipts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    photo text NOT NULL,
    status text NOT NULL DEFAULT 'reading' CHECK (status IN ('reading', 'done', 'failed')),
    found jsonb NOT NULL DEFAULT '{}',
    created_by uuid NOT NULL REFERENCES public.users (id),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS supply_receipts_created ON public.supply_receipts (created_at);
CREATE INDEX IF NOT EXISTS supply_receipts_tenant ON public.supply_receipts (tenant_id);

ALTER TABLE public.supply_stock_checks ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.supply_recipes ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.supply_receipts ENABLE ROW LEVEL SECURITY;
