-- Tea-Center, the third app (task 101): its own level, and its sessions and phones. Only widens checks.
ALTER TABLE public.user_app_access DROP CONSTRAINT user_app_access_check;
ALTER TABLE public.user_app_access ADD CONSTRAINT user_app_access_check CHECK (
    (app = 'seller' AND access = 'member')
    OR (app = 'backoffice' AND access IN ('guest', 'admin'))
    OR (app = 'chat' AND access IN ('member', 'vip', 'admin'))
    OR (app = 'tasks' AND access IN ('guest', 'admin'))
    OR (app = 'finance' AND access IN ('guest', 'admin'))
    OR (app = 'center' AND access IN ('member', 'admin'))
);

ALTER TABLE public.sessions DROP CONSTRAINT sessions_app_check;
ALTER TABLE public.sessions ADD CONSTRAINT sessions_app_check CHECK (app IN ('seller', 'backoffice', 'center'));

ALTER TABLE public.push_subscriptions DROP CONSTRAINT IF EXISTS push_subscriptions_app_check;
ALTER TABLE public.push_subscriptions ADD CONSTRAINT push_subscriptions_app_check CHECK (app IN ('seller', 'backoffice', 'center'));
