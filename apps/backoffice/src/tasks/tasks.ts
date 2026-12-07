import { $api, api, type components } from "@tea-pos/api-client";
import { STALE } from "@tea-pos/api-client/query";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { useSlug } from "@tea-pos/shell/tenant";
import { useQueryClient } from "@tanstack/react-query";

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

function useRefetchTasks() {
    const queryClient = useQueryClient();
    return () =>
        void queryClient.invalidateQueries({
            predicate: (q) => String(q.queryKey[1] ?? "").startsWith("/tenants/{tenant}/tasks"),
        });
}

/** Ticks or unticks a row of today's list; the row changes at once, the server confirms. */
export function useTick() {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    const refetch = useRefetchTasks();
    return useApiMutation<unknown, { task: DueTask; done: boolean }>(
        async ({ task, done }, headers) => {
            const res = done
                ? await api.POST("/tenants/{tenant}/tasks/{id}/ticks", {
                      params: { path: { tenant, id: task.id } },
                      body: task.assigneeId ? {} : { storeId: task.storeId },
                      headers,
                  })
                : await api.DELETE("/tenants/{tenant}/tasks/{id}/ticks/{tick}", {
                      params: { path: { tenant, id: task.id, tick: task.tick?.id ?? "" } },
                      headers,
                  });
            if (res.error) throw res.error;
        },
        {
            onMutate: ({ task, done }) => {
                const same = (x: DueTask) => x.id === task.id && x.storeId === task.storeId;
                queryClient.setQueriesData<{ date: string; tasks: DueTask[] }>(
                    { predicate: (q) => q.queryKey[1] === "/tenants/{tenant}/tasks" },
                    (old) =>
                        old && {
                            ...old,
                            tasks: old.tasks.map((x) =>
                                same(x)
                                    ? {
                                          ...x,
                                          tick: done
                                              ? {
                                                    id: "",
                                                    doneAt: new Date().toISOString(),
                                                    doneBy: "",
                                                }
                                              : undefined,
                                      }
                                    : x,
                            ),
                        },
                );
            },
            onSettled: refetch,
        },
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
