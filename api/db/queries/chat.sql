-- Chat (RFC: Chat (v2)). Who is in a channel is decided here, the same way in every query:
-- an active member of the tenant with a chat level (the owner always), and by kind: everyone for
-- general, chat admins for admin, the person for personal, the tenant's owner for owner (Developer), whoever works the store for a store's,
-- the people picked for a group. A chat admin may open any channel but someone's Notifications or Developer;
-- one they follow counts as theirs for badges, Activity and pushes (task 070).

-- name: EnsureChatChannels :exec
-- Makes whichever of the caller's channels do not exist yet: General, their Notifications, Admin
-- for a VIP (or admin: the VIP chat, kind admin), one per store they work (a chat admin: every
-- store, for Other channels). Reads only, once they all exist.
WITH want AS (
    SELECT 'general'::text AS kind, NULL::uuid AS store_id, NULL::uuid AS user_id
    UNION SELECT 'personal', NULL, @user_id::uuid
    UNION SELECT 'admin', NULL, NULL WHERE @chat_vip::bool
    UNION SELECT 'owner', NULL, NULL WHERE EXISTS (SELECT 1 FROM tenants WHERE id = @tenant_id AND owner_id = @user_id)
    UNION
    SELECT 'store', s.id, NULL
    FROM stores s
    WHERE s.tenant_id = @tenant_id AND (@chat_admin::bool OR EXISTS (
        SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = s.id AND sa.user_id = @user_id
    ))
)
INSERT INTO chat_channels (tenant_id, kind, store_id, user_id)
SELECT @tenant_id, w.kind, w.store_id, w.user_id
FROM want w
WHERE NOT EXISTS (
    SELECT 1 FROM chat_channels c
    WHERE c.tenant_id = @tenant_id AND c.kind = w.kind
      AND c.store_id IS NOT DISTINCT FROM w.store_id AND c.user_id IS NOT DISTINCT FROM w.user_id
)
ON CONFLICT DO NOTHING;

-- name: ListChatChannels :many
-- The caller's channels, the newest message first: the name (a store's read live), the last
-- message, and how many unread (stops at 100: "99+"). A chat admin also gets every other
-- channel but someone's Notifications: member and following say which are theirs.
SELECT c.id, c.kind, coalesce(s.name, c.name, '')::text AS name,
    coalesce(s.status, 'active')::text AS store_status,
    (c.archived_at IS NOT NULL)::bool AS archived,
    (CASE c.kind
        WHEN 'general' THEN true
        WHEN 'admin' THEN @chat_vip::bool
        WHEN 'personal' THEN c.user_id = @user_id
        WHEN 'owner' THEN EXISTS (SELECT 1 FROM tenants ot WHERE ot.id = c.tenant_id AND ot.owner_id = @user_id)
        WHEN 'store' THEN EXISTS (SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = c.store_id AND sa.user_id = @user_id)
        WHEN 'group' THEN EXISTS (SELECT 1 FROM chat_channel_members gm WHERE gm.channel_id = c.id AND gm.user_id = @user_id)
        ELSE false
    END)::bool AS member,
    (r.followed_at IS NOT NULL)::bool AS following,
    c.last_message_at,
    coalesce(m.body, '')::text AS last_body,
    coalesce(m.author_type, '')::text AS last_author_type,
    coalesce(m.event_type, '')::text AS last_event_type,
    coalesce(m.metadata, '{}')::jsonb AS last_metadata,
    coalesce(m.author_id = @user_id, false)::bool AS last_mine,
    coalesce(au.full_name, '')::text AS last_author,
    (m.deleted_at IS NOT NULL)::bool AS last_deleted,
    (SELECT count(*) FROM (
        SELECT 1 FROM chat_messages x
        WHERE x.channel_id = c.id AND NOT x.in_thread AND x.created_at > greatest(coalesce(r.last_read_at, '-infinity'), coalesce(c.cleared_at, '-infinity'))
          AND x.deleted_at IS NULL AND x.author_id IS DISTINCT FROM @user_id
        LIMIT 100
    ) unread)::int AS unread,
    -- Who is in it, the same rule as ListChatMembers: the line under its name.
    (SELECT count(*) FROM user_tenant_assignments ma
        LEFT JOIN user_app_access mx ON mx.tenant_id = ma.tenant_id AND mx.user_id = ma.user_id AND mx.app = 'chat'
        WHERE ma.tenant_id = c.tenant_id AND ma.status = 'active'
          AND (t.owner_id = ma.user_id OR mx.access IS NOT NULL)
          AND CASE c.kind
            WHEN 'general' THEN true
            WHEN 'admin' THEN t.owner_id = ma.user_id OR mx.access IN ('vip', 'admin')
            WHEN 'personal' THEN ma.user_id = c.user_id
            WHEN 'owner' THEN t.owner_id = ma.user_id
            WHEN 'store' THEN EXISTS (SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = c.store_id AND sa.user_id = ma.user_id)
            WHEN 'group' THEN EXISTS (SELECT 1 FROM chat_channel_members gm WHERE gm.channel_id = c.id AND gm.user_id = ma.user_id)
            ELSE false
          END
    )::int AS members,
    -- Faces (owner, task 077): who wrote last first, then the other members, up to 4; so a chat
    -- nobody wrote in yet still shows who is in it.
    coalesce((SELECT jsonb_agg(jsonb_build_object('name', fu.full_name, 'avatar', coalesce(fu.avatar_url, '')) ORDER BY f.at DESC NULLS LAST, fu.full_name)
        FROM (
            SELECT p.user_id, max(w.created_at) AS at
            FROM (
                SELECT ma.user_id FROM user_tenant_assignments ma
                LEFT JOIN user_app_access mx ON mx.tenant_id = ma.tenant_id AND mx.user_id = ma.user_id AND mx.app = 'chat'
                WHERE ma.tenant_id = c.tenant_id AND ma.status = 'active'
                  AND (t.owner_id = ma.user_id OR mx.access IS NOT NULL)
                  AND CASE c.kind
                    WHEN 'general' THEN true
                    WHEN 'admin' THEN t.owner_id = ma.user_id OR mx.access IN ('vip', 'admin')
                    WHEN 'personal' THEN ma.user_id = c.user_id
                    WHEN 'owner' THEN t.owner_id = ma.user_id
                    WHEN 'store' THEN EXISTS (SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = c.store_id AND sa.user_id = ma.user_id)
                    WHEN 'group' THEN EXISTS (SELECT 1 FROM chat_channel_members gm WHERE gm.channel_id = c.id AND gm.user_id = ma.user_id)
                    ELSE false
                  END
                UNION
                SELECT x.author_id FROM (SELECT author_id FROM chat_messages
                    WHERE channel_id = c.id AND author_type = 'user' AND deleted_at IS NULL
                      AND created_at > coalesce(c.cleared_at, '-infinity')
                    ORDER BY created_at DESC LIMIT 50) x
            ) p
            LEFT JOIN (SELECT author_id, created_at FROM chat_messages
                WHERE channel_id = c.id AND author_type = 'user' AND deleted_at IS NULL
                  AND created_at > coalesce(c.cleared_at, '-infinity')
                ORDER BY created_at DESC LIMIT 50) w ON w.author_id = p.user_id
            GROUP BY p.user_id
            ORDER BY at DESC NULLS LAST
            LIMIT 4
        ) f JOIN users fu ON fu.id = f.user_id), '[]')::jsonb AS faces
FROM chat_channels c
JOIN tenants t ON t.id = c.tenant_id
LEFT JOIN stores s ON s.id = c.store_id
LEFT JOIN chat_reads r ON r.channel_id = c.id AND r.user_id = @user_id
LEFT JOIN chat_messages m ON m.id = c.last_message_id
LEFT JOIN users au ON au.id = m.author_id
WHERE c.tenant_id = @tenant_id AND s.deleted_at IS NULL AND (CASE c.kind
        WHEN 'general' THEN true
        WHEN 'admin' THEN @chat_vip::bool
        WHEN 'personal' THEN c.user_id = @user_id
        WHEN 'owner' THEN EXISTS (SELECT 1 FROM tenants ot WHERE ot.id = c.tenant_id AND ot.owner_id = @user_id)
        WHEN 'store' THEN EXISTS (SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = c.store_id AND sa.user_id = @user_id)
        WHEN 'group' THEN EXISTS (SELECT 1 FROM chat_channel_members gm WHERE gm.channel_id = c.id AND gm.user_id = @user_id)
        ELSE false
    END
    OR (@chat_admin::bool AND c.kind NOT IN ('personal', 'owner')))
ORDER BY c.last_message_at DESC NULLS LAST, c.kind, 3;

-- name: GetChatChannel :one
-- One channel, only if the caller is in it or a chat admin (the same rule as ListChatChannels).
SELECT c.id, c.kind, coalesce(s.name, c.name, '')::text AS name, coalesce(s.status, 'active')::text AS store_status,
    (c.archived_at IS NOT NULL)::bool AS archived,
    (CASE c.kind
        WHEN 'general' THEN true
        WHEN 'admin' THEN @chat_vip::bool
        WHEN 'personal' THEN c.user_id = @user_id
        WHEN 'owner' THEN EXISTS (SELECT 1 FROM tenants ot WHERE ot.id = c.tenant_id AND ot.owner_id = @user_id)
        WHEN 'store' THEN EXISTS (SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = c.store_id AND sa.user_id = @user_id)
        WHEN 'group' THEN EXISTS (SELECT 1 FROM chat_channel_members gm WHERE gm.channel_id = c.id AND gm.user_id = @user_id)
        ELSE false
    END)::bool AS member,
    coalesce((SELECT r.followed_at IS NOT NULL FROM chat_reads r WHERE r.channel_id = c.id AND r.user_id = @user_id), false)::bool AS following,
    c.cleared_at
FROM chat_channels c
LEFT JOIN stores s ON s.id = c.store_id
WHERE c.id = @id AND c.tenant_id = @tenant_id AND (CASE c.kind
        WHEN 'general' THEN true
        WHEN 'admin' THEN @chat_vip::bool
        WHEN 'personal' THEN c.user_id = @user_id
        WHEN 'owner' THEN EXISTS (SELECT 1 FROM tenants ot WHERE ot.id = c.tenant_id AND ot.owner_id = @user_id)
        WHEN 'store' THEN EXISTS (SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = c.store_id AND sa.user_id = @user_id)
        WHEN 'group' THEN EXISTS (SELECT 1 FROM chat_channel_members gm WHERE gm.channel_id = c.id AND gm.user_id = @user_id)
        ELSE false
    END
    OR (@chat_admin::bool AND c.kind NOT IN ('personal', 'owner')));

-- name: ListChatMembers :many
-- Everyone in a channel, with how far they have read: Seen by, Not yet, and who to tell. A chat
-- admin following it is told too (follower: not one of its members).
SELECT u.id, u.full_name, coalesce(u.avatar_url, '')::text AS avatar_url, r.last_read_at,
    coalesce(t.owner_id = a.user_id OR x.access = 'admin', false)::bool AS chat_admin,
    coalesce(t.owner_id = a.user_id OR x.access IN ('vip', 'admin'), false)::bool AS chat_vip,
    (NOT CASE c.kind
        WHEN 'general' THEN true
        WHEN 'admin' THEN t.owner_id = a.user_id OR x.access IN ('vip', 'admin')
        WHEN 'personal' THEN a.user_id = c.user_id
        WHEN 'owner' THEN t.owner_id = a.user_id
        WHEN 'store' THEN EXISTS (SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = c.store_id AND sa.user_id = a.user_id)
        WHEN 'group' THEN EXISTS (SELECT 1 FROM chat_channel_members gm WHERE gm.channel_id = c.id AND gm.user_id = a.user_id)
        ELSE false
    END)::bool AS follower
FROM chat_channels c
JOIN tenants t ON t.id = c.tenant_id
JOIN user_tenant_assignments a ON a.tenant_id = c.tenant_id AND a.status = 'active'
JOIN users u ON u.id = a.user_id
LEFT JOIN user_app_access x ON x.tenant_id = c.tenant_id AND x.user_id = a.user_id AND x.app = 'chat'
LEFT JOIN chat_reads r ON r.channel_id = c.id AND r.user_id = a.user_id
WHERE c.id = @channel_id
  AND (t.owner_id = a.user_id OR x.access IS NOT NULL)
  AND (CASE c.kind
    WHEN 'general' THEN true
    WHEN 'admin' THEN t.owner_id = a.user_id OR x.access IN ('vip', 'admin')
    WHEN 'personal' THEN a.user_id = c.user_id
    WHEN 'owner' THEN t.owner_id = a.user_id
    WHEN 'store' THEN EXISTS (SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = c.store_id AND sa.user_id = a.user_id)
    WHEN 'group' THEN EXISTS (SELECT 1 FROM chat_channel_members gm WHERE gm.channel_id = c.id AND gm.user_id = a.user_id)
    ELSE false
  END OR (r.followed_at IS NOT NULL AND c.kind NOT IN ('personal', 'owner') AND (t.owner_id = a.user_id OR x.access = 'admin')))
ORDER BY u.full_name;

-- name: ListChatMessages :many
-- A page of a channel, newest first (page.Input's cursor), with its author.
SELECT m.id, m.author_type, m.author_id, coalesce(u.full_name, '')::text AS author_name,
    coalesce(u.avatar_url, '')::text AS author_avatar, m.event_type, m.body, m.metadata, m.client_key,
    m.edited_at, m.deleted_at, m.created_at, m.mentioned, m.mention_everyone,
    (CASE WHEN m.in_thread THEN NULL ELSE m.thread_root_id END)::uuid AS reply_id, coalesce(ru.full_name, '')::text AS reply_author,
    coalesce(r.body, '')::text AS reply_body, (r.deleted_at IS NOT NULL)::bool AS reply_deleted,
    EXISTS (SELECT 1 FROM chat_message_photos p WHERE p.message_id = r.id)::bool AS reply_photo,
    -- Its thread (task 079): how many replies, the last one's time, the last repliers' faces.
    (SELECT count(*) FROM chat_messages tr WHERE tr.thread_root_id = m.id AND tr.in_thread AND tr.deleted_at IS NULL)::int AS thread_replies,
    (SELECT max(tr.created_at) FROM chat_messages tr WHERE tr.thread_root_id = m.id AND tr.in_thread AND tr.deleted_at IS NULL)::timestamptz AS thread_last,
    coalesce((SELECT jsonb_agg(jsonb_build_object('name', fu.full_name, 'avatar', coalesce(fu.avatar_url, '')) ORDER BY f.at DESC)
        FROM (SELECT tr.author_id, max(tr.created_at) AS at FROM chat_messages tr
            WHERE tr.thread_root_id = m.id AND tr.in_thread AND tr.deleted_at IS NULL AND tr.author_id IS NOT NULL
            GROUP BY tr.author_id ORDER BY at DESC LIMIT 3) f
        JOIN users fu ON fu.id = f.author_id), '[]')::jsonb AS thread_faces
FROM chat_messages m
LEFT JOIN users u ON u.id = m.author_id
LEFT JOIN chat_messages r ON r.id = m.thread_root_id AND NOT m.in_thread
LEFT JOIN users ru ON ru.id = r.author_id
WHERE m.channel_id = @channel_id AND NOT m.in_thread AND (m.created_at, m.id) < (@cursor_at::timestamptz, @cursor_id::uuid)
  AND m.created_at > coalesce((SELECT cc.cleared_at FROM chat_channels cc WHERE cc.id = @channel_id), '-infinity')
ORDER BY m.created_at DESC, m.id DESC
LIMIT @lim;

-- name: ListChatMessagesSince :many
-- What a channel gained after the phone's newest message, oldest first: a live update's fetch.
-- A message changed since then (a reaction, an edit, a delete) comes again.
SELECT m.id, m.author_type, m.author_id, coalesce(u.full_name, '')::text AS author_name,
    coalesce(u.avatar_url, '')::text AS author_avatar, m.event_type, m.body, m.metadata, m.client_key,
    m.edited_at, m.deleted_at, m.created_at, m.mentioned, m.mention_everyone,
    (CASE WHEN m.in_thread THEN NULL ELSE m.thread_root_id END)::uuid AS reply_id, coalesce(ru.full_name, '')::text AS reply_author,
    coalesce(r.body, '')::text AS reply_body, (r.deleted_at IS NOT NULL)::bool AS reply_deleted,
    EXISTS (SELECT 1 FROM chat_message_photos p WHERE p.message_id = r.id)::bool AS reply_photo,
    -- Its thread (task 079): how many replies, the last one's time, the last repliers' faces.
    (SELECT count(*) FROM chat_messages tr WHERE tr.thread_root_id = m.id AND tr.in_thread AND tr.deleted_at IS NULL)::int AS thread_replies,
    (SELECT max(tr.created_at) FROM chat_messages tr WHERE tr.thread_root_id = m.id AND tr.in_thread AND tr.deleted_at IS NULL)::timestamptz AS thread_last,
    coalesce((SELECT jsonb_agg(jsonb_build_object('name', fu.full_name, 'avatar', coalesce(fu.avatar_url, '')) ORDER BY f.at DESC)
        FROM (SELECT tr.author_id, max(tr.created_at) AS at FROM chat_messages tr
            WHERE tr.thread_root_id = m.id AND tr.in_thread AND tr.deleted_at IS NULL AND tr.author_id IS NOT NULL
            GROUP BY tr.author_id ORDER BY at DESC LIMIT 3) f
        JOIN users fu ON fu.id = f.author_id), '[]')::jsonb AS thread_faces
FROM chat_messages m
LEFT JOIN users u ON u.id = m.author_id
LEFT JOIN chat_messages r ON r.id = m.thread_root_id AND NOT m.in_thread
LEFT JOIN users ru ON ru.id = r.author_id
WHERE m.channel_id = @channel_id AND NOT m.in_thread AND (m.created_at > @since::timestamptz OR m.changed_at > @since::timestamptz)
  AND m.created_at > coalesce((SELECT cc.cleared_at FROM chat_channels cc WHERE cc.id = @channel_id), '-infinity')
ORDER BY m.created_at, m.id
LIMIT 200;

-- name: ListChatThread :many
-- A thread (task 079): its first message, then every reply in it, oldest first.
SELECT m.id, m.author_type, m.author_id, coalesce(u.full_name, '')::text AS author_name,
    coalesce(u.avatar_url, '')::text AS author_avatar, m.event_type, m.body, m.metadata, m.client_key,
    m.edited_at, m.deleted_at, m.created_at, m.mentioned, m.mention_everyone,
    (CASE WHEN m.in_thread THEN NULL ELSE m.thread_root_id END)::uuid AS reply_id, coalesce(ru.full_name, '')::text AS reply_author,
    coalesce(r.body, '')::text AS reply_body, (r.deleted_at IS NOT NULL)::bool AS reply_deleted,
    EXISTS (SELECT 1 FROM chat_message_photos p WHERE p.message_id = r.id)::bool AS reply_photo,
    -- Its thread (task 079): how many replies, the last one's time, the last repliers' faces.
    (SELECT count(*) FROM chat_messages tr WHERE tr.thread_root_id = m.id AND tr.in_thread AND tr.deleted_at IS NULL)::int AS thread_replies,
    (SELECT max(tr.created_at) FROM chat_messages tr WHERE tr.thread_root_id = m.id AND tr.in_thread AND tr.deleted_at IS NULL)::timestamptz AS thread_last,
    coalesce((SELECT jsonb_agg(jsonb_build_object('name', fu.full_name, 'avatar', coalesce(fu.avatar_url, '')) ORDER BY f.at DESC)
        FROM (SELECT tr.author_id, max(tr.created_at) AS at FROM chat_messages tr
            WHERE tr.thread_root_id = m.id AND tr.in_thread AND tr.deleted_at IS NULL AND tr.author_id IS NOT NULL
            GROUP BY tr.author_id ORDER BY at DESC LIMIT 3) f
        JOIN users fu ON fu.id = f.author_id), '[]')::jsonb AS thread_faces
FROM chat_messages m
LEFT JOIN users u ON u.id = m.author_id
LEFT JOIN chat_messages r ON r.id = m.thread_root_id AND NOT m.in_thread
LEFT JOIN users ru ON ru.id = r.author_id
WHERE m.channel_id = @channel_id AND (m.id = @root_id OR (m.thread_root_id = @root_id AND m.in_thread))
ORDER BY m.created_at, m.id
LIMIT 500;

-- name: InsertChatMessage :one
-- A person's message; a repeat of the same client_key returns the first one, saved once.
-- thread_root_id is the message it replies to (shown quoted above it); metadata holds a shared screen.
INSERT INTO chat_messages (tenant_id, channel_id, author_type, author_id, body, client_key, thread_root_id, metadata, in_thread,
    mentioned, mention_everyone)
VALUES (@tenant_id, @channel_id, 'user', @author_id, @body, @client_key, sqlc.narg(reply_to)::uuid, @metadata, @in_thread,
    @mentioned::uuid[], @mention_everyone)
ON CONFLICT (author_id, client_key) WHERE client_key IS NOT NULL DO UPDATE SET client_key = excluded.client_key
RETURNING id, created_at;

-- name: SetChatChannelLast :exec
UPDATE chat_channels SET last_message_id = @message_id, last_message_at = @at
WHERE id = @id AND (last_message_at IS NULL OR last_message_at <= @at);

-- name: MarkChatRead :one
-- Moves how far someone has read, only ever forward, and logs a move for Seen by (task 109);
-- returns where it was before and the time stored, capped at the database's now (task 112).
WITH mark AS (
    SELECT LEAST(@at::timestamptz, now()) AS at
), before AS (
    SELECT last_read_at FROM chat_reads WHERE user_id = @user_id AND channel_id = @channel_id
), logged AS (
    INSERT INTO chat_read_log (user_id, channel_id, read_to)
    SELECT @user_id, @channel_id, mark.at FROM mark
    WHERE mark.at > coalesce((SELECT last_read_at FROM before), '-infinity'::timestamptz)
)
INSERT INTO chat_reads (user_id, channel_id, last_read_at)
SELECT @user_id, @channel_id, mark.at FROM mark
ON CONFLICT (user_id, channel_id) DO UPDATE
SET last_read_at = GREATEST(chat_reads.last_read_at, excluded.last_read_at), updated_at = now()
RETURNING (SELECT coalesce((SELECT last_read_at FROM before), '-infinity'::timestamptz))::timestamptz AS was,
    (SELECT at FROM mark)::timestamptz AS until;

-- name: ChatAuthorsBetween :many
-- Whose messages someone has just read: the people whose Seen by changed.
SELECT DISTINCT author_id::uuid FROM chat_messages
WHERE channel_id = @channel_id AND author_id IS NOT NULL AND author_id <> @reader_id
  AND created_at > @after::timestamptz AND created_at <= @until::timestamptz;

-- name: InsertChatPhoto :exec
INSERT INTO chat_message_photos (message_id, position, path, preview_path, width, height)
VALUES (@message_id, @position, @path, @preview_path, @width, @height);

-- name: ListChatPhotos :many
-- The photos of a page of messages, in their order.
SELECT message_id, position, path, preview_path, width, height
FROM chat_message_photos
WHERE message_id = ANY(@message_ids::uuid[])
ORDER BY message_id, position;

-- name: GetChatMessage :one
-- One message of a channel: what a reply quotes, or what is deleted.
SELECT m.id, m.channel_id, m.author_id, m.author_type, m.deleted_at, m.created_at, m.body, m.in_thread,
    m.mentioned, m.mention_everyone, m.thread_root_id
FROM chat_messages m
WHERE m.id = @id AND m.channel_id = @channel_id;

-- name: DeleteChatMessage :exec
-- Soft: a "deleted" line stays where it was, its text and photos no longer shown. A thread's
-- reply changes its first message too (one reply fewer), so live updates bring that again.
WITH gone AS (
    UPDATE chat_messages d SET deleted_at = now(), changed_at = now()
    WHERE d.id = @id AND d.deleted_at IS NULL
    RETURNING d.thread_root_id, d.in_thread
)
UPDATE chat_messages root SET changed_at = now()
FROM gone WHERE gone.in_thread AND root.id = gone.thread_root_id;

-- name: ListChatActivity :many
-- Activity, as Slack's: every message from someone else across the caller's channels, newest
-- first, without opening them; a reply to one of theirs is marked. A thread reply only from
-- a thread they are in: they wrote in it, or it names them or @everyone (task 102). Unread past their read mark.
-- Reactions to the caller's own messages come as one row per message, at the latest one, never
-- unread. @filter picks one kind (Slack's chips): all, unread, mentions, replies, reactions, system.
WITH chans AS (
    SELECT c.id, c.kind, coalesce(s.name, c.name, '')::text AS name, c.cleared_at, cr.last_read_at
    FROM chat_channels c
    LEFT JOIN stores s ON s.id = c.store_id
    LEFT JOIN chat_reads cr ON cr.channel_id = c.id AND cr.user_id = @user_id
    WHERE c.tenant_id = @tenant_id
      AND (CASE c.kind
        WHEN 'general' THEN true
        WHEN 'admin' THEN @chat_vip::bool
        WHEN 'personal' THEN c.user_id = @user_id
        WHEN 'owner' THEN EXISTS (SELECT 1 FROM tenants ot WHERE ot.id = c.tenant_id AND ot.owner_id = @user_id)
        WHEN 'store' THEN EXISTS (SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = c.store_id AND sa.user_id = @user_id)
        WHEN 'group' THEN EXISTS (SELECT 1 FROM chat_channel_members gm WHERE gm.channel_id = c.id AND gm.user_id = @user_id)
        ELSE false
      END OR (@chat_admin::bool AND cr.followed_at IS NOT NULL AND c.kind NOT IN ('personal', 'owner')))
),
reacted AS (
    SELECT r.message_id, max(r.created_at) AS at, array_agg(DISTINCT r.emoji)::text[] AS emojis,
        array_agg(DISTINCT coalesce(u.full_name, ''))::text[] AS names,
        (array_agg(coalesce(u.avatar_url, '') ORDER BY r.created_at DESC))[1]::text AS avatar
    FROM chat_message_reactions r
    JOIN chat_messages m ON m.id = r.message_id
    JOIN users u ON u.id = r.user_id
    WHERE m.author_id = @user_id AND r.user_id <> @user_id AND m.deleted_at IS NULL
      AND @filter::text IN ('all', 'reactions')
    GROUP BY r.message_id
),
activity AS (
    SELECT false AS reaction, m.id, m.author_type, m.author_id, coalesce(u.full_name, '')::text AS author_name,
        coalesce(u.avatar_url, '')::text AS author_avatar, m.event_type, m.body, m.metadata, m.client_key,
        m.edited_at, m.deleted_at, m.created_at,
        ch.id AS channel_id, ch.kind AS channel_kind, ch.name AS channel_name,
        (CASE WHEN m.in_thread THEN m.thread_root_id END)::uuid AS thread_root,
        (m.created_at > coalesce(ch.last_read_at, '-infinity'))::bool AS unread,
        coalesce(rt.author_id = @user_id, false)::bool AS to_me,
        (m.mention_everyone OR @user_id = ANY(m.mentioned))::bool AS mentions_me,
        NULL::text[] AS reactors, NULL::text[] AS emojis
    FROM chat_messages m
    JOIN chans ch ON ch.id = m.channel_id
    LEFT JOIN users u ON u.id = m.author_id
    LEFT JOIN chat_messages rt ON rt.id = m.thread_root_id
    WHERE m.deleted_at IS NULL
      AND m.created_at > coalesce(ch.cleared_at, '-infinity')
      AND (NOT m.in_thread OR EXISTS (SELECT 1 FROM chat_messages pr
            WHERE (pr.id = m.thread_root_id OR (pr.thread_root_id = m.thread_root_id AND pr.in_thread)) AND pr.deleted_at IS NULL
              AND (pr.author_id = @user_id OR pr.mention_everyone OR @user_id = ANY(pr.mentioned))))
      AND m.author_id IS DISTINCT FROM @user_id
      AND @filter::text <> 'reactions'
    UNION ALL
    SELECT true, m.id, m.author_type, m.author_id, '', re.avatar, m.event_type, m.body, m.metadata, m.client_key,
        m.edited_at, m.deleted_at, re.at,
        ch.id, ch.kind, ch.name,
        (CASE WHEN m.in_thread THEN m.thread_root_id END)::uuid,
        false, false, false, re.names, re.emojis
    FROM reacted re
    JOIN chat_messages m ON m.id = re.message_id
    JOIN chans ch ON ch.id = m.channel_id
    WHERE m.created_at > coalesce(ch.cleared_at, '-infinity')
)
SELECT * FROM activity a
WHERE (a.created_at, a.id) < (@cursor_at::timestamptz, @cursor_id::uuid)
  AND (CASE @filter::text
    WHEN 'unread' THEN a.unread
    WHEN 'mentions' THEN a.mentions_me
    WHEN 'replies' THEN a.to_me OR a.thread_root IS NOT NULL
    WHEN 'reactions' THEN a.reaction
    WHEN 'system' THEN a.author_id IS NULL AND NOT a.reaction
    ELSE true
  END)
ORDER BY a.created_at DESC, a.id DESC
LIMIT @lim;

-- name: CountChatActivityUnread :one
-- How many of ListChatActivity's are unread (stops at 100), for the Activity switch.
SELECT count(*)::int FROM (
    SELECT 1
    FROM chat_messages m
    JOIN chat_channels c ON c.id = m.channel_id
    LEFT JOIN chat_reads cr ON cr.channel_id = c.id AND cr.user_id = @user_id
    WHERE c.tenant_id = @tenant_id AND m.deleted_at IS NULL
      AND m.created_at > coalesce(c.cleared_at, '-infinity')
      AND (NOT m.in_thread OR EXISTS (SELECT 1 FROM chat_messages pr
          WHERE (pr.id = m.thread_root_id OR (pr.thread_root_id = m.thread_root_id AND pr.in_thread)) AND pr.deleted_at IS NULL
            AND (pr.author_id = @user_id OR pr.mention_everyone OR @user_id = ANY(pr.mentioned))))
      AND m.author_id IS DISTINCT FROM @user_id
      AND m.created_at > coalesce(cr.last_read_at, '-infinity')
      AND (CASE c.kind
        WHEN 'general' THEN true
        WHEN 'admin' THEN @chat_vip::bool
        WHEN 'personal' THEN c.user_id = @user_id
        WHEN 'owner' THEN EXISTS (SELECT 1 FROM tenants ot WHERE ot.id = c.tenant_id AND ot.owner_id = @user_id)
        WHEN 'store' THEN EXISTS (SELECT 1 FROM user_store_assignments sa WHERE sa.store_id = c.store_id AND sa.user_id = @user_id)
        WHEN 'group' THEN EXISTS (SELECT 1 FROM chat_channel_members gm WHERE gm.channel_id = c.id AND gm.user_id = @user_id)
        ELSE false
      END OR (@chat_admin::bool AND cr.followed_at IS NOT NULL AND c.kind NOT IN ('personal', 'owner')))
    LIMIT 100
) a;

-- name: EditChatMessage :exec
-- Its author's new text; edited_at shows "edited", changed_at brings it to the phones.
UPDATE chat_messages SET body = @body, mentioned = @mentioned::uuid[], mention_everyone = @mention_everyone,
    edited_at = now(), changed_at = now()
WHERE id = @id AND deleted_at IS NULL;

-- name: AddChatReaction :exec
INSERT INTO chat_message_reactions (message_id, user_id, emoji) VALUES (@message_id, @user_id, @emoji)
ON CONFLICT DO NOTHING;

-- name: RemoveChatReaction :exec
DELETE FROM chat_message_reactions WHERE message_id = @message_id AND user_id = @user_id AND emoji = @emoji;

-- name: TouchChatMessage :exec
UPDATE chat_messages SET changed_at = now() WHERE id = @id;

-- name: ListChatReactions :many
-- The reactions of a page of messages: who, which, in order.
SELECT x.message_id, x.emoji, x.user_id, coalesce(u.full_name, '')::text AS name
FROM chat_message_reactions x
LEFT JOIN users u ON u.id = x.user_id
WHERE x.message_id = ANY(@message_ids::uuid[])
ORDER BY x.message_id, x.created_at;

-- name: CreateChatGroup :one
INSERT INTO chat_channels (tenant_id, kind, name, created_by)
VALUES (@tenant_id, 'group', @name, @created_by)
RETURNING id;

-- name: UpdateChatGroup :one
-- Renames a group, or archives it (read only, history kept) and back; a nil leaves it as it is.
UPDATE chat_channels SET
    name = coalesce(sqlc.narg(name)::text, name),
    archived_at = CASE
        WHEN sqlc.narg(archived)::bool IS NULL THEN archived_at
        WHEN sqlc.narg(archived)::bool THEN coalesce(archived_at, now())
    END
WHERE id = @id AND tenant_id = @tenant_id AND kind = 'group'
RETURNING id;

-- name: SetChatGroupMembers :exec
-- A group's people, the whole list: whoever is not in it leaves, only the tenant's active people join.
WITH keep AS (SELECT unnest(@user_ids::uuid[]) AS user_id),
gone AS (
    DELETE FROM chat_channel_members g
    WHERE g.channel_id = @channel_id AND g.user_id NOT IN (SELECT user_id FROM keep)
)
INSERT INTO chat_channel_members (channel_id, user_id, added_by)
SELECT @channel_id, k.user_id, @added_by
FROM keep k
JOIN user_tenant_assignments a ON a.user_id = k.user_id AND a.tenant_id = @tenant_id AND a.status = 'active'
ON CONFLICT DO NOTHING;

-- name: ListChatPeople :many
-- Everyone in the tenant with a chat level (the owner always): who a group can be made of.
SELECT u.id, u.full_name, coalesce(u.avatar_url, '')::text AS avatar_url
FROM user_tenant_assignments a
JOIN tenants t ON t.id = a.tenant_id
JOIN users u ON u.id = a.user_id
LEFT JOIN user_app_access x ON x.tenant_id = a.tenant_id AND x.user_id = a.user_id AND x.app = 'chat'
WHERE a.tenant_id = @tenant_id AND a.status = 'active' AND (t.owner_id = a.user_id OR x.access IS NOT NULL)
ORDER BY u.full_name;

-- name: ListChatGroupMembers :many
SELECT user_id FROM chat_channel_members WHERE channel_id = @channel_id;

-- name: SetChatFollow :exec
-- A chat admin follows a channel (or stops): its badge counts from now, not its whole history.
INSERT INTO chat_reads (user_id, channel_id, last_read_at, followed_at)
VALUES (@user_id, @channel_id, now(), CASE WHEN @follow::bool THEN now() END)
ON CONFLICT (user_id, channel_id) DO UPDATE
SET followed_at = CASE WHEN @follow::bool THEN coalesce(chat_reads.followed_at, now()) END, updated_at = now();

-- name: ListUserChatGroups :many
-- UAC: every group of the tenant, and whether this person is in it.
SELECT c.id, coalesce(c.name, '')::text AS name, (c.archived_at IS NOT NULL)::bool AS archived,
    EXISTS (SELECT 1 FROM chat_channel_members g WHERE g.channel_id = c.id AND g.user_id = @user_id)::bool AS member
FROM chat_channels c
WHERE c.tenant_id = @tenant_id AND c.kind = 'group'
ORDER BY c.archived_at IS NOT NULL, lower(c.name);

-- name: SetUserChatGroups :exec
-- UAC: the groups this person is in, the whole list; the same rows a group's own screen writes.
WITH want AS (SELECT unnest(@channel_ids::uuid[]) AS id),
gone AS (
    DELETE FROM chat_channel_members g
    USING chat_channels c
    WHERE c.id = g.channel_id AND c.tenant_id = @tenant_id AND c.kind = 'group'
      AND g.user_id = @user_id AND g.channel_id NOT IN (SELECT id FROM want)
)
INSERT INTO chat_channel_members (channel_id, user_id, added_by)
SELECT c.id, @user_id, @added_by
FROM chat_channels c
JOIN want w ON w.id = c.id
WHERE c.tenant_id = @tenant_id AND c.kind = 'group'
ON CONFLICT DO NOTHING;

-- name: CountChatMessages :one
-- How many messages a chat has, for its info (task 077).
SELECT count(*)::int FROM chat_messages WHERE channel_id = @channel_id AND deleted_at IS NULL AND NOT in_thread
    AND created_at > coalesce((SELECT cc.cleared_at FROM chat_channels cc WHERE cc.id = @channel_id), '-infinity');

-- name: ClearChatChannel :exec
-- Clear chat (task 078): everything before now is hidden for everyone; nothing is deleted.
UPDATE chat_channels SET cleared_at = now(), last_message_id = NULL, last_message_at = NULL WHERE id = @id;

-- name: ListChannelPhotos :many
-- A chat's photos for its info, newest first.
SELECT p.message_id, p.position, p.path, p.preview_path, p.width, p.height
FROM chat_message_photos p
JOIN chat_messages m ON m.id = p.message_id
WHERE m.channel_id = @channel_id AND m.deleted_at IS NULL
  AND m.created_at > coalesce((SELECT cc.cleared_at FROM chat_channels cc WHERE cc.id = @channel_id), '-infinity')
  -- A reply in a thread whose first message was deleted is out of sight too.
  AND NOT (m.in_thread AND EXISTS (SELECT 1 FROM chat_messages r WHERE r.id = m.thread_root_id AND r.deleted_at IS NOT NULL))
ORDER BY m.created_at DESC, p.position
LIMIT @lim;

-- name: ListChannelShared :many
-- What was shared in a chat (a day, a pay period, a payslip), newest first, for its info.
SELECT m.id, m.metadata, m.created_at, coalesce(u.full_name, '')::text AS author_name
FROM chat_messages m
LEFT JOIN users u ON u.id = m.author_id
WHERE m.channel_id = @channel_id AND m.deleted_at IS NULL AND m.metadata ? 'link'
  AND m.metadata->'link'->>'kind' <> 'whats_new'
  AND m.created_at > coalesce((SELECT cc.cleared_at FROM chat_channels cc WHERE cc.id = @channel_id), '-infinity')
  -- A reply in a thread whose first message was deleted is out of sight too.
  AND NOT (m.in_thread AND EXISTS (SELECT 1 FROM chat_messages r WHERE r.id = m.thread_root_id AND r.deleted_at IS NOT NULL))
ORDER BY m.created_at DESC
LIMIT @lim;

-- name: ForwardSource :one
-- The message being forwarded (task 089), with what its card copies: who wrote it, its first photo.
SELECT m.id, m.author_type, coalesce(m.event_type, '')::text AS event_type, m.body, m.metadata,
    m.created_at, m.in_thread, m.thread_root_id,
    coalesce(u.full_name, '')::text AS author_name, coalesce(u.avatar_url, '')::text AS author_avatar,
    coalesce((SELECT p.preview_path FROM chat_message_photos p WHERE p.message_id = m.id ORDER BY p.position LIMIT 1), '')::text AS photo,
    coalesce((SELECT p.width FROM chat_message_photos p WHERE p.message_id = m.id ORDER BY p.position LIMIT 1), 0)::int AS photo_width,
    coalesce((SELECT p.height FROM chat_message_photos p WHERE p.message_id = m.id ORDER BY p.position LIMIT 1), 0)::int AS photo_height
FROM chat_messages m
LEFT JOIN users u ON u.id = m.author_id
WHERE m.id = @id AND m.channel_id = @channel_id AND m.deleted_at IS NULL;

-- name: SearchChatMessages :many
-- A chat's messages holding the words (task 099), newest first: people's own, not in a thread,
-- not deleted, after a Clear chat. @pattern comes escaped for ILIKE.
SELECT m.id, coalesce(u.full_name, '')::text AS author_name, coalesce(u.avatar_url, '')::text AS author_avatar,
    m.body, m.created_at
FROM chat_messages m
JOIN users u ON u.id = m.author_id
WHERE m.channel_id = @channel_id AND NOT m.in_thread AND m.deleted_at IS NULL AND m.event_type IS NULL
  AND m.body ILIKE @pattern::text
  AND (m.created_at, m.id) < (@cursor_at::timestamptz, @cursor_id::uuid)
  AND m.created_at > coalesce((SELECT cc.cleared_at FROM chat_channels cc WHERE cc.id = @channel_id), '-infinity')
ORDER BY m.created_at DESC, m.id DESC
LIMIT @lim;

-- name: MarkChatThreadRead :one
-- Moves how far someone has read a thread (task 105), only ever forward, and logs a move for
-- Seen by (task 109); returns where it was before and the time stored, capped at the database's now (task 112).
WITH mark AS (
    SELECT LEAST(@at::timestamptz, now()) AS at
), before AS (
    SELECT last_read_at FROM chat_thread_reads WHERE user_id = @user_id AND root_id = @root_id
), logged AS (
    INSERT INTO chat_read_log (user_id, channel_id, root_id, read_to)
    SELECT @user_id, m.channel_id, m.id, mark.at FROM chat_messages m, mark
    WHERE m.id = @root_id AND mark.at > coalesce((SELECT last_read_at FROM before), '-infinity'::timestamptz)
)
INSERT INTO chat_thread_reads (user_id, root_id, last_read_at)
SELECT @user_id, @root_id, mark.at FROM mark
ON CONFLICT (root_id, user_id) DO UPDATE
SET last_read_at = GREATEST(chat_thread_reads.last_read_at, excluded.last_read_at), updated_at = now()
RETURNING (SELECT coalesce((SELECT last_read_at FROM before), '-infinity'::timestamptz))::timestamptz AS was,
    (SELECT at FROM mark)::timestamptz AS until;

-- name: ThreadAuthorsBetween :many
-- Whose replies someone has just read in a thread: the people whose Seen by changed.
SELECT DISTINCT author_id::uuid FROM chat_messages
WHERE thread_root_id = @root_id AND in_thread AND author_id IS NOT NULL AND author_id <> @reader_id
  AND created_at > @after::timestamptz AND created_at <= @until::timestamptz;

-- name: ListChatThreadReads :many
-- How far each person has read a thread, for its replies' Seen by.
SELECT user_id, last_read_at FROM chat_thread_reads WHERE root_id = @root_id;

-- name: ChatMessageSeen :many
-- When each person first read up to a message. Scope: the thread's root for a reply, else the channel.
SELECT user_id, min(at)::timestamptz AS at FROM chat_read_log
WHERE coalesce(root_id, channel_id) = @scope::uuid AND read_to >= @created_at::timestamptz
GROUP BY user_id;
