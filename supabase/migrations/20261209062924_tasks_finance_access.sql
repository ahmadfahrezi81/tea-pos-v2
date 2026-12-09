-- Tasks and Finance get their own access inside the backoffice (task 100). Only widens the check.
ALTER TABLE public.user_app_access DROP CONSTRAINT user_app_access_check;
ALTER TABLE public.user_app_access ADD CONSTRAINT user_app_access_check CHECK (
    (app = 'seller' AND access = 'member')
    OR (app = 'backoffice' AND access IN ('guest', 'admin'))
    OR (app = 'chat' AND access IN ('member', 'vip', 'admin'))
    OR (app = 'tasks' AND access IN ('guest', 'admin'))
    OR (app = 'finance' AND access IN ('guest', 'admin'))
);
