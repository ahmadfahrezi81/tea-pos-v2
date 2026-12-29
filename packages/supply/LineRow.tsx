import { formatDay, formatMoney } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { ConfirmSheet } from "@tea-pos/shell/FormFooter";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { useNavigate } from "@tanstack/react-router";
import { ChevronDown, ListChecks, PencilLine, ShoppingBasket, type LucideIcon } from "lucide-react";
import { useState } from "react";

import { useDeleteCheck, useSeesPrices, type SupplyLine } from "./supply";
import { useAmount } from "./words";

export const LINE = {
    bought: { icon: ShoppingBasket, word: "supply.lineBought" },
    adjust: { icon: PencilLine, word: "supply.lineAdjust" },
    stock: { icon: ListChecks, word: "supply.stockCheck" },
} as const satisfies Record<string, { icon: LucideIcon; word: string }>;
export type LineKind = keyof typeof LINE;

/** One item counted by itself is an adjustment, all of them a stock check. */
export const kindOf = (l: SupplyLine): LineKind =>
    l.kind === "bought" ? "bought" : l.stockCheckId ? "stock" : "adjust";

/** The app thought otherwise. */
const wasOff = (l: SupplyLine) => l.expected !== undefined && l.expected !== l.amount;

/** A purchase opens to change it; the latest count can be taken back. */
export function LineRow({
    line: l,
    named = false,
    dated = false,
    short = false,
}: {
    line: SupplyLine;
    /** Among other items' lines: its name on top. */
    named?: boolean;
    /** No day above it. */
    dated?: boolean;
    /** Under a row that already says what and who: only the item, its amount and what the app thought. */
    short?: boolean;
}) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const navigate = useNavigate();
    const amount = useAmount();
    const { canWrite } = useAccess();
    const seesPrices = useSeesPrices();
    const remove = useDeleteCheck(l.id);
    const [asking, setAsking] = useState(false);
    const { icon: Icon, word } = LINE[kindOf(l)];
    const price = seesPrices && l.price ? formatMoney(l.price) : "";
    const act = !canWrite
        ? undefined
        : l.kind === "bought"
          ? () => void navigate({ to: `/${slug}/supply/entries/${l.id}` })
          : l.latest
            ? () => setAsking(true)
            : undefined;
    const under = [
        named && !short && t(word),
        dated && formatDay(l.date, locale),
        !short && l.createdBy,
        l.note,
    ]
        .filter(Boolean)
        .join(" · ");
    const body = (
        <>
            {!short && (
                <span className="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-full bg-slate-100 text-gray-900">
                    <Icon size={16} />
                </span>
            )}
            <span className="min-w-0 flex-1">
                <span
                    className={`block text-[15px] text-gray-900 ${short ? "" : "truncate font-semibold"}`}
                >
                    {named ? l.item : t(word)}
                </span>
                {under && <span className="block text-[13px] text-gray-700">{under}</span>}
            </span>
            <span className="shrink-0 text-right">
                <span className="block text-[15px] font-bold text-gray-900">
                    {l.kind === "bought" ? "+" : ""}
                    {amount(l.amount, l.unit)}
                </span>
                {wasOff(l) && (
                    <span className="block text-[13px] font-semibold text-brand">
                        {t("supply.guessed").replace("{n}", String(Math.max(0, l.expected!)))}
                    </span>
                )}
                {price && <span className="block text-[13px] text-gray-700">{price}</span>}
                {!!l.amountBefore && (
                    <span className="block text-[13px] text-gray-700 line-through">
                        {amount(l.amountBefore, l.unit)}
                    </span>
                )}
            </span>
        </>
    );
    const row = `flex w-full items-start gap-3 text-left ${short ? "py-2.5" : "py-3"}`;
    return (
        <div>
            {act ? (
                <button type="button" onClick={act} className={`${row} active:opacity-60`}>
                    {body}
                </button>
            ) : (
                <div className={row}>{body}</div>
            )}
            {asking && (
                <ConfirmSheet
                    title={t("supply.removeCountTitle")}
                    message={t("supply.removeCountBody")}
                    emoji="refresh"
                    tone="red"
                    label={t("supply.removeCount")}
                    onConfirm={() => remove.mutateAsync({}).then(() => setAsking(false))}
                    onError={() => setAsking(false)}
                    onCancel={() => setAsking(false)}
                />
            )}
        </div>
    );
}

/** Many items' lines as rows: a stock check is one. */
export function rowsOf(lines: SupplyLine[]): SupplyLine[][] {
    const rows: SupplyLine[][] = [];
    for (const l of lines) {
        const same = l.stockCheckId && rows.find((r) => r[0]!.stockCheckId === l.stockCheckId);
        if (same) same.push(l);
        else rows.push([l]);
    }
    return rows;
}

/** One row of many items' history; a stock check opens to its items, those changed first. */
export function HistoryRow({ lines, dated = false }: { lines: SupplyLine[]; dated?: boolean }) {
    const t = useT();
    const locale = useLocale();
    const [open, setOpen] = useState(false);
    const first = lines[0]!;
    if (lines.length === 1) return <LineRow line={first} named dated={dated} />;
    return (
        <div>
            <button
                type="button"
                onClick={() => setOpen(!open)}
                aria-expanded={open}
                className="flex w-full items-start gap-3 py-3 text-left active:opacity-60"
            >
                <span className="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-full bg-slate-100 text-gray-900">
                    <ListChecks size={16} />
                </span>
                <span className="min-w-0 flex-1">
                    <span className="block truncate text-[15px] font-semibold text-gray-900">
                        {t("supply.stockCheck")}
                    </span>
                    <span className="block truncate text-[13px] text-gray-700">
                        {[
                            t("supply.checkedMany")
                                .replace("{n}", String(lines.length))
                                .replace("{m}", String(lines.filter(wasOff).length)),
                            dated && formatDay(first.date, locale),
                            first.createdBy,
                        ]
                            .filter(Boolean)
                            .join(" · ")}
                    </span>
                </span>
                <ChevronDown
                    size={20}
                    className={`mt-1.5 shrink-0 text-gray-600 ${open ? "rotate-180" : ""}`}
                />
            </button>
            {open && (
                <div className="mb-1 divide-y-2 divide-slate-100 border-t-2 border-slate-100 pl-11">
                    {[...lines.filter(wasOff), ...lines.filter((l) => !wasOff(l))].map((l) => (
                        <LineRow key={l.id} line={l} named short />
                    ))}
                </div>
            )}
        </div>
    );
}
