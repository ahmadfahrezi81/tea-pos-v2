import { $api, api, type components } from "@tea-pos/api-client";
import { STALE } from "@tea-pos/api-client/query";
import { localDate } from "@tea-pos/format";
import type { MessageKey } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { useSlug } from "@tea-pos/shell/tenant";
import { useQueryClient } from "@tanstack/react-query";

export type FinancePlace = components["schemas"]["FinancePlace"];
export type FinanceLine = components["schemas"]["FinanceLine"];
export type FinanceMonth = components["schemas"]["FinanceMonth"];
export type FinanceTotal = components["schemas"]["FinanceTotal"];
export type FinanceEntry = components["schemas"]["FinanceEntry"];
export type FinanceEntryChange = components["schemas"]["FinanceEntryChange"];
export type FinanceCount = components["schemas"]["FinanceCount"];
export type SpendingType = NonNullable<FinanceEntryChange["type"]>;
export type OutType = components["schemas"]["FinanceOut"]["type"];

/** The business costs a person can pick, in the order offered; other takes its own name. The rest stay for old lines. */
export const SPENDING_TYPES: SpendingType[] = ["supply", "rent", "other"];

/** Spending for the family's own use: not a business cost, kept apart from Spent and what is left. */
export const OURS = "owner" as const satisfies SpendingType;

export const TYPE_WORD = {
    store: "finance.types.store",
    pay: "finance.types.pay",
    supply: "finance.types.supply",
    rent: "finance.types.rent",
    utilities: "finance.types.utilities",
    equipment: "finance.types.equipment",
    transport: "finance.types.transport",
    owner: "finance.types.owner",
    other: "finance.types.other",
} as const satisfies Record<OutType, MessageKey>;

export const PLACE_WORD = {
    cash: "finance.cash",
    bank: "finance.bank",
    savings: "finance.savings",
} as const satisfies Record<FinancePlace["kind"], MessageKey>;

/** Where money in comes from. */
export const SOURCES = ["owner", "other"] as const satisfies readonly SpendingType[];

/** A pocket from the address (`?pocket=bank`), else the cash. */
export const pocketKind = (p: string): FinancePlace["kind"] =>
    p === "bank" || p === "savings" ? p : "cash";

/** A place's own name (BCA), else the app's word for it. */
export function usePlaceName() {
    const t = useT();
    return (p: FinancePlace | undefined) => (p ? p.name || t(PLACE_WORD[p.kind]) : "");
}

const isMonth = (m: string) => /^\d{4}-(0[1-9]|1[0-2])$/.test(m);

/** The month in the address (`?month=2026-11`), or this one. */
export function useMonth() {
    const [param, setParam] = useSearchParam("month");
    const thisMonth = localDate().slice(0, 7);
    const month = isMonth(param) && param <= thisMonth ? param : thisMonth;
    return [month, (m: string) => setParam(m === thisMonth ? "" : m)] as const;
}

// A closed day changes the balance too.
const LIVE = { live: ["finance", "day"] } as const;

/** The places and this month. */
export function useFinance() {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/finance",
        { params: { path: { tenant } } },
        { enabled: !!tenant, staleTime: STALE.WARM, meta: LIVE },
    );
}

/** The 12 months up to this one, oldest first, for Insight. */
export function useFinanceMonths() {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/finance/months",
        { params: { path: { tenant } } },
        { enabled: !!tenant, staleTime: STALE.WARM, meta: LIVE },
    );
}

/** A month's lines (this one when left out), newest first. */
export function useFinanceLines(month?: string) {
    const tenant = useSlug();
    // This month is asked without one, so the tab and History share it.
    if (month === localDate().slice(0, 7)) month = undefined;
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/finance/lines",
        { params: { path: { tenant }, query: { month } } },
        { enabled: !!tenant, staleTime: STALE.WARM, meta: LIVE },
    );
}

export function useFinanceEntry(id: string) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/finance/entries/{id}",
        { params: { path: { tenant, id } } },
        { enabled: !!tenant && !!id, staleTime: STALE.WARM },
    );
}

function useRefetchFinance() {
    const queryClient = useQueryClient();
    return () =>
        void queryClient.invalidateQueries({
            predicate: (q) => String(q.queryKey[1] ?? "").startsWith("/tenants/{tenant}/finance"),
        });
}

/** Adds spending, a move or money in, or changes one with `id`. */
export function useSaveEntry(id?: string) {
    const tenant = useSlug();
    const refetch = useRefetchFinance();
    return useApiMutation<unknown, FinanceEntryChange>(
        async (body, headers) => {
            const res = id
                ? await api.PUT("/tenants/{tenant}/finance/entries/{id}", {
                      params: { path: { tenant, id } },
                      body,
                      headers,
                  })
                : await api.POST("/tenants/{tenant}/finance/entries", {
                      params: { path: { tenant } },
                      body,
                      headers,
                  });
            if (res.error) throw res.error;
        },
        { onSuccess: refetch },
    );
}

export function useDeleteEntry(id: string) {
    const tenant = useSlug();
    const refetch = useRefetchFinance();
    return useApiMutation<unknown, object>(
        async (_, headers) => {
            const res = await api.DELETE("/tenants/{tenant}/finance/entries/{id}", {
                params: { path: { tenant, id } },
                headers,
            });
            if (res.error) throw res.error;
        },
        { onSuccess: refetch },
    );
}

export function useFinanceCheck(id: string) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/finance/checks/{id}",
        { params: { path: { tenant, id } } },
        { enabled: !!tenant && !!id, staleTime: STALE.WARM },
    );
}

export function useDeleteCheck(id: string) {
    const tenant = useSlug();
    const refetch = useRefetchFinance();
    return useApiMutation<unknown, object>(
        async (_, headers) => {
            const res = await api.DELETE("/tenants/{tenant}/finance/checks/{id}", {
                params: { path: { tenant, id } },
                headers,
            });
            if (res.error) throw res.error;
        },
        { onSuccess: refetch },
    );
}

/** A balance check: each place's count, and what explains a gap. */
export function useSaveCheck() {
    const tenant = useSlug();
    const refetch = useRefetchFinance();
    return useApiMutation<unknown, FinanceCount[]>(
        async (places, headers) => {
            const res = await api.POST("/tenants/{tenant}/finance/checks", {
                params: { path: { tenant } },
                body: { places },
                headers,
            });
            if (res.error) throw res.error;
        },
        { onSuccess: refetch },
    );
}

/** Renames a pocket; an empty name goes back to the app's word. */
export function useRenamePlace(id: string) {
    const tenant = useSlug();
    const refetch = useRefetchFinance();
    return useApiMutation<unknown, { name: string }>(
        async (body, headers) => {
            const res = await api.PUT("/tenants/{tenant}/finance/places/{id}", {
                params: { path: { tenant, id } },
                body,
                headers,
            });
            if (res.error) throw res.error;
        },
        { onSuccess: refetch },
    );
}

/** Whether a line touched this pocket: a day fills the cash, pay leaves the bank, a move touches both ends. */
export function touches(l: FinanceLine, p: FinancePlace) {
    if (l.kind === "day") return p.kind === "cash";
    if (l.kind === "payout") return p.kind === "bank";
    return l.refId === p.id || l.toId === p.id;
}
