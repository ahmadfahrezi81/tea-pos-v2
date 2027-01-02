-- What dictation in the Assistant cost (task 170): it counts toward the business's daily limit. No
-- sound and no words are kept. Logs: removed after 30 days by the worker's cleanup.
CREATE TABLE IF NOT EXISTS public.assistant_dictations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    user_id uuid NOT NULL REFERENCES public.users (id),
    -- In US dollars.
    cost numeric(12, 8) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS assistant_dictations_tenant ON public.assistant_dictations (tenant_id, created_at);

-- Go is the only way in.
ALTER TABLE public.assistant_dictations ENABLE ROW LEVEL SECURITY;
