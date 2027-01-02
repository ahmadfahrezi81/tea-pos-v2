-- What the worker sends by itself (task 173): what a business changed about a message's times, and what
-- each run did. No settings row: the code's own times.
CREATE TABLE IF NOT EXISTS public.schedule_settings (
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    schedule text NOT NULL,
    is_on boolean NOT NULL,
    -- Minutes from midnight, WIB; once a day, until is from and every is 0.
    from_minute smallint NOT NULL CHECK (from_minute BETWEEN 0 AND 1439),
    until_minute smallint NOT NULL CHECK (until_minute BETWEEN from_minute AND 1439),
    every_minutes smallint NOT NULL CHECK (every_minutes >= 0),
    updated_by uuid NOT NULL REFERENCES public.users (id),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, schedule)
);

-- A log: removed after 30 days by the worker's cleanup.
CREATE TABLE IF NOT EXISTS public.schedule_runs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    -- None: the system's own, for every business.
    tenant_id uuid REFERENCES public.tenants (id),
    schedule text NOT NULL,
    due_at timestamptz NOT NULL,
    started_at timestamptz NOT NULL,
    -- None: still running, or the worker stopped in the middle.
    finished_at timestamptz,
    ok boolean NOT NULL DEFAULT false,
    tries smallint NOT NULL DEFAULT 1,
    sent integer NOT NULL DEFAULT 0,
    -- What it was about: the items, the stores.
    names text[] NOT NULL DEFAULT '{}',
    -- Never the same message twice.
    UNIQUE (tenant_id, schedule, due_at)
);
CREATE INDEX IF NOT EXISTS schedule_runs_newest ON public.schedule_runs (schedule, started_at DESC);

-- Go is the only way in.
ALTER TABLE public.schedule_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.schedule_runs ENABLE ROW LEVEL SECURITY;

-- When each kind of the app's own messages was last sent.
CREATE INDEX IF NOT EXISTS chat_messages_event ON public.chat_messages (tenant_id, event_type, created_at DESC) WHERE event_type IS NOT NULL;
