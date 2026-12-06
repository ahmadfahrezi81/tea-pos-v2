import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import type { components } from "@tea-pos/api-client";
import { formatCalendarDay, formatMoney, formatMonth, localDate, weeks } from "@tea-pos/format";
import type { MessageKey } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useFirstMonth, useSlug } from "@tea-pos/shell/tenant";
import { CopyButton } from "@tea-pos/ui/CopyButton";
import { Badge } from "@tea-pos/ui/Badge";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Tile } from "@tea-pos/ui/Tile";
import { PayslipView } from "@tea-pos/shell/PayslipView";
import { MonthStepper } from "@tea-pos/ui/MonthStepper";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Link } from "@tanstack/react-router";
import { BadgeCheck, CalendarClock } from "lucide-react";
import { useState } from "react";

import { useMyPay, useMyPayslip } from "./mine";

const STATUS = { pending: "amber", paid: "green", skipped: "slate" } as const;

const STATUS_WORD = {
    pending: "earnings.statusOngoing",
    paid: "earnings.statusPaid",
    skipped: "earnings.statusSkipped",
} as const satisfies Record<string, MessageKey>;

const FREQUENCY: Record<string, MessageKey> = {
    weekly: "earnings.freqWeekly",
    bi_weekly: "earnings.freqBiWeekly",
    four_weekly: "earnings.freqFourWeekly",
};

/** My Pay: how the seller is paid, then a month's periods (the newest month with one first). */
export function MyPay() {
    const firstMonth = useFirstMonth(true);
    const t = useT();
    const locale = useLocale();
    const { data, error } = useMyPay();
    const [picked, setPicked] = useState<string>();
    if (error && !data) return <LoadFailed error={error} />;
    if (!data)
        return (
            <div className="space-y-3">
                {[1, 2, 3].map((i) => (
                    <Skeleton key={i} delay={i * 80} className="h-24 rounded-2xl" />
                ))}
            </div>
        );
    const today = localDate();
    const newest = data.payouts
        .map((p) => p.start.slice(0, 7))
        .sort()
        .at(-1);
    const month = picked ?? newest ?? today.slice(0, 7);
    const payouts = data.payouts.filter((p) => p.start.slice(0, 7) === month);
    const frequency = FREQUENCY[data.payFrequency];
    const row = (label: string, value: string) => (
        <div className="flex justify-between items-center" key={label}>
            <span className="text-gray-900">{label}</span>
            <span className="font-medium text-gray-900">{value}</span>
        </div>
    );
    return (
        <div className="space-y-4">
            <div className="bg-white p-3 rounded-2xl flex items-center gap-3">
                <div className="w-11 h-11 rounded-xl bg-brand/10 flex items-center justify-center shrink-0">
                    <CalendarClock size={24} className="text-brand" />
                </div>
                <div className="min-w-0">
                    <p className="text-xs font-medium text-gray-900">
                        {t("earnings.nextExpectedPayout")}
                    </p>
                    <p className="text-lg font-bold text-gray-900">
                        {formatCalendarDay(data.nextPayout, locale, "full")}
                    </p>
                </div>
            </div>
            <div className="bg-white p-4 rounded-2xl space-y-2 text-sm">
                <h3 className="font-semibold text-gray-800">{t("earnings.payConfig")}</h3>
                {row(t("earnings.payFrequency"), frequency ? t(frequency) : "—")}
                {row(
                    t("earnings.perCupLabel"),
                    data.ratePerCup === null ? "—" : formatMoney(data.ratePerCup),
                )}
                <div className="flex justify-between items-center">
                    <span className="text-gray-900">{t("earnings.commissionConfig")}</span>
                    <div className="flex items-center gap-1">
                        <span className="font-medium text-gray-800">{data.slug || "—"}</span>
                        {data.slug && (
                            <CopyButton value={data.slug} label={t("earnings.commissionConfig")} />
                        )}
                    </div>
                </div>
            </div>
            <MonthStepper
                month={month}
                label={formatMonth(`${month}-01`, locale)}
                onChange={setPicked}
                first={firstMonth}
                pick={{ title: t("store.pickMonth"), today, locale }}
            />
            {payouts.length === 0 ? (
                <EmptyState title={t("earnings.noPeriods")} />
            ) : (
                <div className="space-y-2">
                    {payouts.map((p) => (
                        <PayoutRow key={p.id} payout={p} />
                    ))}
                </div>
            )}
        </div>
    );
}

const plain = (amount: number) => formatMoney(amount).replace(/^Rp\s*/, "");

/** A period, as the backoffice's person card: the week and where it stands, the total, then its tiles. */
function PayoutRow({ payout: p }: { payout: components["schemas"]["Payout"] }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const reviewed = p.approved + p.pending;
    return (
        <Link
            to="/$tenant/more/earnings/$payoutId"
            params={{ tenant: slug, payoutId: p.id }}
            className="block bg-white rounded-2xl p-3 space-y-2.5 active:scale-[0.99]"
        >
            <div className="space-y-1">
                <p className="text-lg font-bold text-gray-900 truncate">
                    {weeks(p.start, p.end, t("earnings.week"))}
                </p>
                {/* Under the week, a grid: each row on one baseline (Total with the badges, its amount with the dates). */}
                <div className="grid grid-cols-[1fr_auto] items-baseline gap-x-3 gap-y-0.5">
                    <div className="flex flex-wrap items-center gap-1">
                        <Badge tone={STATUS[p.status]}>{t(STATUS_WORD[p.status])}</Badge>
                        {reviewed > 0 && (
                            <Badge>
                                <span className="inline-flex items-center gap-1">
                                    {p.approved}/{reviewed}
                                    <BadgeCheck size={13} strokeWidth={2.5} />
                                </span>
                            </Badge>
                        )}
                    </div>
                    <p className="text-xs font-semibold text-gray-900 text-right">
                        {t("earnings.totalRow")}
                    </p>
                    <p className="text-sm text-gray-900">
                        {formatCalendarDay(p.start, locale, "short")} –{" "}
                        {formatCalendarDay(p.end, locale, "short")}
                    </p>
                    <p className="text-lg font-bold leading-6 text-green-700 text-right whitespace-nowrap">
                        {formatMoney(p.total)}
                    </p>
                </div>
            </div>
            <div className="grid grid-cols-3 gap-1.5">
                <Tile label={t("analytics.cups")} value={String(p.cups)} className="bg-blue-100" />
                <Tile
                    label={t("earnings.commissionsRow")}
                    value={plain(p.commissions)}
                    className="bg-teal-100"
                />
                <Tile
                    label={t("earnings.claimsRow")}
                    value={plain(p.claims)}
                    className="bg-purple-100"
                />
            </div>
        </Link>
    );
}

/** One period, read only: the payslip both apps show (`PayslipView`). */
export function MyPayslip({ id }: { id: string }) {
    const t = useT();
    const { data: slip, error } = useMyPayslip(id);
    if (error) return <EmptyState title={t("earnings.periodNotFound")} />;
    if (!slip)
        return (
            <div className="space-y-3">
                {[1, 2, 3].map((i) => (
                    <Skeleton key={i} delay={i * 80} className="h-24 rounded-2xl" />
                ))}
            </div>
        );
    return (
        <div className="pb-24">
            <PayslipView slip={slip} />
        </div>
    );
}
