-- The code a person in no business shows the owner, who types it in UAC to let them in (task 111).
-- A link, not business data: a new code replaces the old row.
CREATE TABLE IF NOT EXISTS public.user_join_codes (
    user_id uuid PRIMARY KEY REFERENCES public.users (id),
    code text NOT NULL UNIQUE CHECK (code ~ '^[0-9]{6}$'),
    expires_at timestamptz NOT NULL
);

-- Go is the only way in.
ALTER TABLE public.user_join_codes ENABLE ROW LEVEL SECURITY;
