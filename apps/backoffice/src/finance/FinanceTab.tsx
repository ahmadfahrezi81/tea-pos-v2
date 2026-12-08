import { formatCalendarDay, formatMoney, formatMonth, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { rowIcon, SettingsGroup, SettingsRow } from "@tea-pos/shell/Settings";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { TextInput } from "@tea-pos/ui/form/TextInput";
import { ActionButton } from "@tea-pos/ui/ActionButton";
import { MonthStepper } from "@tea-pos/ui/MonthStepper";
import { Panel } from "@tea-pos/ui/Panel";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Link, useNavigate } from "@tanstack/react-router";
import { ArrowLeftRight, Landmark, ListChecks, Lock, Receipt, Wallet } from "lucide-react";
import { useState } from "react";

import {
    TYPE_WORD,
    useFinance,
    useFinanceLines,
    useSavePlace,
    type FinanceLine,
    type FinancePlace,
} from "./finance";

const isMonth = (m: string) => /^\d{4}-(0[1-9]|1[0-2])$/.test(m);

/** The month in the address (`?month=2026-11`), or this one. */
function useMonth() {
    const [param, setParam] = useSearchParam("month");
    const thisMonth = localDate().slice(0, 7);
    const month = isMonth(param) && param <= thisMonth ? param : thisMonth;
    return [month, (m: string) => setParam(m === thisMonth ? "" : m)] as const;
}

/** Finance: where the money is, the month's in and out, and the latest lines. Backoffice admins only. */
export function FinanceTab() {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const { level } = useAccess();
    const [month, setMonth] = useMonth();
    const { data, error } = useFinance(month);
    const lines = useFinanceLines(month).data?.lines;
    if (level !== "admin") return <EmptyState icon={Lock} title={t("finance.onlyAdmins")} />;
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <FinanceSkeleton />;
    if (data.places.length === 0) return <Setup />;
    const m = data.month;
    return (
        <div className="space-y-4">
            <div className="grid grid-cols-2 gap-3">
                {data.places.map((p) => (
                    <PlaceCard key={p.id} place={p} />
                ))}
            </div>
            <SettingsGroup>
                <SettingsRow
                    to={`/${slug}/finance/spending`}
                    icon={<Receipt {...rowIcon} />}
                    label={t("finance.spending")}
                />
                <SettingsRow
                    to={`/${slug}/finance/move`}
                    icon={<ArrowLeftRight {...rowIcon} />}
                    label={t("finance.moveMoney")}
                />
                <SettingsRow
                    to={`/${slug}/finance/check`}
                    icon={<ListChecks {...rowIcon} />}
                    label={t("finance.check")}
                />
            </SettingsGroup>
            <MonthStepper
                month={month}
                label={formatMonth(`${month}-01`, locale)}
                onChange={setMonth}
                pick={{ title: t("finance.month"), today: localDate(), locale }}
            />
            <Panel>
                <MoneyRow label={t("finance.in")} amount={m.in} tone="text-green-700" />
                <MoneyRow
                    label={t("finance.out")}
                    amount={m.out.reduce((n, o) => n + o.amount, 0)}
                />
                {m.notRecorded !== 0 && (
                    <MoneyRow
                        label={t("finance.notRecorded")}
                        amount={m.notRecorded}
                        tone="text-red-700"
                    />
                )}
                <div className="border-t-2 border-slate-100 pt-3">
                    <MoneyRow label={t("finance.left")} amount={m.left} big />
                    <p className="px-1 text-sm text-gray-700">
                        {t("finance.lastMonth").replace(
                            "{amount}",
                            formatMoney(data.lastMonth.left),
                        )}
                    </p>
                </div>
            </Panel>
            {m.out.length > 0 && <OutByType out={m.out} />}
            <section className="space-y-2">
                <div className="flex items-center justify-between pr-1">
                    <SectionLabel>{t("finance.latest")}</SectionLabel>
                    {lines && lines.length > 5 && (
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
                <Lines lines={lines?.slice(0, 5)} />
            </section>
        </div>
    );
}

function MoneyRow({
    label,
    amount,
    tone = "text-gray-900",
    big = false,
}: {
    label: string;
    amount: number;
    tone?: string;
    big?: boolean;
}) {
    return (
        <div className="flex items-baseline justify-between gap-3 px-1">
            <span className={`${big ? "text-[17px] font-semibold" : "text-[16px]"} text-gray-900`}>
                {label}
            </span>
            <span className={`${big ? "text-[22px]" : "text-[17px]"} font-bold ${tone}`}>
                {formatMoney(amount)}
            </span>
        </div>
    );
}

function PlaceCard({ place }: { place: FinancePlace }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const Icon = place.kind === "cash" ? Wallet : Landmark;
    const checked = place.checkedAt && localDate(place.checkedAt);
    return (
        <Link
            to="/$tenant/finance/places"
            params={{ tenant: slug }}
            className="flex min-w-0 flex-col gap-1 rounded-2xl bg-white p-3 active:bg-slate-50"
        >
            <span className="flex items-center gap-1.5 text-[15px] font-semibold text-gray-900">
                <Icon size={18} className="shrink-0 text-brand" />
                <span className="truncate">{place.name}</span>
            </span>
            {place.balance === undefined ? (
                <span className="text-[15px] font-semibold text-amber-700">
                    {t("finance.countToStart")}
                </span>
            ) : (
                <span className="text-[20px] leading-tight font-bold tracking-tight text-gray-900">
                    {formatMoney(place.balance)}
                </span>
            )}
            {checked && (
                <span className="text-xs text-gray-700">
                    {checked === localDate()
                        ? t("finance.checkedToday")
                        : t("finance.checkedOn").replace(
                              "{date}",
                              formatCalendarDay(checked, locale, "dayMonth"),
                          )}
                </span>
            )}
        </Link>
    );
}

function OutByType({ out }: { out: { type: keyof typeof TYPE_WORD; amount: number }[] }) {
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

/** A month's lines; each opens where it came from (a day, a payslip) or its spending to change. */
function Lines({ lines }: { lines: FinanceLine[] | undefined }) {
    const t = useT();
    if (!lines) return <Skeleton className="h-40 rounded-2xl" />;
    if (lines.length === 0) return <EmptyState title={t("finance.nothingYet")} />;
    return (
        <div className="divide-y-2 divide-slate-100 rounded-2xl bg-white px-4">
            {lines.map((l) => (
                <LineRow key={`${l.kind}:${l.id}`} line={l} />
            ))}
        </div>
    );
}

function LineRow({ line: l }: { line: FinanceLine }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const navigate = useNavigate();
    const title =
        l.kind === "day"
            ? t("finance.lineDay").replace("{store}", l.label ?? "")
            : l.kind === "payout"
              ? t("finance.linePayout").replace("{name}", l.label ?? "")
              : l.kind === "check"
                ? t("finance.lineCheck").replace("{place}", l.label ?? "")
                : l.kind === "move"
                  ? (l.label ?? "")
                  : [t(TYPE_WORD[(l.type || "other") as keyof typeof TYPE_WORD]), l.label]
                        .filter(Boolean)
                        .join(" · ");
    const to =
        l.kind === "day" && l.refId
            ? `/${slug}/store/${l.refId}/analytics/days/${l.id}`
            : l.kind === "payout" && l.refId && l.refDate
              ? `/${slug}/pay/${l.refDate}/${l.refId}`
              : l.kind === "spending" || l.kind === "move"
                ? `/${slug}/finance/entries/${l.id}`
                : undefined;
    const amount =
        l.kind === "check" ? (
            l.amount === 0 ? (
                <span className="text-[15px] font-semibold text-gray-700">
                    {t("finance.matched")}
                </span>
            ) : l.amount > 0 ? (
                <span className="text-right text-[15px] font-bold text-red-700">
                    {t("finance.missing").replace("{amount}", formatMoney(l.amount))}
                </span>
            ) : (
                <span className="text-right text-[15px] font-bold text-green-700">
                    {t("finance.extra").replace("{amount}", formatMoney(-l.amount))}
                </span>
            )
        ) : (
            <span
                className={`text-[16px] font-bold ${l.kind === "day" ? "text-green-700" : l.kind === "move" ? "text-gray-900" : "text-red-700"}`}
            >
                {l.kind === "day" ? "+" : l.kind === "move" ? "" : "−"}
                {formatMoney(l.amount)}
            </span>
        );
    const body = (
        <>
            <div className="min-w-0 flex-1">
                <p className="truncate text-[16px] font-medium text-gray-900">{title}</p>
                <p className="truncate text-sm text-gray-700">
                    {[formatCalendarDay(l.date, locale, "short"), l.note]
                        .filter(Boolean)
                        .join(" · ")}
                </p>
            </div>
            <div className="shrink-0">{amount}</div>
        </>
    );
    return to ? (
        <button
            type="button"
            onClick={() => void navigate({ to })}
            className="flex w-full items-center gap-3 py-3.5 text-left active:opacity-60"
        >
            {body}
        </button>
    ) : (
        <div className="flex items-center gap-3 py-3.5">{body}</div>
    );
}

/** The first visit: Cash in hand (closed days come in here) and one bank (pay is paid from it). */
function Setup() {
    const t = useT();
    const save = useSavePlace();
    const [bank, setBank] = useState("");
    return (
        <div className="space-y-4 rounded-2xl bg-white p-4">
            <div className="space-y-1">
                <p className="text-[20px] font-bold text-gray-900">{t("finance.setupTitle")}</p>
                <p className="text-[16px] text-gray-900">{t("finance.setupBody")}</p>
            </div>
            <div className="flex items-center gap-3 rounded-2xl bg-slate-50 p-3">
                <Wallet size={22} className="text-brand" />
                <span className="text-[17px] font-semibold text-gray-900">
                    {t("finance.cashInHand")}
                </span>
            </div>
            <div className="space-y-1.5">
                <SectionLabel inset={false}>{t("finance.bankName")}</SectionLabel>
                <TextInput
                    value={bank}
                    onChange={setBank}
                    placeholder={t("finance.bankPlaceholder")}
                />
            </div>
            <ActionButton
                action={async () => {
                    await save.mutateAsync({
                        name: t("finance.cashInHand"),
                        kind: "cash",
                        getsDays: true,
                    });
                    await save.mutateAsync({
                        name: bank.trim() || t("finance.bankPlaceholder"),
                        kind: "bank",
                        paysPayouts: true,
                    });
                }}
                className="flex w-full items-center justify-center rounded-xl bg-brand py-4 text-base font-semibold text-white active:scale-[0.98]"
            >
                {t("finance.start")}
            </ActionButton>
        </div>
    );
}

function FinanceSkeleton() {
    return (
        <div className="space-y-4">
            <div className="grid grid-cols-2 gap-3">
                <Skeleton className="h-24 rounded-2xl" />
                <Skeleton className="h-24 rounded-2xl" />
            </div>
            <Skeleton className="h-36 rounded-2xl" />
            <Skeleton className="h-40 rounded-2xl" />
        </div>
    );
}

/** Every line of a month. */
export function MonthLines() {
    const t = useT();
    const locale = useLocale();
    const [month, setMonth] = useMonth();
    const lines = useFinanceLines(month).data?.lines;
    return (
        <div className="space-y-3">
            <MonthStepper
                month={month}
                label={formatMonth(`${month}-01`, locale)}
                onChange={setMonth}
                pick={{ title: t("finance.month"), today: localDate(), locale }}
            />
            <Lines lines={lines} />
        </div>
    );
}
