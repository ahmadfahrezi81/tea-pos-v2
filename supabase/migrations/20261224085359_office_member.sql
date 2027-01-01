-- The Office gets member: does the daily work (Finance, Tasks, fixing a day), manages nobody (task 147).
ALTER TABLE public.user_app_access DROP CONSTRAINT user_app_access_check;
ALTER TABLE public.user_app_access ADD CONSTRAINT user_app_access_check CHECK (
    (app = 'seller' AND access = 'member')
    OR (app = 'backoffice' AND access IN ('guest', 'member', 'admin'))
    OR (app = 'chat' AND access IN ('member', 'vip', 'admin'))
    OR (app = 'tasks' AND access IN ('guest', 'admin'))
    OR (app = 'finance' AND access IN ('guest', 'admin'))
    OR (app = 'center' AND access IN ('member', 'admin'))
);

-- A guest who may change Finance or Tasks today keeps that. The tasks and finance rows stay one more
-- release, for the API that is still running.
UPDATE public.user_app_access o
SET access = 'member', updated_at = now()
WHERE o.app = 'backoffice' AND o.access = 'guest'
  AND EXISTS (
    SELECT 1 FROM public.user_app_access x
    WHERE x.tenant_id = o.tenant_id AND x.user_id = o.user_id
      AND x.app IN ('tasks', 'finance') AND x.access = 'admin'
  );
