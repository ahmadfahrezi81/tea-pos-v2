-- The picture an item was given; null: guessed from its name.
ALTER TABLE public.supply_items ADD COLUMN IF NOT EXISTS icon text CHECK (char_length(icon) BETWEEN 1 AND 20);
