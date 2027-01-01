-- Supply (task 149): what we keep in stock, what was bought, and what was really there. New, empty tables;
-- what is left is worked out from them and the cups sold, never stored. Go is the only way in.
CREATE TABLE public.supply_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 60),
    -- g, kg, ml, l, pcs, bottle, pack, or any word typed by hand.
    unit text NOT NULL CHECK (char_length(unit) BETWEEN 1 AND 20),
    pack_name text CHECK (char_length(pack_name) BETWEEN 1 AND 20),
    pack_size numeric(12, 3) CHECK (pack_size > 0),
    -- How much 100 sold cups use (per cup would be rounded away); null: it does not go down by itself.
    per_100 numeric(12, 3) CHECK (per_100 > 0),
    cover_days integer NOT NULL DEFAULT 3 CHECK (cover_days BETWEEN 1 AND 60),
    -- Days between two reminders to check it; null: none.
    check_every integer CHECK (check_every BETWEEN 1 AND 90),
    watched boolean NOT NULL DEFAULT false,
    created_by uuid NOT NULL REFERENCES public.users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_by uuid REFERENCES public.users (id),
    updated_at timestamptz,
    deleted_at timestamptz,
    CHECK ((pack_name IS NULL) = (pack_size IS NULL))
);
CREATE UNIQUE INDEX supply_items_name ON public.supply_items (tenant_id, lower(name)) WHERE deleted_at IS NULL;

-- A count. cups and used: sold and taken out since the count before, by the use known then; null at the first.
CREATE TABLE public.supply_checks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    item_id uuid NOT NULL REFERENCES public.supply_items (id),
    counted numeric(12, 3) NOT NULL CHECK (counted >= 0),
    expected numeric(12, 3),
    cups integer,
    used numeric(12, 3),
    at timestamptz NOT NULL,
    created_by uuid NOT NULL REFERENCES public.users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    deleted_by uuid REFERENCES public.users (id),
    deleted_at timestamptz
);
CREATE INDEX supply_checks_item ON public.supply_checks (item_id, at DESC) WHERE deleted_at IS NULL;

CREATE TABLE public.supply_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    item_id uuid NOT NULL REFERENCES public.supply_items (id),
    kind text NOT NULL CHECK (kind IN ('bought', 'waste')),
    amount numeric(12, 3) NOT NULL CHECK (amount > 0),
    amount_before numeric(12, 3),
    bought_on date NOT NULL,
    -- When it counts from: what is left takes only what comes after the last count.
    at timestamptz NOT NULL,
    -- It explains this count's gap, so it is already inside it.
    check_id uuid REFERENCES public.supply_checks (id),
    -- Its own share of the cost, when known; the money itself is entry_id's, in Finance.
    price bigint CHECK (price > 0),
    entry_id uuid REFERENCES public.finance_entries (id),
    note text NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    created_by uuid NOT NULL REFERENCES public.users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_by uuid REFERENCES public.users (id),
    updated_at timestamptz,
    deleted_at timestamptz
);
CREATE INDEX supply_entries_item ON public.supply_entries (item_id, at DESC) WHERE deleted_at IS NULL;
CREATE INDEX supply_entries_tenant ON public.supply_entries (tenant_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX supply_entries_check ON public.supply_entries (check_id) WHERE check_id IS NOT NULL;
CREATE INDEX supply_entries_entry ON public.supply_entries (entry_id) WHERE entry_id IS NOT NULL;

ALTER TABLE public.supply_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.supply_checks ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.supply_entries ENABLE ROW LEVEL SECURITY;
