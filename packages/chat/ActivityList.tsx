import { api, type components } from "@tea-pos/api-client";
import type { MessageKey } from "@tea-pos/i18n";
import { useInfiniteList } from "@tea-pos/api-client/list";
import { STALE } from "@tea-pos/api-client/query";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { useSlug } from "@tea-pos/shell/tenant";
import { Avatar } from "@tea-pos/ui/Avatar";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { ListCard, ListRowSkeleton } from "@tea-pos/ui/ListRow";
import { LoadMore } from "@tea-pos/ui/LoadMore";
import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Bell } from "lucide-react";

import { AiBadge, AssistantFace } from "./AssistantFace";
import { eventText } from "./events";
import { BotBadge, SystemFace, ViaAi } from "./SystemFace";
import { channelName, KIND_ICON, listTime } from "./labels";
import { linkLabel } from "./links";
import { plainText } from "./marks";
import { withEmoji } from "./emoji/Twemoji";

type Activity = components["schemas"]["ChatActivity"];

// Slack's chips: one line, sideways when wider than the phone.
const FILTERS = [
    { value: "all", labelKey: "chat.filterAll" },
    { value: "unread", labelKey: "chat.filterUnread" },
    { value: "mentions", labelKey: "chat.filterMentions" },
    { value: "replies", labelKey: "chat.filterReplies" },
    { value: "reactions", labelKey: "chat.filterReactions" },
    { value: "system", labelKey: "chat.filterSystem" },
] as const satisfies readonly { value: string; labelKey: MessageKey }[];
type Filter = (typeof FILTERS)[number]["value"];

/** How many of Activity's are unread, for the switch: one small ask, refreshed with chat's changes. */
export function useActivityUnread(tenant: string) {
    return useQuery({
        queryKey: ["chat-activity-unread", tenant],
        enabled: !!tenant,
        staleTime: STALE.QUICK,
        meta: { live: ["chat", "chat_read"] },
        queryFn: async ({ signal }) => {
            const { data, error } = await api.GET("/tenants/{tenant}/chat/activity", {
                params: { path: { tenant }, query: { limit: 1 } },
                signal,
            });
            if (error) throw error;
            return data.unread;
        },
    });
}

/**
 * Activity, as Slack's (task 068c): every message from someone else across my channels, newest
 * first, without opening them; a reply to me is marked. A tap opens the channel at that message.
 */
export function ActivityList() {
    const [saved, setFilter] = useSearchParam("filter");
    const filter = FILTERS.find((f) => f.value === saved)?.value ?? "all";
    return (
        <div className="space-y-3">
            <FilterChips value={filter} onChange={setFilter} />
            <Activities filter={filter} />
        </div>
    );
}

function FilterChips({ value, onChange }: { value: Filter; onChange: (v: string) => void }) {
    const t = useT();
    return (
        <div className="-mx-4 flex gap-2 overflow-x-auto px-4 no-scrollbar">
            {FILTERS.map((f) => (
                <button
                    key={f.value}
                    type="button"
                    aria-pressed={f.value === value}
                    onClick={() => onChange(f.value === "all" ? "" : f.value)}
                    className={`shrink-0 rounded-full px-3.5 py-2 text-[15px] font-semibold transition-colors ${
                        f.value === value
                            ? "bg-gray-900 text-white"
                            : "bg-white text-gray-900 active:bg-slate-100"
                    }`}
                >
                    {t(f.labelKey)}
                </button>
            ))}
        </div>
    );
}

function Activities({ filter }: { filter: Filter }) {
    const t = useT();
    const slug = useSlug();
    const list = useInfiniteList<Activity>(
        ["chat-activity", slug, filter],
        async (cursor) => {
            const { data, error } = await api.GET("/tenants/{tenant}/chat/activity", {
                params: {
                    path: { tenant: slug },
                    query: { filter, cursor: cursor || undefined },
                },
            });
            if (error) throw error;
            return { items: data.items ?? [], next: data.next };
        },
        ["chat", "chat_read"],
    );
    if (!list.data)
        return (
            <ListCard>
                {[0, 1, 2].map((i) => (
                    <ListRowSkeleton key={i} withLeading />
                ))}
            </ListCard>
        );
    if (list.data.length === 0)
        return (
            <EmptyState
                title={t(filter === "all" ? "chat.noActivity" : "chat.noActivityFilter")}
                body={filter === "all" ? t("chat.noActivitySub") : undefined}
                icon={Bell}
                className="py-16"
            />
        );
    return (
        <>
            <ListCard>
                {list.data.map((a) => (
                    <ActivityRow key={a.id} a={a} />
                ))}
            </ListCard>
            <LoadMore
                hasMore={!!list.hasNextPage}
                loading={list.isFetchingNextPage}
                onMore={() => void list.fetchNextPage()}
                label={t("chat.earlier")}
            />
        </>
    );
}

function ActivityRow({ a }: { a: Activity }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const navigate = useNavigate();
    const system = !a.authorId && !a.reacted && !a.answer;
    const Icon = KIND_ICON[a.channelKind];
    const where = channelName({ kind: a.channelKind, name: a.channelName }, t);
    const how = a.reacted
        ? "chat.activityReacted"
        : a.mentionsMe
          ? "chat.activityMentioned"
          : a.toMe
            ? "chat.activityReplied"
            : "chat.activityPosted";
    const text = a.deleted
        ? t("chat.deleted")
        : a.event
          ? eventText(a, t, locale)
          : plainText(a.body ?? "") ||
            (a.forward
                ? t("chat.forwardedFrom")
                : a.link
                  ? t(linkLabel(a.link.kind))
                  : t("chat.photo"));
    return (
        // As Slack's: the person with where it came from in the photo's corner; where it was
        // posted; the message at the size it has in its chat.
        <button
            onClick={() =>
                // Each app types its own routes' search; chat is shared by both.
                void navigate({
                    // A thread's reply opens its thread (task 079).
                    to: a.threadRoot
                        ? `/${slug}/chats/${a.channelId}/thread/${a.threadRoot}`
                        : `/${slug}/chats/${a.channelId}`,
                    search: { m: a.id } as never,
                })
            }
            className="group flex w-full items-start gap-3 text-left active:opacity-70"
        >
            <span className="relative mt-3 shrink-0">
                {system ? (
                    <SystemFace size={36} />
                ) : a.answer && !a.reacted ? (
                    <AssistantFace size={36} />
                ) : (
                    <Avatar url={a.avatar} size={36} />
                )}
                <span className="absolute -right-1 -bottom-1 flex size-[18px] items-center justify-center rounded-full bg-white ring-2 ring-white">
                    <Icon size={12} strokeWidth={2.5} className="text-gray-900" />
                </span>
            </span>
            <span className="min-w-0 flex-1 border-b-2 border-slate-100 py-3 group-last:border-b-0">
                <span className="flex items-center gap-2">
                    <span
                        className={`min-w-0 flex-1 truncate text-[14px] leading-5 text-gray-900 ${a.unread ? "font-bold" : "font-semibold"}`}
                    >
                        {system ? (
                            <span className="inline-flex items-center gap-1.5">
                                {t("chat.system")}
                                <BotBadge />
                            </span>
                        ) : a.reacted ? (
                            withEmoji(`${a.reacted.names.join(", ")} ${a.reacted.emojis.join("")}`)
                        ) : a.answer ? (
                            <span className="inline-flex items-center gap-1.5">
                                {t("chat.assistant")}
                                <AiBadge />
                            </span>
                        ) : a.via ? (
                            <span className="inline-flex max-w-full items-center gap-1.5">
                                <span className="truncate">{a.author}</span>
                                <ViaAi />
                            </span>
                        ) : (
                            a.author
                        )}
                    </span>
                    <span className="shrink-0 text-[12px] leading-4 text-gray-600 tabular-nums">
                        {listTime(a.at, locale)}
                    </span>
                    {a.unread && <span className="size-2 shrink-0 rounded-full bg-brand" />}
                </span>
                <span className="flex min-w-0 items-center gap-1 text-[12px] leading-4 text-gray-600">
                    <span className="shrink-0">{t(how)}</span>
                    <Icon size={12} strokeWidth={2.5} className="shrink-0" />
                    <span className="truncate font-medium">{where}</span>
                </span>
                <span className="mt-0.5 flex items-start gap-3">
                    <span className="min-w-0 flex-1 line-clamp-3 text-[15px] leading-5 text-gray-900 whitespace-pre-wrap break-words">
                        {a.body || !a.photos?.length ? withEmoji(text) : t("chat.photo")}
                    </span>
                    {/* A photo shows as itself, small, as the seller's activity log. */}
                    {!a.deleted && !!a.photos?.length && (
                        <img
                            src={a.photos[0]!.previewUrl || undefined}
                            alt=""
                            className="size-11 shrink-0 rounded-lg bg-slate-200 object-cover"
                        />
                    )}
                </span>
            </span>
        </button>
    );
}
