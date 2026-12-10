import { ChevronDown, ChevronRight, X, type LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

/**
 * What a picker shows before it opens: with `icon`, a row of a form card (Google Calendar's: the icon, the
 * pick, no box); without, a boxed field. `onClear` puts an × at the end instead of the chevron.
 */
export function PickRow({
    icon: Icon,
    leading,
    children,
    muted = false,
    onClick,
    onClear,
    clearLabel,
}: {
    icon?: LucideIcon;
    /** Stands in for the icon: the pick's own photo or icon. */
    leading?: ReactNode;
    children: ReactNode;
    muted?: boolean;
    onClick: () => void;
    onClear?: () => void;
    clearLabel?: string;
}) {
    const Chevron = Icon ? ChevronRight : ChevronDown;
    return (
        <div className="flex items-center">
            <button
                type="button"
                onClick={onClick}
                className={`flex min-w-0 flex-1 items-center gap-3 text-left text-base active:bg-gray-50 ${Icon ? "min-h-14 py-2" : "rounded-xl border border-gray-200 bg-white p-3"}`}
            >
                {leading ?? (Icon && <Icon size={22} className="shrink-0 text-gray-700" />)}
                <span
                    className={`flex min-w-0 flex-1 items-center gap-2 ${muted ? "text-gray-600" : "text-gray-900"}`}
                >
                    {children}
                </span>
                {!onClear && <Chevron size={20} className="shrink-0 text-gray-600" />}
            </button>
            {onClear && (
                <button
                    type="button"
                    onClick={onClear}
                    aria-label={clearLabel}
                    className="flex size-9 shrink-0 items-center justify-center rounded-full text-gray-700 active:bg-gray-100"
                >
                    <X size={20} />
                </button>
            )}
        </div>
    );
}
