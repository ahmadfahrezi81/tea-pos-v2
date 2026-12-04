-- A deleted store (task 084): hidden in v2, kept with its history; never hard deleted.
ALTER TABLE public.stores ADD COLUMN IF NOT EXISTS deleted_at timestamptz;
