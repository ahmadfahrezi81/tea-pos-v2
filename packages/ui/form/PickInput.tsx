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
    /** A photo or an icon, before the name. */
    leading?: ReactNode;
    /** After the name: a Demo badge. */
    badge?: ReactNode;
    /** In the sheet, at the far end: a pocket's balance. */
    detail?: string;
};

/** An icon in a tinted box, before a name in a picker's rows. */
export function IconBox({ icon: Icon }: { icon: LucideIcon }) {
    return (
        <span className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-brand/10">
            <Icon size={20} className="text-brand" />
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
    beside,
}: {
    options: PickOption[];
    value: string;
    onChange: (value: string) => void;
    placeholder: string;
    title: string;
    search?: { placeholder: string; clearLabel: string; noMatch: string };
    /** A row of a form card, as Google Calendar's: this icon, the pick, no box. */
    rowIcon?: LucideIcon;
    /** Beside the sheet's title: a switch. */
    beside?: ReactNode;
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
                icon={RowIcon}
                leading={picked?.leading}
                muted={!picked}
                onClick={() => setOpen(true)}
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
                                <button
                                    key={o.value}
                                    type="button"
                                    onClick={() => {
                                        onChange(o.value);
                                        setOpen(false);
                                        setQ("");
                                    }}
                                    className="flex w-full items-center gap-3 border-b-2 border-slate-100 py-3.5 text-left last:border-b-0 active:bg-gray-50"
                                >
                                    {o.leading}
                                    <span className="min-w-0 truncate text-[17px] font-medium text-gray-900">
                                        {o.label}
                                    </span>
                                    {o.badge}
                                    <span className="ml-auto flex shrink-0 items-center gap-3">
                                        {o.detail && (
                                            <span className="text-[15px] font-semibold text-gray-900">
                                                {o.detail}
                                            </span>
                                        )}
                                        <RadioMark on={o.value === value} />
                                    </span>
                                </button>
                            ))}
                        </div>
                    )}
                </div>
            </Sheet>
        </>
    );
}
