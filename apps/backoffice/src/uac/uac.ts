import type { MessageKey } from "@tea-pos/i18n";
import { $api, api } from "@tea-pos/api-client";
import { STALE } from "@tea-pos/api-client/query";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { useMe } from "@tea-pos/api-client/me";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { useQueryClient } from "@tanstack/react-query";
import type { components } from "@tea-pos/api-client";

export type Person = components["schemas"]["UacPerson"];
export type Change = components["schemas"]["UacPersonChange"];

/** The apps where only the owner makes someone an admin (Go's mayEdit). */
export const OWNER_MAKES_ADMIN = ["backoffice", "chat"] as const;

/** Whether the caller may change this person: an admin, but another admin or the owner only by the owner. */
export function useCanEdit(p: Pick<Person, "id" | "owner" | "access">) {
    const { admin, owner } = useAccess();
    const self = useMe().data?.user.id === p.id;
    const above = p.owner || OWNER_MAKES_ADMIN.some((app) => p.access[app] === "admin");
    return admin && (owner || self || !above);
}

/** The Stores row's line: the picked stores' names, or No stores. */
export const storesSummary = (
    t: (key: MessageKey) => string,
    stores: { id: string; name: string }[],
    ids: string[],
) =>
    stores
        .filter((s) => ids.includes(s.id))
        .map((s) => s.name)
        .join(", ") || t("uac.noStores");

/** Everyone in the tenant; refetched when anyone's access changes. */
export function useUac() {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/uac",
        { params: { path: { tenant } } },
        { enabled: !!tenant, staleTime: STALE.QUICK, meta: { live: ["access"] } },
    );
}

export function useUacPerson(userId: string) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/uac/people/{userId}",
        { params: { path: { tenant, userId } } },
        { enabled: !!tenant, staleTime: STALE.QUICK, meta: { live: ["access"] } },
    );
}

/** Saves a person's levels, stores and status at once, then UAC and /me refetch. */
export function useSetPerson(userId: string) {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useApiMutation<unknown, Change>(
        async (body, headers) => {
            const res = await api.PUT("/tenants/{tenant}/uac/people/{userId}", {
                params: { path: { tenant, userId } },
                body,
                headers,
            });
            if (res.error) throw res.error;
            return res.data;
        },
        {
            onSuccess: () =>
                void queryClient.invalidateQueries({
                    predicate: (q) =>
                        String(q.queryKey[1] ?? "").includes("/uac") || q.queryKey[0] === "me",
                }),
        },
    );
}

/** Changes a person's name and phone, then UAC and /me refetch. */
export function useSetDetails(userId: string) {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useApiMutation<unknown, { fullName: string; phone: string }>(
        async (body, headers) => {
            const res = await api.PUT("/tenants/{tenant}/uac/people/{userId}/details", {
                params: { path: { tenant, userId } },
                body,
                headers,
            });
            if (res.error) throw res.error;
            return res.data;
        },
        {
            onSuccess: () =>
                void queryClient.invalidateQueries({
                    predicate: (q) =>
                        String(q.queryKey[1] ?? "").includes("/uac") || q.queryKey[0] === "me",
                }),
        },
    );
}

/** Turns a person's notifications off in one app, or on again. */
export function useSetPush(userId: string) {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useApiMutation<unknown, { app: Push["app"]; off: boolean }>(
        async ({ app, off }, headers) => {
            const { error } = await api.PUT("/tenants/{tenant}/uac/people/{userId}/push/{app}", {
                params: { path: { tenant, userId, app } },
                body: { off },
                headers,
            });
            if (error) throw error;
        },
        {
            // Awaited, so the switch waits for the new state.
            onSuccess: () =>
                queryClient.invalidateQueries({
                    predicate: (q) =>
                        String(q.queryKey[1] ?? "").includes("/uac") || q.queryKey[0] === "me",
                }),
        },
    );
}

export type Push = NonNullable<components["schemas"]["UacPerson"]["push"]>[number];
export type Session = components["schemas"]["UacSession"];

const sessionsPath = "/tenants/{tenant}/uac/people/{userId}/sessions";

/** Where a person is signed in; admins only. */
export function useUacSessions(userId: string, enabled = true) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        sessionsPath,
        { params: { path: { tenant, userId } } },
        { enabled: !!tenant && enabled, staleTime: STALE.QUICK },
    );
}

const refetchSessions = (queryClient: ReturnType<typeof useQueryClient>) =>
    void queryClient.invalidateQueries({ predicate: (q) => q.queryKey[1] === sessionsPath });

/** Signs a person out of one phone or computer. */
export function useEndSession(userId: string) {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useApiMutation<unknown, { sessionId: string }>(
        async ({ sessionId }) => {
            const res = await api.DELETE(
                "/tenants/{tenant}/uac/people/{userId}/sessions/{sessionId}",
                { params: { path: { tenant, userId, sessionId } } },
            );
            if (res.error) throw res.error;
            return null;
        },
        { onSettled: () => refetchSessions(queryClient) },
    );
}

/** Signs a person out of every app on every phone. */
export function useLogoutPerson(userId: string) {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useApiMutation<unknown, object>(
        async (_, headers) => {
            const res = await api.POST("/tenants/{tenant}/uac/people/{userId}/logout", {
                params: { path: { tenant, userId } },
                headers,
            });
            if (res.error) throw res.error;
            return null;
        },
        { onSuccess: () => refetchSessions(queryClient) },
    );
}

const refetchUac = (queryClient: ReturnType<typeof useQueryClient>) =>
    void queryClient.invalidateQueries({
        predicate: (q) => String(q.queryKey[1] ?? "").includes("/uac"),
    });

/** Who is showing this code on their phone (task 111). */
export function useFindByCode() {
    const tenant = useSlug();
    return useApiMutation<components["schemas"]["JoinPerson"], { code: string }>(
        async (body, headers) => {
            const res = await api.POST("/tenants/{tenant}/uac/people/find", {
                params: { path: { tenant } },
                body,
                headers,
            });
            if (res.error) throw res.error;
            return res.data;
        },
    );
}

/** Lets the person showing this code in, with these levels and stores. */
export function useAddPerson() {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useApiMutation<Person, Change & { code: string }>(
        async (body, headers) => {
            const res = await api.POST("/tenants/{tenant}/uac/people", {
                params: { path: { tenant } },
                body,
                headers,
            });
            if (res.error) throw res.error;
            return res.data;
        },
        {
            onSuccess: (person) => {
                // Their page opens next: drawn at once from this answer (a new person has no bank yet).
                queryClient.setQueryData(
                    $api.queryOptions("get", "/tenants/{tenant}/uac/people/{userId}", {
                        params: { path: { tenant, userId: person.id } },
                    }).queryKey,
                    person,
                );
                refetchUac(queryClient);
            },
        },
    );
}

type Store = { id: string; name: string; status: string };

/** The tenant's stores by type, real ones first: active, demo (`fake`), then closed. */
export function storeGroups<S extends Store>(stores: S[]): { key: MessageKey; stores: S[] }[] {
    const groups: [string, MessageKey][] = [
        ["active", "uac.storesActive"],
        ["fake", "uac.storesFake"],
        ["inactive", "uac.storesInactive"],
    ];
    return groups
        .map(([status, key]) => ({ key, stores: stores.filter((s) => s.status === status) }))
        .filter((g) => g.stores.length > 0);
}

/** Every group chat, and whether this person is in it (their Group chats; task 070). */
export function useUacChatGroups(userId: string) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/uac/people/{userId}/chat-groups",
        { params: { path: { tenant, userId } } },
        { enabled: !!tenant, staleTime: STALE.QUICK, meta: { live: ["access", "chat"] } },
    );
}

/** Sets the group chats a person is in, the whole list. */
export function useSetChatGroups(userId: string) {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useApiMutation<unknown, { groups: string[] }>(
        async (body, headers) => {
            const res = await api.PUT("/tenants/{tenant}/uac/people/{userId}/chat-groups", {
                params: { path: { tenant, userId } },
                body,
                headers,
            });
            if (res.error) throw res.error;
            return res.data;
        },
        {
            onSuccess: () =>
                void queryClient.invalidateQueries({
                    predicate: (q) => {
                        const path = String(q.queryKey[1] ?? "");
                        return path.includes("/chat-groups") || path.includes("/chat/");
                    },
                }),
        },
    );
}

/** Every app a person gets a level in, as UAC lists them (auth.Levels in Go). */
export const APPS = ["seller", "backoffice", "center", "chat"] as const;

export const APP_LABEL = {
    seller: "uac.seller",
    backoffice: "uac.office",
    center: "uac.center",
    chat: "uac.chat",
} as const;
