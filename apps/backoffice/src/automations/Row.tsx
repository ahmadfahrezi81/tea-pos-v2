import { ICON } from "@tea-pos/ui/icon";
import { ChevronRight } from "lucide-react";
import type { ReactNode } from "react";

/** A label and its value on one line; with `onClick`, one to change. */
export function Row({
    label,
    children,
    onClick,
}: {
    label: string;
    children?: ReactNode;
    onClick?: () => void;
}) {
    const inner = (
        <>
            <span className="shrink-0 text-gray-900">{label}</span>
            <span className="flex min-w-0 items-center gap-1.5 text-right font-medium text-gray-900 tabular-nums">
                {children}
                {onClick && (
                    <ChevronRight
                        size={ICON}
                        strokeWidth={2.5}
                        className="shrink-0 text-brand/90"
                    />
                )}
            </span>
        </>
    );
    const className =
        "flex min-h-14 w-full py-2 items-center justify-between gap-4 border-b-2 border-slate-100 text-left text-[17px] last:border-b-0";
    return onClick ? (
        <button onClick={onClick} className={`${className} active:bg-gray-50`}>
            {inner}
        </button>
    ) : (
        <div className={className}>{inner}</div>
    );
}
