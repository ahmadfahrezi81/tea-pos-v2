import { useT } from "@tea-pos/i18n/react";
import { Drawer, DrawerHandle } from "@tea-pos/ui/Drawer";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { useState } from "react";

import { Emoji } from "./Emoji";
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
}: {
    open: boolean;
    onClose: () => void;
    onPick: (emoji: string) => void;
}) {
    const t = useT();
    const [q, setQ] = useState("");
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
                    onClick={() => close(() => onPick(e))}
                    aria-label={e}
                    className="flex aspect-square items-center justify-center rounded-xl active:bg-slate-100"
                >
                    <Emoji e={e} className="size-7" />
                </button>
            ))}
        </div>
    );
    const found = q.trim() ? matching(q.trim()) : null;
    return (
        <Drawer
            open={open}
            onClose={() => close()}
            label={t("chat.addEmoji")}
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
                <div className="max-h-[45vh] space-y-3 overflow-y-auto">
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
                            <section>
                                <h3 className="pb-1 text-[13px] font-semibold text-gray-600">
                                    {t("chat.emojiRecent")}
                                </h3>
                                {grid(mostUsed(16))}
                            </section>
                            {GROUPS.map(([g, label]) => (
                                <section key={g}>
                                    <h3 className="pb-1 text-[13px] font-semibold text-gray-600">
                                        {t(label)}
                                    </h3>
                                    {grid(SHORT.filter((x) => x.g === g).map((x) => x.e))}
                                </section>
                            ))}
                        </>
                    )}
                </div>
            </div>
        </Drawer>
    );
}
