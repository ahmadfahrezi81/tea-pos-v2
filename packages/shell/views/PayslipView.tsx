import type { components } from "@tea-pos/api-client";
import { addDays, formatCalendarDay, formatMoney, localDate, weeks } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { Badge } from "@tea-pos/ui/Badge";
import { CopyButton } from "@tea-pos/ui/CopyButton";
import { ImagePreview } from "@tea-pos/ui/ImagePreview";
import { Picture } from "@tea-pos/ui/Picture";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { useState, type ReactNode } from "react";

type Slip = components["schemas"]["Payslip"];
export type PayslipRow = { id: string; date: string; status: string; amount: number };

const WEEKDAYS = ["mon", "tue", "wed", "thu", "fri", "sat", "sun"] as const;

const STATUS = {
    pending: { tone: "amber", key: "pay.ongoing" },
    paid: { tone: "green", key: "pay.paid" },
    skipped: { tone: "slate", key: "pay.skipped" },
} as const;

/**
 * A payslip in both apps (its words in the `pay` area): the totals, the payment details, the days
 * worked and each day's commissions and claims. The backoffice puts its approve and reject buttons
 * at each row's end (`rowEnd`) and under a day (`dayEnd`); without them, a row says only where it
 * stands, for the seller to read.
 */
export function PayslipView({
    slip,
    staff = false,
    rowEnd,
    dayEnd,
}: {
    slip: Slip;
    /** The person's name among the details: the backoffice's. */
    staff?: boolean;
    rowEnd?: (row: PayslipRow, kind: "commission" | "claim", label: string) => ReactNode;
    dayEnd?: (date: string, pending: PayslipRow[]) => ReactNode;
}) {
    const t = useT();
    const locale = useLocale();
    const [proof, setProof] = useState(false);
    const byDate = <T extends { date: string }>(rows: T[]) =>
        rows.reduce<Record<string, T[]>>((acc, r) => ((acc[r.date] ??= []).push(r), acc), {});
    const commissionsOn = byDate(slip.commissionRows);
    const claimsOn = byDate(slip.claimRows);
    const dates = [...new Set([...Object.keys(commissionsOn), ...Object.keys(claimsOn)])].sort(
        (a, b) => b.localeCompare(a),
    );
    const worked = new Set(slip.commissionRows.map((c) => c.date));
    const days = Array.from(
        { length: Math.round((Date.parse(slip.end) - Date.parse(slip.start)) / 86_400_000) + 1 },
        (_, i) => addDays(slip.start, i),
    );
    const day = (d: string) => formatCalendarDay(d, locale, "full");
    const detail = (label: string, value: ReactNode) => (
        <div key={label} className="flex justify-between items-center gap-3">
            <span className="text-gray-900">{label}</span>
            <span className="font-medium text-gray-900 text-right">{value}</span>
        </div>
    );
    const where = (r: PayslipRow) =>
        r.status === "pending" ? (
            <Badge tone="amber">{t("pay.dayPending")}</Badge>
        ) : r.status === "rejected" ? (
            <Badge>{t("pay.rejected")}</Badge>
        ) : null;
    const end = (r: PayslipRow, kind: "commission" | "claim", label: string) =>
        rowEnd ? rowEnd(r, kind, label) : where(r);
    const status = STATUS[slip.status];

    return (
        <div className="space-y-3">
            <div className="bg-white p-3 rounded-2xl space-y-2.5">
                <div className="flex items-center justify-between gap-2">
                    <h3 className="text-lg font-bold text-gray-900">
                        {weeks(slip.start, slip.end, t("pay.week"))}
                    </h3>
                    <Badge tone={status.tone}>{t(status.key)}</Badge>
                </div>
                <div className="grid grid-cols-4 gap-1.5">
                    <Figure
                        label={t("pay.orders")}
                        value={String(slip.orders)}
                        className="bg-orange-100 text-orange-900"
                    />
                    <Figure
                        label={t("pay.cups")}
                        value={String(slip.cups)}
                        className="bg-blue-100 text-blue-900"
                    />
                    <Figure
                        label={t("pay.totalPay")}
                        value={formatMoney(slip.total)}
                        className="col-span-2 bg-green-100 text-green-900"
                    />
                </div>
            </div>

            <Group title={t("pay.paymentDetails")}>
                <div className="bg-white p-4 rounded-2xl space-y-2 text-sm">
                    {staff && detail(t("pay.staff"), slip.name)}
                    {detail(t("pay.from"), day(slip.start))}
                    {detail(t("pay.to"), day(slip.end))}
                    {detail(
                        t("pay.perCupLabel"),
                        slip.ratePerCup > 0 ? formatMoney(slip.ratePerCup) : "—",
                    )}
                    {detail(t("pay.expectedPayout"), day(addDays(slip.end, 1)))}
                    <div className="flex justify-between items-center pt-1.5 border-t border-gray-100">
                        <span className="text-gray-900">{t("pay.payslipId")}</span>
                        <CopyButton
                            value={slip.id}
                            size={13}
                            className="flex items-center gap-1 active:opacity-70"
                        >
                            <span className="font-mono text-xs text-gray-900">
                                {slip.id.slice(0, 8)}…
                            </span>
                        </CopyButton>
                    </div>
                    {detail(t("pay.paidOn"), slip.paidAt ? day(localDate(slip.paidAt)) : "—")}
                    {detail(t("pay.paidBy"), slip.paidBy || "—")}
                    {!!slip.sent &&
                        (slip.sent !== slip.total || slip.edited) &&
                        detail(
                            t("pay.amountSent"),
                            <>
                                {formatMoney(slip.sent)}
                                {!!slip.sentBefore && (
                                    <span className="block text-sm font-normal text-gray-700">
                                        <s>{formatMoney(slip.sentBefore)}</s> · {t("pay.edited")}
                                    </span>
                                )}
                            </>,
                        )}
                    {(slip.paymentProofUrl || slip.notes) && (
                        <div className="pt-2.5 border-t border-gray-100 space-y-3">
                            {slip.paymentProofUrl && (
                                <div className="space-y-1.5">
                                    <SectionLabel inset={false}>{t("pay.receipt")}</SectionLabel>
                                    <button
                                        onClick={() => setProof(true)}
                                        className="block size-20 rounded-lg overflow-hidden bg-gray-100 active:opacity-80"
                                    >
                                        <Picture
                                            src={slip.paymentProofUrl}
                                            alt={t("pay.receipt")}
                                            className="size-full"
                                        />
                                    </button>
                                </div>
                            )}
                            {slip.notes && (
                                <div className="space-y-1.5">
                                    <SectionLabel inset={false}>
                                        {t("pay.noteForStaff")}
                                    </SectionLabel>
                                    <p className="text-sm text-gray-900 whitespace-pre-wrap bg-slate-50 rounded-xl p-3">
                                        {slip.notes}
                                    </p>
                                </div>
                            )}
                        </div>
                    )}
                </div>
            </Group>

            <Group title={t("pay.workDays")}>
                <div className="bg-white rounded-2xl px-3 py-3 space-y-1.5">
                    <div className="grid grid-cols-7 gap-1.5 mb-1">
                        {WEEKDAYS.map((d) => (
                            <span
                                key={d}
                                className="text-xs font-semibold text-gray-900 text-center"
                            >
                                {t(`common.weekdays.${d}`)}
                            </span>
                        ))}
                    </div>
                    {Array.from({ length: Math.ceil(days.length / 7) }, (_, w) =>
                        days.slice(w * 7, w * 7 + 7),
                    ).map((week, wi) => (
                        <div key={wi} className="grid grid-cols-7 gap-1.5 items-center">
                            {week.map((d) => (
                                <div
                                    key={d}
                                    className={`size-9 mx-auto flex items-center justify-center rounded-lg text-sm font-medium ${worked.has(d) ? "bg-blue-500 text-white font-semibold" : "bg-gray-100 text-gray-900"}`}
                                >
                                    {Number(d.slice(8))}
                                </div>
                            ))}
                        </div>
                    ))}
                </div>
            </Group>

            {dates.length > 0 && (
                <Group title={t("pay.dailyBreakdown")}>
                    <div className="space-y-2">
                        {dates.map((d) => {
                            const cms = commissionsOn[d] ?? [];
                            const cls = claimsOn[d] ?? [];
                            const rows = [...cms, ...cls];
                            const approved = rows
                                .filter((r) => r.status === "approved")
                                .reduce((s, r) => s + r.amount, 0);
                            const pending = rows.filter((r) => r.status === "pending");
                            return (
                                <div
                                    key={d}
                                    id={`day-${d}`}
                                    className="bg-white rounded-2xl overflow-hidden"
                                >
                                    <div className="flex items-center justify-between px-4 py-3 border-b border-gray-100">
                                        <div className="flex items-center gap-2">
                                            <p className="text-base font-bold text-gray-900">
                                                {formatCalendarDay(d, locale, "short")}
                                            </p>
                                            <Badge tone={pending.length ? "amber" : "green"}>
                                                {t(
                                                    pending.length
                                                        ? "pay.dayPending"
                                                        : "pay.dayDone",
                                                )}
                                            </Badge>
                                        </div>
                                        <p className="text-base font-bold text-gray-900">
                                            {formatMoney(approved)}
                                        </p>
                                    </div>
                                    {cms.map((c) => (
                                        <Line
                                            key={c.id}
                                            title={c.storeName || "—"}
                                            rejected={c.status === "rejected"}
                                            amount={formatMoney(c.amount)}
                                            sum={`${c.cups} ${t("pay.cupsUnit")} × ${formatMoney(c.ratePerCup)} = `}
                                            end={end(
                                                c,
                                                "commission",
                                                c.storeName || t("pay.commission"),
                                            )}
                                        />
                                    ))}
                                    {cls.map((c) => (
                                        <Line
                                            key={c.id}
                                            title={c.type || t("pay.claim")}
                                            rejected={c.status === "rejected"}
                                            amount={formatMoney(c.amount)}
                                            end={end(c, "claim", c.type || t("pay.claim"))}
                                        />
                                    ))}
                                    {dayEnd?.(d, pending)}
                                </div>
                            );
                        })}
                    </div>
                </Group>
            )}

            {slip.paymentProofUrl && (
                <ImagePreview
                    open={proof}
                    onClose={() => setProof(false)}
                    src={slip.paymentProofUrl}
                    title={`${t("pay.receipt")} · ${weeks(slip.start, slip.end, t("pay.week"))}`}
                />
            )}
        </div>
    );
}

function Figure({ label, value, className }: { label: string; value: string; className: string }) {
    return (
        <div className={`min-w-0 rounded-xl px-3 py-2 ${className}`}>
            <p className="text-sm font-semibold text-gray-900 truncate">{label}</p>
            <p className="text-xl font-extrabold truncate">{value}</p>
        </div>
    );
}

function Line({
    title,
    sum = "",
    amount,
    rejected,
    end,
}: {
    title: string;
    sum?: string;
    amount: string;
    rejected: boolean;
    end: ReactNode;
}) {
    return (
        <div className="flex items-center gap-3 px-4 py-3 border-b border-gray-100 last:border-none">
            <div className="flex-1 min-w-0">
                <p className="text-sm font-medium text-gray-900 truncate">{title}</p>
                <p className="text-sm text-gray-900">
                    {sum}
                    <span className={rejected ? "line-through text-red-600" : "font-semibold"}>
                        {amount}
                    </span>
                </p>
            </div>
            {end}
        </div>
    );
}

function Group({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section className="space-y-2">
            <SectionLabel>{title}</SectionLabel>
            {children}
        </section>
    );
}
