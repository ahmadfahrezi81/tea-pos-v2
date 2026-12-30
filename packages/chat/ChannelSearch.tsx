import { api } from "@tea-pos/api-client";
import { useInfiniteList } from "@tea-pos/api-client/list";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { useSearchText } from "@tea-pos/shell/searchParam";
import { useSlug } from "@tea-pos/shell/tenant";
import { Avatar } from "@tea-pos/ui/Avatar";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { ListCard, ListRow, ListRowSkeleton } from "@tea-pos/ui/ListRow";
import { LoadMore } from "@tea-pos/ui/LoadMore";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { useNavigate } from "@tanstack/react-router";
import { Search } from "lucide-react";
import type { ReactNode } from "react";

import { withEmoji } from "./emoji/Twemoji";
import { listTime } from "./labels";
import { plainText } from "./marks";
import { backToMessage } from "./scroll";

/**
 * Search inside one chat (task 099), as WhatsApp: the header is the search box, the matches a
 * list, newest first; a tap opens the chat at that message, lit up.
 */
export default function ChannelSearch({ channelId }: { channelId: string }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const navigate = useNavigate();
    const [text, setText] = useSearchText();
    const q = text.trim();
    const ready = q.length >= 2;
    const hits = useInfiniteList(
        ["chat-search", slug, channelId, q],
        async (cursor) => {
            const { data, error } = await api.GET("/tenants/{tenant}/chat/channels/{id}/search", {
                params: {
                    path: { tenant: slug, id: channelId },
                    query: { q, cursor: cursor || undefined, limit: 30 },
                },
            });
            if (error) throw error;
            return data;
        },
        ["chat"],
        // Typing on: the last matches stay until the new ones come.
        (previous) => previous[0] === "chat-search" && previous[2] === channelId,
        ready,
    );
    const list = ready ? hits.data : undefined;
    return (
        <div className="chat pb-6">
            <HeaderTitle>
                <SearchBox
                    compact
                    autoFocus
                    value={text}
                    onChange={setText}
                    placeholder={t("chat.searchChat")}
                    clearLabel={t("common.close")}
                />
            </HeaderTitle>
            {!ready ? (
                <EmptyState icon={Search} title={t("chat.searchHint")} />
            ) : !list ? (
                <ListCard>
                    {[0, 1, 2].map((i) => (
                        <ListRowSkeleton key={i} withLeading />
                    ))}
                </ListCard>
            ) : list.length === 0 ? (
                <EmptyState icon={Search} title={t("chat.searchNone")} />
            ) : (
                <ListCard>
                    {list.map((m) => (
                        <ListRow
                            key={m.id}
                            top
                            leading={<Avatar url={m.authorAvatar} size={40} />}
                            title={
                                <span className="flex items-baseline justify-between gap-3">
                                    <span className="truncate">{m.authorName}</span>
                                    <span className="shrink-0 text-sm font-normal text-gray-600">
                                        {listTime(m.at, locale)}
                                    </span>
                                </span>
                            }
                            subtitle={
                                <span className="line-clamp-2 text-[15px] text-gray-700">
                                    {lit(plainText(m.body), q)}
                                </span>
                            }
                            // Back to the chat, not a new one on top: one back then reaches the list.
                            onClick={() =>
                                backToMessage(
                                    channelId,
                                    m.id,
                                    () =>
                                        void navigate({
                                            to: `/${slug}/chats/${channelId}`,
                                            search: { m: m.id } as never,
                                        }),
                                )
                            }
                        />
                    ))}
                </ListCard>
            )}
            {ready && (
                <LoadMore
                    hasMore={!!hits.hasNextPage}
                    loading={hits.isFetchingNextPage}
                    onMore={() => void hits.fetchNextPage()}
                    label={t("common.loadMore")}
                />
            )}
        </div>
    );
}

/** The text with each place it holds the words in bold. */
function lit(text: string, q: string): ReactNode {
    const lower = text.toLowerCase();
    const needle = q.toLowerCase();
    const out: ReactNode[] = [];
    let last = 0;
    for (let at = lower.indexOf(needle); at !== -1; at = lower.indexOf(needle, last)) {
        if (at > last) out.push(withEmoji(text.slice(last, at), `t${last}`));
        out.push(
            <b key={at} className="font-bold text-gray-900">
                {withEmoji(text.slice(at, at + needle.length))}
            </b>,
        );
        last = at + needle.length;
    }
    out.push(withEmoji(text.slice(last), `t${last}`));
    return out;
}
