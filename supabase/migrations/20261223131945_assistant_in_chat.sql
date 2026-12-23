-- The Assistant in chat (task 137): a card remembers how it ended, an answer can carry one card
-- that opens a screen, an answer can be marked wrong, and how far the person has read.
ALTER TABLE public.assistant_messages
    ADD COLUMN IF NOT EXISTS decided_at timestamptz,
    ADD COLUMN IF NOT EXISTS result text CHECK (result IN ('confirmed', 'cancelled', 'changed')),
    ADD COLUMN IF NOT EXISTS link jsonb;

ALTER TABLE public.assistant_turns
    ADD COLUMN IF NOT EXISTS marked_wrong_at timestamptz;

-- Chats from before this count as read.
ALTER TABLE public.assistant_chats
    ADD COLUMN IF NOT EXISTS read_at timestamptz NOT NULL DEFAULT now();

-- The chat is read newest first, on every change of it.
CREATE INDEX IF NOT EXISTS assistant_messages_chat_created_idx
    ON public.assistant_messages (chat_id, created_at DESC, id DESC);
