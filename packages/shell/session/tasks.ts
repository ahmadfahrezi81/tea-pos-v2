import { $api, api, type components } from "@tea-pos/api-client";
import { STALE } from "@tea-pos/api-client/query";
import { useQueryClient } from "@tanstack/react-query";

import { useSlug } from "./tenant";
import { useApiMutation } from "./useApiMutation";

type DueTask = components["schemas"]["DueTask"];

/** A day's tasks (today when left out): mine, or everyone's (the backoffice watches them all). */
export function useDueTasks(date?: string, view?: "everyone") {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/tasks",
        { params: { path: { tenant }, query: { view, date } } },
        { enabled: !!tenant, staleTime: STALE.QUICK, meta: { live: ["task"] } },
    );
}

/** Refetches every tasks list, after a change. */
export function useRefetchTasks() {
    const queryClient = useQueryClient();
    return () =>
        void queryClient.invalidateQueries({
            predicate: (q) => String(q.queryKey[1] ?? "").startsWith("/tenants/{tenant}/tasks"),
        });
}

/** Ticks or unticks a row of today's list; the row changes at once, the server confirms. */
function useTick() {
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

/** Ticks a row, or unticks it; a tick still on its way has no id to undo yet. */
export function useToggleTask() {
    const tick = useTick();
    return (task: DueTask) => {
        if (task.tick && !task.tick.id) return;
        tick.mutate({ task, done: !task.tick });
    };
}
