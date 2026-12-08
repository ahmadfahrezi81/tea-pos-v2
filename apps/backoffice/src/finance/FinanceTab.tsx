import { formatCalendarDay, formatDay, formatMoney, formatMonth, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { MonthStepper } from "@tea-pos/ui/MonthStepper";
import { Panel } from "@tea-pos/ui/Panel";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Link, useNavigate } from "@tanstack/react-router";
import {
    ArrowDownLeft,
    ArrowLeftRight,
    ArrowUpRight,
    Landmark,
    ListChecks,
    Lock,
    Receipt,
    Store,
    UserRound,
    Wallet,
    type LucideIcon,
} from "lucide-react";
import { useState, type ReactNode } from "react";

import {
    TYPE_WORD,
    useFinance,
    useFinanceLines,
    usePlaceName,
    type FinanceLine,
    type FinanceMonth,
    type FinancePlace,
} from "./finance";
import { RenamePlace } from "./RenamePlace";

const isMonth = (m: string) => /^\d{4}-(0[1-9]|1[0-2])$/.test(m);
const LATEST = 10;

/** The month in the address (`?month=2026-11`), or this one. */
function useMonth() {
    const [param, setParam] = useSearchParam("month");
    const thisMonth = localDate().slice(0, 7);
    const month = isMonth(param) && param <= thisMonth ? param : thisMonth;
    return [month, (m: string) => setParam(m === thisMonth ? "" : m)] as const;
}

/** Finance, like a bank app: the total, the cash and the bank, three actions, the month, the history. */
export function FinanceTab() {
    const t = useT();
    const slug = useSlug();
    const { level } = useAccess();
    const [month, setMonth] = useMonth();
    const { data, error } = useFinance(month);
    const lines = useFinanceLines(month).data?.lines;
    const [renaming, setRenaming] = useState<FinancePlace>();
    const [renameOpen, setRenameOpen] = useState(false);
    if (level !== "admin") return <EmptyState icon={Lock} title={t("finance.onlyAdmins")} />;
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <FinanceSkeleton />;
    const counted = data.places.every((p) => p.balance !== undefined);
    return (
        <div className="space-y-5">
            {counted ? (
                <div className="px-1">
                    <p className="text-[15px] font-medium text-gray-700">{t("finance.total")}</p>
                    <p className="text-[34px] leading-tight font-bold tracking-tight text-gray-900">
                        {formatMoney(data.places.reduce((n, p) => n + (p.balance ?? 0), 0))}
                    </p>
                </div>
            ) : (
                <div className="space-y-3 rounded-3xl bg-white p-5">
                    <p className="text-[20px] font-bold text-gray-900">{t("finance.startTitle")}</p>
                    <p className="text-[16px] text-gray-900">{t("finance.startBody")}</p>
                    <Link
                        to="/$tenant/finance/check"
                        params={{ tenant: slug }}
                        className="flex w-full items-center justify-center rounded-2xl bg-brand py-4 text-[17px] font-semibold text-white active:scale-[0.98]"
                    >
                        {t("finance.countNow")}
                    </Link>
                </div>
            )}
            <div className="grid grid-cols-2 gap-3">
                {data.places.map((p) => (
                    <Pocket
                        key={p.id}
                        place={p}
                        onTap={() => {
                            setRenaming(p);
                            setRenameOpen(true);
                        }}
                    />
                ))}
            </div>
            <div className="grid grid-cols-3 gap-2">
                <Action to="/$tenant/finance/spending" icon={Receipt}>
                    {t("finance.spending")}
                </Action>
                <Action to="/$tenant/finance/move" icon={ArrowLeftRight}>
                    {t("finance.moveMoney")}
                </Action>
                <Action to="/$tenant/finance/check" icon={ListChecks}>
                    {t("finance.check")}
                </Action>
            </div>
            <section className="space-y-2">
                <Stepper month={month} onChange={setMonth} />
                <MonthCard month={data.month} lastLeft={data.lastMonth.left} />
            </section>
            {data.month.out.length > 0 && <OutByType out={data.month.out} />}
            <section className="space-y-3">
                <div className="flex items-center justify-between pr-1">
                    <SectionLabel>{t("finance.history")}</SectionLabel>
                    {lines && lines.length > LATEST && (
                        <Link
                            to="/$tenant/finance/lines"
                            params={{ tenant: slug }}
                            search={{ month }}
                            className="px-2 py-1 text-[15px] font-semibold text-brand"
                        >
                            {t("finance.seeAll")}
                        </Link>
                    )}
                </div>
                <History lines={lines?.slice(0, LATEST)} places={data.places} />
            </section>
            {renaming && (
                <RenamePlace
                    place={renaming}
                    open={renameOpen}
                    onClose={() => setRenameOpen(false)}
                />
            )}
        </div>
    );
}

function Stepper({ month, onChange }: { month: string; onChange: (m: string) => void }) {
    const t = useT();
    const locale = useLocale();
    return (
        <MonthStepper
            month={month}
            label={formatMonth(`${month}-01`, locale)}
            onChange={onChange}
            pick={{ title: t("finance.month"), today: localDate(), locale }}
        />
    );
}

/** A pocket, as in a bank app: the cash or the bank, what it holds, when it was last counted. */
function Pocket({ place, onTap }: { place: FinancePlace; onTap: () => void }) {
    const t = useT();
    const locale = useLocale();
    const name = usePlaceName()(place);
    const Icon = place.kind === "cash" ? Wallet : Landmark;
    const checked = place.checkedAt && localDate(place.checkedAt);
    return (
        <button
            type="button"
            onClick={onTap}
            className={`flex min-w-0 flex-col gap-3 rounded-3xl p-4 text-left text-white active:opacity-90 ${place.kind === "cash" ? "bg-emerald-700" : "bg-sky-800"}`}
        >
            <span className="flex size-10 items-center justify-center rounded-full bg-white/20">
                <Icon size={22} />
            </span>
            <span className="block min-w-0 space-y-0.5">
                <span className="block truncate text-[15px] font-semibold">{name}</span>
                <span className="block truncate text-[20px] leading-tight font-bold tracking-tight">
                    {place.balance === undefined
                        ? t("finance.notCounted")
                        : formatMoney(place.balance)}
                </span>
                {checked && (
                    <span className="block truncate text-[13px] font-medium">
                        {checked === localDate()
                            ? t("finance.checkedToday")
                            : t("finance.checkedOn").replace(
                                  "{date}",
                                  formatCalendarDay(checked, locale, "dayMonth"),
                              )}
                    </span>
                )}
            </span>
        </button>
    );
}

function Action({
    to,
    icon: Icon,
    children,
}: {
    to: "/$tenant/finance/spending" | "/$tenant/finance/move" | "/$tenant/finance/check";
    icon: LucideIcon;
    children: ReactNode;
}) {
    const slug = useSlug();
    return (
        <Link
            to={to}
            params={{ tenant: slug }}
            className="flex flex-col items-center gap-2 py-1 text-center active:opacity-70"
        >
            <span className="flex size-14 items-center justify-center rounded-full bg-white text-brand shadow-sm">
                <Icon size={26} />
            </span>
            <span className="text-[15px] leading-tight font-semibold text-gray-900">
                {children}
            </span>
        </Link>
    );
}

/** The month: in and out side by side, how much of what came in went out, what is left. */
function MonthCard({ month: m, lastLeft }: { month: FinanceMonth; lastLeft: number }) {
    const t = useT();
    const out = m.out.reduce((n, o) => n + o.amount, 0);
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
                <p className="text-right text-sm text-gray-700">
                    {t("finance.lastMonth").replace("{amount}", formatMoney(lastLeft))}
                </p>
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
        <div className="flex min-w-0 items-center gap-2.5">
            <span
                className={`flex size-10 shrink-0 items-center justify-center rounded-full ${tone}`}
            >
                <Icon size={20} />
            </span>
            <span className="min-w-0">
                <span className="block text-sm text-gray-700">{label}</span>
                <span className="block truncate text-[17px] font-bold text-gray-900">
                    {formatMoney(amount)}
                </span>
            </span>
        </div>
    );
}

function OutByType({ out }: { out: FinanceMonth["out"] }) {
    const t = useT();
    const top = out[0]?.amount || 1;
    return (
        <Panel title={t("finance.outByType")}>
            <div className="space-y-2.5 px-1">
                {out.map((o) => (
                    <div key={o.type} className="space-y-1">
                        <div className="flex items-baseline justify-between gap-3">
                            <span className="text-[15px] text-gray-900">
                                {t(TYPE_WORD[o.type])}
                            </span>
                            <span className="text-[15px] font-semibold text-gray-900">
                                {formatMoney(o.amount)}
                            </span>
                        </div>
                        <div className="h-2 overflow-hidden rounded-full bg-slate-100">
                            <div
                                className="h-full rounded-full bg-brand"
                                style={{ width: `${Math.max(4, (o.amount / top) * 100)}%` }}
                            />
                        </div>
                    </div>
                ))}
            </div>
        </Panel>
    );
}

/** Lines grouped by day, newest first; each opens where it came from or its spending to change. */
function History({ lines, places }: { lines: FinanceLine[] | undefined; places: FinancePlace[] }) {
    const t = useT();
    const locale = useLocale();
    if (!lines) return <Skeleton className="h-40 rounded-3xl" />;
    if (lines.length === 0) return <EmptyState title={t("finance.nothingYet")} />;
    const days: { date: string; lines: FinanceLine[] }[] = [];
    for (const l of lines) {
        const last = days.at(-1);
        if (last?.date === l.date) last.lines.push(l);
        else days.push({ date: l.date, lines: [l] });
    }
    return (
        <div className="space-y-4">
            {days.map((d) => (
                <section key={d.date} className="space-y-1.5">
                    <p className="px-1 text-[15px] font-semibold text-gray-900">
                        {formatDay(d.date, locale)}
                    </p>
                    <div className="divide-y-2 divide-slate-100 rounded-3xl bg-white px-4">
                        {d.lines.map((l) => (
                            <LineRow key={`${l.kind}:${l.id}`} line={l} places={places} />
                        ))}
                    </div>
                </section>
            ))}
        </div>
    );
}

const KIND_ICON: Record<FinanceLine["kind"], LucideIcon> = {
    day: Store,
    payout: UserRound,
    spending: Receipt,
    move: ArrowLeftRight,
    check: ListChecks,
};

function LineRow({ line: l, places }: { line: FinanceLine; places: FinancePlace[] }) {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    const placeName = usePlaceName();
    const place = (kind: FinancePlace["kind"]) => placeName(places.find((p) => p.kind === kind));
    const from = placeName(places.find((p) => p.id === l.refId));
    const [title, sub] =
        l.kind === "day"
            ? [
                  t("finance.lineDay").replace("{store}", l.label ?? ""),
                  t("finance.dayInto").replace("{place}", place("cash")),
              ]
            : l.kind === "payout"
              ? [
                    t("finance.linePayout").replace("{name}", l.label ?? ""),
                    t("finance.paidFrom").replace("{place}", place("bank")),
                ]
              : l.kind === "check"
                ? [t("finance.lineCheck").replace("{place}", from), ""]
                : l.kind === "move"
                  ? [
                        t("finance.lineMove")
                            .replace("{from}", from)
                            .replace("{to}", placeName(places.find((p) => p.id !== l.refId))),
                        l.note,
                    ]
                  : [
                        t(TYPE_WORD[(l.type || "other") as keyof typeof TYPE_WORD]),
                        [l.label, from, l.note].filter(Boolean).join(" · "),
                    ];
    const to =
        l.kind === "day" && l.refId
            ? `/${slug}/store/${l.refId}/analytics/days/${l.id}`
            : l.kind === "payout" && l.refId && l.refDate
              ? `/${slug}/pay/${l.refDate}/${l.refId}`
              : l.kind === "spending" || l.kind === "move"
                ? `/${slug}/finance/entries/${l.id}`
                : undefined;
    const Icon = KIND_ICON[l.kind];
    const body = (
        <>
            <span className="flex size-11 shrink-0 items-center justify-center rounded-full bg-slate-100 text-gray-900">
                <Icon size={20} />
            </span>
            <div className="min-w-0 flex-1">
                <p className="truncate text-[16px] font-semibold text-gray-900">{title}</p>
                {sub && <p className="truncate text-sm text-gray-700">{sub}</p>}
            </div>
            <div className="shrink-0 text-right">
                <Amount line={l} />
            </div>
        </>
    );
    return to ? (
        <button
            type="button"
            onClick={() => void navigate({ to })}
            className="flex w-full items-center gap-3 py-3 text-left active:opacity-60"
        >
            {body}
        </button>
    ) : (
        <div className="flex items-center gap-3 py-3">{body}</div>
    );
}

function Amount({ line: l }: { line: FinanceLine }) {
    const t = useT();
    if (l.kind === "check") {
        if (l.amount === 0)
            return (
                <span className="text-[15px] font-semibold text-gray-900">
                    {t("finance.matched")}
                </span>
            );
        return l.amount > 0 ? (
            <span className="text-[15px] font-bold text-red-700">
                {t("finance.missing").replace("{amount}", formatMoney(l.amount))}
            </span>
        ) : (
            <span className="text-[15px] font-bold text-green-700">
                {t("finance.extra").replace("{amount}", formatMoney(-l.amount))}
            </span>
        );
    }
    if (l.kind === "day")
        return (
            <span className="text-[16px] font-bold text-green-700">+{formatMoney(l.amount)}</span>
        );
    return (
        <span className="text-[16px] font-bold text-gray-900">
            {l.kind === "move" ? "" : "−"}
            {formatMoney(l.amount)}
        </span>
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

/** Every line of a month. */
export function MonthLines() {
    const [month, setMonth] = useMonth();
    const places = useFinance().data?.places ?? [];
    const lines = useFinanceLines(month).data?.lines;
    return (
        <div className="space-y-4">
            <Stepper month={month} onChange={setMonth} />
            <History lines={lines} places={places} />
        </div>
    );
}
