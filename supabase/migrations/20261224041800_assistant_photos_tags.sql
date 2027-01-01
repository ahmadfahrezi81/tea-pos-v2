-- A question to the Assistant can carry photos and tagged people (task 143). photos: [{path,
-- previewPath, width, height}], in Storage under the person's own folder; tagged: [{id, name}].
ALTER TABLE public.assistant_messages
    ADD COLUMN IF NOT EXISTS photos jsonb,
    ADD COLUMN IF NOT EXISTS tagged jsonb;
