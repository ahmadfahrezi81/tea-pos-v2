-- name: LatestAssistantChat :one
-- The person's newest chat in the business, to carry on when they come back within a while.
SELECT id, last_at FROM assistant_chats
WHERE user_id = $1 AND tenant_id = $2
ORDER BY last_at DESC
LIMIT 1;

-- name: GetAssistantChat :one
SELECT id, last_at FROM assistant_chats WHERE id = $1 AND user_id = $2 AND tenant_id = $3;

-- name: CreateAssistantChat :one
INSERT INTO assistant_chats (tenant_id, user_id) VALUES ($1, $2) RETURNING id;

-- name: TouchAssistantChat :exec
UPDATE assistant_chats SET last_at = now() WHERE id = $1;

-- name: CreateAssistantTurn :one
-- Refused by assistant_turns_one_running while the chat has a turn queued or running.
INSERT INTO assistant_turns (chat_id, tenant_id, user_id, session_id)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: AddAssistantMessage :exec
INSERT INTO assistant_messages (chat_id, turn_id, role, content, tool_calls, tool_call_id, tool_name, preview)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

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

-- name: AssistantTurnMessages :many
-- What this turn has said so far, in order: the question, then each saved step.
SELECT role, content, tool_calls, tool_call_id, tool_name
FROM assistant_messages
WHERE turn_id = $1
ORDER BY seq;

-- name: AssistantEarlier :many
-- The chat's last questions and answers from turns that ended (no tool steps), newest first.
SELECT m.role, m.content
FROM assistant_messages m
JOIN assistant_turns t ON t.id = m.turn_id
WHERE m.chat_id = $1 AND t.status = 'done'
    AND (m.role = 'user' OR (m.role = 'assistant' AND m.content <> ''))
ORDER BY m.seq DESC
LIMIT $2;

-- name: AssistantEarlierPreviews :many
-- The Confirm cards the chat's other turns made that may still be open (a preview ends after an hour), in order.
SELECT tool_name, content
FROM assistant_messages
WHERE chat_id = $1 AND turn_id <> $2 AND preview IS NOT NULL AND created_at > now() - interval '1 hour'
ORDER BY seq;

-- name: ListAssistantMessages :many
-- A chat as the phone shows it: questions, answers and previews, never the tools' raw steps.
SELECT m.id, m.turn_id, m.role, m.content, m.tool_name, (m.preview IS NOT NULL)::boolean AS has_preview, m.created_at
FROM assistant_messages m
WHERE m.chat_id = $1
    AND (m.role = 'user' OR (m.role = 'assistant' AND m.content <> '') OR m.preview IS NOT NULL)
ORDER BY m.seq;

-- name: ListAssistantChatTurns :many
SELECT id, status, error FROM assistant_turns WHERE chat_id = $1 ORDER BY created_at;

-- name: AssistantSpentSince :one
-- What a business's turns cost since a time (the daily cap).
SELECT coalesce(sum(cost), 0)::float8 FROM assistant_turns WHERE tenant_id = $1 AND created_at >= $2;

-- name: DeleteOldAssistantMessages :execrows
-- Chats unused for 30 days are removed: their messages, then turns, then the chats (item 55).
DELETE FROM assistant_messages m USING assistant_chats c
WHERE m.chat_id = c.id AND c.last_at < now() - interval '30 days';

-- name: DeleteOldAssistantTurns :execrows
DELETE FROM assistant_turns t USING assistant_chats c
WHERE t.chat_id = c.id AND c.last_at < now() - interval '30 days';

-- name: DeleteOldAssistantChats :execrows
DELETE FROM assistant_chats WHERE last_at < now() - interval '30 days';
