import { useT } from "@tea-pos/i18n/react";
import { ChoiceList } from "@tea-pos/ui/ChoiceList";
import { FilterButton } from "@tea-pos/ui/FilterButton";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { Sheet } from "@tea-pos/ui/Sheet";
import { useState, type ReactNode } from "react";

import { useSearchParam, useSearchText } from "../session/searchParam";

/**
 * A settings list's search box and one-choice filter, as People's, kept in the address
 * (`?q=` and `?filter=`): what was typed (lower case), the choice ('' is all) and the bar.
 */
export function useListFilter<T extends string>({
    placeholder,
    title,
    choices,
}: {
    placeholder: string;
    title: string;
    choices: { value: T; label: string }[];
}): { q: string; filter: T | ""; bar: ReactNode } {
    const t = useT();
    const [text, setText] = useSearchText();
    const [raw, setFilter] = useSearchParam("filter");
    const [open, setOpen] = useState(false);
    const filter = choices.some((c) => c.value === raw) ? (raw as T) : "";
    const bar = (
        <>
            <div className="flex gap-2">
                <div className="flex-1 min-w-0">
                    <SearchBox
                        value={text}
                        onChange={setText}
                        placeholder={placeholder}
                        clearLabel={t("common.close")}
                    />
                </div>
                <FilterButton
                    active={filter !== ""}
                    label={t("common.filter")}
                    onClick={() => setOpen(true)}
                />
            </div>
            <Sheet open={open} onClose={() => setOpen(false)} title={title}>
                <ChoiceList<T | "">
                    value={filter}
                    onChange={(v) => {
                        setFilter(v);
                        setOpen(false);
                    }}
                    choices={[{ value: "", label: t("common.all") }, ...choices]}
                />
            </Sheet>
        </>
    );
    return { q: text.trim().toLowerCase(), filter, bar };
}
