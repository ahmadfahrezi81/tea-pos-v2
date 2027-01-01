import { api } from "@tea-pos/api-client";
import { useT } from "@tea-pos/i18n/react";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { useSlug } from "@tea-pos/shell/tenant";
import { Drawer, DrawerHandle } from "@tea-pos/ui/Drawer";
import { SheetMenu } from "@tea-pos/ui/Sheet";
import { useQueryClient } from "@tanstack/react-query";
import {
    Forward,
    CheckCheck,
    Copy,
    Link2,
    MessageSquareReply,
    Pencil,
    RotateCw,
    ThumbsDown,
    ThumbsUp,
    Trash2,
    type LucideIcon,
} from "lucide-react";
import { useRef, useState, type PointerEvent as ReactPointerEvent } from "react";

import type { Rating } from "./assistant";
import { copyText } from "./messages";
import { patchMessage, type ChatMessage } from "./queries";
import { useQuickReactions } from "./emoji/QuickRow";

/** How long a finger rests on a message before its menu opens. */
const HOLD_MS = 450;
/** A finger that moves this far is scrolling, not holding. */
const SLOP = 10;
const MAX_TILES = 3;

/**
 * A long press (or a right click) opens a message's menu; the tap that ends a hold does nothing
 * else (a photo under the finger does not open). The phone's own text menu is kept off.
 */
export function useHold(onHold: () => void) {
    const timer = useRef(0);
    const start = useRef<{ x: number; y: number } | null>(null);
    const fired = useRef(false);
    // A finger resting on it: the message sinks a little, so it shows it can be held.
    const [pressing, setPressing] = useState(false);
    const cancel = () => {
        clearTimeout(timer.current);
        start.current = null;
        setPressing(false);
    };
    const fire = () => {
        fired.current = true;
        setPressing(false);
        navigator.vibrate?.(15);
        onHold();
    };
    const handlers = {
        onPointerDown: (e: ReactPointerEvent) => {
            // React passes events up from portals (a photo's full preview, a sheet): a finger
            // there, zooming a photo, never holds the message under it.
            if (e.button !== 0 || !e.currentTarget.contains(e.target as Node)) return;
            fired.current = false;
            start.current = { x: e.clientX, y: e.clientY };
            // A finger on a button in it (Reply, a reaction, a photo) lights that button only,
            // not the whole message (task 080); holding it still opens the menu.
            const control = (e.target as Element).closest("button, a, input, textarea");
            if (!control || !e.currentTarget.contains(control) || control === e.currentTarget)
                setPressing(true);
            timer.current = window.setTimeout(fire, HOLD_MS);
        },
        onPointerMove: (e: ReactPointerEvent) => {
            const s = start.current;
            if (s && Math.hypot(e.clientX - s.x, e.clientY - s.y) > SLOP) cancel();
        },
        onPointerUp: cancel,
        onPointerCancel: cancel,
        onContextMenu: (e: React.MouseEvent) => {
            if (!e.currentTarget.contains(e.target as Node)) return;
            e.preventDefault();
            if (!fired.current) {
                cancel();
                fire();
            }
        },
        onClickCapture: (e: React.MouseEvent) => {
            if (!fired.current) return;
            fired.current = false;
            e.preventDefault();
            e.stopPropagation();
        },
    };
    return { handlers, pressing };
}

/** A menu slides away before what it does runs. */
function useClosing(onClose: () => void) {
    const [open, setOpen] = useState(true);
    const close = (then?: () => void) => {
        setOpen(false);
        setTimeout(() => {
            onClose();
            then?.();
        }, 200);
    };
    return { open, setOpen, close };
}

/** The last says it is already chosen. */
type Tile = [LucideIcon, string, () => void, boolean?];

function Tiles({ tiles }: { tiles: Tile[] }) {
    return (
        <div
            className="grid gap-2"
            style={{ gridTemplateColumns: `repeat(${tiles.length}, minmax(0, 1fr))` }}
        >
            {tiles.map(([Icon, label, act, on]) => (
                <button
                    key={label}
                    onClick={act}
                    className="flex flex-col items-center gap-1.5 rounded-2xl bg-slate-100 px-2 py-3.5 text-[14px] font-medium text-gray-900 active:bg-slate-200"
                >
                    <Icon
                        size={22}
                        className={on ? "text-violet-600" : "text-gray-800"}
                        fill={on ? "currentColor" : "none"}
                    />
                    {label}
                </button>
            ))}
        </div>
    );
}

/** Good answer, Bad answer; the one already chosen is filled, and the same tap takes it back. */
const rateTiles = (
    t: ReturnType<typeof useT>,
    rating: Rating | undefined,
    onRate: (rating: Rating) => void,
    close: (then: () => void) => void,
): Tile[] => [
    [ThumbsUp, t("chat.goodAnswer"), () => close(() => onRate("good")), rating === "good"],
    [ThumbsDown, t("chat.badAnswer"), () => close(() => onRate("bad")), rating === "bad"],
];

/**
 * What a held message offers, as Slack's (task 079): the reactions in a row, three tiles (Reply
 * opens its thread, Forward, Copy), then Seen by, Copy link, Edit and Delete. System's get the same, less those two.
 */
export function MessageMenu({
    m,
    channelId,
    root,
    text,
    canReply,
    canDelete,
    canEdit,
    onReply,
    onEdit,
    onReact,
    onRate,
    onSeen,
    onForward,
    canLink,
    onClose,
}: {
    m: ChatMessage;
    channelId: string;
    /** The thread it is in, for its link. */
    root?: string;
    /** What Copy copies: the message's text, or what System's says. */
    text: string;
    canReply: boolean;
    canDelete: boolean;
    /** Mine, with text, sent less than 15 minutes ago. */
    canEdit: boolean;
    onReply: () => void;
    onEdit: () => void;
    /** Absent where nobody posts. */
    onReact?: (emoji: string) => void;
    /** On the Assistant's answer, for whoever asked: good or bad, big tiles of their own. */
    onRate?: (rating: Rating) => void;
    /** Absent on a thread's reply (the chat's read marks do not reach into its threads) and in Inbox. */
    onSeen?: () => void;
    /** Absent on a deleted message (task 089). */
    onForward?: () => void;
    /** Not in Inbox: its link opens for nobody else. */
    canLink: boolean;
    onClose: () => void;
}) {
    const t = useT();
    const slug = useSlug();
    const queryClient = useQueryClient();
    const { open, setOpen, close } = useClosing(onClose);
    const [confirm, setConfirm] = useState(false);
    // Its + slides the menu away and the picker takes its place.
    const react = useQuickReactions({
        isMine: (e) => !!m.reactions?.find((r) => r.emoji === e)?.mine,
        onPick: (e) => onReact?.(e),
        onHide: () => setOpen(false),
        onDone: onClose,
    });
    const remove = useApiMutation(
        async (_: object, headers) => {
            const { error } = await api.DELETE(
                "/tenants/{tenant}/chat/channels/{id}/messages/{message}",
                { params: { path: { tenant: slug, id: channelId, message: m.id } }, headers },
            );
            if (error) throw error;
        },
        {
            onSuccess: () => {
                // Shown deleted at once, in its chat and its thread; the live update brings everyone else's.
                patchMessage(queryClient, slug, m.id, (x) => ({
                    ...x,
                    deleted: true,
                    body: "",
                    photos: undefined,
                }));
                close();
            },
        },
    );
    const tiles: Tile[] = [];
    if (canReply)
        tiles.push([
            MessageSquareReply,
            t("chat.reply"),
            // In the tap itself: the phone opens its keyboard only for a focus a finger caused.
            () => {
                onReply();
                close();
            },
        ]);
    if (onForward) tiles.push([Forward, t("chat.forward"), () => close(onForward)]);
    if (text)
        tiles.push([Copy, t("chat.copy"), () => close(() => copyText(text, t("chat.copied")))]);
    if (onSeen) tiles.push([CheckCheck, t("chat.seenByTitle"), () => close(onSeen)]);
    // Three tiles at most, as Slack's; the rest become rows.
    const rows: [LucideIcon, string, () => void, boolean?][] = tiles.splice(MAX_TILES);
    // Its address in this app: pasted in a chat, it becomes the message's card (task 108).
    if (canLink)
        rows.push([
            Link2,
            t("chat.copyLink"),
            () => {
                const where = root && root !== m.id ? `/thread/${root}` : "";
                const url = `${location.origin}/${slug}/chats/${channelId}${where}?m=${m.id}`;
                close(() => copyText(url, t("chat.linkCopied")));
            },
        ]);
    if (canEdit)
        rows.push([
            Pencil,
            t("chat.editMessage"),
            () => {
                onEdit();
                close();
            },
        ]);
    if (canDelete) rows.push([Trash2, t("chat.deleteMessage"), () => setConfirm(true), true]);

    return (
        <>
            <Drawer
                open={open}
                onClose={() => close()}
                label={t("chat.message")}
                className="px-4 pt-5 pb-3"
            >
                <DrawerHandle />
                {confirm ? (
                    <div className="chat space-y-4 pt-2">
                        <div>
                            <p className="text-xl font-bold text-gray-900">
                                {t("chat.deleteConfirm")}
                            </p>
                            <p className="mt-1 text-[15px] text-gray-600">{t("chat.deleteSub")}</p>
                        </div>
                        <div className="grid grid-cols-2 gap-2">
                            <button
                                onClick={() => close()}
                                className="rounded-xl bg-slate-100 py-3 font-semibold text-gray-900 active:opacity-70"
                            >
                                {t("common.cancel")}
                            </button>
                            <button
                                disabled={remove.isPending}
                                onClick={() => remove.mutate({})}
                                className="rounded-xl bg-red-600 py-3 font-semibold text-white active:opacity-70 disabled:opacity-50"
                            >
                                {t("chat.delete")}
                            </button>
                        </div>
                    </div>
                ) : (
                    <div className="chat space-y-3 pt-2">
                        {onReact && react.row}
                        <Tiles tiles={tiles} />
                        {onRate && <Tiles tiles={rateTiles(t, m.answer?.rating, onRate, close)} />}
                        {rows.length > 0 && (
                            <SheetMenu
                                rows={rows.map(([icon, label, onClick, danger]) => ({
                                    icon,
                                    label,
                                    onClick,
                                    danger,
                                }))}
                            />
                        )}
                    </div>
                )}
            </Drawer>
            {onReact && react.picker}
        </>
    );
}

/** What a held question or answer of the Assistant's offers, as a message's. */
export function AssistantMenu({
    text,
    rating,
    onRate,
    onClose,
}: {
    text: string;
    rating?: Rating;
    /** Absent on a question. */
    onRate?: (rating: Rating) => void;
    onClose: () => void;
}) {
    const t = useT();
    const { open, close } = useClosing(onClose);
    const tiles: Tile[] = [
        [Copy, t("chat.copy"), () => close(() => copyText(text, t("chat.copied")))],
    ];
    if (onRate) tiles.push(...rateTiles(t, rating, onRate, close));
    return (
        <Drawer
            open={open}
            onClose={() => close()}
            label={t("chat.message")}
            className="px-4 pt-5 pb-3"
        >
            <DrawerHandle />
            <div className="chat pt-2">
                <Tiles tiles={tiles} />
            </div>
        </Drawer>
    );
}

/** A message that did not send: try again, or drop it. */
export function FailedMenu({
    onRetry,
    onDelete,
    onClose,
}: {
    onRetry: () => void;
    onDelete: () => void;
    onClose: () => void;
}) {
    const t = useT();
    const { open, close } = useClosing(onClose);
    return (
        <Drawer
            open={open}
            onClose={() => close()}
            label={t("chat.notSentShort")}
            className="px-4 pt-5 pb-3"
        >
            <DrawerHandle />
            <div className="chat space-y-3 pt-2">
                <p className="text-xl font-bold text-gray-900">{t("chat.notSentShort")}</p>
                <SheetMenu
                    rows={[
                        {
                            icon: RotateCw,
                            label: t("chat.retry"),
                            accent: true,
                            onClick: () => close(onRetry),
                        },
                        {
                            icon: Trash2,
                            label: t("chat.delete"),
                            danger: true,
                            onClick: () => close(onDelete),
                        },
                    ]}
                />
            </div>
        </Drawer>
    );
}
