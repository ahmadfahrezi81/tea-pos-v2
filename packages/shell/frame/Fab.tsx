import { useNavigate } from "@tanstack/react-router";
import { Plus } from "lucide-react";
import { useContext } from "react";
import { createPortal } from "react-dom";

import { MainSlotContext } from "./FooterSlotContext";

/**
 * The round + at the bottom right, as Android and Google Calendar: over the list, above the
 * tabs, still while the list scrolls. The page leaves room for it (`pb-20`).
 */
export function Fab({
    to,
    search,
    label,
}: {
    to: string;
    search?: Record<string, string>;
    label: string;
}) {
    const navigate = useNavigate();
    const main = useContext(MainSlotContext);
    if (!main) return null;
    return createPortal(
        <button
            type="button"
            aria-label={label}
            onClick={() => void navigate({ to, search })}
            className="absolute right-4 bottom-4 z-10 flex size-14 items-center justify-center rounded-2xl bg-brand text-white shadow-lg active:scale-95 transition-transform"
        >
            <Plus size={28} strokeWidth={2.5} />
        </button>,
        main,
    );
}
