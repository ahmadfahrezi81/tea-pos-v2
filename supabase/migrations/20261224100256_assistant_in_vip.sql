-- Tagging the Assistant in VIP (task 152).
-- It answers in chat as itself: a message with no person behind it.
ALTER TABLE public.chat_messages DROP CONSTRAINT IF EXISTS chat_messages_author_type_check;
ALTER TABLE public.chat_messages ADD CONSTRAINT chat_messages_author_type_check
    CHECK (author_type IN ('user', 'system', 'assistant'));

-- A thread's part of it: one per person who tagged it there. thread_id is the thread's first
-- message; null is one's own chat.
ALTER TABLE public.assistant_chats ADD COLUMN IF NOT EXISTS thread_id uuid REFERENCES public.chat_messages (id);
CREATE UNIQUE INDEX IF NOT EXISTS assistant_chats_thread ON public.assistant_chats (thread_id, user_id)
    WHERE thread_id IS NOT NULL;

-- message_id is the message that tagged it, answer_id its answer in the thread.
ALTER TABLE public.assistant_turns
    ADD COLUMN IF NOT EXISTS thread_id uuid REFERENCES public.chat_messages (id),
    ADD COLUMN IF NOT EXISTS message_id uuid REFERENCES public.chat_messages (id),
    ADD COLUMN IF NOT EXISTS answer_id uuid REFERENCES public.chat_messages (id);

-- One question at a time in one's own chat; in a thread a second one waits for the first.
DROP INDEX IF EXISTS public.assistant_turns_one_running;
CREATE UNIQUE INDEX assistant_turns_one_running ON public.assistant_turns (chat_id)
    WHERE status IN ('queued', 'running') AND thread_id IS NULL;
