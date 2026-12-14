import { useT } from "@tea-pos/i18n/react";
import { Plus } from "lucide-react";
import { useState } from "react";

import { Emoji } from "./Emoji";
import { mostUsed } from "./used";

/** The quick reactions: this phone's six most used (RFC item 2), then + for every emoji. */
export function QuickRow({
    isMine,
    onPick,
    onMore,
}: {
    isMine: (emoji: string) => boolean;
    onPick: (emoji: string) => void;
    onMore: () => void;
}) {
    const t = useT();
    const [six] = useState(() => mostUsed(6));
    const ring = (on: boolean) => (on ? "bg-brand/15 ring-1 ring-brand/40" : "bg-slate-100");
    return (
        <div className="flex justify-between">
            {six.map((e) => (
                <button
                    key={e}
                    onClick={() => onPick(e)}
                    aria-pressed={isMine(e)}
                    className={`flex size-12 items-center justify-center rounded-full transition-transform active:scale-90 ${ring(isMine(e))}`}
                >
                    <Emoji e={e} className="size-7" />
                </button>
            ))}
            <button
                onClick={onMore}
                aria-label={t("chat.moreEmoji")}
                className="flex size-12 items-center justify-center rounded-full bg-slate-100 text-gray-700 transition-transform active:scale-90"
            >
                <Plus size={24} />
            </button>
        </div>
    );
}
