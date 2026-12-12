import { $api, api, type components } from "@tea-pos/api-client";
import { STALE } from "@tea-pos/api-client/query";
import { localDate } from "@tea-pos/format";
import type { MessageKey } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { toast } from "@tea-pos/ui/toast";
import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "@tanstack/react-router";

export type Fix = components["schemas"]["Fix"];
export type Reason = Fix["reason"];
export type OrderFix = components["schemas"]["OrderFixOutputBody"];
type Done = components["schemas"]["FixOutputBody"];

/** The reasons each fix offers, most likely first. */
export const REASONS = {
    cash: ["counted_wrong", "wrong_amount", "test", "other"],
    expense: ["wrong_amount", "forgot", "test", "other"],
    order: ["twice", "wrong_items", "cancelled", "test", "other"],
} satisfies Record<string, Reason[]>;

export const reasonWord = (r: Reason) => `fix.reason.${r}` as MessageKey;

/** A fix is ready once a reason is picked, and Something else has its note. */
export const fixReady = (fix: { reason?: Reason; note: string }) =>
    !!fix.reason && (fix.reason !== "other" || !!fix.note.trim());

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
    return useApiMutation<Done, TVars>(
        async (vars, headers) => {
            const res = await write(tenant, vars, headers);
            if (res.error || !res.data) throw res.error;
            return res.data;
        },
        {
            onSuccess: (done) => {
                void queryClient.invalidateQueries();
                router.history.back();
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

export function useDay(id: string) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/days/{id}",
        { params: { path: { tenant, id } } },
        { enabled: !!tenant && !!id, staleTime: STALE.COLD },
    );
}

/** The first day a fix reaches: 3 months back, as Go's fixMonths. */
function fixFrom() {
    const d = new Date();
    d.setMonth(d.getMonth() - 3);
    return localDate(d);
}

/** Whether the caller may fix this day: an admin, on a day of the last 3 months. */
export function useCanFixDay(id: string) {
    const { level, owner } = useAccess();
    const { data } = useDay(id);
    return (owner || level === "admin") && !!data && data.date >= fixFrom();
}
