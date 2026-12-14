import { formatDay, formatMoney, formatMonth, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { FilterSheet } from "@tea-pos/shell/FilterSheet";
import { rowIcon } from "@tea-pos/shell/Settings";
import { useSearchParam, useSearchText, useSetSearch } from "@tea-pos/shell/searchParam";
import { useAccess, useFirstMonth, useSlug } from "@tea-pos/shell/tenant";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { FilterButton } from "@tea-pos/ui/FilterButton";
import { MonthStepper } from "@tea-pos/ui/MonthStepper";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Link, useNavigate } from "@tanstack/react-router";
import {
    type LucideIcon,
    ArrowDownRight,
    ArrowUpRight,
    ArrowLeftRight,
    Layers,
    ListChecks,
    ListFilter,
    Receipt,
    Store,
    UserRound,
    Wallet,
} from "lucide-react";
import { useState } from "react";

import {
    SOURCES,
    touches,
    TYPE_WORD,
    useFinance,
    useFinanceLines,
    useMonth,
    usePlaceName,
    type FinanceLine,
    type FinancePlace,
} from "./finance";
import { POCKET_ICON } from "./Pockets";

// The filter's groups (task 108): in, out, moved and checks, not seven kinds; `value` is the address's.
const GROUPS: { value: string; flow: Flow; icon: LucideIcon }[] = [
    { value: "income", flow: "in", icon: ArrowUpRight },
    { value: "outgo", flow: "out", icon: ArrowDownRight },
    { value: "move", flow: "move", icon: ArrowLeftRight },
    { value: "check", flow: "check", icon: ListChecks },
];

/** A line's title and the line under it, in words. */
function useLineText(places: FinancePlace[]) {
    const t = useT();
    const placeName = usePlaceName();
    const place = (kind: FinancePlace["kind"]) => placeName(places.find((p) => p.kind === kind));
    return (l: FinanceLine): [string, string] => {
        const from = placeName(places.find((p) => p.id === l.refId));
        const to = placeName(places.find((p) => p.id === l.toId));
        switch (l.kind) {
            case "day":
                return [
                    t("finance.lineDay").replace("{store}", l.label ?? ""),
                    t("finance.dayInto").replace("{place}", place("cash")),
                ];
            case "payout":
                return [
                    t("finance.linePayout").replace("{name}", l.label ?? ""),
                    t("finance.paidFrom").replace("{place}", place("bank")),
                ];
            case "check":
                return [
                    t(l.type === "opening" ? "finance.lineOpening" : "finance.lineCheck").replace(
                        "{place}",
                        from,
                    ),
                    "",
                ];
            case "move":
                return [
                    t("finance.lineMove").replace("{from}", from).replace("{to}", to),
                    l.note ?? "",
                ];
            case "in": {
                const source = SOURCES.find((x) => x === l.type) ?? "other";
                return [
                    t("finance.lineIn").replace("{source}", t(`finance.sources.${source}`)),
                    [t("finance.intoPlace").replace("{place}", from), l.note]
                        .filter(Boolean)
                        .join(" · "),
                ];
            }
            default:
                return [
                    l.title || t(TYPE_WORD[(l.type || "other") as keyof typeof TYPE_WORD]),
                    [l.label, from, l.note].filter(Boolean).join(" · "),
                ];
        }
    };
}

const LATEST = 5;

/** The latest lines (of one pocket, if given) in a thin grey frame, as Home's Latest orders; See all opens History. */
export function HistorySnippet({
    lines: all,
    places,
    pocket,
}: {
    lines: FinanceLine[] | undefined;
    places: FinancePlace[];
    pocket?: FinancePlace;
}) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const text = useLineText(places);
    const lines = all?.filter((l) => !pocket || touches(l, pocket)).slice(0, LATEST);
    return (
        <section className="space-y-2">
            <div className="flex items-center justify-between">
                <SectionLabel>{t("finance.history")}</SectionLabel>
                <Link
                    to="/$tenant/finance/lines"
                    params={{ tenant: slug }}
                    search={pocket ? { pocket: pocket.kind } : undefined}
                    className="px-1 text-sm font-semibold text-brand active:opacity-70"
                >
                    {t("store.seeAll")} ›
                </Link>
            </div>
            {!lines ? (
                <Skeleton className="h-40 rounded-2xl" />
            ) : (
                <div className="rounded-2xl bg-slate-200/70 p-1">
                    <div className="divide-y-2 divide-slate-100 rounded-xl bg-white px-3">
                        {lines.length === 0 ? (
                            <p className="py-4 text-gray-900">{t("finance.nothingYet")}</p>
                        ) : (
                            lines.map((l) => (
                                <LineRow
                                    key={`${l.kind}:${l.id}`}
                                    line={l}
                                    text={text(l)}
                                    day={formatDay(l.date, locale)}
                                />
                            ))
                        )}
                    </div>
                </div>
            )}
        </section>
    );
}

/** History: a month's lines by day, with a search and a filter (what, and which pocket). */
export function HistoryPage() {
    const t = useT();
    const [month, setMonth] = useMonth();
    const [search, setSearch] = useSearchText();
    const [typed] = useSearchParam("q");
    const [kind] = useSearchParam("kind");
    const [pocket] = useSearchParam("pocket");
    const setSearchParams = useSetSearch();
    const [filtering, setFiltering] = useState(false);
    const { data, error } = useFinance();
    const lines = useFinanceLines(month).data?.lines;
    const text = useLineText(data?.places ?? []);
    if (error && !data) return <LoadFailed error={error} />;
    const places = data?.places ?? [];
    const place = places.find((p) => p.kind === pocket);
    const q = typed.toLowerCase();
    const group = GROUPS.find((g) => g.value === kind);
    const shown = lines?.filter(
        (l) =>
            // An older address may name one kind on its own.
            (group ? flow(l) === group.flow : !kind || l.kind === kind) &&
            (!place || touches(l, place)) &&
            (!q || [...text(l), String(l.amount)].some((s) => s.toLowerCase().includes(q))),
    );
    const filtered = !!kind || !!place || !!q;
    return (
        <div className="space-y-3">
            <div className="flex gap-2">
                <div className="min-w-0 flex-1">
                    <SearchBox
                        value={search}
                        onChange={setSearch}
                        placeholder={t("finance.search")}
                        clearLabel={t("common.close")}
                    />
                </div>
                <FilterButton
                    active={!!kind || !!place}
                    label={t("common.filter")}
                    onClick={() => setFiltering(true)}
                />
            </div>
            <Stepper month={month} onChange={setMonth} />
            {shown && shown.length === 0 && filtered ? (
                <EmptyState title={t("common.noMatch")} />
            ) : (
                <History lines={shown} places={places} />
            )}
            <HistoryFilter
                open={filtering}
                onClose={() => setFiltering(false)}
                kind={kind}
                pocket={pocket}
                places={places}
                onChange={setSearchParams}
            />
        </div>
    );
}

/** The filter: what, and which pocket. */
function HistoryFilter({
    open,
    onClose,
    kind,
    pocket,
    places,
    onChange,
}: {
    open: boolean;
    onClose: () => void;
    kind: string;
    pocket: string;
    places: FinancePlace[];
    onChange: (patch: Record<string, string>) => void;
}) {
    const t = useT();
    const placeName = usePlaceName();
    return (
        <FilterSheet
            open={open}
            onClose={onClose}
            questions={[
                {
                    key: "kind",
                    label: t("finance.filterWhat"),
                    icon: <ListFilter {...rowIcon} />,
                    value: kind,
                    choices: [
                        { value: "", label: t("finance.everything"), icon: Layers },
                        ...GROUPS.map((g) => ({
                            value: g.value,
                            label: t(`finance.flow.${g.flow}`),
                            icon: g.icon,
                        })),
                    ],
                },
                {
                    key: "pocket",
                    label: t("finance.filterPocket"),
                    icon: <Wallet {...rowIcon} />,
                    value: pocket,
                    choices: [
                        { value: "", label: t("finance.allPockets"), icon: Layers },
                        ...places.map((p) => ({
                            value: p.kind,
                            label: placeName(p),
                            icon: POCKET_ICON[p.kind],
                        })),
                    ],
                },
            ]}
            onPick={(key, v) => onChange({ [key]: v })}
            onReset={kind || pocket ? () => onChange({ kind: "", pocket: "" }) : undefined}
        />
    );
}

export function Stepper({
    month,
    onChange,
    first,
}: {
    month: string;
    onChange: (m: string) => void;
    /** A later first month than the books' own. */
    first?: string;
}) {
    const t = useT();
    const locale = useLocale();
    const books = useFirstMonth();
    return (
        <MonthStepper
            month={month}
            first={first && first > books ? first : books}
            label={formatMonth(`${month}-01`, locale)}
            onChange={onChange}
            pick={{ title: t("store.pickMonth"), today: localDate(), locale }}
        />
    );
}

/** Lines grouped by day, newest first. */
function History({ lines, places }: { lines: FinanceLine[] | undefined; places: FinancePlace[] }) {
    const t = useT();
    const locale = useLocale();
    const text = useLineText(places);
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
                    <div className="divide-y-2 divide-slate-100 rounded-2xl bg-white px-4">
                        {d.lines.map((l) => (
                            <LineRow key={`${l.kind}:${l.id}`} line={l} text={text(l)} />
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
    in: ArrowUpRight,
    check: ListChecks,
};

/** A line; it opens where it came from (a day, a payslip) or its spending to change. `day` adds the date. */
function LineRow({
    line: l,
    text: [title, sub],
    day,
}: {
    line: FinanceLine;
    text: [string, string];
    day?: string;
}) {
    const slug = useSlug();
    const navigate = useNavigate();
    const { canWrite } = useAccess("finance");
    const to =
        l.kind === "day" && l.refId
            ? `/${slug}/store/${l.refId}/analytics/days/${l.id}`
            : l.kind === "payout" && l.refId && l.refDate
              ? `/${slug}/pay/${l.refDate}/${l.refId}`
              : l.kind === "check"
                ? `/${slug}/finance/checks/${l.id}`
                : canWrite && (l.kind === "spending" || l.kind === "move" || l.kind === "in")
                  ? `/${slug}/finance/entries/${l.id}`
                  : undefined;
    const Icon = KIND_ICON[l.kind];
    const t = useT();
    const under = [day, l.edited && t("finance.edited"), sub].filter(Boolean).join(" · ");
    const body = (
        <>
            <span className="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-full bg-slate-100 text-gray-900">
                <Icon size={16} />
            </span>
            <div className="min-w-0 flex-1">
                <p className="truncate text-[15px] font-semibold text-gray-900">{title}</p>
                {under && <p className="truncate text-[13px] text-gray-700">{under}</p>}
            </div>
            <div className="shrink-0 text-right">
                <Amount line={l} />
                <p className="text-[13px] text-gray-700">{t(`finance.flow.${flow(l)}`)}</p>
                {!!l.was && (
                    <p className="text-[13px] text-gray-700 line-through">{formatMoney(l.was)}</p>
                )}
            </div>
        </>
    );
    return to ? (
        <button
            type="button"
            onClick={() => void navigate({ to })}
            className="flex w-full items-start gap-3 py-3 text-left active:opacity-60"
        >
            {body}
        </button>
    ) : (
        <div className="flex items-start gap-3 py-3">{body}</div>
    );
}

function Amount({ line: l }: { line: FinanceLine }) {
    const t = useT();
    const money = "text-[15px] font-bold";
    if (l.kind === "check" && l.type !== "opening") {
        if (l.amount === 0)
            return <p className={`${money} text-gray-900`}>{t("finance.matched")}</p>;
        // A count below what was expected is money gone: red, not the black of money paid out.
        return l.amount > 0 ? (
            <p className={`${money} text-red-700`}>−{formatMoney(l.amount)}</p>
        ) : (
            <p className={`${money} text-green-700`}>+{formatMoney(-l.amount)}</p>
        );
    }
    const f = flow(l);
    if (f === "in") return <p className={`${money} text-green-700`}>+{formatMoney(l.amount)}</p>;
    return (
        <p className={`${money} text-gray-900`}>
            {f === "out" ? "−" : ""}
            {formatMoney(l.amount)}
        </p>
    );
}

type Flow = "in" | "out" | "move" | "check";

function flow(l: FinanceLine): Flow {
    if (l.kind === "day" || l.kind === "in") return "in";
    if (l.kind === "move" || l.kind === "check") return l.kind;
    return "out";
}
