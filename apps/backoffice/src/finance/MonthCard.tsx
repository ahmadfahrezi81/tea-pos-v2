import { formatMoney } from "@tea-pos/format";
import { useT } from "@tea-pos/i18n/react";
import { Sheet } from "@tea-pos/ui/Sheet";
import {
    AlertTriangle,
    ArrowDownRight,
    ArrowUpRight,
    Info,
    UserRound,
    type LucideIcon,
} from "lucide-react";
import { useState, type ReactNode } from "react";

import type { FinanceMonth } from "./finance";

/**
 * A month: what is left after the recorded costs beside half of sales, then sales and spent (spent with
 * what no one recorded, so the two add up to what is left), and apart what the family took for itself.
 * The Finance tab and Insight show the same card; Insight adds its chart.
 */
export function MonthCard({
    month: m,
    lastLeft,
    children,
}: {
    month: FinanceMonth;
    lastLeft?: number;
    children?: ReactNode;
}) {
    const t = useT();
    return (
        <div className="space-y-3 rounded-3xl bg-white p-4">
            <div className="space-y-2 border-b-2 border-slate-100 pb-3">
                <div className="grid grid-cols-2 gap-2">
                    <div className="min-w-0 space-y-0.5">
                        <p className="text-xs font-semibold text-gray-900">{t("finance.left")}</p>
                        <p
                            className={`truncate text-[20px] leading-tight font-bold tracking-tight ${m.left < 0 ? "text-red-700" : "text-gray-900"}`}
                        >
                            {formatMoney(m.left)}
                        </p>
                    </div>
                    <Expected amount={Math.round(m.in / 2)} />
                </div>
                {lastLeft !== undefined && (
                    <p className="text-sm text-gray-700">
                        {t("finance.lastMonth").replace("{amount}", formatMoney(lastLeft))}
                    </p>
                )}
                {m.notRecorded !== 0 && <NotRecorded amount={m.notRecorded} />}
            </div>
            <div className="grid grid-cols-2 gap-2">
                <Flow
                    icon={ArrowUpRight}
                    tone="bg-green-100 text-green-700"
                    label={t("finance.in")}
                    amount={m.in}
                />
                <Flow
                    icon={ArrowDownRight}
                    tone="bg-red-100 text-red-700"
                    label={t("finance.out")}
                    amount={m.outTotal + m.notRecorded}
                />
                {m.ours > 0 && (
                    <Flow
                        icon={UserRound}
                        tone="bg-violet-100 text-violet-700"
                        label={t("finance.types.owner")}
                        amount={m.ours}
                    />
                )}
            </div>
            {children}
        </div>
    );
}

/** Half of sales, beside what is left: the gap says how much cost may not be recorded yet. */
function Expected({ amount }: { amount: number }) {
    const t = useT();
    const [open, setOpen] = useState(false);
    return (
        <div className="min-w-0 space-y-0.5">
            <button
                type="button"
                onClick={() => setOpen(true)}
                className="flex items-center gap-1 text-xs font-semibold text-gray-900"
            >
                {t("finance.expected")}
                <Info size={14} className="text-gray-600" />
            </button>
            <p className="truncate text-[20px] leading-tight font-bold tracking-tight text-gray-900">
                {formatMoney(amount)}
            </p>
            <Sheet open={open} onClose={() => setOpen(false)} title={t("finance.expected")}>
                <p className="text-[16px] text-gray-900">{t("finance.expectedWhat")}</p>
            </Sheet>
        </div>
    );
}

/** A small warning under the numbers; a tap says what the checks found that no one explained. */
function NotRecorded({ amount }: { amount: number }) {
    const t = useT();
    const [open, setOpen] = useState(false);
    return (
        <>
            <button
                type="button"
                onClick={() => setOpen(true)}
                className="inline-flex items-center gap-1 rounded-full bg-amber-50 px-2.5 py-1 text-[13px] font-semibold text-amber-800 active:bg-amber-100"
            >
                <AlertTriangle size={14} />
                {t("finance.notRecorded")}
            </button>
            <Sheet open={open} onClose={() => setOpen(false)} title={t("finance.notRecorded")}>
                <p className="text-[16px] text-gray-900">
                    {t(
                        amount > 0 ? "finance.notRecordedMissing" : "finance.notRecordedExtra",
                    ).replace("{amount}", formatMoney(Math.abs(amount)))}
                </p>
            </Sheet>
        </>
    );
}

function Flow({
    icon: Icon,
    tone,
    label,
    amount,
}: {
    icon: LucideIcon;
    tone: string;
    label: string;
    amount: number;
}) {
    return (
        <div className="flex min-w-0 items-center gap-2.5">
            <span
                className={`flex size-9 shrink-0 items-center justify-center rounded-full ${tone}`}
            >
                <Icon size={18} />
            </span>
            <span className="min-w-0">
                <span className="block text-[13px] leading-tight text-gray-700">{label}</span>
                <span className="block truncate text-[15px] font-bold tracking-tight text-gray-900">
                    {formatMoney(amount)}
                </span>
            </span>
        </div>
    );
}
