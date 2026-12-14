import { api } from "@tea-pos/api-client";
import { Avatar } from "@tea-pos/ui/Avatar";
import { Drawer, DrawerHandle } from "@tea-pos/ui/Drawer";
import { Sheet } from "@tea-pos/ui/Sheet";
import { toast } from "@tea-pos/ui/toast";
import type { QueryClient } from "@tanstack/react-query";
import { useT } from "@tea-pos/i18n/react";
import { SmilePlus } from "lucide-react";
import { useState, type ReactNode } from "react";

import { Emoji } from "./emoji/Emoji";
import { EmojiPicker } from "./emoji/Picker";
import { QuickRow } from "./emoji/QuickRow";
import { noteUsed } from "./emoji/used";
import { patchMessage, type ChatMessage } from "./queries";

type Reaction = NonNullable<ChatMessage["reactions"]>[number];

/** Adds my reaction, or takes it back: shown at once, put back if Go refuses. */
export async function toggleReaction(
    queryClient: QueryClient,
    tenant: string,
    channel: string,
    m: ChatMessage,
    emoji: string,
    myName: string,
    failed: string,
) {
    const mine = !!m.reactions?.find((r) => r.emoji === emoji)?.mine;
    const next = (rs: Reaction[] = []): Reaction[] => {
        if (mine)
            return rs
                .map((r) =>
                    r.emoji === emoji
                        ? { ...r, mine: false, names: removeOnce(r.names, myName) }
                        : r,
                )
                .filter((r) => r.names.length > 0);
        return rs.some((r) => r.emoji === emoji)
            ? rs.map((r) =>
                  r.emoji === emoji ? { ...r, mine: true, names: [...r.names, myName] } : r,
              )
            : [...rs, { emoji, mine: true, names: [myName] }];
    };
    if (!mine) noteUsed(emoji);
    const undo = patchMessage(queryClient, tenant, m.id, (x) => ({
        ...x,
        reactions: next(x.reactions ?? undefined),
    }));
    const path = { tenant, id: channel, message: m.id, emoji };
    const { error } = mine
        ? await api.DELETE(
              "/tenants/{tenant}/chat/channels/{id}/messages/{message}/reactions/{emoji}",
              { params: { path } },
          )
        : await api.PUT(
              "/tenants/{tenant}/chat/channels/{id}/messages/{message}/reactions/{emoji}",
              { params: { path } },
          );
    if (error) {
        undo();
        toast(failed, { kind: "error" });
    }
}

function removeOnce(names: string[], name: string) {
    const i = names.indexOf(name);
    return i < 0 ? names.slice(1) : [...names.slice(0, i), ...names.slice(i + 1)];
}

/** One emoji under a message and how many; mine lit. A tap shows who (task 080, as WhatsApp). */
function Chip({ r, onWho }: { r: Reaction; onWho: (emoji: string) => void }) {
    const look = r.mine
        ? "bg-brand/10 text-brand ring-1 ring-brand/30"
        : "bg-slate-100 text-gray-700";
    return (
        <button
            // Inside a row that has its own hold: the chip's touch is the chip's alone.
            onPointerDown={(e) => e.stopPropagation()}
            onContextMenu={(e) => e.stopPropagation()}
            onClick={() => onWho(r.emoji)}
            className={`flex h-8 select-none items-center gap-1 rounded-full px-2.5 text-[16px] leading-none [-webkit-touch-callout:none] active:opacity-70 ${look}`}
        >
            <Emoji e={r.emoji} />
            {r.names.length > 1 && (
                <span className="text-[14px] font-semibold tabular-nums">{r.names.length}</span>
            )}
        </button>
    );
}

/** Under a message: each emoji and how many; a tap opens who reacted, where mine can be taken back. */
export function Reactions({
    reactions,
    onToggle,
    canAdd,
    people = [],
    myName = "",
}: {
    reactions: Reaction[];
    onToggle: (emoji: string) => void;
    /** A thread's first message (task 079): the button to add one, always there, as Slack's. */
    canAdd?: boolean;
    /** The chat's people: their photos in the sheet of who reacted. */
    people?: { name: string; avatar?: string }[];
    myName?: string;
}) {
    const t = useT();
    const [who, setWho] = useState<string | null>(null);
    const [picking, setPicking] = useState(false);
    return (
        <>
            <span className="mt-1.5 mb-0.5 flex flex-wrap gap-1.5">
                {reactions.map((r) => (
                    <Chip key={r.emoji} r={r} onWho={setWho} />
                ))}
                {canAdd && (
                    <button
                        onClick={() => setPicking(true)}
                        aria-label={t("chat.addReaction")}
                        className="flex h-8 items-center rounded-full border border-slate-300 bg-white px-2.5 text-gray-700 active:bg-slate-100"
                    >
                        <SmilePlus size={19} />
                    </button>
                )}
            </span>
            {picking && (
                <ReactionSheet
                    reactions={reactions}
                    onPick={onToggle}
                    onClose={() => setPicking(false)}
                />
            )}
            {who !== null && (
                <WhoReacted
                    reactions={reactions}
                    first={who}
                    people={people}
                    myName={myName}
                    onRemove={(e) => {
                        setWho(null);
                        onToggle(e);
                    }}
                    onClose={() => setWho(null)}
                />
            )}
        </>
    );
}

/**
 * Who reacted, as WhatsApp's: All and each emoji with its count along the top, then each person
 * with their photo, name and emoji. Mine says so, and a tap takes it back.
 */
function WhoReacted({
    reactions,
    first,
    people,
    myName,
    onRemove,
    onClose,
}: {
    reactions: Reaction[];
    first: string;
    people: { name: string; avatar?: string }[];
    myName: string;
    onRemove: (emoji: string) => void;
    onClose: () => void;
}) {
    const t = useT();
    const [only, setOnly] = useState<string>(first);
    const total = reactions.reduce((n, r) => n + r.names.length, 0);
    const rows = reactions
        .filter((r) => !only || r.emoji === only)
        .flatMap((r) =>
            r.names.map((name, i) => ({
                key: `${r.emoji}-${i}`,
                emoji: r.emoji,
                name,
                mine: r.mine && name === myName,
            })),
        );
    const tab = (key: string, label: ReactNode) => (
        <button
            key={key}
            onClick={() => setOnly(key)}
            className={`shrink-0 rounded-full px-3 py-1.5 text-[14px] font-semibold ${only === key ? "bg-brand/15 text-brand" : "bg-slate-100 text-gray-700"}`}
        >
            {label}
        </button>
    );
    return (
        <Sheet open onClose={onClose} title={t("chat.reactions")}>
            <div className="chat pb-4">
                <div className="-mx-1 flex gap-1.5 overflow-x-auto px-1 pb-2">
                    {tab("", `${t("chat.all")} ${total}`)}
                    {reactions.map((r) =>
                        tab(
                            r.emoji,
                            <>
                                <Emoji e={r.emoji} /> {r.names.length}
                            </>,
                        ),
                    )}
                </div>
                {rows.map((x) => (
                    <button
                        key={x.key}
                        disabled={!x.mine}
                        onClick={() => onRemove(x.emoji)}
                        className="flex w-full items-center gap-3 border-b border-slate-100 py-2.5 text-left last:border-b-0 enabled:active:bg-slate-50"
                    >
                        <Avatar url={people.find((p) => p.name === x.name)?.avatar} size={36} />
                        <span className="min-w-0 flex-1">
                            <span className="block truncate text-[16px] text-gray-900">
                                {x.mine ? t("chat.you") : x.name}
                            </span>
                            {x.mine && (
                                <span className="block text-[13px] text-gray-600">
                                    {t("chat.tapToRemove")}
                                </span>
                            )}
                        </span>
                        <Emoji e={x.emoji} className="size-7" />
                    </button>
                ))}
            </div>
        </Sheet>
    );
}

/** The add-reaction button's own sheet, as Slack's: the quick row, and + for every emoji. */
function ReactionSheet({
    reactions,
    onPick,
    onClose,
}: {
    reactions: Reaction[];
    onPick: (emoji: string) => void;
    onClose: () => void;
}) {
    const t = useT();
    const [open, setOpen] = useState(true);
    const [picking, setPicking] = useState(false);
    const close = (then?: () => void) => {
        setOpen(false);
        setTimeout(() => {
            onClose();
            then?.();
        }, 200);
    };
    return (
        <>
            <Drawer
                open={open}
                onClose={() => close()}
                label={t("chat.addReaction")}
                className="px-4 pt-5 pb-4"
            >
                <DrawerHandle />
                <div className="pt-2">
                    <QuickRow
                        isMine={(e) => !!reactions.find((r) => r.emoji === e)?.mine}
                        onPick={(e) => close(() => onPick(e))}
                        onMore={() => {
                            setOpen(false);
                            setPicking(true);
                        }}
                    />
                </div>
            </Drawer>
            <EmojiPicker
                open={picking}
                onClose={() => {
                    setPicking(false);
                    setTimeout(onClose, 200);
                }}
                onPick={onPick}
            />
        </>
    );
}
