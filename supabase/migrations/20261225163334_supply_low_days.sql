-- Under how many days an item is low (task 158): one number for every item. No row: the app's own number.
CREATE TABLE IF NOT EXISTS public.supply_settings (
    tenant_id uuid PRIMARY KEY REFERENCES public.tenants (id),
    low_days smallint NOT NULL CHECK (low_days BETWEEN 1 AND 14),
    updated_by uuid NOT NULL REFERENCES public.users (id),
    updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE public.supply_settings ENABLE ROW LEVEL SECURITY;
