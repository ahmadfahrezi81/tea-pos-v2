import { Search, type LucideIcon } from "lucide-react";
import { useState, type ReactNode } from "react";

import { RadioMark } from "../controls/ChoiceList";
import { SearchBox } from "../controls/SearchBox";
import { EmptyState } from "../feedback/EmptyState";
import { Sheet } from "../layout/Sheet";
import { PickRow } from "./PickRow";

export type PickOption = {
    value: string;
    label: string;
    /** A photo, before the name. */
    leading?: ReactNode;
    /** Or an icon: in a tinted circle in the sheet (`tone`, else the brand's), plain in the row. */
    icon?: LucideIcon;
    tone?: string;
    /** After the name: a Demo badge. */
    badge?: ReactNode;
    /** In the sheet, at the far end: a pocket's balance. */
    detail?: string;
    /** In the sheet, a short line under the name: what the choice does. */
    sub?: string;
};

function OptionIcon({ icon: Icon, tone }: { icon: LucideIcon; tone?: string }) {
    return (
        <span
            className={`flex size-9 shrink-0 items-center justify-center rounded-full ${tone ?? "bg-brand/10 text-brand"}`}
        >
            <Icon size={19} />
        </span>
    );
}

/**
 * A select that opens a sheet of big rows, each with its photo or icon: what the phone's own
 * picker cannot show. With `search`, a search box on top.
 */
export function PickInput({
    options,
    value,
    onChange,
    placeholder,
    title,
    search,
    rowIcon: RowIcon,
    label,
    beside,
    onClear,
    clearLabel,
}: {
    options: PickOption[];
    value: string;
    onChange: (value: string) => void;
    placeholder: string;
    title: string;
    search?: { placeholder: string; clearLabel: string; noMatch: string };
    /** A row of a form card, as Google Calendar's: this icon, the pick, no box. */
    rowIcon?: LucideIcon;
    /** Small, above the pick in the row: what it is for (From, To). */
    label?: string;
    /** Beside the sheet's title: a switch. */
    beside?: ReactNode;
    /** An optional pick: once picked, an × at the row's end takes it off. */
    onClear?: () => void;
    clearLabel?: string;
}) {
    const [open, setOpen] = useState(false);
    const [q, setQ] = useState("");
    const picked = options.find((o) => o.value === value);
    const needle = q.trim().toLowerCase();
    const shown = needle ? options.filter((o) => o.label.toLowerCase().includes(needle)) : options;
    return (
        <>
            {/* Once picked, its own photo or icon stands in for the row's. */}
            <PickRow
                icon={RowIcon && (picked?.icon ?? RowIcon)}
                leading={picked?.leading}
                label={label}
                muted={!picked}
                onClick={() => setOpen(true)}
                onClear={picked ? onClear : undefined}
                clearLabel={clearLabel}
            >
                <span className="min-w-0 truncate">{picked?.label ?? placeholder}</span>
                {picked?.badge}
            </PickRow>
            <Sheet
                open={open}
                onClose={() => {
                    setOpen(false);
                    setQ("");
                }}
                title={title}
                beside={beside}
            >
                <div className="space-y-3">
                    {search && (
                        <SearchBox
                            value={q}
                            onChange={setQ}
                            placeholder={search.placeholder}
                            clearLabel={search.clearLabel}
                        />
                    )}
                    {shown.length === 0 && search ? (
                        <EmptyState title={search.noMatch} icon={Search} className="py-10" />
                    ) : (
                        <div>
                            {shown.map((o) => (
                                <PickOptionButton
                                    key={o.value}
                                    option={o}
                                    on={o.value === value}
                                    onClick={() => {
                                        onChange(o.value);
                                        setOpen(false);
                                        setQ("");
                                    }}
                                />
                            ))}
                        </div>
                    )}
                </div>
            </Sheet>
        </>
    );
}

/** One big row of a picker's sheet: its photo or icon, the name, a detail, the radio. */
export function PickOptionButton({
    option: o,
    on,
    onClick,
}: {
    option: PickOption;
    on: boolean;
    onClick: () => void;
}) {
    return (
        <button
            type="button"
            onClick={onClick}
            className="flex w-full items-center gap-3 border-b-2 border-slate-100 py-3.5 text-left last:border-b-0 active:bg-gray-50"
        >
            {o.leading ?? (o.icon && <OptionIcon icon={o.icon} tone={o.tone} />)}
            <span className="min-w-0">
                <span className="block truncate text-[17px] font-medium text-gray-900">
                    {o.label}
                </span>
                {o.sub && <span className="block text-[15px] text-gray-700">{o.sub}</span>}
            </span>
            {o.badge}
            <span className="ml-auto flex shrink-0 items-center gap-3">
                {o.detail && (
                    <span className="text-[15px] font-semibold text-gray-900">{o.detail}</span>
                )}
                <RadioMark on={on} />
            </span>
        </button>
    );
}
