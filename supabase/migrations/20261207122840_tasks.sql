-- Tasks (task 095): for a person, or for a store (anyone on shift). New, empty tables; nothing v1 reads.
CREATE TABLE public.tasks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    title text NOT NULL CHECK (char_length(btrim(title)) BETWEEN 1 AND 120),
    details text NOT NULL DEFAULT '' CHECK (char_length(details) <= 1000),
    -- Set: a person's task. Unset: the store's (store_id), or every store's.
    assignee_id uuid REFERENCES public.users (id),
    store_id uuid REFERENCES public.stores (id),
    every_store boolean NOT NULL DEFAULT false,
    -- A one-off's day, or the first day a repeat is due.
    starts_on date NOT NULL,
    at time,
    repeat text NOT NULL DEFAULT 'none' CHECK (repeat IN ('none', 'daily', 'weekly')),
    -- Weekly: a bit per day, Monday 1 to Sunday 64.
    weekdays smallint NOT NULL DEFAULT 0 CHECK (weekdays BETWEEN 0 AND 127),
    created_by uuid NOT NULL REFERENCES public.users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    -- Exactly one: a person, a store, or every store.
    CHECK (num_nonnulls(assignee_id, store_id) + every_store::int = 1),
    CHECK ((repeat = 'weekly') = (weekdays > 0))
);
CREATE INDEX tasks_tenant ON public.tasks (tenant_id) WHERE deleted_at IS NULL;

-- A tick: who did a task on a day. Unticking deletes it, an undo the same day.
CREATE TABLE public.task_ticks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES public.tenants (id),
    task_id uuid NOT NULL REFERENCES public.tasks (id),
    -- A store's task: which store's list it was ticked on. A person's: unset.
    store_id uuid REFERENCES public.stores (id),
    on_date date NOT NULL,
    done_by uuid NOT NULL REFERENCES public.users (id),
    done_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE NULLS NOT DISTINCT (task_id, store_id, on_date)
);
CREATE INDEX task_ticks_tenant_day ON public.task_ticks (tenant_id, on_date);

-- Go is the only way in: v1's browser carries the Supabase key.
ALTER TABLE public.tasks ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.task_ticks ENABLE ROW LEVEL SECURITY;

-- Due on day: daily, weekly on its days, or a one-off from its day (until ticked: the caller checks).
CREATE FUNCTION public.task_due(repeat text, weekdays smallint, starts_on date, day date) RETURNS boolean
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT day >= starts_on AND (repeat <> 'weekly' OR weekdays & (1 << (extract(isodow FROM day)::int - 1)) <> 0)
$$;
