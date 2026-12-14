-- Reactions take any emoji the apps draw; Go checks which (task 110).
ALTER TABLE public.chat_message_reactions DROP CONSTRAINT IF EXISTS chat_message_reactions_emoji_check;
