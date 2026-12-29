import { formatDay } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FilterSheet } from "@tea-pos/shell/FilterSheet";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { MonthBar, useMonth } from "@tea-pos/shell/MonthBar";
import { useSearchParam, useSearchText, useSetSearch } from "@tea-pos/shell/searchParam";
import { rowIcon } from "@tea-pos/shell/Settings";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { FilterButton } from "@tea-pos/ui/FilterButton";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Layers, ListFilter, Package } from "lucide-react";
import { useState } from "react";

import { Card } from "./fields";
import { iconOf } from "./icons";
import { HistoryRow, kindOf, LINE, rowsOf, type LineKind } from "./LineRow";
import { useSupply, useSupplyHistory, type SupplyLine } from "./supply";

const KINDS = ["bought", "adjust", "stock"] as const satisfies readonly LineKind[];

/** A month's purchases, adjustments and stock checks by day, as Finance's History: a search, and a filter (what, and which item). */
export function HistoryScreen() {
    const t = useT();
    const [month, setMonth] = useMonth();
    const [search, setSearch] = useSearchText();
    const [typed] = useSearchParam("q");
    const [kind] = useSearchParam("kind");
    const [item] = useSearchParam("item");
    const [filtering, setFiltering] = useState(false);
    const { data, error } = useSupplyHistory({ month });
    const q = typed.toLowerCase();
    const shown = data?.items.filter(
        (l) =>
            (!kind || kindOf(l) === kind) &&
            (!item || l.itemId === item) &&
            (!q ||
                [l.item, t(LINE[kindOf(l)].word), l.createdBy, l.note ?? ""].some((s) =>
                    s.toLowerCase().includes(q),
                )),
    );
    const filtered = !!kind || !!item || !!q;
    return (
        <div className="space-y-3">
            <div className="flex gap-2">
                <div className="min-w-0 flex-1">
                    <SearchBox
                        value={search}
                        onChange={setSearch}
                        placeholder={t("supply.searchHistory")}
                        clearLabel={t("common.close")}
                    />
                </div>
                <FilterButton
                    active={!!kind || !!item}
                    label={t("common.filter")}
                    onClick={() => setFiltering(true)}
                />
            </div>
            <MonthBar month={month} onChange={setMonth} />
            {error && !data ? (
                <LoadFailed error={error} />
            ) : !shown ? (
                <Skeleton className="h-96 rounded-2xl" />
            ) : shown.length === 0 ? (
                <EmptyState title={t(filtered ? "common.noMatch" : "supply.noneThisMonth")} />
            ) : (
                <Days lines={shown} />
            )}
            <HistoryFilter
                open={filtering}
                onClose={() => setFiltering(false)}
                kind={kind}
                item={item}
            />
        </div>
    );
}

function Days({ lines }: { lines: SupplyLine[] }) {
    const locale = useLocale();
    const days: { date: string; lines: SupplyLine[] }[] = [];
    for (const l of lines) {
        const last = days.at(-1);
        if (last?.date === l.date) last.lines.push(l);
        else days.push({ date: l.date, lines: [l] });
    }
    return (
        <div className="space-y-4">
            {days.map((d) => (
                <section key={d.date} className="space-y-1.5">
                    <p className="px-1 text-[15px] font-semibold text-gray-900">
                        {formatDay(d.date, locale)}
                    </p>
                    <Card>
                        {rowsOf(d.lines).map((r) => (
                            <HistoryRow key={`${r[0]!.kind}:${r[0]!.id}`} lines={r} />
                        ))}
                    </Card>
                </section>
            ))}
        </div>
    );
}

/** The filter: what, and which item. */
function HistoryFilter({
    open,
    onClose,
    kind,
    item,
}: {
    open: boolean;
    onClose: () => void;
    kind: string;
    item: string;
}) {
    const t = useT();
    const setSearch = useSetSearch();
    const items = [...(useSupply().data?.items ?? [])].sort((a, b) => a.name.localeCompare(b.name));
    return (
        <FilterSheet
            open={open}
            onClose={onClose}
            questions={[
                {
                    key: "kind",
                    label: t("supply.filterWhat"),
                    icon: <ListFilter {...rowIcon} />,
                    value: kind,
                    choices: [
                        { value: "", label: t("supply.everything"), icon: Layers },
                        ...KINDS.map((k) => ({
                            value: k,
                            label: t(LINE[k].word),
                            icon: LINE[k].icon,
                        })),
                    ],
                },
                {
                    key: "item",
                    label: t("supply.filterItem"),
                    icon: <Package {...rowIcon} />,
                    value: item,
                    choices: [
                        { value: "", label: t("supply.allItems"), icon: Layers },
                        ...items.map((i) => ({ value: i.id, label: i.name, icon: iconOf(i) })),
                    ],
                },
            ]}
            onPick={(key, v) => setSearch({ [key]: v })}
            onReset={kind || item ? () => setSearch({ kind: "", item: "" }) : undefined}
        />
    );
}
