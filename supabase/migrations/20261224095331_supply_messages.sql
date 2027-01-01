-- Supply's messages in VIP (task 151).
-- The market price an item goes with; null: none.
ALTER TABLE public.supply_items ADD COLUMN market text CHECK (market IN ('sugar'));

-- What VIP was already told about an item. One open row per reason, so nothing is said twice.
CREATE TABLE public.supply_told (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    item_id uuid NOT NULL REFERENCES public.supply_items (id),
    -- low, market, holiday:<its day> or price:<the purchase>
    reason text NOT NULL,
    told_at timestamptz NOT NULL DEFAULT now(),
    ended_at timestamptz
);
CREATE UNIQUE INDEX supply_told_open ON public.supply_told (item_id, reason) WHERE ended_at IS NULL;

-- Bank Indonesia's weekly prices, the same for every business.
CREATE TABLE public.supply_prices (
    commodity text NOT NULL,
    province text NOT NULL,
    -- The week's Monday.
    week date NOT NULL,
    price bigint NOT NULL CHECK (price > 0),
    fetched_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (commodity, province, week)
);

ALTER TABLE public.supply_told ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.supply_prices ENABLE ROW LEVEL SECURITY;
