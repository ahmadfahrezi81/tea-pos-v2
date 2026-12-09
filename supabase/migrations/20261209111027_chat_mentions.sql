-- Who a message names, saved once when it is written (task 102): Activity, its count, pushes and
-- the yellow row read these instead of searching the text.
ALTER TABLE public.chat_messages
    ADD COLUMN IF NOT EXISTS mentioned uuid[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS mention_everyone boolean NOT NULL DEFAULT false;

-- Older messages, as the text search found them; harmless to run twice.
UPDATE public.chat_messages m SET
    mention_everyone = position('@everyone' IN m.body) > 0,
    mentioned = coalesce(ARRAY(
        SELECT u.id FROM public.users u
        JOIN public.user_tenant_assignments a ON a.user_id = u.id AND a.tenant_id = m.tenant_id
        WHERE u.full_name <> '' AND position('@' || u.full_name IN m.body) > 0), '{}')
WHERE position('@' IN m.body) > 0;

-- The weather and pay cards of the last two weeks: their threads keep reaching everyone, as
-- they did before (task 081's rule, now this tag).
UPDATE public.chat_messages SET mention_everyone = true
WHERE author_type = 'system' AND event_type IN ('weather_day', 'pay_total')
  AND created_at > now() - interval '14 days' AND NOT mention_everyone;
