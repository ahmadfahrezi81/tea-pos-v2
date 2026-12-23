import { useChatChannels, type ChatChannel } from "@tea-pos/api-client/chat";
import { pushState, type PushState } from "@tea-pos/api-client/push";
import type { Locale } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useTurnPushOn } from "@tea-pos/shell/push";
import { isInstalled, isIPhone, showPermissionHelp } from "@tea-pos/ui/permissions";
import { useSlug, useTenant } from "@tea-pos/shell/tenant";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { Avatar } from "@tea-pos/ui/Avatar";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Segmented, slideFrom, useSwitchFrom } from "@tea-pos/ui/form/Segmented";
import { ListCard, ListRow, ListRowSkeleton } from "@tea-pos/ui/ListRow";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { useNavigate } from "@tanstack/react-router";
import { Bell, ChevronDown, Hash, Lock, MessagesSquare, Plus } from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";

import { ActivityList, useActivityUnread } from "./ActivityList";
import { AiBadge, AssistantFace } from "./AssistantFace";
import { eventText } from "./events";
import { useChatAdmin, useFollow } from "./groups";
import { channelName, KIND_ICON, listTime } from "./labels";
import { useChannel } from "./queries";
import { typingText, useTyping } from "./typing";
import { withEmoji } from "./emoji/Twemoji";

/** The Chats tab: the caller's channels, the newest message first (RFC: Chat (v2), screen 1). */
export default function ChatsScreen() {
    return (
        <div className="chat min-h-full">
            <Chats />
        </div>
    );
}

function Chats() {
    const t = useT();
    const hasChat = !!useTenant()?.tenant.access.chat;
    const [view, setView] = useSearchParam("view");
    const slug = useSlug();
    const activity = useActivityUnread(hasChat ? slug : "").data ?? 0;
    const index = view === "activity" ? 1 : 0;
    const from = useSwitchFrom(index);
    if (!hasChat) return <NoAccess />;
    return (
        <div className="space-y-3">
            <Segmented
                size="lg"
                value={view === "activity" ? "activity" : "messages"}
                onChange={(v) => setView(v === "activity" ? v : "")}
                choices={[
                    { value: "messages", label: t("chat.channels"), icon: Hash },
                    {
                        value: "activity",
                        icon: Bell,
                        label: t("chat.activity"),
                        badge: activity,
                    },
                ]}
            />
            <div key={index} className={slideFrom(from, index)}>
                {index === 1 ? <ActivityList /> : <Channels />}
            </div>
        </div>
    );
}

/**
 * Messages: what only this person sees first (the Assistant, their Notifications once it has a
 * message), then their channels. A chat admin also sees Other channels (RFC screen 1): not
 * theirs, opened to read, followed to be told.
 */
function Channels() {
    const t = useT();
    const slug = useSlug();
    const admin = useChatAdmin();
    const navigate = useNavigate();
    const [showOther, setShowOther] = useState(false);
    const { data } = useChatChannels(slug, true);
    if (!data)
        return (
            <ListCard>
                {[0, 1, 2].map((i) => (
                    <ListRowSkeleton key={i} withLeading />
                ))}
            </ListCard>
        );
    const shown = data.channels.filter((c) => c.kind !== "personal");
    const inbox = data.channels.find((c) => c.kind === "personal" && c.last);
    const personal = !!data.assistant || !!inbox;
    const mine = shown.filter((c) => c.mine);
    // Other channels: stores' first, then groups, by name.
    const other = shown
        .filter((c) => !c.mine)
        .sort(
            (a, b) =>
                a.kind.localeCompare(b.kind) * -1 ||
                channelName(a, t).localeCompare(channelName(b, t)),
        );
    if (shown.length === 0 && !admin && !personal)
        return <EmptyState title={t("chat.noChats")} icon={MessagesSquare} />;
    return (
        <>
            {personal && (
                <section className="mb-4 space-y-1.5">
                    <SectionLabel>{t("chat.onlyMine")}</SectionLabel>
                    <ListCard>
                        {data.assistant && (
                            <PersonalRow
                                to="assistant"
                                face={<AssistantFace size={40} />}
                                name={t("chat.assistant")}
                                badge={<AiBadge />}
                                unread={data.assistant.unread}
                            />
                        )}
                        {inbox && (
                            <PersonalRow
                                to={inbox.id}
                                face={
                                    <span className="flex size-10 items-center justify-center rounded-xl bg-slate-100">
                                        <Bell size={20} className="text-gray-900" />
                                    </span>
                                }
                                name={channelName(inbox, t)}
                                unread={inbox.unread}
                            />
                        )}
                    </ListCard>
                </section>
            )}
            {personal && mine.length > 0 && (
                <div className="mb-1.5">
                    <SectionLabel>{t("chat.channels")}</SectionLabel>
                </div>
            )}
            {mine.length > 0 && (
                <ListCard>
                    {mine.map((c) => (
                        <ChannelRow key={c.id} channel={c} />
                    ))}
                </ListCard>
            )}
            {admin && (
                <button
                    type="button"
                    onClick={() => void navigate({ to: `/${slug}/chats/new-group` })}
                    className="mt-3 flex w-full items-center gap-3 rounded-2xl bg-white px-4 py-3.5 text-left active:opacity-70"
                >
                    <span className="flex size-10 items-center justify-center rounded-xl bg-brand/10 text-brand">
                        <Plus size={20} />
                    </span>
                    <span className="text-[16px] font-medium text-gray-900">
                        {t("chat.newGroup")}
                    </span>
                </button>
            )}
            {other.length > 0 && (
                <section className="mt-4 space-y-1.5">
                    {/* Folded away until asked for: every store is here. */}
                    <button
                        type="button"
                        onClick={() => setShowOther((o) => !o)}
                        className="flex w-full items-center justify-between pr-1 active:opacity-70"
                    >
                        <SectionLabel>
                            {t("chat.otherChannels")} · {other.length}
                        </SectionLabel>
                        <ChevronDown
                            size={18}
                            className={`text-gray-600 transition-transform ${showOther ? "rotate-180" : ""}`}
                        />
                    </button>
                    {showOther && (
                        <ListCard>
                            {other.map((c) => (
                                <ChannelRow key={c.id} channel={c} />
                            ))}
                        </ListCard>
                    )}
                </section>
            )}
            <PushCard />
        </>
    );
}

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

/**
 * Notifications, where chat is (owner): while this phone does not get them, a card under the
 * chats asks once with a tap (phones allow the question only then). No off switch in the app:
 * that is the phone's settings, so nobody turns them off by accident.
 */
function PushCard() {
    const t = useT();
    const [state, setState] = useState<PushState | null>(null);
    const { turnOn, busy } = useTurnPushOn(setState);
    useEffect(() => {
        void pushState().then(setState);
    }, []);
    // An iPhone in Safari: notifications come only once the app is on the Home Screen.
    const iphoneTab = state === "unsupported" && isIPhone() && !isInstalled();
    if (state !== "off" && state !== "blocked" && !iphoneTab) return null;
    return (
        <div className="mt-3 flex items-start gap-3 rounded-2xl bg-white p-4">
            <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-brand/10 text-brand">
                <Bell size={20} />
            </span>
            <span className="min-w-0 flex-1">
                <span className="block text-[15px] font-semibold text-gray-900">
                    {t("chat.pushTitle")}
                </span>
                <span className="block text-sm text-gray-600">
                    {t(
                        iphoneTab
                            ? "chat.pushInstall"
                            : state === "blocked"
                              ? "chat.pushBlocked"
                              : "chat.pushBody",
                    )}
                </span>
                {state === "blocked" && (
                    <button
                        onClick={() => showPermissionHelp("notifications", "blocked")}
                        className="mt-3 rounded-xl bg-brand px-4 py-2 text-sm font-semibold text-white active:opacity-80"
                    >
                        {t("chat.pushHow")}
                    </button>
                )}
                {state === "off" && (
                    <button
                        disabled={busy}
                        onClick={() => void turnOn()}
                        className="mt-3 rounded-xl bg-brand px-4 py-2 text-sm font-semibold text-white active:opacity-80 disabled:opacity-50"
                    >
                        {t("chat.pushTurnOn")}
                    </button>
                )}
            </span>
        </div>
    );
}

/** Something only its person sees: smaller than a channel's row, its name and how much is unread. */
function PersonalRow({
    to,
    face,
    name,
    badge,
    unread,
}: {
    to: string;
    face: ReactNode;
    name: string;
    badge?: ReactNode;
    unread: number;
}) {
    const slug = useSlug();
    const navigate = useNavigate();
    return (
        <ListRow
            leading={face}
            title={
                <span className="flex min-w-0 items-center gap-1.5">
                    <span className={`truncate ${unread > 0 ? "font-semibold" : ""}`}>{name}</span>
                    {badge}
                </span>
            }
            onClick={() => void navigate({ to: `/${slug}/chats/${to}` })}
            trailing={unread > 0 && <Unread n={unread} />}
        />
    );
}

const Unread = ({ n }: { n: number }) => (
    <span className="min-w-6 h-5 px-1.5 rounded-full bg-brand text-white text-xs font-bold leading-5 text-center">
        {n > 99 ? "99+" : n}
    </span>
);

function ChannelRow({ channel: c }: { channel: ChatChannel }) {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    const Icon = KIND_ICON[c.kind];
    const typers = useTyping(c.id);
    const typing = typers.length > 0;
    const locale = useLocale();
    const unread = c.mine && c.unread > 0;
    return (
        <ListRow
            top
            leading={
                <span className="flex size-12 items-center justify-center rounded-xl bg-slate-100">
                    <Icon size={22} className="text-gray-900" />
                </span>
            }
            // As WhatsApp (owner, task 077): the name and the time; the last message and the count;
            // who wrote lately and how many are in it.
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
                            withEmoji(lastLine(c, t, locale))
                        )}
                    </span>
                    <span className="flex h-5 justify-end self-start">
                        {unread && <Unread n={c.unread} />}
                    </span>
                    <span className="flex min-w-0 items-center gap-1.5 pt-0.5 text-sm font-normal text-gray-600">
                        {!!c.faces?.length && (
                            // Side by side with a thin gap, as Slack now (task 078).
                            <span className="flex shrink-0 gap-0.5">
                                {c.faces.map((f, i) => (
                                    <Avatar key={i} url={f.avatar} size={22} />
                                ))}
                            </span>
                        )}
                        <span className="truncate">
                            {[
                                ...(c.archived ? [t("chat.archived")] : []),
                                t(c.members === 1 ? "chat.oneMember" : "chat.memberCount").replace(
                                    "{n}",
                                    String(c.members ?? 0),
                                ),
                            ].join(" · ")}
                        </span>
                    </span>
                    <span />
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
    const text = m.body || (m.forward ? t("chat.forwardedFrom") : `📷 ${t("chat.photo")}`);
    return `${m.mine ? t("chat.you") : m.author}: ${text}`;
}

/** Someone on chat None who reached the address anyway; the tab itself is hidden for them. */
function NoAccess() {
    const t = useT();
    return (
        <EmptyState
            title={t("chat.noAccess")}
            body={t("chat.noAccessSub")}
            icon={Lock}
            className="min-h-full py-24"
        />
    );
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
