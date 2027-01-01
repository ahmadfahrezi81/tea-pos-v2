-- The message a thread's reply answers, shown quoted above it (task 166). thread_root_id already
-- holds the thread's first message there.
ALTER TABLE public.chat_messages ADD COLUMN IF NOT EXISTS quote_id uuid REFERENCES public.chat_messages (id);
