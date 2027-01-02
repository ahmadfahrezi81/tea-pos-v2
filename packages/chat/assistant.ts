import { $api, api, type components } from "@tea-pos/api-client";
import { STALE } from "@tea-pos/api-client/query";
import { showFailure } from "@tea-pos/shell/failed";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { useSlug } from "@tea-pos/shell/tenant";
import { useT } from "@tea-pos/i18n/react";
import { useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import { upload, type OutPhoto } from "./outbox";
import { merge } from "./queries";

// The chat with the Assistant (task 137): its own routes, apart from the channels'.

export type AssistantMessage = components["schemas"]["AssistantMessage"];
export type AssistantCard = components["schemas"]["AssistantCard"];

interface Held {
    items: AssistantMessage[];
    next?: string;
    /** The day's limit is reached: the box is closed until tomorrow. */
    closed: boolean;
    /** The box has a mic. */
    dictation?: boolean;
}

const PAGE = 30;
/** While it works, asked again this often in case the live update was missed. */
const WORKING_MS = 5000;

const keyOf = (tenant: string) => ["assistant-messages", tenant] as const;

export const isWorking = (status: AssistantMessage["status"] | undefined) =>
    status === "queued" || status === "running";

async function readPage(tenant: string, cursor?: string, signal?: AbortSignal) {
    const { data, error } = await api.GET("/tenants/{tenant}/assistant/messages", {
        params: { path: { tenant }, query: { cursor, limit: PAGE } },
        signal,
    });
    if (error) throw error;
    return data;
}

/** The caller's one long chat: the newest page is read again on every change, older ones are kept. */
export function useAssistantChat() {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useQuery<Held>({
        queryKey: keyOf(tenant),
        enabled: !!tenant,
        staleTime: STALE.HOT,
        // Supply: a saved card asks for a price until there is one.
        meta: { live: ["assistant", "assistant_step", "supply"] },
        refetchInterval: (q) =>
            isWorking(q.state.data?.items.at(-1)?.status) ? WORKING_MS : false,
        queryFn: async ({ signal }) => {
            const page = await readPage(tenant, undefined, signal);
            const held = queryClient.getQueryData<Held>(keyOf(tenant));
            const known = new Set(held?.items.map((m) => m.id));
            // Nothing in common with what is held: older pages would leave a hole.
            const joined = page.items.some((m) => known.has(m.id));
            return {
                items: merge(joined ? held!.items : [], page.items),
                next: joined ? held!.next : page.next,
                closed: !!page.closed,
                dictation: !!page.dictation,
            };
        },
    });
}

/** The page before the oldest held, put in front of it. */
export async function loadEarlierAnswers(queryClient: QueryClient, tenant: string) {
    const held = queryClient.getQueryData<Held>(keyOf(tenant));
    if (!held?.next) return;
    const page = await readPage(tenant, held.next);
    queryClient.setQueryData<Held>(
        keyOf(tenant),
        (now) => now && { ...now, items: merge(now.items, page.items), next: page.next },
    );
}

function usePatch() {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return {
        /** Shown at once, before the server's own copy. */
        patch: (id: string, change: (m: AssistantMessage) => AssistantMessage) =>
            queryClient.setQueryData<Held>(
                keyOf(tenant),
                (now) =>
                    now && { ...now, items: now.items.map((m) => (m.id === id ? change(m) : m)) },
            ),
        close: () =>
            queryClient.setQueryData<Held>(keyOf(tenant), (now) => now && { ...now, closed: true }),
        refetch: () => queryClient.invalidateQueries({ queryKey: keyOf(tenant) }),
    };
}

/** Someone picked with an @, or a store from the store button. */
export type Tagged = components["schemas"]["AssistantTag"];

/** A question on its way. */
export interface Asked {
    text: string;
    at: string;
    photos: OutPhoto[];
    tagged: Tagged[];
}

/** A question from the chat, asked again as it was. */
export const askedBefore = (q: AssistantMessage): Omit<Asked, "at"> => ({
    text: q.text ?? "",
    tagged: q.tagged ?? [],
    photos: (q.photos ?? []).map(({ previewUrl, path, previewPath, width, height }) => ({
        local: previewUrl,
        uploaded: { path, previewPath, width, height },
    })),
});

/** Everyone in the business, for an @; read once one is typed. */
export function useEveryone(wanted: boolean) {
    const tenant = useSlug();
    const { data } = $api.useQuery(
        "get",
        "/tenants/{tenant}/uac",
        { params: { path: { tenant } } },
        { enabled: !!tenant && wanted, staleTime: STALE.QUICK, meta: { live: ["access"] } },
    );
    return data?.people ?? [];
}

/** The business's stores, for the store button; only someone with Office access has it. */
export function useAskableStores(wanted: boolean) {
    const tenant = useSlug();
    const { data } = $api.useQuery(
        "get",
        "/tenants/{tenant}/assistant/stores",
        { params: { path: { tenant } } },
        { enabled: !!tenant && wanted, staleTime: STALE.QUICK },
    );
    return data?.stores ?? [];
}

/** One question. `onFailed` gives it back; the day's limit closes the box, without an error. */
export function useAsk(onAsked: (text: string) => void, onFailed: (asked: Asked) => void) {
    const t = useT();
    const tenant = useSlug();
    const { close, refetch } = usePatch();
    return useApiMutation(
        async ({ text, photos, tagged }: Asked, headers) => {
            await Promise.all(photos.map((p) => upload(tenant, p, "assistant_photo")));
            const { data, error } = await api.POST("/tenants/{tenant}/assistant/messages", {
                params: { path: { tenant } },
                body: {
                    text,
                    photos: photos.flatMap((p) => p.uploaded ?? []),
                    tagged: tagged.map((p) => p.id),
                },
                headers,
            });
            if (error) throw error;
            return data;
        },
        {
            onSuccess: async (_, { text, photos }) => {
                onAsked(text);
                await refetch();
                photos.forEach((p) => URL.revokeObjectURL(p.local));
            },
            onError: (error, asked) => {
                onFailed(asked);
                if ((error as { code?: string } | null)?.code === "assistant_daily_limit") close();
                else showFailure(t, error);
            },
        },
    );
}

/** What a tap on a thumb means: the same one again takes it back. */
export const tapped = (now: Rating | undefined, tap: Rating) => (now === tap ? undefined : tap);

/** Thumbs up or down on an answer, shown at once and saved in the order they were tapped. */
export function useSaveRating(
    show: (id: string, rating: Rating | undefined) => void,
    refetch: () => void,
) {
    const t = useT();
    const tenant = useSlug();
    return useApiMutation(
        async ({ turn, rating }: { id: string; turn: string; rating: Rating | undefined }) => {
            const { error } = await api.PUT("/tenants/{tenant}/assistant/turns/{id}/rating", {
                params: { path: { tenant, id: turn } },
                body: { rating: rating ?? "none" },
            });
            if (error) throw error;
        },
        {
            scope: { id: "assistant-rating" },
            onMutate: ({ id, rating }) => show(id, rating),
            onError: (error) => {
                showFailure(t, error);
                refetch();
            },
        },
    );
}

export function useRate() {
    const { patch, refetch } = usePatch();
    return useSaveRating(
        (id, rating) => patch(id, (m) => ({ ...m, rating })),
        () => void refetch(),
    );
}

export type Rating = NonNullable<AssistantMessage["rating"]>;

export type CardEnd = NonNullable<AssistantCard["result"]> | "expired";

/** A card's end, if it has one, and its two buttons. */
export function useCard(id: string, card: AssistantCard, onSaved?: () => void) {
    const t = useT();
    const tenant = useSlug();
    const { patch, refetch } = usePatch();
    // Until the message itself says so: in a thread it is the chat's, not this chat's.
    const [ended, setEnded] = useState<CardEnd>();
    const [late, setLate] = useState(() => Date.now() >= Date.parse(card.expiresAt));
    useEffect(() => {
        const timer = setTimeout(
            () => setLate(true),
            Math.max(0, Date.parse(card.expiresAt) - Date.now()),
        );
        return () => clearTimeout(timer);
    }, [card.expiresAt]);

    const decide = useApiMutation(
        async ({ save }: { save: boolean }) => {
            const params = { params: { path: { tenant, id } } };
            const { data, error } = save
                ? await api.POST("/tenants/{tenant}/assistant/cards/{id}/confirm", params)
                : await api.POST("/tenants/{tenant}/assistant/cards/{id}/cancel", params);
            if (error) throw error;
            return data.result;
        },
        {
            onSuccess: (result, { save }) => {
                setEnded(result);
                patch(id, (m) => ({ ...m, card: m.card && { ...m.card, result } }));
                if (save) onSaved?.();
            },
            onError: (error) => {
                const code = (error as { code?: string } | null)?.code;
                if (code === "preview_expired") setLate(true);
                else if (code === "preview_changed") {
                    setEnded("changed");
                    patch(id, (m) => ({ ...m, card: m.card && { ...m.card, result: "changed" } }));
                } else showFailure(t, error);
                void refetch();
            },
        },
    );
    const end: CardEnd | undefined = card.result ?? ended ?? (late ? "expired" : undefined);
    return { end, decide };
}

/** Says the answers on screen are read, as they show and as the app comes back to the front. */
export function useReadAnswers(newest: string | undefined) {
    const tenant = useSlug();
    useEffect(() => {
        if (!newest) return;
        let said = false;
        const say = () => {
            if (said || document.visibilityState !== "visible") return;
            said = true;
            void api
                .POST("/tenants/{tenant}/assistant/read", {
                    params: { path: { tenant } },
                    body: { at: newest },
                })
                .catch(() => (said = false));
        };
        say();
        document.addEventListener("visibilitychange", say);
        return () => document.removeEventListener("visibilitychange", say);
    }, [tenant, newest]);
}

/** One card, for its own page. */
export function useCardMessage(id: string) {
    const { data } = useAssistantChat();
    return { loading: !data, card: data?.items.find((m) => m.id === id)?.card };
}
