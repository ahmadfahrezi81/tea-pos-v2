-- Per person and thread: how far they have read its replies (task 105), for a reply's Seen by.
-- A link, not business data: no soft delete.
CREATE TABLE IF NOT EXISTS public.chat_thread_reads (
    user_id uuid NOT NULL REFERENCES public.users (id),
    root_id uuid NOT NULL REFERENCES public.chat_messages (id),
    last_read_at timestamptz NOT NULL DEFAULT '-infinity',
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (root_id, user_id)
);

-- Go is the only way in, as the other chat tables.
ALTER TABLE public.chat_thread_reads ENABLE ROW LEVEL SECURITY;
