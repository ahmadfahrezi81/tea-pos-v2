-- A chat's turns are read whenever the chat opens, and checked when a chat is removed (task 135).
CREATE INDEX IF NOT EXISTS assistant_turns_chat ON public.assistant_turns (chat_id, created_at);
