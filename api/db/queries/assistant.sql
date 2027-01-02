-- name: CreateAssistantChat :one
INSERT INTO assistant_chats (tenant_id, user_id) VALUES ($1, $2) RETURNING id;

-- name: AssistantThreadChat :one
-- The person's part of a thread in VIP (task 152), made the first time they tag it there.
INSERT INTO assistant_chats (tenant_id, user_id, thread_id) VALUES (@tenant_id, @user_id, @thread_id::uuid)
ON CONFLICT (thread_id, user_id) WHERE thread_id IS NOT NULL DO UPDATE SET last_at = now()
RETURNING id;

-- name: TouchAssistantChat :exec
UPDATE assistant_chats SET last_at = now() WHERE id = $1;

-- name: CreateAssistantTurn :one
-- Refused by assistant_turns_one_running while one's own chat has a turn queued or running.
INSERT INTO assistant_turns (chat_id, tenant_id, user_id, session_id, thread_id, message_id)
VALUES (@chat_id, @tenant_id, @user_id, @session_id, sqlc.narg(thread_id)::uuid, sqlc.narg(message_id)::uuid)
RETURNING id;

-- name: GetAssistantTurn :one
SELECT t.id, t.chat_id, t.tenant_id, t.user_id, t.session_id, t.status, t.created_at,
    tn.slug AS tenant_slug,
    -- The app they asked in; '' once that session ended, which ends the turn too.
    coalesce((SELECT s.app FROM sessions s WHERE s.id = t.session_id), '')::text AS app,
    -- In a thread in VIP (task 152): where, the message that tagged it, and whether it is gone.
    t.thread_id, t.message_id, cm.channel_id, coalesce(cm.deleted_at IS NOT NULL OR root.deleted_at IS NOT NULL, false)::bool AS message_gone,
    coalesce(u.preferred_language, '')::text AS language, u.full_name
FROM assistant_turns t
JOIN tenants tn ON tn.id = t.tenant_id
JOIN users u ON u.id = t.user_id
LEFT JOIN chat_messages cm ON cm.id = t.message_id
LEFT JOIN chat_messages root ON root.id = t.thread_id
WHERE t.id = $1;

-- name: StartAssistantTurn :execrows
-- Queued or running (a retry carries on); 0 once it has ended, or while the same person's earlier
-- question in the thread is being answered (10 minutes at most: one stuck holds nobody).
UPDATE assistant_turns t SET status = 'running'
WHERE t.id = $1 AND t.status IN ('queued', 'running')
    AND NOT EXISTS (
        SELECT 1 FROM assistant_turns e
        WHERE e.chat_id = t.chat_id AND t.thread_id IS NOT NULL AND e.status IN ('queued', 'running')
            AND (e.created_at, e.id) < (t.created_at, t.id) AND e.created_at > now() - interval '10 minutes');

-- name: FinishAssistantTurn :exec
-- The turn's end and its numbers, and its chat as used now, in one statement. A Supply card it made
-- closes the ones of its kind still waiting: the new one holds what still stands. A change (task 162) or a
-- post (task 163) closes only the one it says it replaces, by something that card shows. One the same
-- answer replaced was never shown, so it is no card at all.
WITH t AS (
    UPDATE assistant_turns u
    SET status = @status, error = @error, model = @model, host = @host, model_calls = @model_calls,
        tool_calls = @tool_calls, tokens_in = @tokens_in, tokens_cached = @tokens_cached,
        tokens_out = @tokens_out, cost = @cost::float8, ms = @ms, finished_at = now()
    WHERE u.id = @id
    RETURNING u.id, u.chat_id, u.status
), replaced AS (
    UPDATE assistant_messages o SET result = 'cancelled', decided_at = now(),
        preview = CASE WHEN o.turn_id = t.id THEN NULL ELSE o.preview END
    FROM t
    WHERE t.status = 'done' AND o.chat_id = t.chat_id AND o.preview IS NOT NULL AND o.result IS NULL
        AND o.created_at > now() - interval '1 hour' AND (o.tool_name IN ('buy', 'check', 'cost', 'post') OR starts_with(o.tool_name, 'change_'))
        AND EXISTS (
            SELECT 1 FROM assistant_messages n
            WHERE n.turn_id = t.id AND n.preview IS NOT NULL AND n.tool_name = o.tool_name AND n.seq > o.seq
                -- Two purchases asked for at once both stand.
                AND (o.turn_id <> t.id OR n.tool_name NOT IN ('buy', 'check', 'cost'))
                AND CASE WHEN (n.tool_name = 'post' OR starts_with(n.tool_name, 'change_')) AND n.preview IS NOT NULL
                    THEN strpos(o.content, nullif(n.content::jsonb ->> 'replaces', '')) > 0 ELSE true END
        )
)
UPDATE assistant_chats c SET last_at = now() FROM t WHERE c.id = t.chat_id;

-- name: AssistantSpentSince :one
-- What a business's turns and dictation cost since a time (the daily cap).
SELECT (
    (SELECT coalesce(sum(t.cost), 0) FROM assistant_turns t WHERE t.tenant_id = $1 AND t.created_at >= $2)
    + (SELECT coalesce(sum(s.cost), 0) FROM assistant_dictations s WHERE s.tenant_id = $1 AND s.created_at >= $2)
)::float8;

-- name: AddAssistantDictation :exec
INSERT INTO assistant_dictations (tenant_id, user_id, cost) VALUES ($1, $2, @cost::float8);

-- name: DictationWords :many
-- The names dictation listens for: the drinks on sale, and the stores the person may see (all in the
-- Office, else the ones they are rostered at).
SELECT p.name FROM tenant_products p WHERE p.tenant_id = @tenant_id AND p.status = 'active'
UNION
SELECT s.name FROM stores s
WHERE s.tenant_id = @tenant_id AND s.deleted_at IS NULL AND s.status = 'active'
    AND (@office::bool OR EXISTS (
        SELECT 1 FROM user_store_assignments a WHERE a.store_id = s.id AND a.user_id = @user_id
    ))
ORDER BY name;

-- name: LatestAssistantChat :one
-- The person's chat in the business: one long one (task 137), the newest where older ones exist.
SELECT id FROM assistant_chats
WHERE user_id = $1 AND tenant_id = $2 AND thread_id IS NULL
ORDER BY last_at DESC
LIMIT 1;

-- name: AddAssistantMessage :exec
INSERT INTO assistant_messages (chat_id, turn_id, role, content, tool_calls, tool_call_id, tool_name, preview, link, photos, tagged)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: ReplaceAssistantCard :exec
-- A card a later one of the same answer put right: it was never shown, so it is no card at all. The very
-- same made twice in a second has the same preview: the first of them.
UPDATE assistant_messages SET preview = NULL, content = @content
WHERE seq = (SELECT min(m.seq) FROM assistant_messages m WHERE m.turn_id = @turn_id AND m.preview = @preview);

-- name: AssistantTurnMessages :many
-- What this turn has said so far, in order: the question, then each saved step.
SELECT role, content, tool_calls, tool_call_id, tool_name, photos, tagged
FROM assistant_messages
WHERE turn_id = $1
ORDER BY seq;

-- name: AssistantEarlier :many
-- The chat's last questions and answers from turns that ended (no tool steps, no notes between them), newest first.
SELECT m.role, m.content, m.photos, m.tagged, m.created_at
FROM assistant_messages m
JOIN assistant_turns t ON t.id = m.turn_id
WHERE m.chat_id = $1 AND t.status = 'done'
    AND (m.role = 'user' OR (m.role = 'assistant' AND m.content <> '' AND m.tool_calls IS NULL))
ORDER BY m.seq DESC
LIMIT $2;

-- name: AssistantEarlierPreviews :many
-- The last cards the person was shown by other turns since a time and how each ended, newest first.
SELECT m.tool_name, m.content, m.result, m.created_at
FROM assistant_messages m
JOIN assistant_turns t ON t.id = m.turn_id
WHERE m.chat_id = $1 AND m.turn_id <> $2 AND t.status = 'done' AND m.preview IS NOT NULL AND m.created_at > $3
ORDER BY m.seq DESC
LIMIT $4;

-- name: ListAssistantMessages :many
-- The person's messages in the business, newest first: questions, answers and cards, never the
-- tools' raw steps or the model's notes between them.
SELECT m.id, m.turn_id, m.role, m.content, m.tool_name, (m.preview IS NOT NULL)::boolean AS has_preview,
    m.result, m.link, m.saved, m.photos, m.tagged, m.created_at, t.status, t.error,
    (CASE WHEN t.marked_good_at IS NOT NULL THEN 'good' WHEN t.marked_wrong_at IS NOT NULL THEN 'bad' ELSE '' END)::text AS rating
FROM assistant_messages m
JOIN assistant_chats c ON c.id = m.chat_id
JOIN assistant_turns t ON t.id = m.turn_id
WHERE c.user_id = @user_id AND c.tenant_id = @tenant_id AND c.thread_id IS NULL
    AND (m.role = 'user' OR (m.role = 'assistant' AND m.content <> '' AND m.tool_calls IS NULL)
        OR (m.preview IS NOT NULL AND t.status = 'done'))
    AND (m.created_at, m.id) < (@cursor_at::timestamptz, @cursor_id::uuid)
ORDER BY m.created_at DESC, m.id DESC
LIMIT @row_limit;

-- name: AssistantSteps :many
-- What the turn has asked the tools so far and what came back, in order, for the phone to show while
-- it works.
SELECT coalesce(tool_calls, 'null')::jsonb AS tool_calls, coalesce(tool_call_id, '')::text AS tool_call_id,
    starts_with(content, 'error: ')::bool AS refused
FROM assistant_messages
WHERE turn_id = $1 AND (tool_calls IS NOT NULL OR role = 'tool')
ORDER BY seq;

-- name: CountAssistantUnread :one
-- Answers since the person last read; stops at 100, as a channel's.
SELECT count(*)::int FROM (
    SELECT 1 FROM assistant_messages m
    JOIN assistant_chats c ON c.id = m.chat_id
    WHERE c.user_id = $1 AND c.tenant_id = $2 AND c.thread_id IS NULL AND m.created_at > c.read_at
        AND m.role = 'assistant' AND m.content <> '' AND m.tool_calls IS NULL
    LIMIT 100
) x;

-- name: ReadAssistant :execrows
-- Read up to a time, never past now; only ever moves forward.
UPDATE assistant_chats SET read_at = least(@at::timestamptz, now())
WHERE user_id = @user_id AND tenant_id = @tenant_id AND thread_id IS NULL AND read_at < least(@at::timestamptz, now());

-- name: GetAssistantCard :one
-- One of the person's own cards, with its signed id (Go's alone).
-- In a thread, never once its message was deleted.
SELECT m.id, m.preview::text AS preview, m.result, m.chat_id, a.channel_id
FROM assistant_messages m
JOIN assistant_chats c ON c.id = m.chat_id
JOIN assistant_turns t ON t.id = m.turn_id
LEFT JOIN chat_messages a ON a.id = t.answer_id
WHERE m.id = $1 AND c.user_id = $2 AND c.tenant_id = $3 AND m.preview IS NOT NULL
    AND (c.thread_id IS NULL OR (a.id IS NOT NULL AND a.deleted_at IS NULL));

-- name: EndAssistantCard :execrows
-- How a card ended, once; only a save that went through replaces another end.
UPDATE assistant_messages SET result = @result, saved = @saved, decided_at = now()
WHERE id = @id AND (result IS NULL OR (@result = 'confirmed' AND result <> 'confirmed'));

-- name: RateAssistantTurn :execrows
-- Good, bad, or taken back.
UPDATE assistant_turns SET
    marked_good_at = CASE WHEN @rating::text = 'good' THEN now() END,
    marked_wrong_at = CASE WHEN @rating::text = 'bad' THEN now() END
WHERE id = @id AND user_id = @user_id AND tenant_id = @tenant_id AND status = 'done';

-- name: OldAssistantPhotos :many
-- The photos DeleteOldAssistantMessages leaves behind in Storage: removed there first.
SELECT photos FROM assistant_messages WHERE photos IS NOT NULL AND created_at < now() - interval '30 days';

-- name: DeleteOldAssistantMessages :execrows
-- Messages go 30 days after they were written (one long chat is never unused), then turns and
-- chats left with none (item 55).
DELETE FROM assistant_messages WHERE created_at < now() - interval '30 days';

-- name: DeleteOldAssistantTurns :execrows
DELETE FROM assistant_turns t
WHERE t.created_at < now() - interval '30 days'
    AND NOT EXISTS (SELECT 1 FROM assistant_messages m WHERE m.turn_id = t.id);

-- name: DeleteOldAssistantChats :execrows
DELETE FROM assistant_chats c
WHERE c.last_at < now() - interval '30 days'
    AND NOT EXISTS (SELECT 1 FROM assistant_turns t WHERE t.chat_id = c.id);

-- name: DeleteOldAssistantDictations :execrows
DELETE FROM assistant_dictations WHERE created_at < now() - interval '30 days';

-- name: AssistantStores :many
-- The stores a question can be about: the open ones, not a demo store.
SELECT id, name FROM stores WHERE tenant_id = $1 AND deleted_at IS NULL AND status = 'active' ORDER BY name;

-- name: AssistantThread :many
-- A thread as it was when the Assistant was tagged in it: its first message and the last 20 before
-- the one that tags it, with what the Assistant said since, oldest first.
SELECT m.author_type, coalesce(u.full_name, '')::text AS author_name, coalesce(m.event_type, '')::text AS event_type,
    m.body, m.metadata, m.created_at, EXISTS (SELECT 1 FROM chat_message_photos p WHERE p.message_id = m.id)::bool AS photo
FROM chat_messages m
LEFT JOIN users u ON u.id = m.author_id
WHERE m.deleted_at IS NULL AND m.id <> @message_id::uuid AND (m.id = @root_id::uuid OR m.id IN (
    SELECT r.id FROM chat_messages r
    WHERE r.thread_root_id = @root_id::uuid AND r.in_thread AND r.deleted_at IS NULL AND r.id <> @message_id::uuid
        AND (r.author_type = 'assistant' OR r.created_at <= (SELECT coalesce(x.edited_at, x.created_at) FROM chat_messages x WHERE x.id = @message_id::uuid))
    ORDER BY r.created_at DESC, r.id DESC
    LIMIT 20))
ORDER BY m.created_at, m.id;

-- name: AssistantQuoted :one
-- The message a question answers, quoted above it in its thread.
SELECT q.author_type, coalesce(u.full_name, '')::text AS author_name, coalesce(q.event_type, '')::text AS event_type,
    q.body, q.metadata, q.created_at, EXISTS (SELECT 1 FROM chat_message_photos p WHERE p.message_id = q.id)::bool AS photo
FROM chat_messages m
JOIN chat_messages q ON q.id = m.quote_id
LEFT JOIN users u ON u.id = q.author_id
WHERE m.id = @message_id AND q.deleted_at IS NULL;

-- name: AssistantThreadPhotos :many
-- The photos of the message that tags it or, with none, of the same person's last one in the thread
-- that has any, a day back at most: a receipt sent first, or a card being corrected. One sent in the
-- channel right before the thread's own first message counts as in it.
SELECT p.path FROM chat_message_photos p
WHERE p.message_id = (
    SELECT m.id FROM chat_messages m
    JOIN chat_messages x ON x.id = @message_id::uuid
    WHERE (m.id = @root_id::uuid OR (m.thread_root_id = @root_id::uuid AND m.in_thread) OR m.id = (
            SELECT b.id FROM chat_messages b
            JOIN chat_messages r ON r.id = @root_id::uuid
            WHERE b.channel_id = r.channel_id AND NOT b.in_thread AND b.deleted_at IS NULL
                AND b.author_id = x.author_id AND r.author_id = x.author_id
                AND b.created_at < r.created_at AND b.created_at > r.created_at - interval '10 minutes'
            ORDER BY b.created_at DESC, b.id DESC
            LIMIT 1))
        AND m.author_id = x.author_id
        AND m.deleted_at IS NULL AND m.created_at <= x.created_at AND m.created_at > x.created_at - interval '24 hours'
        AND EXISTS (SELECT 1 FROM chat_message_photos y WHERE y.message_id = m.id)
    ORDER BY m.created_at DESC, m.id DESC
    LIMIT 1)
ORDER BY p.position;

-- name: AssistantSaid :one
-- A turn's own last words, and the screen under them.
SELECT content, link FROM assistant_messages
WHERE turn_id = $1 AND role = 'assistant' AND tool_calls IS NULL
ORDER BY seq DESC
LIMIT 1;

-- name: AssistantTurnCards :many
-- The cards a turn made.
SELECT id, tool_name, content, created_at FROM assistant_messages
WHERE turn_id = $1 AND preview IS NOT NULL
ORDER BY seq;

-- name: InsertAssistantAnswer :one
-- The Assistant's message in a thread; its first message changes too. Stamped by the clock, so it
-- stands after a question saved in the same transaction.
WITH line AS (
    INSERT INTO chat_messages (tenant_id, channel_id, author_type, body, metadata, thread_root_id, in_thread, mentioned, created_at)
    VALUES (@tenant_id, @channel_id, 'assistant', @body, @metadata, @root_id, true, @mentioned::uuid[], clock_timestamp())
    RETURNING id
), touched AS (
    UPDATE chat_messages SET changed_at = now() WHERE id = @root_id
)
SELECT id FROM line;

-- name: OthersInThread :one
-- Whether someone besides this person wrote in the thread.
SELECT EXISTS (
    SELECT 1 FROM chat_messages m
    WHERE (m.id = @root_id::uuid OR (m.thread_root_id = @root_id::uuid AND m.in_thread))
        AND m.author_type = 'user' AND m.author_id <> @user_id::uuid AND m.deleted_at IS NULL)::bool;

-- name: AskedInThread :one
-- Whether a message in the thread was the person's question already.
SELECT EXISTS (
    SELECT 1 FROM assistant_turns t
    JOIN assistant_chats c ON c.id = t.chat_id
    WHERE c.thread_id = @root_id::uuid AND c.user_id = @user_id AND t.message_id = @message_id::uuid)::bool;

-- name: ThreadRatings :many
-- The answers a person got in a thread, to rate, and what they thought of each.
SELECT t.id, t.answer_id::uuid AS answer_id,
    (CASE WHEN t.marked_good_at IS NOT NULL THEN 'good' WHEN t.marked_wrong_at IS NOT NULL THEN 'bad' ELSE '' END)::text AS rating
FROM assistant_turns t
JOIN assistant_chats c ON c.id = t.chat_id
WHERE c.thread_id = @root_id::uuid AND c.user_id = @user_id AND c.tenant_id = @tenant_id
    AND t.status = 'done' AND t.answer_id IS NOT NULL;

-- name: SetAssistantAnswer :exec
UPDATE assistant_turns SET answer_id = @answer_id WHERE id = @id;

-- name: ShowCardEnds :execrows
-- Writes how a thread's cards ended into its messages, which outlive the Assistant's own rows.
-- 0 rows: nothing new, or one's own chat.
UPDATE chat_messages m
SET changed_at = now(), metadata = jsonb_set(m.metadata, '{answer,cards}', (
    SELECT jsonb_agg(CASE WHEN a.id IS NULL THEN x.card ELSE x.card || jsonb_strip_nulls(jsonb_build_object(
            'result', a.result, 'noPrice', to_jsonb(a.saved))) END ORDER BY x.n)
    FROM jsonb_array_elements(m.metadata->'answer'->'cards') WITH ORDINALITY x(card, n)
    LEFT JOIN assistant_messages a ON a.id = (x.card->>'id')::uuid AND a.result IS NOT NULL))
WHERE m.id IN (
    SELECT t.answer_id FROM assistant_turns t
    JOIN assistant_messages a ON a.turn_id = t.id AND a.preview IS NOT NULL AND a.result IS NOT NULL
    JOIN chat_messages c ON c.id = t.answer_id
    CROSS JOIN jsonb_array_elements(c.metadata->'answer'->'cards') x(card)
    WHERE t.chat_id = @chat_id AND (x.card->>'id')::uuid = a.id AND x.card->>'result' IS DISTINCT FROM a.result);

-- name: OwnChatPhoto :one
-- Whether the person sent this photo in a chat of the business lately: it may become a receipt.
SELECT EXISTS (
    SELECT 1 FROM chat_message_photos p JOIN chat_messages m ON m.id = p.message_id
    WHERE p.path = @path AND m.author_id = @user_id AND m.tenant_id = @tenant_id AND m.created_at > now() - interval '3 days')::bool;
