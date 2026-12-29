import { useT } from "@tea-pos/i18n/react";
import { useSlug } from "@tea-pos/shell/tenant";
import { Skeleton } from "@tea-pos/ui/Skeleton";

import { HistoryRow, LineRow, rowsOf } from "./LineRow";
import { SectionHead } from "./SectionHead";
import { useSupplyHistory } from "./supply";

const SHOWN = 5;

/** The latest changes (of one item, if given) in a thin grey frame, as Finance's; See all opens History. */
export function Latest({ item }: { item?: string }) {
    const t = useT();
    const slug = useSlug();
    const lines = useSupplyHistory({ item }).data?.items;
    return (
        <section className="space-y-2">
            <SectionHead
                title={t("supply.history")}
                link={{
                    label: t("supply.seeAll"),
                    to: `/${slug}/supply/history`,
                    search: { item },
                }}
            />
            {!lines ? (
                <Skeleton className="h-40 rounded-2xl" />
            ) : (
                <div className="rounded-2xl bg-slate-200/70 p-1">
                    <div className="divide-y-2 divide-slate-100 rounded-xl bg-white px-3">
                        {lines.length === 0 ? (
                            <p className="py-4 text-gray-900">{t("supply.noHistory")}</p>
                        ) : item ? (
                            lines
                                .slice(0, SHOWN)
                                .map((l) => <LineRow key={`${l.kind}:${l.id}`} line={l} dated />)
                        ) : (
                            rowsOf(lines)
                                .slice(0, SHOWN)
                                .map((r) => (
                                    <HistoryRow key={`${r[0]!.kind}:${r[0]!.id}`} lines={r} dated />
                                ))
                        )}
                    </div>
                </div>
            )}
        </section>
    );
}
