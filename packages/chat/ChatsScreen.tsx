import { useChatChannels } from "@tea-pos/api-client/chat";
import { pushState, type PushState } from "@tea-pos/api-client/push";
import { useT } from "@tea-pos/i18n/react";
import { useTurnPushOn } from "@tea-pos/shell/push";
import { isInstalled, isIPhone, showPermissionHelp } from "@tea-pos/ui/permissions";
import { useSlug, useTenant } from "@tea-pos/shell/tenant";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Segmented, slideFrom, useSwitchFrom } from "@tea-pos/ui/form/Segmented";
import { ListCard, ListRow, ListRowSkeleton } from "@tea-pos/ui/ListRow";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { useNavigate } from "@tanstack/react-router";
import { Bell, Hash, MessagesSquare } from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";

import { ActivityList, useActivityUnread } from "./ActivityList";
import { AiBadge, AssistantFace } from "./AssistantFace";
import { ChannelFace } from "./ChannelFace";
import { channelName } from "./labels";
import { ChannelRow, FACE, Unread } from "./ChannelRow";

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
    // Without a chat level: the Assistant and their Inbox, nothing to switch to (task 148).
    if (!hasChat) return <Channels />;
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
 * Messages: what only this person sees first (the Assistant, their Inbox), then their channels. The
 * ones that aren't theirs are in the Office's Settings (task 155), and so are archived groups (task 181).
 */
function Channels() {
    const t = useT();
    const slug = useSlug();
    const { data } = useChatChannels(slug, true);
    if (!data)
        return (
            <ListCard>
                {[0, 1, 2].map((i) => (
                    <ListRowSkeleton key={i} withLeading />
                ))}
            </ListCard>
        );
    const inbox = data.channels.find((c) => c.kind === "personal");
    const personal = !!data.assistant || !!inbox;
    const mine = data.channels.filter((c) => c.mine && !c.archived && c.kind !== "personal");
    if (mine.length === 0 && !personal)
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
                                face={<AssistantFace size={FACE} />}
                                name={t("chat.assistant")}
                                badge={<AiBadge />}
                                unread={data.assistant.unread}
                            />
                        )}
                        {inbox && (
                            <PersonalRow
                                to={inbox.id}
                                face={<ChannelFace kind="personal" size={FACE} />}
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
            <PushCard />
        </>
    );
}

/**
 * Notifications, where chat is (owner): while this phone does not get them, a card under the
 * chats asks once with a tap (phones allow the question only then). No off switch in the app:
 * that is the phone's settings, so nobody turns them off by accident.
 */
function PushCard() {
    const t = useT();
    const offByManager = !!useTenant()?.tenant.pushOff;
    const [state, setState] = useState<PushState | null>(null);
    const { turnOn, busy } = useTurnPushOn(setState);
    useEffect(() => {
        void pushState().then(setState);
    }, []);
    // An iPhone in Safari: notifications come only once the app is on the Home Screen.
    const iphoneTab = state === "unsupported" && isIPhone() && !isInstalled();
    if (offByManager || (state !== "off" && state !== "blocked" && !iphoneTab)) return null;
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

/** Something only its person sees: one line, its name and how much is unread. */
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
