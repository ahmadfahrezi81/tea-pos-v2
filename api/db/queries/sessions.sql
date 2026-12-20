-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, app, expires_at, ip, user_agent)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetSession :one
-- The caller's session with the user's current role, status and apps, so a change
-- applies without signing in again.
SELECT s.id, s.user_id, s.app, s.last_seen_at, s.expires_at, u.role, u.status,
    coalesce(ARRAY(
        SELECT x.app FROM user_app_access x WHERE x.user_id = u.id AND x.app IN ('seller', 'backoffice', 'center')
        -- An owner is a Center admin without a row.
        UNION SELECT 'center' FROM tenants o WHERE o.owner_id = u.id
    ), '{}')::text[] AS apps
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: RenewSession :exec
UPDATE sessions SET last_seen_at = now(), expires_at = $2 WHERE id = $1;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteUserSessions :exec
-- Signing out everywhere: every app, every phone.
DELETE FROM sessions WHERE user_id = $1;

-- name: ListUserSessions :many
-- A person's sessions still running, the latest used first, for UAC.
SELECT id, token_hash, app, created_at, last_seen_at, ip, user_agent
FROM sessions
WHERE user_id = $1 AND expires_at > now()
ORDER BY last_seen_at DESC, created_at DESC;

-- name: DeleteUserSession :execrows
-- Ends one of a person's sessions; 0 when it is not theirs or already gone.
DELETE FROM sessions WHERE id = $1 AND user_id = $2;

-- name: GetSessionByID :one
-- A session by its id, for the Assistant's turn in the worker (task 135): the cookie's token is
-- only stored hashed, so the turn carries the id; expiry and signing out apply as to the cookie.
SELECT s.id, s.user_id, s.app, s.last_seen_at, s.expires_at, u.role, u.status,
    coalesce(ARRAY(
        SELECT x.app FROM user_app_access x WHERE x.user_id = u.id AND x.app IN ('seller', 'backoffice', 'center')
        UNION SELECT 'center' FROM tenants o WHERE o.owner_id = u.id
    ), '{}')::text[] AS apps
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.id = $1 AND s.expires_at > now();
