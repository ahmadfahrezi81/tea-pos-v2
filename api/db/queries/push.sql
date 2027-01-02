-- name: UpsertPushSubscription :exec
-- A phone's subscription, asked again on every start: one row per endpoint, whoever holds it now.
INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, user_agent, app, session_id)
VALUES (@user_id, @endpoint, @p256dh, @auth, @user_agent, @app, @session_id)
ON CONFLICT (endpoint) DO UPDATE
SET user_id = excluded.user_id, p256dh = excluded.p256dh, auth = excluded.auth,
    user_agent = excluded.user_agent, app = excluded.app, session_id = excluded.session_id, last_seen_at = now();

-- name: DeleteOldPushSubscriptions :exec
-- This phone signed up again: what it had before in this app goes, and what no session is known for
-- and no phone has used for a week (saved before sessions were kept).
DELETE FROM push_subscriptions
WHERE user_id = @user_id AND app = @app AND endpoint <> @endpoint
  AND (session_id = @session_id OR (session_id IS NULL AND last_seen_at < now() - interval '7 days'));

-- name: DeletePushSubscription :exec
DELETE FROM push_subscriptions WHERE endpoint = @endpoint AND user_id = @user_id;

-- name: DeleteGonePushSubscription :exec
-- The push service answered 404 or 410: the phone dropped it.
DELETE FROM push_subscriptions WHERE endpoint = @endpoint;

-- name: LatestChatMessage :one
-- What a channel's push says: its newest message, the channel and the tenant.
SELECT m.id, m.author_type, m.author_id, m.body, m.created_at,
    coalesce(m.event_type, '')::text AS event_type, m.metadata,
    coalesce(u.full_name, '')::text AS author_name, coalesce(u.avatar_url, '')::text AS author_avatar,
    (SELECT count(*) FROM chat_message_photos p WHERE p.message_id = m.id)::int AS photos,
    c.kind, coalesce(s.name, c.name, '')::text AS channel_name, t.slug, c.tenant_id
FROM chat_messages m
JOIN chat_channels c ON c.id = m.channel_id
JOIN tenants t ON t.id = c.tenant_id
LEFT JOIN stores s ON s.id = c.store_id
LEFT JOIN users u ON u.id = m.author_id
WHERE m.channel_id = @channel_id AND m.deleted_at IS NULL AND NOT m.in_thread
ORDER BY m.created_at DESC, m.id DESC
LIMIT 1;

-- name: ChatPushTargets :many
-- Who a message is pushed to: the channel's members but the author, who want it (their level),
-- with each of their phones (one app per phone), even with the app open. A message in the chat:
-- those who have not read it yet. A thread reply (@root_id): only those in the thread, who
-- wrote in it or are named in it, @everyone being all of them (task 102).
-- A phone rings only while its person may use its app here (auth.LevelIn's rule, as in
-- internal/auth/access.go) and is signed in to it (task 139), and no admin turned it off (task 144).
WITH phones AS (
  SELECT ps.*, u.preferred_language
  FROM chat_channels c
  JOIN tenants t ON t.id = c.tenant_id
  JOIN user_tenant_assignments a ON a.tenant_id = c.tenant_id AND a.status = 'active'
  JOIN users u ON u.id = a.user_id
  JOIN push_subscriptions ps ON ps.user_id = u.id
  WHERE c.id = @channel_id
    AND (t.owner_id = u.id
      OR EXISTS (SELECT 1 FROM user_app_access l WHERE l.tenant_id = t.id AND l.user_id = u.id AND l.app = ps.app)
      OR (NOT a.levels_set
        AND NOT EXISTS (SELECT 1 FROM user_app_access l WHERE l.tenant_id = t.id AND l.user_id = u.id AND l.app IN ('seller', 'backoffice'))
        AND ((ps.app = 'seller' AND u.role IN ('USER', 'ADMIN')) OR (ps.app = 'backoffice' AND u.role = 'ADMIN'))))
    AND (ps.app <> 'seller' OR u.status = 'active')
    AND NOT EXISTS (SELECT 1 FROM push_off o WHERE o.tenant_id = t.id AND o.user_id = u.id AND o.app = ps.app)
    AND EXISTS (
        SELECT 1 FROM sessions s
        WHERE s.expires_at > now() AND s.user_id = ps.user_id AND s.app = ps.app
          AND (ps.session_id IS NULL OR s.id = ps.session_id))
)
SELECT ps.id, ps.user_id, ps.preferred_language, ps.app::text AS app, ps.endpoint, ps.p256dh, ps.auth
FROM phones ps
JOIN chat_channels c ON c.id = @channel_id
JOIN tenants t ON t.id = c.tenant_id
LEFT JOIN user_app_access x ON x.tenant_id = c.tenant_id AND x.user_id = ps.user_id AND x.app = 'chat'
LEFT JOIN chat_reads r ON r.channel_id = c.id AND r.user_id = ps.user_id
WHERE (t.owner_id = ps.user_id OR x.access IS NOT NULL OR c.kind = 'personal')
  AND (CASE c.kind
    WHEN 'general' THEN true
    WHEN 'admin' THEN t.owner_id = ps.user_id OR x.access IN ('vip', 'admin')
    WHEN 'personal' THEN ps.user_id = c.user_id
    WHEN 'store' THEN EXISTS (SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = c.store_id AND sa.user_id = ps.user_id)
    WHEN 'group' THEN EXISTS (SELECT 1 FROM chat_channel_members gm WHERE gm.channel_id = c.id AND gm.user_id = ps.user_id)
    ELSE false
  END OR (r.followed_at IS NOT NULL AND c.kind NOT IN ('personal', 'owner') AND (t.owner_id = ps.user_id OR x.access = 'admin')))
  AND ps.user_id IS DISTINCT FROM @author_id::uuid
  AND coalesce(r.notify_level, 'all') <> 'none'
  AND NOT (coalesce(r.notify_level, 'all') = 'humans' AND @system::bool)
  AND (CASE WHEN sqlc.narg(root_id)::uuid IS NULL THEN coalesce(r.last_read_at, '-infinity') < @at::timestamptz
    ELSE EXISTS (SELECT 1 FROM chat_messages tm
      WHERE (tm.id = sqlc.narg(root_id)::uuid OR (tm.thread_root_id = sqlc.narg(root_id)::uuid AND tm.in_thread)) AND tm.deleted_at IS NULL
        AND (tm.author_id = ps.user_id OR tm.mention_everyone OR ps.user_id = ANY(tm.mentioned)))
  END)
  -- One app per phone (task 068d): with Tea-POS and Tea-Office both subscribed on one phone (the
  -- same user agent), only one gets it: an app that can open what it is about (@opens_in, task 180),
  -- then the app this person used last.
  AND NOT EXISTS (
    SELECT 1 FROM phones other
    WHERE other.user_id = ps.user_id AND other.user_agent = ps.user_agent
      AND other.app <> ps.app
      AND (other.app::text = ANY(coalesce(@opens_in::text[], '{}')),
          coalesce((SELECT max(s.last_seen_at) FROM sessions s WHERE s.user_id = ps.user_id AND s.app = other.app), '-infinity'))
        > (ps.app::text = ANY(coalesce(@opens_in::text[], '{}')),
          coalesce((SELECT max(s.last_seen_at) FROM sessions s WHERE s.user_id = ps.user_id AND s.app = ps.app), '-infinity'))
  );

-- name: ClaimChatPush :one
-- Marks a channel's newest message as pushed; no row when another job already pushed it.
UPDATE chat_channels SET last_pushed_message_id = @message_id
WHERE id = @channel_id AND last_pushed_message_id IS DISTINCT FROM @message_id
RETURNING id;

-- name: ClaimPushSend :one
-- One phone's send, written down before it starts; no row when it got this message already, or is
-- getting it now. A failed one is tried again, and one the worker stopped in the middle of.
INSERT INTO push_sends AS p (tenant_id, message_id, user_id, subscription_id, app, result)
VALUES (@tenant_id, @message_id, @user_id, @subscription_id, @app, 'sending')
ON CONFLICT (message_id, user_id, subscription_id) DO UPDATE
SET result = 'sending', tries = p.tries + 1, updated_at = now()
WHERE p.result = 'failed' OR (p.result = 'sending' AND p.updated_at < now() - interval '2 minutes')
RETURNING id;

-- name: FinishPushSend :exec
UPDATE push_sends SET result = @result, detail = @detail, updated_at = now() WHERE id = @id;

-- name: SavePushSkips :execrows
-- Of a chat's members, who got nothing and why; in a thread, only of those in it (as ChatPushTargets).
INSERT INTO push_sends (tenant_id, message_id, user_id, result, detail)
SELECT c.tenant_id, @message_id, u.id, 'skipped', CASE
    WHEN r.notify_level = 'none' OR (r.notify_level = 'humans' AND @system::bool) THEN 'muted'
    WHEN sqlc.narg(root_id)::uuid IS NULL AND r.last_read_at >= @at::timestamptz THEN 'read'
    WHEN NOT EXISTS (SELECT 1 FROM push_subscriptions ps WHERE ps.user_id = u.id) THEN 'never_on'
    WHEN NOT EXISTS (SELECT 1 FROM push_subscriptions ps WHERE ps.user_id = u.id
        AND NOT EXISTS (SELECT 1 FROM push_off o WHERE o.tenant_id = c.tenant_id AND o.user_id = u.id AND o.app = ps.app)) THEN 'off_in_office'
    WHEN NOT EXISTS (SELECT 1 FROM push_subscriptions ps JOIN sessions s ON s.user_id = ps.user_id AND s.app = ps.app
        WHERE ps.user_id = u.id AND s.expires_at > now() AND (ps.session_id IS NULL OR s.id = ps.session_id)) THEN 'signed_out'
    ELSE 'no_access' END
FROM unnest(@members::uuid[]) AS u (id)
JOIN chat_channels c ON c.id = @channel_id
LEFT JOIN chat_reads r ON r.channel_id = c.id AND r.user_id = u.id
WHERE u.id IS DISTINCT FROM @author_id::uuid
  AND NOT EXISTS (SELECT 1 FROM push_sends p WHERE p.message_id = @message_id AND p.user_id = u.id)
  AND (sqlc.narg(root_id)::uuid IS NULL OR EXISTS (SELECT 1 FROM chat_messages tm
    WHERE (tm.id = sqlc.narg(root_id)::uuid OR (tm.thread_root_id = sqlc.narg(root_id)::uuid AND tm.in_thread)) AND tm.deleted_at IS NULL
      AND (tm.author_id = u.id OR tm.mention_everyone OR u.id = ANY(tm.mentioned))))
ON CONFLICT DO NOTHING;

-- name: DeleteOldPushSends :execrows
DELETE FROM push_sends WHERE created_at < now() - interval '30 days';

-- name: ChatUnreadTotal :one
-- A person's unread messages across their chats (stops at 100), carried in each push so the
-- phone's app badge is right even with the app closed (task 079); as the Chats tab counts them,
-- with the Assistant's unread answers, without archived groups. Without a chat level only the Inbox's count.
SELECT (count(*) + (SELECT count(*) FROM (
    SELECT 1 FROM assistant_messages am
    JOIN assistant_chats ac ON ac.id = am.chat_id
    WHERE ac.user_id = @user_id AND ac.tenant_id = @tenant_id AND ac.thread_id IS NULL AND am.created_at > ac.read_at
        AND am.role = 'assistant' AND am.content <> '' AND am.tool_calls IS NULL
    LIMIT 100) an))::int FROM (
    SELECT 1
    FROM chat_channels c
    JOIN tenants t ON t.id = c.tenant_id
    JOIN chat_messages m ON m.channel_id = c.id
    LEFT JOIN user_app_access x ON x.tenant_id = c.tenant_id AND x.user_id = @user_id AND x.app = 'chat'
    LEFT JOIN chat_reads r ON r.channel_id = c.id AND r.user_id = @user_id
    LEFT JOIN stores s ON s.id = c.store_id
    WHERE c.tenant_id = @tenant_id AND s.status IS DISTINCT FROM 'fake' AND c.archived_at IS NULL
      AND (t.owner_id = @user_id OR x.access IS NOT NULL OR c.kind = 'personal')
      AND (CASE c.kind
        WHEN 'general' THEN true
        WHEN 'admin' THEN t.owner_id = @user_id OR x.access IN ('vip', 'admin')
        WHEN 'personal' THEN c.user_id = @user_id
        WHEN 'store' THEN EXISTS (SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = c.store_id AND sa.user_id = @user_id)
        WHEN 'group' THEN EXISTS (SELECT 1 FROM chat_channel_members gm WHERE gm.channel_id = c.id AND gm.user_id = @user_id)
        ELSE false
      END OR (r.followed_at IS NOT NULL AND c.kind NOT IN ('personal', 'owner') AND (t.owner_id = @user_id OR x.access = 'admin')))
      AND m.created_at > greatest(coalesce(r.last_read_at, '-infinity'), coalesce(c.cleared_at, '-infinity'))
      AND m.deleted_at IS NULL AND NOT m.in_thread AND m.author_id IS DISTINCT FROM @user_id
    LIMIT 100
) u;

-- name: ChatThreadMessage :one
-- A thread reply, as its push says it (task 079).
SELECT m.id, m.author_type, m.author_id, m.body, m.created_at,
    coalesce(m.event_type, '')::text AS event_type, m.metadata,
    coalesce(u.full_name, '')::text AS author_name, coalesce(u.avatar_url, '')::text AS author_avatar,
    (SELECT count(*) FROM chat_message_photos p WHERE p.message_id = m.id)::int AS photos,
    c.kind, coalesce(s.name, c.name, '')::text AS channel_name, t.slug, c.tenant_id, m.channel_id, m.thread_root_id,
    coalesce((SELECT r.metadata->'link'->>'kind' FROM chat_messages r WHERE r.id = m.thread_root_id), '')::text AS root_link,
    EXISTS (SELECT 1 FROM chat_messages n WHERE n.thread_root_id = m.thread_root_id AND n.in_thread
        AND n.deleted_at IS NULL AND (n.created_at, n.id) > (m.created_at, m.id)) AS newer
FROM chat_messages m
JOIN chat_channels c ON c.id = m.channel_id
JOIN tenants t ON t.id = c.tenant_id
LEFT JOIN stores s ON s.id = c.store_id
LEFT JOIN users u ON u.id = m.author_id
WHERE m.id = @id AND m.in_thread AND m.deleted_at IS NULL;

-- name: PersonPush :many
-- The apps a person has notifications on in, signed in, and when that phone last opened the app.
SELECT ps.app::text AS app, max(ps.last_seen_at)::timestamptz AS seen_at
FROM push_subscriptions ps
WHERE ps.user_id = @user_id AND EXISTS (
    SELECT 1 FROM sessions s
    WHERE s.expires_at > now() AND s.user_id = ps.user_id AND s.app = ps.app
      AND (ps.session_id IS NULL OR s.id = ps.session_id))
GROUP BY ps.app;

-- name: PeopleWithoutPush :many
-- Who works here and is signed in, with notifications on in no app: not those an admin turned off.
SELECT u.id, u.full_name
FROM user_tenant_assignments a
JOIN users u ON u.id = a.user_id
WHERE a.tenant_id = @tenant_id AND a.status = 'active'
  AND EXISTS (SELECT 1 FROM sessions s WHERE s.user_id = u.id AND s.expires_at > now())
  AND NOT EXISTS (
    SELECT 1 FROM push_subscriptions ps JOIN sessions s ON s.user_id = ps.user_id AND s.app = ps.app
    WHERE ps.user_id = u.id AND s.expires_at > now() AND (ps.session_id IS NULL OR s.id = ps.session_id))
  AND NOT EXISTS (SELECT 1 FROM push_off o WHERE o.tenant_id = a.tenant_id AND o.user_id = u.id)
ORDER BY u.full_name;

-- name: PersonPushOff :many
-- The apps an admin turned a person's notifications off in, here.
SELECT app FROM push_off WHERE tenant_id = @tenant_id AND user_id = @user_id;

-- name: TurnPushOff :exec
INSERT INTO push_off (tenant_id, user_id, app, off_by) VALUES (@tenant_id, @user_id, @app, @off_by)
ON CONFLICT DO NOTHING;

-- name: TurnPushOn :exec
DELETE FROM push_off WHERE tenant_id = @tenant_id AND user_id = @user_id AND app = @app;
