-- The recipe as groups of lines people name themselves (task 159), in place of one text a model read: per line
-- what it is, how much a cup takes and one holds, in their words, and which items it is. JSON, so it can grow.
-- No recipe was written outside a laptop yet.
ALTER TABLE public.supply_recipes
    ADD COLUMN IF NOT EXISTS groups jsonb NOT NULL DEFAULT '[]',
    DROP COLUMN IF EXISTS body,
    DROP COLUMN IF EXISTS status,
    DROP COLUMN IF EXISTS understood;
