-- The 2026-12-14 pay card was posted without @everyone (task 108); tag it, and any other since the tag began.
UPDATE public.chat_messages SET mention_everyone = true, changed_at = now()
WHERE author_type = 'system' AND event_type = 'pay_total'
  AND created_at >= '2026-12-07' AND NOT mention_everyone AND deleted_at IS NULL;
