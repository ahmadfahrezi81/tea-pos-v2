import { useNavigate } from "@tanstack/react-router";
import { useCloseOnBack } from "@tea-pos/ui/closeOnBack";
import { type LucideIcon, Plus } from "lucide-react";
import { useContext, useState } from "react";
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

/** The same + for a screen with a few main things to do: it opens them above it, the first one nearest. */
export function FabMenu({
    label,
    rows,
}: {
    label: string;
    rows: { icon: LucideIcon; label: string; to: string }[];
}) {
    const navigate = useNavigate();
    const main = useContext(MainSlotContext);
    const [open, setOpen] = useState(false);
    useCloseOnBack(open, () => setOpen(false));
    if (!main) return null;
    return createPortal(
        <>
            {open && (
                <div
                    aria-hidden
                    onClick={() => setOpen(false)}
                    className="absolute inset-0 z-10 animate-fade-in bg-slate-100/85"
                />
            )}
            <div className="absolute right-4 bottom-4 z-10 flex flex-col items-end gap-3">
                {open && (
                    <div className="flex animate-rise-in flex-col-reverse items-end gap-2.5">
                        {rows.map((r) => (
                            <button
                                key={r.to}
                                type="button"
                                onClick={() => void navigate({ to: r.to })}
                                className="flex min-h-14 items-center gap-3 rounded-2xl bg-white px-5 text-[17px] font-semibold text-gray-900 shadow-lg active:scale-95 transition-transform"
                            >
                                <r.icon size={24} className="shrink-0 text-brand" />
                                {r.label}
                            </button>
                        ))}
                    </div>
                )}
                <button
                    type="button"
                    aria-label={label}
                    aria-expanded={open}
                    onClick={() => setOpen(!open)}
                    className="flex size-14 items-center justify-center rounded-2xl bg-brand text-white shadow-lg active:scale-95 transition-transform"
                >
                    <Plus
                        size={28}
                        strokeWidth={2.5}
                        className={`transition-transform ${open ? "rotate-45" : ""}`}
                    />
                </button>
            </div>
        </>,
        main,
    );
}
