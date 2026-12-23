-- Thumbs up and down on the Assistant's answers (task 142): down stays marked_wrong_at, up is new.
-- One answer has one of the two, or neither once it is taken back.
ALTER TABLE public.assistant_turns
    ADD COLUMN IF NOT EXISTS marked_good_at timestamptz;
