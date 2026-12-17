-- Task 123: each nightly backup writes how it went, so the morning check can tell the owner
-- when one failed or never ran. Additive: a new table nothing else reads.
CREATE TABLE IF NOT EXISTS public.backup_runs (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    at timestamptz NOT NULL DEFAULT now(),
    ok boolean NOT NULL,
    step text NOT NULL DEFAULT '',
    bytes bigint NOT NULL DEFAULT 0
);
ALTER TABLE public.backup_runs ENABLE ROW LEVEL SECURITY;
