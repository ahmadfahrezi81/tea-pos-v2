import { formatCalendarDay, formatMoney, formatMonth } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useFinance, type FinancePlace } from "@tea-pos/shell/pockets";
import { useSlug } from "@tea-pos/shell/tenant";
import { Change, pctChange } from "@tea-pos/ui/Change";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Sparkline } from "@tea-pos/ui/Sparkline";
import { Link } from "@tanstack/react-router";

import { useFinanceLines, type FinanceMonth, type FinanceTotal } from "./finance";
import { HistorySnippet } from "./History";
import { MonthCard } from "./MonthCard";
import { ActionTiles, PocketRow } from "./Pockets";

/** Finance, like a bank app: the money and its pockets in one card, three actions, this month, the history. */
export function FinanceTab() {
    const { data, error } = useFinance();
    const lines = useFinanceLines().data?.lines;
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <FinanceSkeleton />;
    return (
        <div className="space-y-3">
            <Money places={data.places} totals={data.totals} />
            <ActionTiles />
            <ThisMonth month={data.month} />
            <HistorySnippet lines={lines} places={data.places} />
        </div>
    );
}

/**
 * As Home's Sales: the total over its change since the chart's first day, each day's end of the last 30
 * beside it; under it, in the same card, each pocket a row opening its own page.
 */
function Money({ places, totals }: { places: FinancePlace[]; totals: FinanceTotal[] }) {
    const t = useT();
    const locale = useLocale();
    const was = totals.length > 1 ? totals[0] : undefined;
    const total = places.reduce((n, p) => n + p.balance, 0);
    const day = (date: string) => formatCalendarDay(date, locale, "dayMonth");
    return (
        <div className="divide-y-2 divide-slate-100 rounded-3xl bg-white px-4">
            <div className="grid grid-cols-2 items-start gap-3 py-3">
                <div className="min-w-0 space-y-1">
                    <p className="text-xs font-semibold text-gray-900">{t("finance.total")}</p>
                    <p className="truncate text-[22px] leading-tight font-bold tracking-tight text-gray-900">
                        {formatMoney(total)}
                    </p>
                    <Change
                        pct={pctChange(total, was?.total)}
                        against={was ? t("finance.vsDay").replace("{date}", day(was.date)) : ""}
                    />
                </div>
                {totals.length > 1 && (
                    <Sparkline
                        height={44}
                        bare
                        points={totals.map((d) => ({
                            label: day(d.date),
                            value: d.total,
                        }))}
                    />
                )}
            </div>
            <div className="py-1">
                {places.map((p) => (
                    <PocketRow key={p.id} place={p} />
                ))}
            </div>
        </div>
    );
}

/** The month's card under its name and the way to Insight. */
function ThisMonth({ month: m }: { month: FinanceMonth }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    return (
        <section className="space-y-2">
            <div className="flex items-center justify-between">
                <SectionLabel>{formatMonth(m.month, locale)}</SectionLabel>
                <Link
                    to="/$tenant/finance/insight"
                    params={{ tenant: slug }}
                    className="px-1 text-sm font-semibold text-brand active:opacity-70"
                >
                    {t("finance.insight")} ›
                </Link>
            </div>
            <MonthCard month={m} />
        </section>
    );
}

function FinanceSkeleton() {
    return (
        <div className="space-y-3">
            <Skeleton className="h-64 rounded-3xl" />
            <Skeleton className="h-24 rounded-3xl" />
            <Skeleton className="h-48 rounded-3xl" />
        </div>
    );
}
