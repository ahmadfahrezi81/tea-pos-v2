import { ArrowLeft, X, type LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

import { Drawer, DrawerHandle } from "./Drawer";

/**
 * The old apps' bottom sheet: a pull tab, a bold title (and what sits beside it), a close
 * button, the content scrolling below. Lists inside (`.sheet`) drop their card padding, so they
 * line up with the title. A nested sheet passes `onBack`: an arrow beside the title, as the header.
 */
export function Sheet({
    open,
    onClose,
    title,
    beside,
    onBack,
    grey = false,
    children,
}: {
    open: boolean;
    onClose: () => void;
    title: string;
    /** Next to the title: a switch, a count. */
    beside?: ReactNode;
    /** Back to the sheet this one opened from. */
    onBack?: () => void;
    /** The app's grey, for white cards inside (as a screen's). */
    grey?: boolean;
    children: ReactNode;
}) {
    return (
        <Drawer
            open={open}
            onClose={onClose}
            label={title}
            grey={grey}
            className="px-4 pt-5 pb-2.5"
        >
            <DrawerHandle />
            <div data-drag className="flex items-center justify-between mb-4 touch-none">
                <div className="flex items-center gap-3 min-w-0">
                    {onBack && (
                        <button
                            onClick={onBack}
                            className="-ml-1 p-1 text-gray-900 active:opacity-70"
                            aria-label={title}
                        >
                            <ArrowLeft size={26} />
                        </button>
                    )}
                    <p className="text-xl font-bold text-gray-900">{title}</p>
                    {beside}
                </div>
                <button
                    onClick={onClose}
                    className="p-1.5 rounded-full text-gray-900 hover:bg-gray-100 -mr-2"
                >
                    <X size={26} />
                </button>
            </div>
            <div className="sheet -mx-4 px-4 max-h-[60vh] overflow-y-auto overflow-x-hidden">
                {children}
            </div>
        </Drawer>
    );
}

/** One choice in a sheet, as chat's Camera / Gallery. */
export function SheetChoice({
    icon: Icon,
    label,
    onClick,
}: {
    icon: LucideIcon;
    label: string;
    onClick: () => void;
}) {
    return (
        <button
            type="button"
            onClick={onClick}
            className="flex w-full items-center gap-3 rounded-2xl bg-slate-100 px-4 py-3.5 text-left text-[16px] font-medium text-gray-900 active:opacity-70"
        >
            <Icon size={22} className="text-brand" />
            {label}
        </button>
    );
}

type MenuRow = {
    icon: LucideIcon;
    label: string;
    /** A small grey line under the label: an ID to copy. */
    detail?: string;
    onClick: () => void;
    danger?: boolean;
    accent?: boolean;
};

/**
 * A sheet's menu: grey rows in one group, a red one for Delete (chat's message menu, Remove).
 * `onDone` runs before any row's own action: the sheet closes, then it acts.
 */
export function SheetMenu({
    rows,
    onDone,
}: {
    rows: (MenuRow | false | null | undefined)[];
    onDone?: () => void;
}) {
    return (
        <div className="overflow-hidden rounded-2xl bg-slate-100">
            {rows
                .filter((r): r is MenuRow => !!r)
                .map(({ icon: Icon, label, detail, onClick, danger, accent }) => (
                    <button
                        key={label}
                        type="button"
                        onClick={() => {
                            onDone?.();
                            onClick();
                        }}
                        className={`flex w-full items-center gap-3 border-b border-white px-4 py-3.5 text-left text-[16px] font-medium last:border-b-0 active:bg-slate-200 ${danger ? "text-red-600" : "text-gray-900"}`}
                    >
                        <Icon
                            size={20}
                            className={`shrink-0 ${danger ? "" : accent ? "text-brand" : "text-gray-800"}`}
                        />
                        {detail ? (
                            <span className="min-w-0">
                                <span className="block">{label}</span>
                                <span className="block truncate font-mono text-xs font-normal text-gray-600">
                                    {detail}
                                </span>
                            </span>
                        ) : (
                            label
                        )}
                    </button>
                ))}
        </div>
    );
}

/** A 3-dot menu: only its rows, no title; a tap outside or a pull down closes it. */
export function MenuSheet({
    open,
    onClose,
    label,
    rows,
}: {
    open: boolean;
    onClose: () => void;
    label: string;
    rows: (MenuRow | false | null | undefined)[];
}) {
    return (
        <Drawer open={open} onClose={onClose} label={label} className="px-4 pt-5 pb-3">
            <DrawerHandle />
            <div className="pt-2">
                <SheetMenu onDone={onClose} rows={rows} />
            </div>
        </Drawer>
    );
}
