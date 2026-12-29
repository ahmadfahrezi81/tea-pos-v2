-- Stock is counted in whole units (packs, bottles), never in kg: how many cups one unit is enough for takes
-- the place of what 100 cups use, and a pack that holds more of another unit is gone. No item exists yet.
ALTER TABLE public.supply_items
    ADD COLUMN IF NOT EXISTS cups_each integer CHECK (cups_each BETWEEN 1 AND 99999),
    DROP COLUMN IF EXISTS pack_name,
    DROP COLUMN IF EXISTS pack_size,
    DROP COLUMN IF EXISTS per_100;
