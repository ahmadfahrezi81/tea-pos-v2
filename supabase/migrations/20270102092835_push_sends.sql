-- Who a chat message's notification went to, and who got none and why (task 176). Never its text.
-- A log: removed after 30 days by the worker's cleanup.
CREATE TABLE IF NOT EXISTS public.push_sends (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    message_id uuid NOT NULL REFERENCES public.chat_messages (id),
    user_id uuid NOT NULL REFERENCES public.users (id),
    -- The phone (push_subscriptions.id, which may be gone since) and its app; none: skipped.
    subscription_id uuid,
    app text,
    result text NOT NULL CHECK (result IN ('sending', 'sent', 'failed', 'refused', 'gone', 'skipped')),
    -- What the push service answered, or why it was skipped.
    detail text NOT NULL DEFAULT '',
    tries smallint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    -- Never the same message twice to one phone.
    UNIQUE NULLS NOT DISTINCT (message_id, user_id, subscription_id)
);
CREATE INDEX IF NOT EXISTS push_sends_user ON public.push_sends (user_id, created_at DESC);

-- Go is the only way in.
ALTER TABLE public.push_sends ENABLE ROW LEVEL SECURITY;
