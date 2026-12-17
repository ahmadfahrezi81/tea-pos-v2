import { useT } from "@tea-pos/i18n/react";
import { Drawer, DrawerHandle } from "@tea-pos/ui/Drawer";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { useState } from "react";

import { Twemoji } from "./Twemoji";
import { matching, SHORT } from "./names";
import { mostUsed } from "./used";

const GROUPS = [
    ["smileys", "chat.emojiSmileys"],
    ["hearts", "chat.emojiHearts"],
    ["more", "chat.emojiMore"],
] as const;

/** The emoji picker, as Slack's: a search box, the most used, then smileys, hearts and a few more. */
export function PickerView({
    open,
    onClose,
    onPick,
    keepKeyboard = false,
}: {
    open: boolean;
    onClose: () => void;
    onPick: (emoji: string) => void;
    /** From the message box: the keyboard stays up and a pick goes in where the caret is. */
    keepKeyboard?: boolean;
}) {
    const t = useT();
    const [q, setQ] = useState("");
    // Read on each open: the view stays mounted between opens (lazySheet).
    const [recent, setRecent] = useState<string[]>([]);
    const [wasOpen, setWasOpen] = useState(false);
    if (open !== wasOpen) {
        setWasOpen(open);
        if (open) setRecent(mostUsed(16));
    }
    const close = (then?: () => void) => {
        onClose();
        setQ("");
        then?.();
    };
    const grid = (list: string[]) => (
        <div className="grid grid-cols-8 gap-1">
            {list.map((e) => (
                <button
                    key={e}
                    // A tap keeps the focus where it is, so the keyboard stays.
                    onPointerDown={(ev) => keepKeyboard && ev.preventDefault()}
                    onMouseDown={(ev) => keepKeyboard && ev.preventDefault()}
                    onClick={() => close(() => onPick(e))}
                    aria-label={e}
                    className="flex aspect-square items-center justify-center rounded-xl active:bg-slate-100"
                >
                    <Twemoji e={e} className="size-7" lazy />
                </button>
            ))}
        </div>
    );
    const section = (key: string, label: string, list: string[]) => (
        <section key={key}>
            <h3 className="pb-1 text-[13px] font-semibold text-gray-600">{label}</h3>
            {grid(list)}
        </section>
    );
    const found = q.trim() ? matching(q.trim()).map((x) => x.e) : null;
    return (
        <Drawer
            open={open}
            onClose={() => close()}
            label={t("chat.addEmoji")}
            grey
            keepKeyboard={keepKeyboard}
            className="px-4 pt-5 pb-4"
        >
            <DrawerHandle />
            <div className="chat space-y-3 pt-2">
                <SearchBox
                    compact
                    value={q}
                    onChange={setQ}
                    placeholder={t("chat.emojiSearch")}
                    clearLabel={t("common.close")}
                />
                {/* One height whatever is found, so the sheet keeps its place; with the keyboard up, what fits above it. */}
                <div className="h-[min(45vh,calc(var(--keyboard-fit,100vh)-9rem))] space-y-3 overflow-y-auto">
                    {found ? (
                        found.length ? (
                            grid(found)
                        ) : (
                            <p className="py-6 text-center text-[15px] text-gray-600">
                                {t("chat.emojiNone")}
                            </p>
                        )
                    ) : (
                        <>
                            {section("recent", t("chat.emojiRecent"), recent)}
                            {GROUPS.map(([g, label]) =>
                                section(
                                    g,
                                    t(label),
                                    SHORT.filter((x) => x.g === g).map((x) => x.e),
                                ),
                            )}
                        </>
                    )}
                </div>
            </div>
        </Drawer>
    );
}
