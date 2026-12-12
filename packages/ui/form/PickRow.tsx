import { ChevronDown, ChevronRight, X, type LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

/**
 * What a picker shows before it opens: with `icon`, a row of a form card (Google Calendar's: the icon, the
 * pick, no box); without, a boxed field. `onClear` puts an × at the end instead of the chevron.
 */
export function PickRow({
    icon: Icon,
    leading,
    label,
    children,
    muted = false,
    onClick,
    onClear,
    clearLabel,
}: {
    icon?: LucideIcon;
    /** Stands in for the icon: the pick's own photo or icon. */
    leading?: ReactNode;
    /** Small, above the pick: what the row is for (From, To). */
    label?: string;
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
                className={`flex min-w-0 flex-1 items-center gap-3 text-left text-base active:bg-gray-50 ${Icon ? "min-h-14 py-2" : "rounded-2xl border-2 border-gray-100 bg-gray-50 p-4 px-3"}`}
            >
                {leading ?? (Icon && <Icon size={22} className="shrink-0 text-gray-700" />)}
                <span className="min-w-0 flex-1">
                    {label && (
                        <span className="block text-[13px] leading-tight text-gray-700">
                            {label}
                        </span>
                    )}
                    <span
                        className={`flex min-w-0 items-center gap-2 ${muted ? "text-gray-600" : "text-gray-900"}`}
                    >
                        {children}
                    </span>
                </span>
                {!onClear && <Chevron size={20} className="shrink-0 text-gray-600" />}
            </button>
            {onClear && (
                <button
                    type="button"
                    onClick={onClear}
                    aria-label={clearLabel}
                    className="-mr-2 flex size-11 shrink-0 items-center justify-center rounded-full text-gray-700 active:bg-gray-100"
                >
                    <X size={20} />
                </button>
            )}
        </div>
    );
}
