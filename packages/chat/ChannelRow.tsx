import type { ChatChannel } from "@tea-pos/api-client/chat";
import type { Locale } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useSlug } from "@tea-pos/shell/tenant";
import { ListRow } from "@tea-pos/ui/ListRow";
import { useNavigate } from "@tanstack/react-router";

import { ChannelFace } from "./ChannelFace";
import { eventText } from "./events";
import { useFollow } from "./groups";
import { channelName, listTime } from "./labels";
import { plainText } from "./marks";
import { keepMoney } from "./messages";
import { useChannel } from "./queries";
import { typingText, useTyping } from "./typing";
import { withEmoji } from "./emoji/Twemoji";

/** Every row's picture is the same size, so the names line up. */
export const FACE = 44;

/** Follow on an Other channel's row: its badge and pushes from now on. */
function FollowButton({ id }: { id: string }) {
    const t = useT();
    const follow = useFollow(id);
    return (
        <button
            type="button"
            disabled={follow.isPending}
            onClick={(e) => {
                e.stopPropagation();
                follow.mutate({ on: true });
            }}
            className="rounded-full bg-brand/10 px-3 py-0.5 text-[13px] leading-4 font-semibold text-brand active:opacity-70 disabled:opacity-50"
        >
            {t("chat.follow")}
        </button>
    );
}

export const Unread = ({ n }: { n: number }) => (
    <span className="min-w-6 h-5 px-1.5 rounded-full bg-brand text-white text-xs font-bold leading-5 text-center">
        {n > 99 ? "99+" : n}
    </span>
);

export function ChannelRow({ channel: c }: { channel: ChatChannel }) {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    const typers = useTyping(c.id);
    const typing = typers.length > 0;
    const locale = useLocale();
    const unread = c.mine && c.unread > 0;
    return (
        <ListRow
            top
            leading={<ChannelFace kind={c.kind} size={FACE} />}
            // As WhatsApp (owner, task 077): the name and the time; the last message and the count.
            title={
                <span className="grid grid-cols-[1fr_auto] items-center gap-x-3 gap-y-0.5">
                    <span
                        className={`truncate text-gray-900 ${unread ? "font-semibold" : "font-medium"}`}
                    >
                        {channelName(c, t)}
                    </span>
                    <span className="flex h-5 items-center justify-end">
                        {!c.mine ? (
                            <FollowButton id={c.id} />
                        ) : (
                            c.lastAt && (
                                <span
                                    className={`text-xs tabular-nums ${unread ? "font-semibold text-brand" : "font-normal text-gray-600"}`}
                                >
                                    {listTime(c.lastAt, locale)}
                                </span>
                            )
                        )}
                    </span>
                    {/* Two lines, as WhatsApp (task 078). */}
                    <span
                        className={`line-clamp-2 self-start text-sm leading-5 break-words whitespace-normal ${typing ? "font-normal text-brand" : unread ? "font-semibold text-gray-900" : "font-normal text-gray-600"}`}
                    >
                        {typing ? (
                            <TypingWho channelId={c.id} ids={typers} />
                        ) : (
                            withEmoji(keepMoney(lastLine(c, t, locale)))
                        )}
                    </span>
                    <span className="flex h-5 justify-end self-start">
                        {unread && <Unread n={c.unread} />}
                    </span>
                    {c.archived && (
                        <span className="truncate text-sm font-normal text-gray-600">
                            {t("chat.archived")}
                        </span>
                    )}
                </span>
            }
            onClick={() => void navigate({ to: `/${slug}/chats/${c.id}` })}
            trailing={false}
        />
    );
}

/** The last message in one line: "You: …", "Budi: …", System's own words, or Photo. */
function lastLine(c: ChatChannel, t: ReturnType<typeof useT>, locale: Locale): string {
    const m = c.last;
    if (!m) return t("chat.noMessages");
    if (m.deleted) return t("chat.deleted");
    if (m.event) return eventText({ event: m.event, data: m.data, body: m.body ?? "" }, t, locale);
    const text =
        plainText(m.body ?? "") || (m.forward ? t("chat.forwardedFrom") : `📷 ${t("chat.photo")}`);
    return `${m.mine ? t("chat.you") : m.author}: ${text}`;
}

/** Who is typing, by name: the channel's people are fetched only while someone types in it. */
function TypingWho({ channelId, ids }: { channelId: string; ids: string[] }) {
    const t = useT();
    const members = useChannel(useSlug(), channelId).data?.members ?? [];
    return typingText(
        t,
        ids.flatMap((id) => members.filter((m) => m.id === id)),
    );
}
