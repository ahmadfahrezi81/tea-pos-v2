-- Which drinks a supply item goes in (task 157): only which, no amounts. A link, so removing one deletes the row.
CREATE TABLE public.supply_item_products (
    item_id uuid NOT NULL REFERENCES public.supply_items (id),
    product_id uuid NOT NULL REFERENCES public.tenant_products (id),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (item_id, product_id)
);
CREATE INDEX supply_item_products_product ON public.supply_item_products (product_id);
CREATE INDEX supply_item_products_tenant ON public.supply_item_products (tenant_id);

ALTER TABLE public.supply_item_products ENABLE ROW LEVEL SECURITY;
