-- A phone's notifications end with its session (task 139): signed out, by itself or by an admin,
-- its subscription goes too. A link, not business data. Filled in as each phone starts the app.
ALTER TABLE public.push_subscriptions ADD COLUMN IF NOT EXISTS session_id uuid
    REFERENCES public.sessions (id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS push_subscriptions_session ON public.push_subscriptions (session_id);
