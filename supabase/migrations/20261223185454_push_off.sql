-- Notifications an admin turned off for someone in one app (task 144). No row: on. A setting, so
-- turning them on again removes the row.
CREATE TABLE IF NOT EXISTS public.push_off (
    tenant_id uuid NOT NULL REFERENCES public.tenants (id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users (id) ON DELETE CASCADE,
    app text NOT NULL CHECK (app IN ('seller', 'backoffice', 'center')),
    off_by uuid REFERENCES public.users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, user_id, app)
);
ALTER TABLE public.push_off ENABLE ROW LEVEL SECURITY;
