-- What a tapped card saved (task 150): a purchase's ids, so the card can ask for their price until it is known.
ALTER TABLE public.assistant_messages
    ADD COLUMN IF NOT EXISTS saved uuid[];
