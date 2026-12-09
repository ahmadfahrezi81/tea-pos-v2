import { ChevronDown, ChevronRight, Search, type LucideIcon } from "lucide-react";
import { useState, type ReactNode } from "react";

import { RadioMark } from "../controls/ChoiceList";
import { SearchBox } from "../controls/SearchBox";
import { EmptyState } from "../feedback/EmptyState";
import { Sheet } from "../layout/Sheet";

export type PickOption = {
    value: string;
    label: string;
    /** A photo or an icon, before the name. */
    leading?: ReactNode;
    /** After the name: a Demo badge. */
    badge?: ReactNode;
};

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
            <button
                type="button"
                onClick={() => setOpen(true)}
                className={`flex w-full items-center gap-3 text-left text-base active:bg-gray-50 ${RowIcon ? "min-h-14 py-2" : "rounded-xl border border-gray-200 bg-white p-3"}`}
            >
                {/* Once picked, its own photo or icon stands in for the row's. */}
                {RowIcon && !picked?.leading && (
                    <RowIcon size={22} className="shrink-0 text-gray-700" />
                )}
                {picked?.leading}
                <span className={`min-w-0 truncate ${picked ? "text-gray-900" : "text-gray-600"}`}>
                    {picked?.label ?? placeholder}
                </span>
                {picked?.badge}
                {RowIcon ? (
                    <ChevronRight size={20} className="ml-auto shrink-0 text-gray-600" />
                ) : (
                    <ChevronDown size={20} className="ml-auto shrink-0 text-gray-600" />
                )}
            </button>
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
                                    <span className="ml-auto">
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
