-- Threads (task 079): a reply in a thread stays in its thread, not in the chat. Additive only:
-- old replies (quoted in the chat) keep false and still show where they were.
ALTER TABLE public.chat_messages ADD COLUMN in_thread boolean NOT NULL DEFAULT false;
