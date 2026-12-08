import { formatCalendarDay, formatMoney } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Change } from "@tea-pos/ui/Change";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Sparkline } from "@tea-pos/ui/Sparkline";
import { Link } from "@tanstack/react-router";
import { ArrowDownLeft, ArrowUpRight, Lock } from "lucide-react";

import {
    useFinance,
    useFinanceLines,
    type FinanceMonth,
    type FinancePlace,
    type FinanceTotal,
} from "./finance";
import { HistorySnippet } from "./History";
import { ActionTiles, PocketCard } from "./Pockets";

/** Finance, like a bank app: the money in one coloured card, three actions, this month, the history. */
export function FinanceTab() {
    const t = useT();
    const { level } = useAccess();
    const { data, error } = useFinance();
    const lines = useFinanceLines().data?.lines;
    if (level !== "admin") return <EmptyState icon={Lock} title={t("finance.onlyAdmins")} />;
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
 * As Home's Sales, in its own card: the total over its change since the chart's first day, each day's end
 * of the last 30 beside it. Under it both pockets in their own colour, each opening its own page.
 */
function Money({ places, totals }: { places: FinancePlace[]; totals: FinanceTotal[] }) {
    const t = useT();
    const locale = useLocale();
    const counted = places.filter((p) => p.balance !== undefined);
    const was = totals.length > 1 ? totals[0] : undefined;
    const now = totals.at(-1);
    const pct =
        was?.total && now
            ? Math.round(((now.total - was.total) / Math.abs(was.total)) * 100)
            : null;
    const day = (date: string) => formatCalendarDay(date, locale, "dayMonth");
    return (
        <>
            <div className="grid grid-cols-2 items-start gap-3 rounded-3xl bg-white px-4 py-3">
                <div className="min-w-0 space-y-1">
                    <p className="text-xs font-semibold text-gray-900">{t("finance.total")}</p>
                    <p className="truncate text-[22px] leading-tight font-bold tracking-tight text-gray-900">
                        {counted.length > 0
                            ? formatMoney(counted.reduce((n, p) => n + (p.balance ?? 0), 0))
                            : t("finance.notCounted")}
                    </p>
                    {counted.length > 0 && (
                        <Change
                            pct={pct}
                            against={was ? t("finance.vsDay").replace("{date}", day(was.date)) : ""}
                        />
                    )}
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
            <div className="grid grid-cols-2 gap-2">
                {places.map((p) => (
                    <PocketCard key={p.id} place={p} />
                ))}
            </div>
        </>
    );
}

/** This month in three lines, In and Out as bars against each other; opens Insight. */
function ThisMonth({ month: m }: { month: FinanceMonth }) {
    const t = useT();
    const slug = useSlug();
    const out = m.outTotal;
    const top = Math.max(m.in, out, 1);
    const flows = [
        ["in", ArrowDownLeft, t("finance.in"), m.in, "bg-green-50 text-green-700", "bg-green-500"],
        ["out", ArrowUpRight, t("finance.out"), out, "bg-red-50 text-red-700", "bg-red-500"],
    ] as const;
    return (
        <section className="space-y-2">
            <div className="flex items-center justify-between pr-1">
                <SectionLabel>{t("finance.thisMonth")}</SectionLabel>
                <Link
                    to="/$tenant/finance/insight"
                    params={{ tenant: slug }}
                    className="px-2 py-1 text-[15px] font-semibold text-brand"
                >
                    {t("finance.insight")} ›
                </Link>
            </div>
            <Link
                to="/$tenant/finance/insight"
                params={{ tenant: slug }}
                className="block space-y-3 rounded-3xl bg-white p-4 active:bg-slate-50"
            >
                {flows.map(([key, Icon, label, amount, tone, bar]) => (
                    <div key={key} className="space-y-1.5">
                        <div className="flex items-center gap-2.5">
                            <span
                                className={`flex size-8 shrink-0 items-center justify-center rounded-full ${tone}`}
                            >
                                <Icon size={18} />
                            </span>
                            <span className="flex-1 text-[15px] text-gray-900">{label}</span>
                            <span className="text-[16px] font-bold text-gray-900">
                                {formatMoney(amount)}
                            </span>
                        </div>
                        <div className="h-1.5 overflow-hidden rounded-full bg-slate-100">
                            <div
                                className={`h-full rounded-full ${bar}`}
                                style={{ width: `${Math.max(2, (amount / top) * 100)}%` }}
                            />
                        </div>
                    </div>
                ))}
                <div className="flex items-baseline justify-between gap-3 border-t-2 border-slate-100 pt-3">
                    <span className="text-[16px] font-semibold text-gray-900">
                        {t("finance.left")}
                    </span>
                    <span className="text-[20px] font-bold tracking-tight text-gray-900">
                        {formatMoney(m.left)}
                    </span>
                </div>
            </Link>
        </section>
    );
}

function FinanceSkeleton() {
    return (
        <div className="space-y-5">
            <Skeleton className="h-16 w-2/3 rounded-2xl" />
            <div className="grid grid-cols-2 gap-3">
                <Skeleton className="h-36 rounded-3xl" />
                <Skeleton className="h-36 rounded-3xl" />
            </div>
            <Skeleton className="h-20 rounded-3xl" />
            <Skeleton className="h-48 rounded-3xl" />
        </div>
    );
}
