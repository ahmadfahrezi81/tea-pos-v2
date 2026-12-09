import { formatCalendarDay, formatMoney, formatMonth } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { Panel } from "@tea-pos/ui/Panel";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { ArrowDownLeft, ArrowUpRight, type LucideIcon } from "lucide-react";
import { useEffect, useRef } from "react";

import { TYPE_WORD, useFinanceMonths, useMonth, type FinanceMonth } from "./finance";

/** Insight: a year of In and Out as bars (a tap picks the month), then that month's figures and where it went. */
export function Insight() {
    const t = useT();
    const locale = useLocale();
    const [month, setMonth] = useMonth();
    const { data, error } = useFinanceMonths();
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-96 rounded-3xl" />;
    const months = data.months;
    // A month older than the chart shows the latest.
    const found = months.findIndex((m) => m.month === month);
    const i = found < 0 ? months.length - 1 : found;
    const m = months[i]!;
    return (
        <div className="space-y-5">
            <InOutChart months={months} picked={m.month} onPick={setMonth} />
            <section className="space-y-2">
                <p className="px-1 text-lg font-bold text-gray-900">
                    {formatMonth(`${m.month}-01`, locale)}
                </p>
                <MonthCard month={m} lastLeft={months[i - 1]?.left} />
            </section>
            {m.out.length > 0 ? (
                <OutByType month={m} />
            ) : (
                <p className="px-1 text-[15px] text-gray-900">{t("finance.nothingYet")}</p>
            )}
        </div>
    );
}

const HEIGHT = 112;

/** In (green) and Out (red) side by side per month; each month is a button, the picked one marked. */
function InOutChart({
    months,
    picked,
    onPick,
}: {
    months: FinanceMonth[];
    picked: string;
    onPick: (month: string) => void;
}) {
    const t = useT();
    const locale = useLocale();
    const scroll = useRef<HTMLDivElement>(null);
    const top = Math.max(1, ...months.flatMap((m) => [m.in, m.outTotal]));
    useEffect(() => {
        const el = scroll.current;
        if (el) el.scrollLeft = el.scrollWidth;
    }, []);
    return (
        <div className="space-y-2 rounded-3xl bg-white p-4">
            <div className="flex items-center gap-4 px-1 text-sm text-gray-900">
                <Key color="bg-green-500">{t("finance.in")}</Key>
                <Key color="bg-red-500">{t("finance.out")}</Key>
            </div>
            <div ref={scroll} className="no-scrollbar -mx-1 flex gap-1 overflow-x-auto px-1">
                {months.map((m) => {
                    const on = m.month === picked;
                    return (
                        <button
                            key={m.month}
                            type="button"
                            aria-pressed={on}
                            onClick={() => onPick(m.month)}
                            className={`flex w-12 shrink-0 flex-col items-center gap-1.5 rounded-xl pt-2 pb-1.5 ${on ? "bg-slate-100" : "active:bg-slate-50"}`}
                        >
                            <span className="flex items-end gap-0.5" style={{ height: HEIGHT }}>
                                <Bar value={m.in} top={top} color="bg-green-500" />
                                <Bar value={m.outTotal} top={top} color="bg-red-500" />
                            </span>
                            <span
                                className={`text-[13px] ${on ? "font-bold text-brand" : "font-medium text-gray-900"}`}
                            >
                                {formatCalendarDay(`${m.month}-15`, locale, "month")}
                            </span>
                        </button>
                    );
                })}
            </div>
        </div>
    );
}

function Bar({ value, top, color }: { value: number; top: number; color: string }) {
    return (
        <span
            className={`w-3 rounded-t ${color}`}
            style={{ height: Math.max(2, (value / top) * HEIGHT) }}
        />
    );
}

function Key({ color, children }: { color: string; children: string }) {
    return (
        <span className="flex items-center gap-1.5">
            <span className={`size-2.5 rounded-full ${color}`} />
            {children}
        </span>
    );
}

/** The month: in and out side by side, how much of what came in went out, what is left. */
function MonthCard({ month: m, lastLeft }: { month: FinanceMonth; lastLeft?: number }) {
    const t = useT();
    const out = m.outTotal;
    const share = m.in > 0 ? Math.round((out / m.in) * 100) : 0;
    return (
        <div className="space-y-4 rounded-3xl bg-white p-4">
            <div className="grid grid-cols-2 gap-3">
                <Flow
                    icon={ArrowDownLeft}
                    tone="bg-green-50 text-green-700"
                    label={t("finance.in")}
                    amount={m.in}
                />
                <Flow
                    icon={ArrowUpRight}
                    tone="bg-red-50 text-red-700"
                    label={t("finance.out")}
                    amount={out}
                />
            </div>
            {m.in > 0 && (
                <div className="space-y-1.5">
                    <div className="h-2.5 overflow-hidden rounded-full bg-green-100">
                        <div
                            className="h-full rounded-full bg-red-500"
                            style={{ width: `${Math.min(100, share)}%` }}
                        />
                    </div>
                    <p className="text-sm text-gray-700">
                        {t("finance.spentShare").replace("{pct}", String(share))}
                    </p>
                </div>
            )}
            {m.notRecorded !== 0 && (
                <div className="flex items-baseline justify-between gap-3 rounded-2xl bg-amber-50 px-3 py-2.5">
                    <span className="text-[15px] font-semibold text-gray-900">
                        {t("finance.notRecorded")}
                    </span>
                    <span className="text-[16px] font-bold text-red-700">
                        {formatMoney(m.notRecorded)}
                    </span>
                </div>
            )}
            <div className="space-y-0.5 border-t-2 border-slate-100 pt-3">
                <div className="flex items-baseline justify-between gap-3">
                    <span className="text-[17px] font-semibold text-gray-900">
                        {t("finance.left")}
                    </span>
                    <span className="text-[24px] font-bold tracking-tight text-gray-900">
                        {formatMoney(m.left)}
                    </span>
                </div>
                {lastLeft !== undefined && (
                    <p className="text-right text-sm text-gray-700">
                        {t("finance.lastMonth").replace("{amount}", formatMoney(lastLeft))}
                    </p>
                )}
            </div>
        </div>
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
        <div className="flex min-w-0 items-center gap-2">
            <span
                className={`flex size-8 shrink-0 items-center justify-center rounded-full ${tone}`}
            >
                <Icon size={18} />
            </span>
            <span className="min-w-0">
                <span className="block text-sm text-gray-700">{label}</span>
                <span className="block truncate text-[16px] font-bold tracking-tight text-gray-900">
                    {formatMoney(amount)}
                </span>
            </span>
        </div>
    );
}

// Each type keeps its colour whatever its rank (the shared chart palette's order).
const TYPE_COLOR: Record<FinanceMonth["out"][number]["type"], string> = {
    pay: "#257de0",
    store: "#f47230",
    supply: "#00b894",
    rent: "#f2a600",
    utilities: "#ee7fac",
    equipment: "#008a17",
    transport: "#6a4ce2",
    owner: "#475569",
    other: "#9ca3af",
};
const MAX_PARTS = 6;

/** Where the money went: one bar split by type, then each type's colour, amount and share. */
function OutByType({ month }: { month: FinanceMonth }) {
    const t = useT();
    const out = month.out;
    const total = month.outTotal || 1;
    // More than six parts: the smallest fold into Other.
    const parts =
        out.length <= MAX_PARTS
            ? out
            : [
                  ...out.filter((o) => o.type !== "other").slice(0, MAX_PARTS - 1),
                  {
                      type: "other" as const,
                      amount: out
                          .filter((o) => o.type !== "other")
                          .slice(MAX_PARTS - 1)
                          .concat(out.filter((o) => o.type === "other"))
                          .reduce((n, o) => n + o.amount, 0),
                  },
              ];
    return (
        <Panel title={t("finance.outByType")}>
            <div className="space-y-3 px-1">
                <div className="flex h-3 gap-0.5 overflow-hidden rounded-full">
                    {parts.map((o) => (
                        <div
                            key={o.type}
                            className="h-full"
                            style={{
                                width: `${Math.max(2, (o.amount / total) * 100)}%`,
                                background: TYPE_COLOR[o.type],
                            }}
                        />
                    ))}
                </div>
                <div className="space-y-2">
                    {parts.map((o) => (
                        <div key={o.type} className="flex items-center gap-2.5">
                            <span
                                className="size-3 shrink-0 rounded-full"
                                style={{ background: TYPE_COLOR[o.type] }}
                            />
                            <span className="min-w-0 flex-1 truncate text-[15px] text-gray-900">
                                {t(TYPE_WORD[o.type])}
                            </span>
                            <span className="text-[15px] font-semibold text-gray-900">
                                {formatMoney(o.amount)}
                            </span>
                            <span className="w-10 text-right text-sm text-gray-700">
                                {Math.round((o.amount / total) * 100)}%
                            </span>
                        </div>
                    ))}
                </div>
            </div>
        </Panel>
    );
}
