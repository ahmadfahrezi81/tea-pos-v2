import { $api, api, type components } from "@tea-pos/api-client";
import { STALE } from "@tea-pos/api-client/query";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { useRefetchTasks } from "@tea-pos/shell/tasks";
import { useSlug } from "@tea-pos/shell/tenant";

export type Task = components["schemas"]["Task"];
export type DueTask = components["schemas"]["DueTask"];
export type TaskChange = components["schemas"]["TaskChange"];

const LIVE = { live: ["task"] } as const;

/** A day's tasks (today when left out), everyone's: the backoffice watches them all. */
export function useDueTasks(date?: string) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/tasks",
        { params: { path: { tenant }, query: { view: "everyone", date } } },
        { enabled: !!tenant, staleTime: STALE.QUICK, meta: LIVE },
    );
}

/** The calendar's days from `from` to `to`: people's tasks due and done on each. */
export function useTaskDays(from: string, to: string) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/tasks/days",
        { params: { path: { tenant }, query: { from, to } } },
        { enabled: !!tenant, staleTime: STALE.QUICK, meta: LIVE },
    );
}

/** Every task, to change them. */
export function useAllTasks(enabled = true) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/tasks/all",
        { params: { path: { tenant } } },
        { enabled: !!tenant && enabled, staleTime: STALE.QUICK, meta: LIVE },
    );
}

/** Adds a task, or changes one with `id`. */
export function useSaveTask(id?: string) {
    const tenant = useSlug();
    const refetch = useRefetchTasks();
    return useApiMutation<unknown, TaskChange>(
        async (body, headers) => {
            const res = id
                ? await api.PUT("/tenants/{tenant}/tasks/{id}", {
                      params: { path: { tenant, id } },
                      body,
                      headers,
                  })
                : await api.POST("/tenants/{tenant}/tasks", {
                      params: { path: { tenant } },
                      body,
                      headers,
                  });
            if (res.error) throw res.error;
        },
        { onSuccess: refetch },
    );
}

export function useDeleteTask(id: string) {
    const tenant = useSlug();
    const refetch = useRefetchTasks();
    return useApiMutation<unknown, object>(
        async (_, headers) => {
            const res = await api.DELETE("/tenants/{tenant}/tasks/{id}", {
                params: { path: { tenant, id } },
                headers,
            });
            if (res.error) throw res.error;
        },
        { onSuccess: refetch },
    );
}
