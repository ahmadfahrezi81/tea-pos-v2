-- The Assistant's chats (task 135, RFC: Assistant and MCP items 12, 54, 55). Logs, not business
-- data: each person's own, out of chat's lists and search, removed after 30 days by the worker's
-- cleanup (turns, then messages, then chats). What the Assistant saved stays in its own tables.
CREATE TABLE IF NOT EXISTS public.assistant_chats (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    user_id uuid NOT NULL REFERENCES public.users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    last_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS assistant_chats_user ON public.assistant_chats (user_id, tenant_id, last_at DESC);

-- One question and its answer. session_id is the person's session the turn calls the tools with:
-- signing out ends it, and the turn with it. Every cost and count is written when it ends.
CREATE TABLE IF NOT EXISTS public.assistant_turns (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    chat_id uuid NOT NULL REFERENCES public.assistant_chats (id),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    user_id uuid NOT NULL REFERENCES public.users (id),
    session_id uuid NOT NULL,
    status text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'done', 'failed')),
    -- Why it failed: one of the Assistant's error codes.
    error text,
    model text NOT NULL DEFAULT '',
    host text NOT NULL DEFAULT '',
    model_calls int NOT NULL DEFAULT 0,
    tool_calls int NOT NULL DEFAULT 0,
    tokens_in int NOT NULL DEFAULT 0,
    tokens_cached int NOT NULL DEFAULT 0,
    tokens_out int NOT NULL DEFAULT 0,
    -- What OpenRouter charged, in US dollars.
    cost numeric(12, 8) NOT NULL DEFAULT 0,
    ms int NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz
);
-- One turn at a time per chat.
CREATE UNIQUE INDEX IF NOT EXISTS assistant_turns_one_running ON public.assistant_turns (chat_id)
    WHERE status IN ('queued', 'running');
-- The daily cap adds up a business's day.
CREATE INDEX IF NOT EXISTS assistant_turns_tenant ON public.assistant_turns (tenant_id, created_at);

-- What was said, in the model's own shape, so a turn carries on from its last saved step after a
-- retry or a deploy. preview is a write's signed id: kept for the Confirm card, never sent to the model.
CREATE TABLE IF NOT EXISTS public.assistant_messages (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    seq bigint GENERATED ALWAYS AS IDENTITY,
    chat_id uuid NOT NULL REFERENCES public.assistant_chats (id),
    turn_id uuid NOT NULL REFERENCES public.assistant_turns (id),
    role text NOT NULL CHECK (role IN ('user', 'assistant', 'tool')),
    content text NOT NULL DEFAULT '' CHECK (char_length(content) <= 100000),
    tool_calls jsonb,
    tool_call_id text,
    tool_name text,
    preview text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS assistant_messages_chat ON public.assistant_messages (chat_id, seq);
CREATE INDEX IF NOT EXISTS assistant_messages_turn ON public.assistant_messages (turn_id);

-- Go is the only way in.
ALTER TABLE public.assistant_chats ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.assistant_turns ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.assistant_messages ENABLE ROW LEVEL SECURITY;
