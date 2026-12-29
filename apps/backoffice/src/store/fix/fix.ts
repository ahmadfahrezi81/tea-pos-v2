import { $api, api, type components } from "@tea-pos/api-client";
import { localDate } from "@tea-pos/format";
import { useT } from "@tea-pos/i18n/react";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { toast } from "@tea-pos/ui/toast";
import { useQueryClient } from "@tanstack/react-query";
import { useCanGoBack, useNavigate, useRouter } from "@tanstack/react-router";

import { useDay } from "../sales";

type Fix = components["schemas"]["Fix"];
export type OrderFix = components["schemas"]["OrderFixOutputBody"];
type Done = components["schemas"]["FixOutputBody"];

/** A fix is ready once what happened is typed. */
export const fixReady = (note: string) => !!note.trim();

/**
 * One fix's save: every screen showing the day, its orders or the pay refetches, the page closes,
 * and a toast says it is fixed, or that the pay was sent already and its commission stays.
 */
function useFix<TVars extends object>(
    write: (
        tenant: string,
        vars: TVars,
        headers: { "Idempotency-Key": string },
    ) => Promise<{ data?: Done; error?: unknown }>,
) {
    const t = useT();
    const tenant = useSlug();
    const queryClient = useQueryClient();
    const router = useRouter();
    const canGoBack = useCanGoBack();
    const navigate = useNavigate();
    return useApiMutation<Done, TVars>(
        async (vars, headers) => {
            const res = await write(tenant, vars, headers);
            if (res.error || !res.data) throw res.error;
            return res.data;
        },
        {
            onSuccess: (done) => {
                void queryClient.invalidateQueries();
                // Opened from a link or a refresh, there is no page to go back to: up to its parent.
                if (canGoBack) router.history.back();
                else void navigate({ to: "..", replace: true });
                toast(t(done.paySent ? "fix.paySent" : "fix.saved"), {
                    kind: done.paySent ? "info" : "success",
                });
            },
        },
    );
}

export function useFixDay(id: string) {
    return useFix<components["schemas"]["FixDayInputBody"]>((tenant, body, headers) =>
        api.PATCH("/tenants/{tenant}/days/{id}", {
            params: { path: { tenant, id } },
            body,
            headers,
        }),
    );
}

export function useAddExpense(id: string) {
    return useFix<components["schemas"]["FixDayExpenseInputBody"]>((tenant, body, headers) =>
        api.POST("/tenants/{tenant}/days/{id}/expenses", {
            params: { path: { tenant, id } },
            body,
            headers,
        }),
    );
}

export function useFixExpense(id: string) {
    return useFix<components["schemas"]["FixExpenseInputBody"]>((tenant, body, headers) =>
        api.PATCH("/tenants/{tenant}/expenses/{id}", {
            params: { path: { tenant, id } },
            body,
            headers,
        }),
    );
}

export function useRemoveExpense(id: string) {
    return useFix<Fix>((tenant, body, headers) =>
        api.DELETE("/tenants/{tenant}/expenses/{id}", {
            params: { path: { tenant, id } },
            body,
            headers,
        }),
    );
}

export function useOrderFix(id: string) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/orders/{id}",
        { params: { path: { tenant, id } } },
        { enabled: !!tenant && !!id, staleTime: 0 },
    );
}

export function useFixOrder(id: string) {
    return useFix<components["schemas"]["FixOrderInputBody"]>((tenant, body, headers) =>
        api.PUT("/tenants/{tenant}/orders/{id}", {
            params: { path: { tenant, id } },
            body,
            headers,
        }),
    );
}

export function useRemoveOrder(id: string) {
    return useFix<Fix>((tenant, body, headers) =>
        api.DELETE("/tenants/{tenant}/orders/{id}", {
            params: { path: { tenant, id } },
            body,
            headers,
        }),
    );
}

/** The first day a fix reaches: 3 months back, as Go's fixMonths. */
export function fixFrom() {
    const d = new Date();
    d.setMonth(d.getMonth() - 3);
    return localDate(d);
}

/** Whether the caller may fix this day: a member or an admin, on a day of the last 3 months. */
export function useCanFixDay(id: string) {
    const { canWrite } = useAccess();
    const { data } = useDay(id);
    return canWrite && !!data && data.date >= fixFrom();
}
