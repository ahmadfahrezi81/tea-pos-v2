import type { MessageKey } from "@tea-pos/i18n";
import { $api, api } from "@tea-pos/api-client";
import { STALE } from "@tea-pos/api-client/query";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { useSlug } from "@tea-pos/shell/tenant";
import { useQueryClient } from "@tanstack/react-query";
import type { components } from "@tea-pos/api-client";

export type Person = components["schemas"]["UacPerson"];
export type Change = components["schemas"]["UacPersonChange"];

/** Requests waiting and everyone in the tenant; refetched when anyone's access changes. */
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

export function useUacRequest(id: string) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/uac/requests/{id}",
        { params: { path: { tenant, id } } },
        { enabled: !!tenant, staleTime: STALE.QUICK, retry: false, meta: { live: ["access"] } },
    );
}

const refetchUac = (queryClient: ReturnType<typeof useQueryClient>) =>
    void queryClient.invalidateQueries({
        predicate: (q) => String(q.queryKey[1] ?? "").includes("/uac"),
    });

/** Lets the person in with these levels and stores; they become a member at once. */
export function useApprove(id: string) {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useApiMutation<unknown, Change>(
        async (body, headers) => {
            const res = await api.POST("/tenants/{tenant}/uac/requests/{id}/approve", {
                params: { path: { tenant, id } },
                body,
                headers,
            });
            if (res.error) throw res.error;
            return res.data;
        },
        { onSuccess: () => refetchUac(queryClient) },
    );
}

/** Turns a request down; `block` also drops the person's later asks. */
export function useReject(id: string) {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useApiMutation<unknown, { block: boolean }>(
        async (body, headers) => {
            const res = await api.POST("/tenants/{tenant}/uac/requests/{id}/reject", {
                params: { path: { tenant, id } },
                body,
                headers,
            });
            if (res.error) throw res.error;
            return null;
        },
        { onSuccess: () => refetchUac(queryClient) },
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

/** Every app and area a person gets a level in, as UAC lists them (auth.Levels in Go). */
export const APPS = ["seller", "backoffice", "center", "chat", "tasks", "finance"] as const;

export const APP_LABEL = {
    seller: "uac.seller",
    backoffice: "uac.office",
    center: "uac.center",
    chat: "uac.chat",
    tasks: "uac.tasks",
    finance: "uac.finance",
} as const;
