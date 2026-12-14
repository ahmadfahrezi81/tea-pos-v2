import { formatCalendarDay, formatMoney } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { Panel } from "@tea-pos/ui/Panel";
import { Skeleton } from "@tea-pos/ui/Skeleton";

import { TYPE_WORD, useFinanceMonths, useMonth, type FinanceMonth } from "./finance";
import { Stepper } from "./History";
import { MonthCard } from "./MonthCard";

/** Insight: the month bar, the month's card with sales and spent for six months around it, then where its spending went. */
export function Insight() {
    const t = useT();
    const [month, setMonth] = useMonth();
    const { data, error } = useFinanceMonths();
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-96 rounded-3xl" />;
    const months = data.months;
    // A month older than the last twelve shows the latest.
    const found = months.findIndex((m) => m.month === month);
    const i = found < 0 ? months.length - 1 : found;
    const m = months[i]!;
    // Six bars, the picked month last; near the first month the window stops there and shows the ones after.
    const from = Math.max(0, Math.min(i - 5, months.length - 6));
    return (
        <div className="space-y-4">
            <Stepper month={m.month} onChange={setMonth} first={months[0]?.month} />
            <MonthCard month={m} lastLeft={months[i - 1]?.left}>
                <InOutChart months={months.slice(from, from + 6)} picked={m.month} />
            </MonthCard>
            {/* For ourselves alone shows on the card: no business spending, but not nothing. */}
            {m.out.length > 0 ? (
                <OutByType month={m} />
            ) : (
                m.ours === 0 && (
                    <p className="px-1 text-[15px] text-gray-900">{t("finance.nothingYet")}</p>
                )
            )}
        </div>
    );
}

const HEIGHT = 112;

/**
 * Each month's sales as a green bar up from a middle line; below it the business's spending in red and
 * under that, in purple, what the family took; the picked month bright.
 */
function InOutChart({ months, picked }: { months: FinanceMonth[]; picked: string }) {
    const locale = useLocale();
    const spent = (m: FinanceMonth) => m.outTotal + Math.max(0, m.notRecorded);
    const up = Math.max(1, ...months.map((m) => m.in));
    const down = Math.max(1, ...months.map((m) => spent(m) + m.ours));
    const span = up + down;
    const bar = (v: number) => (v > 0 ? Math.max(3, (v / span) * HEIGHT) : 0);
    return (
        <div className="space-y-1.5 border-t-2 border-slate-100 pt-3" aria-hidden="true">
            <div className="relative flex">
                <span
                    className="absolute inset-x-0 h-0.5 bg-gray-300"
                    style={{ top: (up / span) * HEIGHT - 1 }}
                />
                {months.map((m) => {
                    const on = m.month === picked;
                    return (
                        <div key={m.month} className="flex flex-1 flex-col items-center">
                            <span
                                className="flex items-end"
                                style={{ height: (up / span) * HEIGHT }}
                            >
                                <span
                                    className={`w-5 rounded-t ${on ? "bg-green-500" : "bg-green-200"}`}
                                    style={{ height: bar(m.in) }}
                                />
                            </span>
                            <span
                                className="flex flex-col"
                                style={{ height: (down / span) * HEIGHT }}
                            >
                                <span
                                    className={`w-5 ${m.ours > 0 ? "" : "rounded-b"} ${on ? "bg-red-500" : "bg-red-200"}`}
                                    style={{ height: bar(spent(m)) }}
                                />
                                <span
                                    className={`w-5 rounded-b ${on ? "bg-violet-500" : "bg-violet-200"}`}
                                    style={{ height: bar(m.ours) }}
                                />
                            </span>
                        </div>
                    );
                })}
            </div>
            <div className="flex">
                {months.map((m) => (
                    <span
                        key={m.month}
                        className={`flex-1 text-center text-[13px] ${m.month === picked ? "font-bold text-brand" : "font-medium text-gray-900"}`}
                    >
                        {formatCalendarDay(`${m.month}-15`, locale, "month")}
                    </span>
                ))}
            </div>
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
