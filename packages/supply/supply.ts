import { $api, api, type components } from "@tea-pos/api-client";
import { useInfiniteList } from "@tea-pos/api-client/list";
import { STALE } from "@tea-pos/api-client/query";
import { useApp } from "@tea-pos/shell/AppContext";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { useQuery, useQueryClient } from "@tanstack/react-query";

type Schemas = components["schemas"];
export type SupplyItem = Schemas["SupplyItem"];
export type SupplyItemFields = Schemas["SupplyItemFields"];
export type SupplyEntry = Schemas["SupplyEntry"];
export type SupplyLine = Schemas["SupplyLine"];
export type SupplyReceipt = Schemas["SupplyReceipt"];
export type SupplyRecipe = Schemas["SupplyRecipe"];
export type SupplyRecipeGroup = Schemas["SupplyRecipeGroup"];
export type SupplyRecipeLine = Schemas["SupplyRecipeLine"];
export type SupplyBuy = Schemas["SupplyBuyInputBody"];
export type SupplyBought = Schemas["SupplyBuyOutputBody"];
type SupplyCostBody = Schemas["SupplyCostInputBody"];
type SupplyCostDone = Schemas["SupplyCostDone"];
type SupplyCheck = Schemas["SupplyCheckInputBody"];
type SupplyCounted = Schemas["SupplyCheckOutputBody"];
type SupplyEntryChange = Schemas["UpdateSupplyEntryInputBody"];

/** Days a full battery lasts. */
const FULL = 14;

/** It runs out in under the days Low stock says. */
export const isLow = (i: SupplyItem) => !!i.low && !isBelow(i);

/** More was sold than the app thinks was there: its number is wrong until it is counted. */
export const isBelow = (i: SupplyItem) => i.left !== undefined && i.left < 0;

/** What the app thinks is there, in whole ones, below zero as nothing; none: never counted. */
export const guessOf = (i: SupplyItem) => (i.left === undefined ? null : Math.max(0, i.left));

/** An item as a battery: how full (1 is two weeks in stock) and its colour; none: not known. */
export function levelOf(i: SupplyItem) {
    if (i.daysLeft === undefined || isBelow(i)) return;
    return {
        full: Math.min(1, i.daysLeft / FULL),
        tone: isLow(i) ? "red" : "green",
    } as const;
}

/** Only the Office sees and types what things cost (Go leaves it out for the Tea-Center too). */
export function useSeesPrices() {
    return useApp().id === "backoffice";
}

/** Every item with what is left; a cup sold changes that, and nothing else says so. */
export function useSupply() {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/supply",
        { params: { path: { tenant } } },
        {
            enabled: !!tenant,
            staleTime: STALE.WARM,
            meta: { live: ["supply", "order", "day", "finance"] },
        },
    );
}

export function useSupplyEntry(id: string) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/supply/entries/{id}",
        { params: { path: { tenant, id } } },
        { enabled: !!tenant && !!id, staleTime: STALE.WARM },
    );
}

/** Purchases and counts, newest first: all of a month, or the latest; of one item, or of all. */
export function useSupplyHistory(query: { item?: string; month?: string } = {}) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/supply/history",
        { params: { path: { tenant }, query } },
        { enabled: !!tenant, staleTime: STALE.WARM, meta: { live: ["supply", "finance"] } },
    );
}

/** The purchases that have no price yet. */
export function useNoPrice() {
    const tenant = useSlug();
    return useInfiniteList(
        ["supply-no-price", tenant],
        async (cursor) => {
            const { data, error } = await api.GET("/tenants/{tenant}/supply/entries", {
                params: {
                    path: { tenant },
                    query: { cursor: cursor || undefined, noPrice: true },
                },
            });
            if (error) throw error;
            return data;
        },
        ["supply", "finance"],
    );
}

/** A write that changes Supply, and Finance when there is a cost. */
function useSupplyWrite<TData, TVars extends object>(
    write: (
        tenant: string,
        vars: TVars,
        headers: { "Idempotency-Key": string },
    ) => Promise<{ data?: TData; error?: unknown }>,
    /** Saves nothing: a preview. */
    dry = false,
) {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useApiMutation<TData, TVars>(
        async (vars, headers) => {
            const { data, error } = await write(tenant, vars, headers);
            if (error) throw error;
            return data as TData;
        },
        dry
            ? {}
            : {
                  onSuccess: () =>
                      void queryClient.invalidateQueries({
                          predicate: ({ queryKey: [a, b] }) =>
                              String(a).startsWith("supply-") ||
                              /^\/tenants\/\{tenant\}\/(supply|finance)/.test(String(b ?? "")),
                      }),
              },
    );
}

export function useSaveItem(id?: string) {
    return useSupplyWrite<SupplyItem, SupplyItemFields>((tenant, body, headers) =>
        id
            ? api.PUT("/tenants/{tenant}/supply/items/{id}", {
                  params: { path: { tenant, id } },
                  body,
                  headers,
              })
            : api.POST("/tenants/{tenant}/supply/items", {
                  params: { path: { tenant } },
                  body,
                  headers,
              }),
    );
}

export function useDeleteItem(id: string) {
    return useSupplyWrite<unknown, object>((tenant, _, headers) =>
        api.DELETE("/tenants/{tenant}/supply/items/{id}", {
            params: { path: { tenant, id } },
            headers,
        }),
    );
}

export function useBuy() {
    return useSupplyWrite<SupplyBought, SupplyBuy>((tenant, body, headers) =>
        api.POST("/tenants/{tenant}/supply/entries", {
            params: { path: { tenant } },
            body,
            headers,
        }),
    );
}

export function usePreviewBuy() {
    return useSupplyWrite<SupplyBought, SupplyBuy>(
        (tenant, body) =>
            api.POST("/tenants/{tenant}/supply/entries/preview", {
                params: { path: { tenant } },
                body,
            }),
        true,
    );
}

export function useSaveCost() {
    return useSupplyWrite<SupplyCostDone, SupplyCostBody>((tenant, body, headers) =>
        api.POST("/tenants/{tenant}/supply/costs", { params: { path: { tenant } }, body, headers }),
    );
}

export function usePreviewCost() {
    return useSupplyWrite<SupplyCostDone, SupplyCostBody>(
        (tenant, body) =>
            api.POST("/tenants/{tenant}/supply/costs/preview", {
                params: { path: { tenant } },
                body,
            }),
        true,
    );
}

export function useSaveEntry(id: string) {
    return useSupplyWrite<SupplyEntry, SupplyEntryChange>((tenant, body, headers) =>
        api.PUT("/tenants/{tenant}/supply/entries/{id}", {
            params: { path: { tenant, id } },
            body,
            headers,
        }),
    );
}

export function useDeleteEntry(id: string) {
    return useSupplyWrite<unknown, object>((tenant, _, headers) =>
        api.DELETE("/tenants/{tenant}/supply/entries/{id}", {
            params: { path: { tenant, id } },
            headers,
        }),
    );
}

export function useSaveCheck() {
    return useSupplyWrite<SupplyCounted, SupplyCheck>((tenant, body, headers) =>
        api.POST("/tenants/{tenant}/supply/checks", {
            params: { path: { tenant } },
            body,
            headers,
        }),
    );
}

export function useDeleteCheck(id: string) {
    return useSupplyWrite<unknown, object>((tenant, _, headers) =>
        api.DELETE("/tenants/{tenant}/supply/checks/{id}", {
            params: { path: { tenant, id } },
            headers,
        }),
    );
}

/** What an item's form sends, from the item itself; its drinks have their own page. */
export function fieldsOf(i: SupplyItem): SupplyItemFields {
    const { name, unit, watched, icon } = i;
    return { name, unit, watched, icon };
}

/** A photo to fill in a purchase from; the answer comes by `useReceipt`. */
export function useReadReceipt() {
    const tenant = useSlug();
    return useApiMutation<SupplyReceipt, { photo: string }>(async (body, headers) => {
        const { data, error } = await api.POST("/tenants/{tenant}/supply/receipts", {
            params: { path: { tenant } },
            body,
            headers,
        });
        if (error) throw error;
        return data;
    });
}

/** Asked again only while it is being read, for when the live update does not come. */
const whileReading = (status?: string) => (status === "reading" ? 3_000 : false);

/** What was read on a receipt's photo. */
export function useReceipt(id: string | undefined) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/supply/receipts/{id}",
        { params: { path: { tenant, id: id ?? "" } } },
        {
            enabled: !!tenant && !!id,
            staleTime: STALE.WARM,
            refetchInterval: (q) => whileReading(q.state.data?.status),
            meta: { live: ["supply"] },
        },
    );
}

const recipeQuery = (tenant: string) =>
    $api.queryOptions("get", "/tenants/{tenant}/supply/recipe", { params: { path: { tenant } } });

export function useRecipe() {
    const tenant = useSlug();
    const { admin } = useAccess();
    return useQuery({
        ...recipeQuery(tenant),
        enabled: !!tenant && admin,
        staleTime: STALE.WARM,
        meta: { live: ["supply"] },
    });
}

export function useSaveLow() {
    return useSupplyWrite<Schemas["SupplyLow"], { days: number }>((tenant, body, headers) =>
        api.PUT("/tenants/{tenant}/supply/low", { params: { path: { tenant } }, body, headers }),
    );
}

/** Saves the whole recipe, changed from the one that was seen: anyone else's change in between is refused. */
export function useSaveRecipe() {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    const save = useSupplyWrite<SupplyRecipe, Schemas["UpdateSupplyRecipeInputBody"]>(
        (slug, body, headers) =>
            api.PUT("/tenants/{tenant}/supply/recipe", {
                params: { path: { tenant: slug } },
                body,
                headers,
            }),
    );
    return async (seen: SupplyRecipe, groups: SupplyRecipeGroup[]) => {
        const { queryKey } = recipeQuery(tenant);
        try {
            const saved = await save.mutateAsync({
                seen: seen.updatedAt,
                groups: groups.map((g) => ({
                    title: g.title,
                    lines: g.lines.map(({ what, amount, holds, items }) => ({
                        what,
                        amount,
                        holds,
                        items,
                    })),
                })),
            });
            // At once: the next line is changed from this one.
            queryClient.setQueryData(queryKey, saved);
        } catch (error) {
            void queryClient.invalidateQueries({ queryKey });
            throw error;
        }
    };
}
