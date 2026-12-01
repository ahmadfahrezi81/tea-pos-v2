import { api } from "@tea-pos/api-client";
import { Drawer, DrawerHandle } from "@tea-pos/ui/Drawer";
import { Sheet } from "@tea-pos/ui/Sheet";
import { toast } from "@tea-pos/ui/toast";
import type { QueryClient } from "@tanstack/react-query";
import { useT } from "@tea-pos/i18n/react";
import { SmilePlus } from "lucide-react";
import { useState } from "react";

import { EMOJI } from "./labels";
import { useHold } from "./menu";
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
    const undo = patchMessage(queryClient, tenant, m.id, (x) => ({
        ...x,
        reactions: next(x.reactions ?? undefined),
    }));
    const path = { tenant, id: channel, message: m.id, emoji: emoji as (typeof EMOJI)[number] };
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

/** One emoji under a bubble: a tap adds or takes back mine; held, who used it. */
function Chip({
    r,
    onToggle,
    onWho,
}: {
    r: Reaction;
    onToggle: (emoji: string) => void;
    onWho: (r: Reaction) => void;
}) {
    const { handlers } = useHold(() => onWho(r));
    // Inside a bubble that has its own hold: the chip's touch is the chip's alone.
    const own = {
        ...handlers,
        onPointerDown: (e: React.PointerEvent) => {
            e.stopPropagation();
            handlers.onPointerDown(e);
        },
        onContextMenu: (e: React.MouseEvent) => {
            e.stopPropagation();
            handlers.onContextMenu(e);
        },
    };
    const look = r.mine
        ? "bg-brand/10 text-brand ring-1 ring-brand/30"
        : "bg-slate-100 text-gray-700";
    return (
        <button
            {...own}
            onClick={() => onToggle(r.emoji)}
            className={`flex h-6 select-none items-center gap-1 rounded-full px-2 text-[13px] leading-none [-webkit-touch-callout:none] active:opacity-70 ${look}`}
        >
            <span>{r.emoji}</span>
            {r.names.length > 1 && (
                <span className="font-semibold tabular-nums">{r.names.length}</span>
            )}
        </button>
    );
}

/** Inside a bubble, under its text: each emoji and how many; mine lit; a tap adds or takes back mine. */
export function Reactions({
    reactions,
    onToggle,
    canAdd,
}: {
    reactions: Reaction[];
    onToggle: (emoji: string) => void;
    /** A thread's first message (task 079): the button to add one, always there, as Slack's. */
    canAdd?: boolean;
}) {
    const t = useT();
    const [who, setWho] = useState<Reaction | null>(null);
    const [picking, setPicking] = useState(false);
    return (
        <>
            <span className="mt-1 mb-0.5 flex flex-wrap gap-1">
                {reactions.map((r) => (
                    <Chip key={r.emoji} r={r} onToggle={onToggle} onWho={setWho} />
                ))}
                {canAdd && (
                    <button
                        onClick={() => setPicking(true)}
                        aria-label={t("chat.addReaction")}
                        className="flex h-6 items-center rounded-full border border-slate-300 bg-white px-2 text-gray-700 active:bg-slate-100"
                    >
                        <SmilePlus size={15} />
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
            {who && (
                <Sheet open onClose={() => setWho(null)} title={who.emoji}>
                    <div className="pb-4">
                        {who.names.map((n, i) => (
                            <p
                                key={i}
                                className="border-b border-slate-100 py-2.5 text-[16px] text-gray-900 last:border-b-0"
                            >
                                {n}
                            </p>
                        ))}
                    </div>
                </Sheet>
            )}
        </>
    );
}

/** The add-reaction button's own sheet, as Slack's: only the six reactions (task 080). */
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
    const close = (then?: () => void) => {
        setOpen(false);
        setTimeout(() => {
            onClose();
            then?.();
        }, 200);
    };
    return (
        <Drawer
            open={open}
            onClose={() => close()}
            label={t("chat.addReaction")}
            className="px-4 pt-5 pb-4"
        >
            <DrawerHandle />
            <div className="flex justify-between pt-2">
                {EMOJI.map((e) => {
                    const on = !!reactions.find((r) => r.emoji === e)?.mine;
                    return (
                        <button
                            key={e}
                            onClick={() => close(() => onPick(e))}
                            aria-pressed={on}
                            className={`flex size-12 items-center justify-center rounded-full text-[26px] transition-transform active:scale-90 ${on ? "bg-brand/15 ring-1 ring-brand/40" : "bg-slate-100"}`}
                        >
                            {e}
                        </button>
                    );
                })}
            </div>
        </Drawer>
    );
}
