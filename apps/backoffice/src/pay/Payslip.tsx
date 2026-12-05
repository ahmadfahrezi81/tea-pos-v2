import type { components } from "@tea-pos/api-client";
import { formatCalendarDay, formatMoney, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { ActionButton } from "@tea-pos/ui/ActionButton";
import { Link, useLocation } from "@tanstack/react-router";
import { useAccess } from "@tea-pos/shell/tenant";
import { AlertTriangle, Check, X } from "lucide-react";
import { useState } from "react";

import { daysLeft, daysLeftText } from "./dates";
import { decisions, usePayslip, usePayWrite } from "./pay";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Drawer } from "@tea-pos/ui/Drawer";
import { ICON } from "@tea-pos/ui/icon";
import { FooterSlot } from "@tea-pos/shell/FooterSlotContext";
import { PayslipView, type PayslipRow } from "@tea-pos/shell/PayslipView";

type Slip = components["schemas"]["Payslip"];

type Confirm = {
    kind: "commission" | "claim" | "day";
    /** The row, or for a day the date. */
    id: string;
    status: "approved" | "rejected";
    label: string;
    amount: number;
    count?: number;
};

/**
 * A person's payslip, as the old backoffice: what is pending, the totals, the payment details,
 * the days worked, and each day's commissions and claims to approve or reject (one, or a day's
 * pending ones at once). Pay opens once nothing is pending (Step 23).
 */
export function Payslip({ id }: { id: string }) {
    const t = useT();
    const locale = useLocale();
    const pathname = useLocation({ select: (l) => l.pathname });
    const { data: slip } = usePayslip(id);
    const { canWrite } = useAccess();
    const [confirm, setConfirm] = useState<Confirm | null>(null);
    const [warningDismissed, setWarningDismissed] = useState(false);
    const commission = usePayWrite(decisions.commission);
    const claim = usePayWrite(decisions.claim);
    const day = usePayWrite(decisions.day);
    if (!slip)
        return (
            <div className="space-y-3">
                {[1, 2, 3].map((i) => (
                    <Skeleton key={i} delay={i * 80} className="h-24 rounded-xl" />
                ))}
            </div>
        );

    const byDate = <T extends { date: string }>(rows: T[]) =>
        rows.reduce<Record<string, T[]>>((acc, r) => ((acc[r.date] ??= []).push(r), acc), {});
    const commissionsOn = byDate(slip.commissionRows);
    const claimsOn = byDate(slip.claimRows);
    const dates = [...new Set([...Object.keys(commissionsOn), ...Object.keys(claimsOn)])].sort(
        (a, b) => b.localeCompare(a),
    );
    const pendingDates = dates.filter((d) =>
        [...(commissionsOn[d] ?? []), ...(claimsOn[d] ?? [])].some((r) => r.status === "pending"),
    );
    const left = daysLeft(slip.end, localDate());
    const isSkip = slip.total === 0;

    const decide = async () => {
        if (!confirm) return false;
        const c = confirm;
        if (c.kind === "day") await day.mutateAsync({ id, date: c.id, status: c.status });
        else if (c.kind === "commission")
            await commission.mutateAsync({ id: c.id, status: c.status });
        else await claim.mutateAsync({ id: c.id, status: c.status });
        setConfirm(null);
    };
    const toggles = (r: PayslipRow, kind: "commission" | "claim", label: string) => (
        <div className="flex gap-1.5 shrink-0">
            {(["rejected", "approved"] as const).map((s) => (
                <button
                    key={s}
                    aria-label={t(s === "approved" ? "pay.approve" : "pay.reject")}
                    onClick={() =>
                        setConfirm({ kind, id: r.id, status: s, label, amount: r.amount })
                    }
                    disabled={slip.status !== "pending" || !canWrite}
                    className={`p-2 rounded-lg disabled:opacity-40 ${
                        r.status === s
                            ? s === "approved"
                                ? "bg-green-100 text-green-600"
                                : "bg-red-100 text-red-600"
                            : "bg-gray-100 text-gray-400"
                    }`}
                >
                    {s === "approved" ? <Check size={15} /> : <X size={15} />}
                </button>
            ))}
        </div>
    );
    return (
        <div className="space-y-3">
            {pendingDates.length > 0 && !warningDismissed && (
                <div className="bg-red-100 p-3.5 rounded-xl">
                    <div className="flex items-start justify-between mb-2">
                        <button
                            className="flex items-center gap-2 text-left active:opacity-60"
                            onClick={() =>
                                document
                                    .getElementById(`day-${pendingDates[pendingDates.length - 1]}`)
                                    ?.scrollIntoView({ behavior: "smooth", block: "start" })
                            }
                        >
                            <AlertTriangle size={ICON} className="text-red-600" />
                            <h3 className="font-semibold text-red-800">
                                {t("pay.daysPending").replace("{n}", String(pendingDates.length))}
                            </h3>
                        </button>
                        <button
                            onClick={() => setWarningDismissed(true)}
                            className="p-1 -mt-1 -mr-2 rounded-full text-red-600 active:opacity-60"
                            aria-label={t("common.close")}
                        >
                            <X size={ICON} />
                        </button>
                    </div>
                    <p className="text-sm text-red-800">{t("pay.daysPendingSub")}</p>
                </div>
            )}

            <PayslipView
                slip={slip}
                staff
                rowEnd={toggles}
                dayEnd={(d, pending) =>
                    // With one left, its own buttons already are the day's.
                    pending.length > 1 &&
                    slip.status === "pending" &&
                    canWrite && (
                        <div className="flex gap-2 px-4 py-3 border-t border-gray-100 bg-gray-50/60">
                            {(["rejected", "approved"] as const).map((s) => (
                                <button
                                    key={s}
                                    onClick={() =>
                                        setConfirm({
                                            kind: "day",
                                            id: d,
                                            status: s,
                                            label: formatCalendarDay(d, locale, "short"),
                                            amount: pending.reduce((n, r) => n + r.amount, 0),
                                            count: pending.length,
                                        })
                                    }
                                    className={`flex-1 flex items-center justify-center gap-1.5 py-2 rounded-lg text-sm font-semibold ${
                                        s === "approved"
                                            ? "text-green-700 bg-green-50 active:bg-green-100"
                                            : "text-red-600 bg-red-50 active:bg-red-100"
                                    }`}
                                >
                                    {s === "approved" ? (
                                        <Check size={15} strokeWidth={2.5} />
                                    ) : (
                                        <X size={15} strokeWidth={2.5} />
                                    )}
                                    {t(s === "approved" ? "pay.approveAll" : "pay.rejectAll")}
                                </button>
                            ))}
                        </div>
                    )
                }
            />

            {slip.status === "pending" && slip.pending === 0 && canWrite && (
                <FooterSlot>
                    <div className="bg-white border-t border-gray-200 px-4 py-3">
                        {left > 0 ? (
                            <button
                                disabled
                                className={`w-full py-3.5 text-white font-bold rounded-xl opacity-40 ${isSkip ? "bg-gray-700" : "bg-green-600"}`}
                            >
                                {daysLeftText(t, left)}
                            </button>
                        ) : (
                            <Link
                                to={pathname.concat("/settle")}
                                className={`block text-center w-full py-3.5 text-white font-bold rounded-xl active:opacity-80 ${isSkip ? "bg-gray-700" : "bg-green-600"}`}
                            >
                                {t(isSkip ? "pay.skip" : "pay.pay")}
                            </Link>
                        )}
                    </div>
                </FooterSlot>
            )}

            {confirm && (
                <Drawer
                    onClose={() => setConfirm(null)}
                    dim="bg-black/40"
                    className="px-5 pt-5 pb-2.5 space-y-4"
                >
                    <div className="flex items-center justify-between">
                        <p className="text-lg font-bold text-gray-900">
                            {confirmTitle(t, confirm)}
                        </p>
                        <button onClick={() => setConfirm(null)} aria-label={t("common.close")}>
                            <X size={ICON} className="text-gray-900" />
                        </button>
                    </div>
                    <div className="bg-gray-50 rounded-xl p-4">
                        <p className="text-base font-medium text-gray-800">{confirm.label}</p>
                        <p className="text-2xl font-bold text-gray-900">
                            {formatMoney(confirm.amount)}
                        </p>
                    </div>
                    <ActionButton
                        action={decide}
                        onError={() => setConfirm(null)}
                        resetOnSuccess
                        busyLabel={t("pay.saving")}
                        className={`w-full py-3.5 font-bold rounded-xl text-white active:opacity-80 disabled:opacity-40 flex items-center justify-center gap-2 ${
                            confirm.status === "approved" ? "bg-green-600" : "bg-red-500"
                        }`}
                    >
                        {t(confirm.status === "approved" ? "pay.approve" : "pay.reject")}
                    </ActionButton>
                    <button
                        onClick={() => setConfirm(null)}
                        className="w-full py-3 text-gray-900 text-sm font-medium"
                    >
                        {t("common.cancel")}
                    </button>
                </Drawer>
            )}
        </div>
    );
}

function confirmTitle(t: ReturnType<typeof useT>, c: Confirm): string {
    if (c.kind === "day")
        return t(c.status === "approved" ? "pay.approveAllN" : "pay.rejectAllN").replace(
            "{n}",
            String(c.count ?? 0),
        );
    const kind = t(c.kind === "commission" ? "pay.commissionWord" : "pay.claimWord");
    return t(c.status === "approved" ? "pay.approveX" : "pay.rejectX").replace("{x}", kind);
}

export type { Slip };
