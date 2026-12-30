import { useSlug } from "@tea-pos/shell/tenant";
import { useT } from "@tea-pos/i18n/react";
import { useQueryClient } from "@tanstack/react-query";
import { ThumbsDown, ThumbsUp } from "lucide-react";

import { tapped, useSaveRating, type Rating } from "./assistant";
import { patchMessage, type ChatMessage } from "./queries";

const THUMBS = [
    ["good", ThumbsUp, "chat.goodAnswer"],
    ["bad", ThumbsDown, "chat.badAnswer"],
] as const;

/** Good or bad, under an answer: one tap, and the same tap takes it back. */
export function Thumbs({ rating, onRate }: { rating?: Rating; onRate: (rating: Rating) => void }) {
    const t = useT();
    return (
        <div className="-ml-2.5 flex">
            {THUMBS.map(([value, Icon, label]) => (
                <button
                    key={value}
                    type="button"
                    aria-label={t(label)}
                    aria-pressed={rating === value}
                    onClick={() => onRate(value)}
                    className={`flex size-10 items-center justify-center active:opacity-60 ${rating === value ? "text-violet-600" : "text-gray-600"}`}
                >
                    <Icon size={20} fill={rating === value ? "currentColor" : "none"} />
                </button>
            ))}
        </div>
    );
}

/** Rates an answer in a thread, for whoever asked. */
export function useThreadRating() {
    const slug = useSlug();
    const queryClient = useQueryClient();
    const save = useSaveRating(
        (id, rating) =>
            void patchMessage(queryClient, slug, id, (x) => ({
                ...x,
                answer: x.answer && { ...x.answer, rating },
            })),
        () => void queryClient.invalidateQueries({ queryKey: ["chat-messages", slug] }),
    );
    return (m: ChatMessage, tap: Rating) =>
        save.mutate({ id: m.id, turn: m.answer!.turn!, rating: tapped(m.answer!.rating, tap) });
}

/** Under an answer in a thread, for whoever asked. */
export function ThreadThumbs({ m }: { m: ChatMessage }) {
    const rate = useThreadRating();
    return <Thumbs rating={m.answer!.rating} onRate={(r) => rate(m, r)} />;
}
