import { useT } from "@tea-pos/i18n/react";
import { Plus } from "lucide-react";
import { useState } from "react";

import { EmojiPicker } from "./Picker";
import { Twemoji } from "./Twemoji";
import { mostUsed } from "./used";

/**
 * The quick reactions inside a sheet: this phone's six most used (RFC item 2), then + for every
 * emoji. A pick, or the +, slides the sheet away (`onHide`); `onDone` once it, or the picker, is
 * gone. `picker` goes outside the sheet, which unmounts what it holds once hidden.
 */
export function useQuickReactions({
    isMine,
    onPick,
    onHide,
    onDone,
}: {
    isMine: (emoji: string) => boolean;
    onPick: (emoji: string) => void;
    onHide: () => void;
    onDone: () => void;
}) {
    const t = useT();
    const [six] = useState(() => mostUsed(6));
    const [picking, setPicking] = useState(false);
    const ring = (on: boolean) => (on ? "bg-brand/15 ring-1 ring-brand/40" : "bg-slate-100");
    const doneSoon = () => setTimeout(onDone, 200);
    const row = (
        <div className="flex justify-between">
            {six.map((e) => (
                <button
                    key={e}
                    onClick={() => {
                        onPick(e);
                        onHide();
                        doneSoon();
                    }}
                    aria-pressed={isMine(e)}
                    className={`flex size-12 items-center justify-center rounded-full transition-transform active:scale-90 ${ring(isMine(e))}`}
                >
                    <Twemoji e={e} className="size-7" />
                </button>
            ))}
            <button
                onClick={() => {
                    onHide();
                    setPicking(true);
                }}
                aria-label={t("chat.moreEmoji")}
                className="flex size-12 items-center justify-center rounded-full bg-slate-100 text-gray-700 transition-transform active:scale-90"
            >
                <Plus size={24} />
            </button>
        </div>
    );
    const picker = (
        <EmojiPicker
            open={picking}
            onClose={() => {
                setPicking(false);
                doneSoon();
            }}
            onPick={onPick}
        />
    );
    return { row, picker };
}
