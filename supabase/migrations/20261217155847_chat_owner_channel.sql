-- Task 123: Developer, a channel only the tenant's owner is in. Additive: a wider check, an index.
ALTER TABLE public.chat_channels DROP CONSTRAINT IF EXISTS chat_channels_kind_check;
ALTER TABLE public.chat_channels ADD CONSTRAINT chat_channels_kind_check
    CHECK (kind IN ('general', 'store', 'group', 'admin', 'personal', 'owner'));
CREATE UNIQUE INDEX IF NOT EXISTS chat_channels_owner ON public.chat_channels (tenant_id) WHERE kind = 'owner';
