-- Each time someone's read mark moves forward, in a chat or a thread (task 109): a message's Seen by
-- time for a person is the first of these that reached it. A link, not business data: no soft delete.
CREATE TABLE IF NOT EXISTS public.chat_read_log (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES public.users (id),
    channel_id uuid NOT NULL REFERENCES public.chat_channels (id),
    root_id uuid REFERENCES public.chat_messages (id),
    read_to timestamptz NOT NULL,
    at timestamptz NOT NULL DEFAULT now()
);

-- One index for both: a thread's rows by its root, a chat's own rows by the channel.
CREATE INDEX IF NOT EXISTS chat_read_log_seen ON public.chat_read_log ((coalesce(root_id, channel_id)), read_to)
    INCLUDE (user_id, at);

-- Go is the only way in, as the other chat tables.
ALTER TABLE public.chat_read_log ENABLE ROW LEVEL SECURITY;
