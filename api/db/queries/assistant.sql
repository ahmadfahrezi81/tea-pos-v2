-- name: CreateAssistantChat :one
INSERT INTO assistant_chats (tenant_id, user_id) VALUES ($1, $2) RETURNING id;

-- name: TouchAssistantChat :exec
UPDATE assistant_chats SET last_at = now() WHERE id = $1;

-- name: CreateAssistantTurn :one
-- Refused by assistant_turns_one_running while the chat has a turn queued or running.
INSERT INTO assistant_turns (chat_id, tenant_id, user_id, session_id)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: GetAssistantTurn :one
SELECT t.id, t.chat_id, t.tenant_id, t.user_id, t.session_id, t.status, t.created_at,
    tn.slug AS tenant_slug
FROM assistant_turns t
JOIN tenants tn ON tn.id = t.tenant_id
WHERE t.id = $1;

-- name: StartAssistantTurn :execrows
-- Queued or running (a retry carries on); 0 once it has ended.
UPDATE assistant_turns SET status = 'running' WHERE id = $1 AND status IN ('queued', 'running');

-- name: FinishAssistantTurn :exec
-- The turn's end and its numbers, and its chat as used now, in one statement.
WITH t AS (
    UPDATE assistant_turns u
    SET status = @status, error = @error, model = @model, host = @host, model_calls = @model_calls,
        tool_calls = @tool_calls, tokens_in = @tokens_in, tokens_cached = @tokens_cached,
        tokens_out = @tokens_out, cost = @cost::float8, ms = @ms, finished_at = now()
    WHERE u.id = @id
    RETURNING u.chat_id
)
UPDATE assistant_chats c SET last_at = now() FROM t WHERE c.id = t.chat_id;

-- name: AssistantSpentSince :one
-- What a business's turns cost since a time (the daily cap).
SELECT coalesce(sum(cost), 0)::float8 FROM assistant_turns WHERE tenant_id = $1 AND created_at >= $2;

-- name: LatestAssistantChat :one
-- The person's chat in the business: one long one (task 137), the newest where older ones exist.
SELECT id FROM assistant_chats
WHERE user_id = $1 AND tenant_id = $2
ORDER BY last_at DESC
LIMIT 1;

-- name: AddAssistantMessage :exec
INSERT INTO assistant_messages (chat_id, turn_id, role, content, tool_calls, tool_call_id, tool_name, preview, link, photos, tagged)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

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
    m.result, m.link, m.photos, m.tagged, m.created_at, t.status, t.error,
    (CASE WHEN t.marked_good_at IS NOT NULL THEN 'good' WHEN t.marked_wrong_at IS NOT NULL THEN 'bad' ELSE '' END)::text AS rating
FROM assistant_messages m
JOIN assistant_chats c ON c.id = m.chat_id
JOIN assistant_turns t ON t.id = m.turn_id
WHERE c.user_id = @user_id AND c.tenant_id = @tenant_id
    AND (m.role = 'user' OR (m.role = 'assistant' AND m.content <> '' AND m.tool_calls IS NULL)
        OR (m.preview IS NOT NULL AND t.status = 'done'))
    AND (m.created_at, m.id) < (@cursor_at::timestamptz, @cursor_id::uuid)
ORDER BY m.created_at DESC, m.id DESC
LIMIT @row_limit;

-- name: CountAssistantUnread :one
-- Answers since the person last read; stops at 100, as a channel's.
SELECT count(*)::int FROM (
    SELECT 1 FROM assistant_messages m
    JOIN assistant_chats c ON c.id = m.chat_id
    WHERE c.user_id = $1 AND c.tenant_id = $2 AND m.created_at > c.read_at
        AND m.role = 'assistant' AND m.content <> '' AND m.tool_calls IS NULL
    LIMIT 100
) x;

-- name: ReadAssistant :execrows
-- Read up to a time, never past now; only ever moves forward.
UPDATE assistant_chats SET read_at = least(@at::timestamptz, now())
WHERE user_id = @user_id AND tenant_id = @tenant_id AND read_at < least(@at::timestamptz, now());

-- name: GetAssistantCard :one
-- One of the person's own cards, with its signed id (Go's alone).
SELECT m.id, m.preview::text AS preview, m.result
FROM assistant_messages m
JOIN assistant_chats c ON c.id = m.chat_id
WHERE m.id = $1 AND c.user_id = $2 AND c.tenant_id = $3 AND m.preview IS NOT NULL;

-- name: EndAssistantCard :execrows
-- How a card ended, once; only a save that went through replaces another end.
UPDATE assistant_messages SET result = @result, decided_at = now()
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
