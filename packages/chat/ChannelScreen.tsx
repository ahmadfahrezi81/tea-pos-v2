import { api } from "@tea-pos/api-client";
import { useMe } from "@tea-pos/api-client/me";
import { addDays, formatDate, formatTime, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FooterSlot } from "@tea-pos/shell/FooterSlotContext";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { useSlug } from "@tea-pos/shell/tenant";
import { Avatar } from "@tea-pos/ui/Avatar";
import { Badge } from "@tea-pos/ui/Badge";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { cameraCameBackEmpty, isIPhone, openCamera } from "@tea-pos/ui/permissions";
import { Drawer, DrawerHandle } from "@tea-pos/ui/Drawer";
import { Sheet, SheetChoice } from "@tea-pos/ui/Sheet";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import {
    ArrowDown,
    AtSign,
    Bell,
    Camera,
    CircleAlert,
    Clock,
    Code,
    EllipsisVertical,
    Image as ImageIcon,
    MessagesSquare,
    Plus,
    Smile,
    SendHorizontal,
    X,
} from "lucide-react";
import {
    Fragment,
    useEffect,
    useLayoutEffect,
    useRef,
    useState,
    useSyncExternalStore,
    type ReactNode,
} from "react";

import { askedEmoji, askedName } from "./asking";
import { ChannelHeader } from "./ChannelInfo";
import { DevCard } from "./developer";
import { eventText, weatherRecap, weatherSummary } from "./events";
import { hasScreen, RainCard, ScreenCard } from "./screens";
import { BotBadge, SystemFace, ViaAiBadge } from "./SystemFace";
import { channelName, KIND_ICON, listTime } from "./labels";
import { LinkCard } from "./links";
import { doneTyping, sayTyping, stoppedTyping, typingText, useTyping } from "./typing";
import { forget, retry, send, snapshot, subscribe, type Pending } from "./outbox";
import { FailedMenu, MessageMenu, useHold } from "./menu";
import { ForwardCard, LinkPreview, messageLinkIn } from "./forward";
import ShareSheet from "./ShareSheet";
import { withMentions } from "./mentions";
import { PhotoGrid, Photos } from "./photos";
import { Reactions, toggleReaction } from "./reactions";
import { draftKey, readDraft, saveDraft } from "./draft";
import { Twemoji, withEmoji } from "./emoji/Twemoji";
import { EmojiPicker } from "./emoji/Picker";
import { noteUsed } from "./emoji/used";
import {
    patchMessage,
    useChannel,
    useReplies,
    useSeen,
    useThread,
    type ChatMessage,
} from "./queries";
import {
    goToMessage,
    rememberPlace,
    repaint,
    takeAsked,
    takePlace,
    useChannelScroll,
    useEarlier,
} from "./scroll";

type Member = { id: string; name: string; avatar?: string; readAt?: string };

/** How often, at most, the phone says how far it has read. */
const READ_EVERY_MS = 5000;
/** A message can be edited this long after it is sent (Go's editWindow). */
const EDIT_MS = 15 * 60 * 1000;
const MAX_LENGTH = 4000;

/** A chat's or a thread's address: those screens scroll themselves to where they open. */
const PLACES_ITSELF = /\/chats\/[^/]+(\/thread\/[^/]+)?$/;

/**
 * One channel: messages newest at the bottom, the box to write in (RFC: Chat (v2), screen 2).
 * With `root`, one message's thread (task 079): it, then its replies, the box replying there.
 */
export default function ChannelScreen({ channelId, root }: { channelId: string; root?: string }) {
    // A chat leaves the page scrolled to its newest; the screen back keeps that unless reset
    // (the iPhone painted it black until a scroll). Not for a chat or a thread next: those place
    // themselves, and may already have (the new screen can mount before this one goes).
    useLayoutEffect(
        () => () => {
            const s = document.getElementById("shell-scroll");
            if (s && !PLACES_ITSELF.test(window.location.pathname)) {
                s.scrollTop = 0;
                repaint(s);
            }
        },
        [],
    );
    return (
        <div className="chat">
            <Channel key={root} channelId={channelId} root={root} />
        </div>
    );
}

function Channel({ channelId, root }: { channelId: string; root?: string }) {
    const t = useT();
    const slug = useSlug();
    const meUser = useMe().data?.user;
    const me = meUser?.id ?? "";
    const myName = meUser?.fullName ?? "";
    const locale = useLocale();
    const navigate = useNavigate();
    const channel = useChannel(slug, channelId).data;
    const held = useThread(slug, channelId, !root);
    const replies = useReplies(slug, channelId, root ?? "");
    const thread = root ? replies : held;
    const outbox = useSyncExternalStore(subscribe, snapshot).filter(
        (p) => p.channel === channelId && p.thread === root,
    );
    // A chat the owner cleared: what this phone saved from before it is hidden too, not only what
    // the server sends (task 078: a saved copy survived the clear, even past a restart).
    const cleared = channel?.clearedAt ? Date.parse(channel.clearedAt) : 0;
    const items = (thread.data?.items ?? []).filter((m) => !cleared || Date.parse(m.at) > cleared);

    // Where I had read to when I opened it: the New messages line stays put while I am here.
    const [readAtOpen, setReadAtOpen] = useState<string | null>(null);
    const myRead = channel?.members.find((m) => m.id === me)?.readAt ?? "";
    if (channel && readAtOpen === null) setReadAtOpen(myRead);

    // A message the server has sent back is no longer pending.
    const sent = new Set(items.map((m) => m.clientKey).filter(Boolean));
    useEffect(() => {
        for (const p of outbox) if (sent.has(p.key)) forget(p.key);
    });
    const waiting = outbox.filter((p) => !sent.has(p.key));

    // A thread's replies leave the chat's mark alone; read here, they leave Activity once
    // nothing in the chat itself is unread (a later mark would pass over those).
    const caughtUp = !channel?.lastAt || myRead >= channel.lastAt;
    useMarkRead(slug, channelId, !root || caughtUp ? items.at(-1)?.at : undefined);
    // The thread's own mark, for its replies' Seen by.
    useMarkRead(slug, channelId, root ? items.at(-1)?.at : undefined, root);
    // Their message came: they have stopped typing.
    const newest = items.at(-1);
    useEffect(() => {
        if (newest?.authorId) stoppedTyping(channelId, newest.authorId);
    }, [channelId, newest?.id, newest?.authorId]);
    const queryClient = useQueryClient();
    const [seenOf, setSeenOf] = useState<ChatMessage | null>(null);
    const [forwardOf, setForwardOf] = useState<ChatMessage | null>(null);
    const [person, setPerson] = useState<{
        name: string;
        avatar?: string;
        vip?: boolean;
        system?: boolean;
    } | null>(null);
    const [menuOf, setMenuOf] = useState<ChatMessage | null>(null);
    // The message held down stays lit while its menu is open; one opened from a ⋮ does not (task 080).
    const [heldId, setHeldId] = useState<string | null>(null);
    const [editing, setEditing] = useState<ChatMessage | null>(null);
    // Whether the held message could still be edited when its menu opened (15 minutes).
    const [editable, setEditable] = useState(false);
    const [sentHere, setSentHere] = useState(0);
    // Opened from Activity: at that message, once.
    const [jump] = useSearchParam("m");
    const [jumpTo] = useState(() => takeAsked(channelId) || jump);

    const ready = !!channel && !!thread.data;
    const firstNew = root
        ? undefined
        : items.find(
              // Never opened before: no line, everything is new.
              (m) => m.authorId !== me && !!readAtOpen && m.at > readAtOpen,
          )?.id;
    // Back from one of its threads: where the reader was (task 083).
    const [place] = useState(() => (root ? undefined : takePlace(channelId)));
    const { end, away, fresh, toBottom } = useChannelScroll({
        ids: ready ? [...items.map((m) => m.id), ...waiting.map((p) => p.key)] : [],
        firstNew,
        jumpTo: jumpTo || undefined,
        sent: sentHere,
        place,
    });
    // A message older than the first page: history loads until it is there.
    useEffect(() => {
        if (
            !root &&
            ready &&
            jumpTo &&
            !document.querySelector(`[data-message-id="${CSS.escape(jumpTo)}"]`)
        )
            void goToMessage(queryClient, slug, channelId, jumpTo);
        // eslint-disable-next-line react-hooks/exhaustive-deps -- once, when it opens
    }, [ready]);
    const { top: earlierTop, busy: earlierBusy } = useEarlier(
        queryClient,
        slug,
        channelId,
        items[0]?.id,
        !!thread.data?.next,
    );

    if (root && replies.error)
        return <EmptyState title={t("chat.threadGone")} icon={MessagesSquare} className="py-16" />;
    if (!channel || !thread.data)
        return (
            <div className="space-y-3">
                <Skeleton className="h-14 rounded-2xl w-2/3" />
                <Skeleton className="h-14 rounded-2xl w-1/2 ml-auto" />
                <Skeleton className="h-14 rounded-2xl w-3/4" />
            </div>
        );

    const vips = new Set(channel.members.filter((m) => m.vip).map((m) => m.id));
    const iAmAdmin = !!channel.members.find((m) => m.id === me)?.admin;
    const focusBox = () =>
        // In the tap itself, so the phone opens its keyboard.
        document.querySelector<HTMLTextAreaElement>("[data-chat-box]")?.focus();
    const openThread = (m: ChatMessage) => {
        rememberPlace(channelId);
        void navigate({ to: `/${slug}/chats/${channelId}/thread/${m.id}` });
    };

    return (
        // As WhatsApp: a tap on the messages puts the keyboard away.
        <div
            className="pb-2"
            onPointerDownCapture={(e) => {
                if (!e.currentTarget.contains(e.target as Node)) return;
                typingAtTap = document.activeElement instanceof HTMLTextAreaElement;
            }}
            // A finger dragging the messages down (reading back) puts the keyboard away too.
            onTouchStart={(e) => {
                dragFrom = e.touches[0]?.clientY ?? 0;
            }}
            onTouchMove={(e) => {
                const a = document.activeElement;
                // Not a drag in the box or a sheet (React passes their touches up from portals).
                if (!e.currentTarget.contains(e.target as Node)) return;
                if (
                    a instanceof HTMLTextAreaElement &&
                    (e.touches[0]?.clientY ?? 0) - dragFrom > 12
                )
                    a.blur();
            }}
            onClick={(e) => {
                // React passes clicks up from portals (the box, sheets): only the messages' own count.
                if (!e.currentTarget.contains(e.target as Node)) return;
                const a = document.activeElement;
                if (a instanceof HTMLTextAreaElement) a.blur();
            }}
        >
            {root ? (
                <ThreadHeader channel={channel} />
            ) : (
                <ChannelHeader channel={channel} me={me} />
            )}
            <FloatingDay />
            {thread.data.next && (
                <div
                    ref={earlierTop}
                    className="flex h-10 items-center justify-center text-xs font-medium text-gray-500"
                >
                    {earlierBusy && t("chat.earlier")}
                </div>
            )}
            {items.length === 0 && waiting.length === 0 && (
                <EmptyState
                    title={t("chat.noMessages")}
                    body={t(channel.readOnly ? "chat.noMessagesInbox" : "chat.noMessagesSub")}
                    icon={
                        channel.kind === "personal"
                            ? Bell
                            : channel.kind === "owner"
                              ? Code
                              : MessagesSquare
                    }
                    className="py-16"
                />
            )}
            {items.map((m, i) => (
                <Fragment key={m.id}>
                    {/* A thread shows its first message's day by its name: a line only where its
                        replies cross into another day. */}
                    {(root
                        ? i > 1 && localDate(items[i - 1]!.at) !== localDate(m.at)
                        : i === 0 || localDate(items[i - 1]!.at) !== localDate(m.at)) && (
                        <DayLine at={m.at} />
                    )}
                    {m.id === firstNew && <NewLine />}
                    <Message
                        root={!!root && i === 0}
                        m={m}
                        // In a thread, the first reply always has its own name and photo.
                        grouped={!(root && i === 1) && !hasCard(m) && joins(items[i - 1], m)}
                        myName={myName}
                        mentionsMe={mentions(m, me)}
                        names={channel.members.map((x) => x.name)}
                        onHold={() => {
                            setMenuOf(m);
                            setHeldId(m.id);
                            setEditable(Date.now() - Date.parse(m.at) < EDIT_MS);
                        }}
                        onReact={
                            channel.readOnly
                                ? undefined
                                : (e) =>
                                      void toggleReaction(
                                          queryClient,
                                          slug,
                                          channelId,
                                          m,
                                          e,
                                          myName,
                                          t("chat.notSentShort"),
                                      )
                        }
                        active={heldId === m.id}
                        onThread={root ? undefined : () => openThread(m)}
                        people={channel.members}
                        onPerson={() =>
                            setPerson(
                                m.event
                                    ? { name: t("chat.system"), system: true }
                                    : {
                                          name: m.author ?? "",
                                          avatar: m.avatar,
                                          vip: !!m.authorId && vips.has(m.authorId),
                                      },
                            )
                        }
                        onQuote={(id) => void goToMessage(queryClient, slug, channelId, id)}
                        vip={!!m.authorId && vips.has(m.authorId)}
                    />
                    {root && i === 0 && (
                        <RepliesBar
                            n={items.length - 1 + waiting.length}
                            onReply={channel.readOnly || m.deleted ? undefined : focusBox}
                            onMore={() => {
                                setMenuOf(m);
                                setEditable(Date.now() - Date.parse(m.at) < EDIT_MS);
                            }}
                        />
                    )}
                </Fragment>
            ))}
            {waiting.map((p, i) => {
                // Joined as the sent one will be.
                const prev =
                    i > 0
                        ? { authorId: me, at: waiting[i - 1]!.at }
                        : root && items.length === 1
                          ? undefined
                          : items.at(-1);
                const grouped = joins(prev, { authorId: me, at: p.at });
                return (
                    <Outgoing
                        key={p.key}
                        p={p}
                        slug={slug}
                        grouped={grouped}
                        names={channel.members.map((x) => x.name)}
                        me={{ name: myName, avatar: meUser?.avatarUrl }}
                        vip={vips.has(me)}
                    />
                );
            })}
            <div ref={end} />
            <Composer
                // Each chat keeps its own draft.
                key={draftKey(me, channelId, root)}
                channelId={channelId}
                name={channelName(channel, t)}
                readOnly={channel.readOnly}
                kind={channel.kind}
                members={channel.members}
                thread={root}
                // A deleted first message takes no more replies (Go refuses them).
                closed={root && items[0]?.deleted ? t("chat.threadClosed") : undefined}
                editing={editing}
                onCancelEdit={() => setEditing(null)}
                me={me}
                onSent={() => {
                    setEditing(null);
                    setSentHere((n) => n + 1);
                }}
                down={away ? { fresh, go: toBottom } : undefined}
            />
            {menuOf && (
                <MessageMenu
                    m={menuOf}
                    channelId={channelId}
                    root={root}
                    text={menuOf.event ? eventText(menuOf, t, locale) : menuOf.body}
                    canReply={!channel.readOnly && !menuOf.deleted}
                    canDelete={!menuOf.event && (menuOf.authorId === me || iAmAdmin)}
                    canEdit={
                        !channel.readOnly &&
                        !menuOf.event &&
                        menuOf.authorId === me &&
                        !!menuOf.body &&
                        editable
                    }
                    onEdit={() => {
                        setEditing(menuOf);
                        focusBox();
                    }}
                    onReact={
                        channel.readOnly
                            ? undefined
                            : (e) =>
                                  void toggleReaction(
                                      queryClient,
                                      slug,
                                      channelId,
                                      menuOf,
                                      e,
                                      myName,
                                      t("chat.notSentShort"),
                                  )
                    }
                    // In a thread, Reply is its box; in the chat, it opens the message's thread.
                    onReply={() => (root ? focusBox() : openThread(menuOf))}
                    onSeen={() => setSeenOf(menuOf)}
                    onForward={menuOf.deleted ? undefined : () => setForwardOf(menuOf)}
                    onClose={() => {
                        setMenuOf(null);
                        setHeldId(null);
                    }}
                />
            )}
            {person && <PersonSheet {...person} onClose={() => setPerson(null)} />}
            {forwardOf && (
                <ShareSheet
                    forward={{ channel: channelId, message: forwardOf.id }}
                    open
                    onClose={() => setForwardOf(null)}
                />
            )}
            {seenOf && (
                <SeenBy
                    channel={channelId}
                    message={seenOf}
                    // Everyone but its author, me too: on someone else's message I am one who saw it.
                    // A thread's reply goes by the thread's own marks (task 105).
                    members={channel.members
                        .filter((m) => m.id !== seenOf.authorId)
                        .map((m) =>
                            root && seenOf.id !== items[0]?.id
                                ? { ...m, readAt: replies.data?.reads?.[m.id] }
                                : m,
                        )}
                    me={me}
                    onClose={() => setSeenOf(null)}
                />
            )}
            {!root && <TypingRoom channelId={channelId} />}
        </div>
    );
}

/** As Slack: room under the newest message for "Budi is typing…", so it covers nothing; at the bottom the list stays there. */
function TypingRoom({ channelId }: { channelId: string }) {
    return useTyping(channelId).length > 0 ? <div aria-hidden className="h-8" /> : null;
}

/**
 * A photo tapped, as WhatsApp's: the photo large and the name under it, nothing at the top. Only
 * that and the VIP badge: nothing more about a person is shown in chat. System's says what it
 * does, as Slack's for an app (task 080).
 */
function PersonSheet({
    name,
    avatar,
    vip,
    system,
    onClose,
}: {
    name: string;
    avatar?: string;
    vip?: boolean;
    system?: boolean;
    onClose: () => void;
}) {
    const t = useT();
    const [open, setOpen] = useState(true);
    const close = () => {
        setOpen(false);
        setTimeout(onClose, 200);
    };
    return (
        <Drawer open={open} onClose={close} label={name} className="px-4 pt-5 pb-8">
            <DrawerHandle />
            <div className="chat flex flex-col items-center gap-2 pt-3">
                {system ? <SystemFace size={112} /> : <Avatar url={avatar} size={112} />}
                <p className="mt-1 flex items-center gap-2 text-xl font-bold text-gray-900">
                    {name}
                    {system && <BotBadge />}
                    {vip && (
                        <Badge tone="brand" size="sm">
                            {t("chat.vip")}
                        </Badge>
                    )}
                </p>
            </div>
            {/* What it does: left, under its own label, as Slack's About for an app. */}
            {system && (
                <div className="chat mt-5 rounded-xl bg-slate-100 px-4 py-3">
                    <p className="text-[13px] font-semibold text-gray-600">{t("chat.about")}</p>
                    <p className="mt-1 text-[15px] leading-6 text-gray-900">
                        {t("chat.systemAbout")}
                    </p>
                </div>
            )}
        </Drawer>
    );
}

function dayLabel(at: string, t: ReturnType<typeof useT>, locale: ReturnType<typeof useLocale>) {
    const day = localDate(at);
    const today = localDate();
    if (day === today) return t("chat.today");
    if (day === addDays(today, -1)) return t("chat.yesterday");
    return formatDate(at, locale);
}

function DayLine({ at }: { at: string }) {
    const t = useT();
    const locale = useLocale();
    return (
        <div data-day className="flex justify-center py-2">
            <span className="rounded-full border border-slate-200 bg-white px-3 py-1 text-xs font-medium text-gray-600">
                {dayLabel(at, t, locale)}
            </span>
        </div>
    );
}

/** Whether the box had the keyboard when this tap began: iOS takes the focus away before the click. */
let typingAtTap = false;
/** Where the finger on the messages started. */
let dragFrom = 0;

/**
 * As WhatsApp: while scrolling, the day of the messages at the top floats over them, and fades
 * a moment after the scrolling stops; hidden where that day's own line is already in sight. Only
 * for the person's own scroll: the app's (opening, sending, the keyboard) would leave it over names.
 */
function FloatingDay() {
    const t = useT();
    const locale = useLocale();
    const [at, setAt] = useState("");
    const [shown, setShown] = useState(false);
    useEffect(() => {
        const s = document.getElementById("shell-scroll");
        if (!s) return;
        let timer = 0;
        let byHand = false;
        const hand = () => {
            byHand = true;
            // A tap that scrolls nothing: the app's next scroll is not the person's.
            clearTimeout(timer);
            timer = window.setTimeout(() => {
                setShown(false);
                byHand = false;
            }, 1000);
        };
        const onScroll = () => {
            if (!byHand) return;
            const top = s.getBoundingClientRect().top;
            const lineAtTop = [...s.querySelectorAll("[data-day]")].some((d) => {
                const r = d.getBoundingClientRect();
                return r.bottom > top && r.top < top + 48;
            });
            const first = [...s.querySelectorAll<HTMLElement>("[data-at]")].find(
                (r) => r.getBoundingClientRect().bottom > top + 8,
            );
            setAt(first?.dataset.at ?? "");
            setShown(!!first && !lineAtTop);
            clearTimeout(timer);
            timer = window.setTimeout(() => {
                setShown(false);
                byHand = false;
            }, 1000);
        };
        s.addEventListener("touchstart", hand, { passive: true });
        s.addEventListener("wheel", hand, { passive: true });
        s.addEventListener("scroll", onScroll, { passive: true });
        return () => {
            s.removeEventListener("touchstart", hand);
            s.removeEventListener("wheel", hand);
            s.removeEventListener("scroll", onScroll);
            clearTimeout(timer);
        };
    }, []);
    return (
        <div className="pointer-events-none sticky top-0 z-10 h-0">
            <div
                className={`flex justify-center pt-1 transition-opacity duration-300 ${shown && at ? "opacity-100" : "opacity-0"}`}
            >
                <span className="rounded-full border border-slate-200 bg-white px-3 py-1 text-xs font-medium text-gray-600 shadow-sm">
                    {at && dayLabel(at, t, locale)}
                </span>
            </div>
        </div>
    );
}

/**
 * Under a message with replies, as Slack's: the repliers, how many, and the last one's time, no
 * border, big enough to tap; the whole line opens the thread (task 080).
 */
function ThreadLine({
    sum,
    onOpen,
    system,
}: {
    sum: NonNullable<ChatMessage["thread"]>;
    onOpen: () => void;
    /** System's message: its own lines are System's, so its face leads (task 082). */
    system?: boolean;
}) {
    const t = useT();
    const locale = useLocale();
    return (
        <button
            onClick={(e) => {
                e.stopPropagation();
                onOpen();
            }}
            className="-mx-1 mt-1 flex w-[calc(100%+0.5rem)] items-center gap-2 rounded-lg px-1 py-1 text-left active:bg-slate-100"
        >
            <span className="flex shrink-0 gap-0.5">
                {system && <SystemFace size={26} />}
                {sum.faces.slice(0, system ? 2 : 3).map((f, i) => (
                    <Avatar key={i} url={f.avatar} size={26} />
                ))}
            </span>
            <span className="shrink-0 text-[15px] font-bold text-brand">
                {sum.replies === 1
                    ? t("chat.oneReply")
                    : t("chat.replies").replace("{n}", String(sum.replies))}
            </span>
            <span className="min-w-0 flex-1 truncate text-[14px] text-gray-600">
                {t("chat.lastReply").replace("{time}", listTime(sum.last, locale))}
            </span>
        </button>
    );
}

/**
 * In a thread, under its first message, as Slack's: how many replies between two lines, and ⋮
 * for the message's sheet. None yet: "Reply in thread", which opens the keyboard.
 */
function RepliesBar({
    n,
    onReply,
    onMore,
}: {
    n: number;
    onReply?: () => void;
    onMore: () => void;
}) {
    const t = useT();
    return (
        <div className="mt-3 flex items-center border-y border-slate-200">
            {n > 0 ? (
                <p className="flex-1 py-3 text-[16px] font-semibold text-gray-900">
                    {n === 1 ? t("chat.oneReply") : t("chat.replies").replace("{n}", String(n))}
                </p>
            ) : (
                <button
                    onClick={onReply}
                    disabled={!onReply}
                    className="flex flex-1 items-center gap-2 py-3 text-left text-[16px] font-semibold text-gray-900 active:opacity-60 disabled:text-gray-600"
                >
                    <MessagesSquare size={20} />
                    {t("chat.replyInThread")}
                </button>
            )}
            <button
                onClick={onMore}
                aria-label={t("chat.cardMenu")}
                className="-mr-2 flex size-11 items-center justify-center text-gray-800 active:opacity-60"
            >
                <EllipsisVertical size={20} />
            </button>
        </div>
    );
}

/** A thread's top bar, as Slack's: "Thread", and the chat it is in under it (a tap goes there). */
function ThreadHeader({
    channel,
}: {
    channel: Parameters<typeof channelName>[0] & { id: string; kind: keyof typeof KIND_ICON };
}) {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    const Icon = KIND_ICON[channel.kind];
    return (
        <HeaderTitle onClick={() => void navigate({ to: `/${slug}/chats/${channel.id}` })}>
            <span className="block min-w-0">
                <span className="block text-lg font-bold leading-tight">{t("chat.thread")}</span>
                <span className="flex min-w-0 items-center gap-1 text-xs font-medium tracking-normal text-brand">
                    <Icon size={12} strokeWidth={2.5} className="shrink-0" />
                    <span className="truncate">{channelName(channel, t)}</span>
                </span>
            </span>
        </HeaderTitle>
    );
}

function NewLine() {
    const t = useT();
    return (
        <div className="flex items-center gap-2 py-2 text-xs font-semibold text-brand">
            <span className="h-px flex-1 bg-brand/40" />
            {t("chat.newMessages")}
            <span className="h-px flex-1 bg-brand/40" />
        </div>
    );
}

/**
 * The Slack row (task 079): no bubbles. The photo, then the name and the time on one line, the
 * text under it across the row; what a message carries (photos, a screen, reactions, a thread)
 * sits under the text, full width. Text the size Slack and WhatsApp use on a phone.
 */
const TEXT = "text-[17px] leading-6 text-gray-900 whitespace-pre-wrap break-words";
/** The same person again within this long, the same day: no new name line, as Slack. */
const JOIN_MS = 5 * 60_000;

/** Whether a message names me (or everyone), as the server saved it (task 102): its row is tinted, as Slack's. */
function mentions(m: ChatMessage, me: string) {
    // System's @everyone cards are not tinted: yellow is for a person naming you.
    return !!m.authorId && !!m.mentions?.some((x) => x === me || x === "everyone");
}

/** A message with a card (System's, a shared screen): its name and photo always show (task 080). */
function hasCard(m: ChatMessage) {
    return !!m.event || (!m.deleted && !!m.link && hasScreen(m.link));
}

/** Whether a message joins the one before under its header (same author, day, a few minutes);
 * one written via AI never shares a header, so its badge always shows. */
function joins(
    prev: { authorId?: string; at: string; via?: string } | undefined,
    m: { authorId?: string; at: string; via?: string },
) {
    return (
        !!prev &&
        !prev.via &&
        !m.via &&
        prev.authorId === m.authorId &&
        localDate(prev.at) === localDate(m.at) &&
        Date.parse(m.at) - Date.parse(prev.at) < JOIN_MS
    );
}

/** One row: the photo (or room for it), the name line unless joined, then the message's parts. */
function Row({
    id,
    at,
    grouped,
    face,
    name,
    time,
    tint,
    rising,
    hold,
    onTap,
    big,
    children,
}: {
    id: string;
    at?: string;
    grouped: boolean;
    face: ReactNode;
    name: ReactNode;
    time: ReactNode;
    /** The row's colour: held, its menu open, or mentioning me. */
    tint?: string;
    rising?: boolean;
    hold?: object;
    /** A tap on the row, not on something in it (a photo, a card, a reaction): its thread. */
    onTap?: () => void;
    /** A thread's first message, as Slack's: the photo, name and date on top, then its parts across. */
    big?: boolean;
    children: ReactNode;
}) {
    return (
        <div
            data-message-id={id}
            data-at={at}
            {...hold}
            onClick={(e) => {
                // With the keyboard up, a tap only puts it away (the screen's own handler); a tap in
                // a portal (a photo's full preview, a sheet) is not on the row.
                if (!onTap || typingAtTap || !e.currentTarget.contains(e.target as Node)) return;
                const inner = (e.target as Element).closest("button, a, img, input");
                if (inner && e.currentTarget.contains(inner)) return;
                onTap();
            }}
            className={`-mx-4 flex gap-2.5 px-4 select-none transition-colors duration-200 [-webkit-touch-callout:none] ${grouped ? "py-1" : "py-2"} ${tint ?? ""} ${rising ? "animate-rise-in" : ""}`}
        >
            {big ? (
                <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-3">
                        {face}
                        <div className="min-w-0">
                            <p className="flex min-w-0 items-center gap-1.5 truncate text-[17px] font-bold leading-6 text-gray-900">
                                {name}
                            </p>
                            <p className="text-[13px] text-gray-600">{time}</p>
                        </div>
                    </div>
                    <div className="mt-2.5">{children}</div>
                </div>
            ) : (
                <>
                    <span className="w-9 shrink-0">{!grouped && face}</span>
                    <div className="min-w-0 flex-1">
                        {!grouped && (
                            <p className="flex min-w-0 items-baseline gap-1.5">
                                <span className="flex min-w-0 items-center gap-1.5 truncate text-[16px] font-bold leading-6 text-gray-900">
                                    {name}
                                </span>
                                <span className="shrink-0 text-[12px] text-gray-600">{time}</span>
                            </p>
                        )}
                        {children}
                    </div>
                </>
            )}
        </div>
    );
}

function Message({
    m,
    grouped,
    onHold,
    onReact,
    onQuote,
    names,
    active,
    vip,
    myName,
    mentionsMe,
    onThread,
    root,
    people,
    onPerson,
}: {
    m: ChatMessage;
    grouped: boolean;
    /** Held down: the message's menu. */
    onHold: () => void;
    /** A reaction tapped under it; absent where nobody posts. */
    onReact?: (emoji: string) => void;
    /** The channel's people, for their @mentions; mine is lit. */
    names: string[];
    /** Its quote tapped: to the message it answers. */
    onQuote: (id: string) => void;
    /** Its menu is open: the row stays lit. */
    active: boolean;
    /** A chat admin: the VIP badge beside the name. */
    vip: boolean;
    /** My name, lit yellow where it is mentioned; the row tinted then (task 079). */
    myName: string;
    mentionsMe: boolean;
    /** Its thread line tapped; absent inside the thread itself. */
    onThread?: () => void;
    /** The thread's first message, drawn large. */
    root?: boolean;
    /** The chat's people: photos in who reacted. */
    people: Member[];
    /** A photo tapped: who that is (task 080). */
    onPerson: () => void;
}) {
    const t = useT();
    const locale = useLocale();
    const { handlers: hold, pressing } = useHold(onHold);
    const time = root
        ? t("chat.dayAt")
              .replace("{day}", dayLabel(m.at, t, locale))
              .replace("{time}", formatTime(m.at, locale))
        : formatTime(m.at, locale);
    const size = root ? 44 : 36;
    // Under a thread's first message, the add button shows even with no reactions yet.
    const reactions = (!!m.reactions?.length || (root && onReact)) && (
        <Reactions
            reactions={m.reactions ?? []}
            onToggle={(e) => onReact?.(e)}
            // As Slack: beside reactions already there, and always under a thread's first message.
            canAdd={!!onReact && (!!root || !!m.reactions?.length)}
            people={people}
            myName={myName}
        />
    );
    const tint = pressing || active ? "bg-brand/10" : mentionsMe ? "bg-amber-50" : undefined;
    const threadLine = onThread && m.thread && m.thread.replies > 0 && (
        <ThreadLine sum={m.thread} onOpen={onThread} system={!!m.event} />
    );
    // The app's own message, as anyone's: System with its BOT badge, and the screen it is about
    // under the text, full width (task 079).
    if (m.event) {
        const weather = m.data as
            | { hours?: Parameters<typeof RainCard>[0]["hours"]; date?: string; now?: number }
            | undefined;
        const hours = weather?.hours;
        return (
            <Row
                id={m.id}
                at={m.at}
                grouped={grouped}
                face={
                    <button
                        onClick={onPerson}
                        aria-label={t("chat.system")}
                        className="block rounded-[30%] active:opacity-70"
                    >
                        <SystemFace size={size} />
                    </button>
                }
                name={
                    <>
                        {t("chat.system")}
                        <BotBadge />
                    </>
                }
                time={time}
                tint={tint}
                // A thread's first message is not held: its ⋮ has the menu (task 082).
                hold={root ? {} : hold}
                onTap={onThread}
                big={root}
            >
                <p className={TEXT}>
                    {/* System's @everyone (task 102), lit as a person's mention of everyone. */}
                    {m.mentions?.includes("everyone") && <>{withMentions("@everyone", [])} </>}
                    {eventText(m, t, locale)}
                </p>
                {m.event?.startsWith("dev_") && <DevCard m={m} />}
                {/* Everyone paid: a plain line, its period's card is the thread's first message. */}
                {m.link && hasScreen(m.link) && m.event !== "pay_all_paid" && (
                    <div className="mt-1.5">
                        <ScreenCard link={m.link} />
                    </div>
                )}
                {!!hours?.length && (
                    <div className="mt-1.5">
                        <RainCard
                            hours={hours}
                            now={m.event === "weather_day" ? weather?.now : undefined}
                            summary={
                                m.event === "weather_day" ? weatherSummary(m.data, t) : undefined
                            }
                            // A card of a day that is over: no hours, when it rained.
                            over={m.event === "weather_day" && (weather?.date ?? "") < localDate()}
                            recap={weatherRecap(m.data, t)}
                        />
                    </div>
                )}
                {reactions}
                {threadLine}
            </Row>
        );
    }
    const screen = !m.deleted && !!m.link && hasScreen(m.link);
    const q = m.replyTo;
    return (
        <Row
            id={m.id}
            at={m.at}
            grouped={grouped}
            face={
                <button
                    onClick={onPerson}
                    aria-label={m.author}
                    className="block rounded-[30%] active:opacity-70"
                >
                    <Avatar url={m.avatar} size={size} />
                </button>
            }
            name={
                <>
                    <span className="truncate">{m.author}</span>
                    {vip && (
                        <Badge tone="brand" size="sm">
                            {t("chat.vip")}
                        </Badge>
                    )}
                    {m.via && <ViaAiBadge />}
                </>
            }
            time={time}
            tint={tint}
            hold={m.deleted || root ? {} : hold}
            onTap={m.deleted ? undefined : onThread}
            big={root}
        >
            {/* An older reply's quote (replies are threads now): kept for what was written. */}
            {!m.deleted && q && (
                <button
                    onClick={(e) => {
                        e.stopPropagation();
                        onQuote(q.id);
                    }}
                    className="mt-0.5 mb-1 flex w-full overflow-hidden rounded-md bg-slate-100 text-left text-[14px] leading-5"
                >
                    <span className="w-1 shrink-0 bg-brand" />
                    <span className="min-w-0 flex-1 px-2 py-1">
                        <span className="block truncate font-semibold text-gray-900">
                            {q.author || t("chat.system")}
                        </span>
                        <span className={`line-clamp-2 text-gray-600 ${q.deleted ? "italic" : ""}`}>
                            {q.deleted ? t("chat.deleted") : withEmoji(q.body || t("chat.photo"))}
                        </span>
                    </span>
                </button>
            )}
            {m.deleted ? (
                <p className={`${TEXT} italic text-gray-600`}>{t("chat.deleted")}</p>
            ) : (
                m.body && (
                    <p className={TEXT}>
                        {withMentions(m.body, names, false, myName)}
                        {m.editedAt && (
                            <span className="ml-1 text-[13px] text-gray-600">
                                ({t("chat.edited")})
                            </span>
                        )}
                    </p>
                )
            )}
            {!m.deleted && !!m.photos?.length && (
                <div className="mt-1.5">
                    <Photos photos={m.photos} />
                </div>
            )}
            {screen && (
                <div className="mt-1.5">
                    <ScreenCard link={m.link!} />
                </div>
            )}
            {!m.deleted && m.link && !screen && <LinkCard link={m.link} />}
            {!m.deleted && m.forward && <ForwardCard fw={m.forward} />}
            {!m.deleted && reactions}
            {!m.deleted && threadLine}
        </Row>
    );
}

/** A picked photo's preview: only ever the phone's own blob: address, never text from the page. */
function preview(file: File): { file: File; url: string }[] {
    const url = URL.createObjectURL(file);
    return url.startsWith("blob:") ? [{ file, url }] : [];
}

/**
 * A message on its way, drawn exactly as the sent one will be (task 068d: the swap crumpled
 * it): the same row and bubble, the time inside with a clock, a photo in its own shape from
 * the phone's copy. It rises in as it is added; the server's copy then replaces it unseen.
 */
function Outgoing({
    p,
    slug,
    grouped,
    names,
    me,
    vip,
}: {
    p: Pending;
    slug: string;
    grouped: boolean;
    names: string[];
    /** My name and photo, as the sent one shows them. */
    me: { name: string; avatar?: string };
    vip: boolean;
}) {
    const t = useT();
    const locale = useLocale();
    const queryClient = useQueryClient();
    const [menu, setMenu] = useState(false);
    const failed = p.state === "failed";
    const stamp = (
        <span className="flex items-center gap-0.5">
            {formatTime(p.at, locale)}
            {!failed && <Clock size={12} strokeWidth={2.5} />}
        </span>
    );
    return (
        <Row
            id={p.key}
            grouped={grouped}
            rising
            face={<Avatar url={me.avatar} size={36} />}
            name={
                <>
                    <span className="truncate">{me.name}</span>
                    {vip && (
                        <Badge tone="brand" size="sm">
                            {t("chat.vip")}
                        </Badge>
                    )}
                </>
            }
            time={stamp}
        >
            <div onClick={() => failed && setMenu(true)} className="flex items-start gap-2">
                <div className="min-w-0 flex-1">
                    {p.body && <p className={TEXT}>{withMentions(p.body, names)}</p>}
                    {p.photos.length > 0 && (
                        <div className="mt-1.5">
                            <PhotoGrid
                                photos={p.photos.map((ph) => ({
                                    src: ph.local,
                                    width: 0,
                                    height: 0,
                                }))}
                            />
                        </div>
                    )}
                </div>
                {failed && (
                    <button
                        onClick={() => setMenu(true)}
                        aria-label={t("chat.notSentShort")}
                        className="shrink-0 text-red-600 active:opacity-60"
                    >
                        <CircleAlert size={22} />
                    </button>
                )}
            </div>
            {failed && (
                <span className="text-[12px] font-semibold text-red-600">
                    {t("chat.notSentShort")}
                </span>
            )}
            {menu && (
                <FailedMenu
                    onRetry={() => retry(queryClient, slug, p.key)}
                    onDelete={() => forget(p.key)}
                    onClose={() => setMenu(false)}
                />
            )}
        </Row>
    );
}

/** The white bar at the bottom: the message and send; a note instead where nobody posts. */
/** At most this many photos in one message. */
const MAX_PHOTOS = 4;

function Composer({
    channelId,
    name,
    readOnly,
    kind,
    members,
    thread,
    closed,
    editing,
    onCancelEdit,
    me,
    onSent,
    down,
}: {
    channelId: string;
    name: string;
    readOnly: boolean;
    kind: string;
    members: Member[];
    /** In a thread: its first message; the box replies there (task 079). */
    thread?: string;
    /** Why nobody can write here, in place of the box (a thread whose message was deleted). */
    closed?: string;
    /** My message being edited: its text in the box, "Editing" over it. */
    editing: ChatMessage | null;
    onCancelEdit: () => void;
    me: string;
    onSent: () => void;
    /** Scrolled up: the arrow back to the newest, with how many came meanwhile. */
    down?: { fresh: number; go: () => void };
}) {
    const t = useT();
    const slug = useSlug();
    const queryClient = useQueryClient();
    const draft = draftKey(me, channelId, thread);
    const [text, setText] = useState(() => readDraft(draft));
    // A pasted message link shows as "Name in Chat" in the text, as Slack's, its card above
    // (task 124); sent as the link.
    const [linked, setLinked] = useState<{ url: string; label: string } | null>(null);
    const named = linked && text.includes(linked.label) ? linked : null;
    const withLink = (s: string) => (named ? s.replace(named.label, named.url) : s);
    // A link put back as text (✕): sent as text, never taken out again.
    const [dropped, setDropped] = useState("");
    const [photos, setPhotos] = useState<{ file: File; url: string }[]>([]);
    const box = useRef<HTMLTextAreaElement>(null);
    const lit = useRef<HTMLDivElement>(null);
    const camera = useRef<HTMLInputElement>(null);
    const gallery = useRef<HTMLInputElement>(null);
    const [adding, setAdding] = useState(false);
    const [caret, setCaret] = useState(0);
    // The emoji button's picker, and where its pick goes (the caret when it opened).
    const [picking, setPicking] = useState(false);
    const pickAt = useRef(0);
    // The picker's names, fetched on the first : typed (task 110).
    const [names, setNames] = useState<typeof import("./emoji/names") | null>(null);
    // A message chosen for editing puts its text in the box, once.
    const [shownEdit, setShownEdit] = useState<string | null>(null);
    if ((editing?.id ?? null) !== shownEdit) {
        setShownEdit(editing?.id ?? null);
        // Done editing: what was being typed before comes back.
        setText(editing?.body ?? readDraft(draft));
    }
    // Kept as typed, so leaving the chat or closing the app loses nothing; an edit is not a draft.
    useEffect(() => {
        if (!editing) saveDraft(draft, named ? text.replace(named.label, named.url) : text);
    }, [draft, editing, text, named]);
    // The box grows with its text, up to about five lines: as typed, a kept draft, a link taken out or put back.
    useLayoutEffect(() => {
        const el = box.current;
        if (!el) return;
        el.style.height = "";
        if (el.value) el.style.height = `${Math.min(el.scrollHeight, 128)}px`;
    }, [text]);
    const body = text.trim();
    const pasted = editing ? "" : messageLinkIn(text);
    const ready = editing
        ? body !== "" && body.length <= MAX_LENGTH
        : (body !== "" || photos.length > 0) && withLink(body).length <= MAX_LENGTH;
    const asked = askedName(text.slice(0, caret), [...members.map((x) => x.name), "everyone"]);
    const suggestions: { name: string; avatar?: string }[] =
        asked === undefined
            ? []
            : [
                  ...members.filter((x) => x.id !== me),
                  // Anyone may @everyone (task 102).
                  { name: "everyone", avatar: undefined },
              ]
                  .filter((x) => x.name.toLowerCase().includes(asked.toLowerCase()))
                  .slice(0, 5);
    const colon = askedEmoji(text.slice(0, caret));
    useEffect(() => {
        if (colon !== undefined && !names) void import("./emoji/names").then(setNames);
    }, [colon, names]);
    const emojiFound = colon && names && asked === undefined ? names.matching(colon, 6) : [];
    // Puts `add` at `at`, in place of the `cut` characters before it, and the caret after it.
    const insert = (add: string, at: number, cut = 0) => {
        const next = text.slice(0, at - cut) + add + text.slice(at);
        const to = at - cut + add.length;
        setText(next);
        setCaret(to);
        box.current?.focus();
        requestAnimationFrame(() => box.current?.setSelectionRange(to, to));
    };
    const putEmoji = (e: string, at: number, cut = 0) => {
        noteUsed(e);
        insert(`${e} `, at, cut);
    };
    const mention = (name: string) =>
        insert(`@${name} `, caret, caret - text.slice(0, caret).lastIndexOf("@"));
    // The @ button: an @ where the caret is (a space before it if needed), and the names show.
    const atSign = () => {
        const el = box.current;
        if (!el) return;
        el.focus();
        const at = document.activeElement === el ? caret : text.length;
        const before = text.slice(0, at);
        insert(before === "" || /\s$/.test(before) ? "@" : " @", at);
    };
    // Shown at once; put back, with the reason, if Go refuses (useApiMutation shows it).
    const saveEdit = useApiMutation(
        async ({ m, text: next }: { m: ChatMessage; text: string }, headers) => {
            const undo = patchMessage(queryClient, slug, m.id, (x) => ({
                ...x,
                body: next,
                editedAt: new Date().toISOString(),
            }));
            const { error } = await api.PATCH(
                "/tenants/{tenant}/chat/channels/{id}/messages/{message}",
                {
                    params: { path: { tenant: slug, id: channelId, message: m.id } },
                    body: { body: next },
                    headers,
                },
            );
            if (error) {
                undo();
                throw error;
            }
        },
    );
    // As Slack: the keyboard stays up after sending. In the tap itself, so iOS allows it.
    const typingAtSend = useRef(false);
    const keepKeyboard = () => {
        if (typingAtSend.current) box.current?.focus();
        typingAtSend.current = false;
    };
    const submit = () => {
        if (!ready) return;
        if (editing) {
            if (body !== editing.body) saveEdit.mutate({ m: editing, text: body });
            onSent();
            setText("");
            keepKeyboard();
            return;
        }
        send(
            queryClient,
            slug,
            channelId,
            withLink(body),
            photos.map((p) => p.file),
            thread,
            !!dropped && body.includes(dropped),
        );
        setDropped("");
        onSent();
        photos.forEach((p) => URL.revokeObjectURL(p.url));
        setPhotos([]);
        setText("");
        setLinked(null);
        doneTyping(channelId);
        keepKeyboard();
    };
    const pick = (files: FileList | null) => {
        const chosen = [...(files ?? [])]
            .filter((file) => file.type.startsWith("image/"))
            .slice(0, MAX_PHOTOS - photos.length);
        setPhotos((now) => [...now, ...chosen.flatMap(preview)]);
    };
    return (
        <FooterSlot>
            {/* White as the chat's page (task 079). */}
            <div className="chat relative bg-white [&:has([data-typing])_[data-down]]:mb-12">
                {!thread && <Typing channelId={channelId} members={members} />}
                {/* Names for an @, or emoji for a :, in a card above the bar (owner: not inside it). */}
                <Suggestions
                    rows={[
                        ...suggestions.map((x) => ({
                            key: x.name,
                            icon:
                                x.name === "everyone" ? (
                                    <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-brand/10 text-brand">
                                        <AtSign size={16} />
                                    </span>
                                ) : (
                                    <Avatar url={x.avatar} size={32} />
                                ),
                            label: x.name === "everyone" ? `@${t("chat.everyone")}` : x.name,
                        })),
                        ...emojiFound.map((x) => ({
                            key: x.e,
                            icon: <Twemoji e={x.e} className="size-7" />,
                            label: `:${x.n.find((n) => n.includes(colon!.toLowerCase())) ?? x.n[0]}:`,
                        })),
                    ]}
                    onPick={(key) =>
                        asked !== undefined ? mention(key) : putEmoji(key, caret, colon!.length + 1)
                    }
                />
                {down && (
                    <button
                        data-down
                        onClick={down.go}
                        aria-label={t("chat.latest")}
                        className="absolute right-3 bottom-full mb-3 flex size-11 animate-pop-in items-center justify-center rounded-full bg-white text-gray-800 shadow-md active:opacity-70"
                    >
                        <ArrowDown size={22} />
                        {down.fresh > 0 && (
                            <span className="absolute -top-1.5 -right-1 min-w-5 rounded-full bg-brand px-1.5 text-center text-[11px] font-bold leading-5 text-white">
                                {down.fresh > 99 ? "99+" : down.fresh}
                            </span>
                        )}
                    </button>
                )}
                {/* As Slack's: full width, a grey border along its rounded top only (task 079). */}
                <div className="overflow-hidden rounded-t-2xl border border-b-0 border-slate-300 bg-white px-3 py-2">
                    {readOnly || closed ? (
                        <p className="py-2 text-center text-sm text-gray-600">
                            {closed ??
                                t(
                                    kind === "personal" || kind === "owner"
                                        ? "chat.readOnly"
                                        : kind === "group"
                                          ? "chat.archivedGroup"
                                          : "chat.storeClosed",
                                )}
                        </p>
                    ) : (
                        <>
                            {editing && (
                                <div className="-mx-1 mb-1.5 flex items-stretch overflow-hidden rounded-lg bg-slate-100">
                                    <span className="w-1 shrink-0 bg-brand" />
                                    <span className="min-w-0 flex-1 px-2 py-1 text-[13px] leading-4">
                                        <span className="block truncate font-semibold text-brand">
                                            {t("chat.editing")}
                                        </span>
                                        <span className="line-clamp-1 text-gray-600">
                                            {withEmoji(editing.body)}
                                        </span>
                                    </span>
                                    <button
                                        onPointerDown={(e) => e.preventDefault()}
                                        onClick={() => {
                                            onCancelEdit();
                                            setText("");
                                        }}
                                        aria-label={t("common.close")}
                                        className="px-2.5 text-gray-600 active:opacity-60"
                                    >
                                        <X size={18} />
                                    </button>
                                </div>
                            )}
                            {(named || (pasted && pasted !== dropped)) && (
                                <LinkPreview
                                    link={named?.url ?? pasted}
                                    // Its address becomes who wrote it and where, lit in the text.
                                    onFound={(label) => {
                                        if (named || !text.includes(pasted)) return;
                                        setLinked({ url: pasted, label });
                                        setText(text.replace(pasted, label));
                                    }}
                                    onDrop={() => {
                                        const url = named?.url ?? pasted;
                                        setDropped(url);
                                        setLinked(null);
                                        if (named) setText(text.replace(named.label, url));
                                    }}
                                />
                            )}
                            {photos.length > 0 && (
                                <div className="flex gap-2 pb-2">
                                    {photos.map((p) => (
                                        <span key={p.url} className="relative size-16 shrink-0">
                                            <img
                                                src={p.url}
                                                alt=""
                                                className="size-16 rounded-xl object-cover"
                                            />
                                            <button
                                                onClick={() => {
                                                    URL.revokeObjectURL(p.url);
                                                    setPhotos((now) =>
                                                        now.filter((x) => x.url !== p.url),
                                                    );
                                                }}
                                                aria-label={t("chat.delete")}
                                                className="absolute -right-1.5 -top-1.5 flex size-6 items-center justify-center rounded-full bg-gray-900 text-white"
                                            >
                                                <X size={14} strokeWidth={3} />
                                            </button>
                                        </span>
                                    ))}
                                </div>
                            )}
                            <div>
                                {/* As Slack, on two lines, always (task 068d: changing shape on a tap jumped):
                                    the box, then its tools; the bar only grows with the text. */}
                                {/* The box's own text is see-through; this copy under it draws the
                                    same text with each @name lit (a textarea cannot colour part of
                                    itself). Colour and background only, so every letter keeps its place. */}
                                <div className="relative">
                                    <div
                                        ref={lit}
                                        aria-hidden
                                        className="pointer-events-none absolute inset-0 overflow-hidden whitespace-pre-wrap break-words px-1 py-2.5 text-[16px] leading-5 text-gray-900"
                                    >
                                        {named
                                            ? text.split(named.label).flatMap((part, i) => [
                                                  ...(i
                                                      ? [
                                                            <span
                                                                key={`l${i}`}
                                                                className="text-brand [-webkit-text-stroke:0.7px_currentColor]"
                                                            >
                                                                {named.label}
                                                            </span>,
                                                        ]
                                                      : []),
                                                  <Fragment key={`t${i}`}>
                                                      {withMentions(
                                                          part,
                                                          members.map((x) => x.name),
                                                          true,
                                                      )}
                                                  </Fragment>,
                                              ])
                                            : withMentions(
                                                  text,
                                                  members.map((x) => x.name),
                                                  true,
                                              )}
                                        {"\u200b"}
                                    </div>
                                    <textarea
                                        ref={box}
                                        data-chat-box
                                        rows={1}
                                        value={text}
                                        maxLength={MAX_LENGTH}
                                        onSelect={(e) => setCaret(e.currentTarget.selectionStart)}
                                        onScroll={(e) => {
                                            if (lit.current)
                                                lit.current.scrollTop = e.currentTarget.scrollTop;
                                        }}
                                        onChange={(e) => {
                                            setText(e.target.value);
                                            setCaret(e.target.selectionStart);
                                            if (!thread && e.target.value.trim())
                                                sayTyping(slug, channelId);
                                        }}
                                        placeholder={
                                            thread
                                                ? t("chat.replyBox")
                                                : t("chat.messageTo").replace("{name}", name)
                                        }
                                        className="relative block h-10 max-h-32 w-full resize-none bg-transparent px-1 py-2.5 text-[16px] leading-5 text-transparent caret-gray-900 outline-none placeholder:text-gray-500"
                                    />
                                </div>
                                <input
                                    ref={camera}
                                    type="file"
                                    accept="image/*"
                                    capture="environment"
                                    hidden
                                    onChange={(e) => {
                                        if (!e.target.files?.length) cameraCameBackEmpty();
                                        pick(e.target.files);
                                        e.target.value = "";
                                    }}
                                />
                                <input
                                    ref={gallery}
                                    type="file"
                                    accept="image/*"
                                    multiple
                                    hidden
                                    onChange={(e) => {
                                        pick(e.target.files);
                                        e.target.value = "";
                                    }}
                                />
                                <div className="flex items-center gap-1.5">
                                    <button
                                        onPointerDown={(e) => e.preventDefault()}
                                        // iPhone's own photo menu already offers the camera: one menu, not two.
                                        onClick={() =>
                                            isIPhone() ? gallery.current?.click() : setAdding(true)
                                        }
                                        disabled={photos.length >= MAX_PHOTOS || !!editing}
                                        aria-label={t("chat.add")}
                                        className="flex size-9 shrink-0 items-center justify-center rounded-full bg-slate-100 text-gray-700 disabled:opacity-40 active:opacity-60"
                                    >
                                        <Plus size={20} />
                                    </button>
                                    <button
                                        onPointerDown={(e) => e.preventDefault()}
                                        // iOS moves the focus on mouse down, not pointer down.
                                        onMouseDown={(e) => e.preventDefault()}
                                        onClick={() => {
                                            pickAt.current =
                                                document.activeElement === box.current
                                                    ? caret
                                                    : text.length;
                                            setPicking(true);
                                        }}
                                        aria-label={t("chat.addEmoji")}
                                        className="flex size-9 shrink-0 items-center justify-center rounded-full bg-slate-100 text-gray-700 active:opacity-60"
                                    >
                                        <Smile size={20} />
                                    </button>
                                    <button
                                        onPointerDown={(e) => e.preventDefault()}
                                        onClick={atSign}
                                        aria-label={t("chat.mention")}
                                        className="flex size-9 shrink-0 items-center justify-center rounded-full bg-slate-100 text-gray-700 active:opacity-60"
                                    >
                                        <AtSign size={19} />
                                    </button>
                                    <button
                                        onPointerDown={(e) => {
                                            e.preventDefault();
                                            typingAtSend.current =
                                                document.activeElement === box.current;
                                        }}
                                        onClick={submit}
                                        disabled={!ready}
                                        aria-label={t("chat.send")}
                                        className="ml-auto flex size-9 shrink-0 items-center justify-center rounded-full bg-brand/15 text-brand transition-colors active:opacity-70 disabled:bg-slate-100 disabled:text-gray-400"
                                    >
                                        <SendHorizontal
                                            size={21}
                                            strokeWidth={2.5}
                                            className="translate-x-[1.5px]"
                                        />
                                    </button>
                                </div>
                            </div>
                            <EmojiPicker
                                open={picking}
                                onClose={() => setPicking(false)}
                                onPick={(e) => putEmoji(e, pickAt.current)}
                            />
                            <Sheet
                                open={adding}
                                onClose={() => setAdding(false)}
                                title={t("chat.add")}
                            >
                                <div className="chat space-y-2 pb-2">
                                    {(
                                        [
                                            [camera, Camera, "chat.camera"],
                                            [gallery, ImageIcon, "chat.gallery"],
                                        ] as const
                                    ).map(([input, icon, key]) => (
                                        <SheetChoice
                                            key={key}
                                            icon={icon}
                                            label={t(key)}
                                            onClick={() => {
                                                setAdding(false);
                                                // The camera checks its permission first; the gallery needs none.
                                                if (input === camera) openCamera(input.current);
                                                else input.current?.click();
                                            }}
                                        />
                                    ))}
                                </div>
                            </Sheet>
                        </>
                    )}
                </div>
            </div>
        </FooterSlot>
    );
}

function SeenBy({
    channel,
    message,
    members,
    me,
    onClose,
}: {
    channel: string;
    message: ChatMessage;
    members: Member[];
    me: string;
    onClose: () => void;
}) {
    const t = useT();
    const locale = useLocale();
    // Who comes from the read marks; when, from the first time each mark reached it (task 109).
    const firstAt = new Map(
        useSeen(useSlug(), channel, message.id).data?.seen.map((s) => [s.userId, s.at]),
    );
    const seen = members
        .filter((m) => (m.readAt ?? "") >= message.at)
        .sort((a, b) => (firstAt.get(a.id) ?? "~").localeCompare(firstAt.get(b.id) ?? "~"));
    const notYet = members.filter((m) => (m.readAt ?? "") < message.at);
    const row = (m: Member, at?: string) => (
        <div
            key={m.id}
            className="flex items-center gap-3 py-2.5 border-b border-slate-100 last:border-b-0"
        >
            <Avatar url={m.avatar} size={32} />
            <span className="flex-1 truncate text-[16px] text-gray-900">
                {m.id === me ? t("chat.you") : m.name}
            </span>
            {at && <span className="text-sm text-gray-500">{formatTime(at, locale)}</span>}
        </div>
    );
    return (
        <Sheet open onClose={onClose} title={t("chat.seenByTitle")}>
            <div className="pb-4">
                {members.length === 0 && (
                    <p className="py-4 text-[15px] text-gray-600">{t("chat.seenByNobody")}</p>
                )}
                {seen.map((m) => row(m, firstAt.get(m.id)))}
                {notYet.length > 0 && (
                    <>
                        <p className="pt-4 pb-1 text-xs font-semibold uppercase tracking-wide text-gray-500">
                            {t("chat.notYet")}
                        </p>
                        {notYet.map((m) => row(m))}
                    </>
                )}
            </div>
        </Sheet>
    );
}

/** What the box's @ or : could be, in a card above the bar; a tap keeps the keyboard up. */
function Suggestions({
    rows,
    onPick,
}: {
    /** A name, or an emoji. */
    rows: { key: string; icon: ReactNode; label: string }[];
    onPick: (key: string) => void;
}) {
    if (rows.length === 0) return null;
    return (
        <div className="absolute inset-x-1 bottom-full z-20 mb-1 overflow-hidden rounded-2xl bg-white shadow-lg ring-1 ring-black/5">
            {rows.map((x) => (
                <button
                    key={x.key}
                    onPointerDown={(e) => e.preventDefault()}
                    onClick={() => onPick(x.key)}
                    className="flex w-full items-center gap-3 border-b border-slate-100 px-3 py-2 text-left last:border-b-0 active:bg-slate-100"
                >
                    {x.icon}
                    <span className="truncate text-[15px] text-gray-900">{x.label}</span>
                </button>
            ))}
        </div>
    );
}

/** "Budi is typing…" over the message box, as Slack: photos and grey words; its own component, so a typing event re-renders this line only. */
function Typing({ channelId, members }: { channelId: string; members: Member[] }) {
    const t = useT();
    const who = useTyping(channelId)
        .map((id) => members.find((m) => m.id === id))
        .filter((m): m is Member => !!m);
    if (who.length === 0) return null;
    const text = typingText(t, who);
    return (
        // Over the box; the messages leave room for it (TypingRoom).
        <div
            role="status"
            data-typing
            className="absolute inset-x-0 bottom-full flex animate-fade-in items-center gap-2 bg-slate-100/95 px-4 py-1.5 text-sm text-gray-600"
        >
            <span className="flex shrink-0 -space-x-1.5" aria-hidden>
                {who.slice(0, 3).map((m) => (
                    <span key={m.id} className="rounded-full ring-2 ring-slate-100">
                        <Avatar url={m.avatar} size={20} />
                    </span>
                ))}
            </span>
            <span className="truncate">{text}</span>
        </div>
    );
}

/**
 * Says how far this phone has read (a chat, or with `thread` its replies): at most every few
 * seconds, and once more on leaving.
 */
function useMarkRead(tenant: string, channel: string, newest?: string, thread?: string) {
    const sentUpTo = useRef("");
    const want = useRef("");
    useEffect(() => {
        const flush = () => {
            if (!want.current || want.current <= sentUpTo.current) return;
            sentUpTo.current = want.current;
            void api
                .POST("/tenants/{tenant}/chat/channels/{id}/read", {
                    params: { path: { tenant, id: channel } },
                    body: { at: want.current, thread },
                })
                .catch(() => {});
        };
        const timer = setInterval(() => {
            if (document.visibilityState === "visible") flush();
        }, READ_EVERY_MS);
        return () => {
            clearInterval(timer);
            flush();
        };
    }, [tenant, channel, thread]);
    useEffect(() => {
        if (!newest || document.visibilityState !== "visible") return;
        const first = want.current === "";
        want.current = newest;
        // Opening a channel says so at once; after that, every few seconds.
        if (first && sentUpTo.current === "") {
            sentUpTo.current = newest;
            void api
                .POST("/tenants/{tenant}/chat/channels/{id}/read", {
                    params: { path: { tenant, id: channel } },
                    body: { at: newest, thread },
                })
                .catch(() => {});
        }
    }, [tenant, channel, newest, thread]);
}
