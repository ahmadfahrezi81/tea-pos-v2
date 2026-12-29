import { addDays, formatDate, formatMoney, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { PocketInput, ReceiptInput, useFinance } from "@tea-pos/shell/pockets";
import { useFirstMonth } from "@tea-pos/shell/tenant";
import { DateInput } from "@tea-pos/ui/form/DateInput";
import { NumberInput } from "@tea-pos/ui/form/NumberInput";
import { PickInput } from "@tea-pos/ui/form/PickInput";
import { Segmented } from "@tea-pos/ui/form/Segmented";
import { CalendarDays, Pencil, Ruler } from "lucide-react";
import type { ReactNode } from "react";

import { useSeesPrices } from "./supply";
import { UNITS, useUnitWord, type Unit } from "./words";

/** A card of rows, as Finance's forms. */
export function Card({ children }: { children: ReactNode }) {
    return <div className="divide-y-2 divide-slate-100 rounded-2xl bg-white px-4">{children}</div>;
}

/** What an item is counted in. */
export function UnitInput({ value, onChange }: { value: Unit; onChange: (unit: Unit) => void }) {
    const t = useT();
    const word = useUnitWord();
    return (
        <PickInput
            rowIcon={Ruler}
            title={t("supply.unit")}
            label={t("supply.unit")}
            placeholder={t("supply.notSet")}
            value={value}
            onChange={(v) => onChange(v as Unit)}
            options={UNITS.map((u) => ({
                value: u,
                label: word(u).replace(/^./, (c) => c.toUpperCase()),
            }))}
        />
    );
}

/** A line typed in a form's card. */
export function TextRow({
    value,
    onChange,
    placeholder,
    maxLength,
    label,
}: {
    value: string;
    onChange: (v: string) => void;
    placeholder: string;
    /** Small, above the line. */
    label?: string;
    maxLength: number;
}) {
    return (
        <label className="flex min-h-14 items-center gap-3 py-2">
            <Pencil size={22} className="shrink-0 text-gray-700" />
            <span className="min-w-0 flex-1">
                {label && (
                    <span className="block text-[13px] leading-tight text-gray-700">{label}</span>
                )}
                <input
                    value={value}
                    onChange={(e) => onChange(e.target.value)}
                    placeholder={placeholder}
                    maxLength={maxLength}
                    enterKeyHint="done"
                    className="block w-full bg-transparent text-base text-gray-900 placeholder:text-gray-600 focus:outline-none"
                />
            </span>
        </label>
    );
}

/** The day something was bought, never ahead. */
export function DayInput({ value, onChange }: { value: string; onChange: (day: string) => void }) {
    const t = useT();
    const locale = useLocale();
    const today = localDate();
    const yesterday = addDays(today, -1);
    return (
        <DateInput
            rowIcon={CalendarDays}
            title={t("supply.pickDate")}
            value={value}
            onChange={onChange}
            text={
                value === today
                    ? t("store.today")
                    : value === yesterday
                      ? t("store.yesterday")
                      : formatDate(value, locale)
            }
            quick={[
                { label: t("store.today"), value: today },
                { label: t("store.yesterday"), value: yesterday },
            ]}
            max={today}
            firstMonth={useFirstMonth()}
            locale={locale}
        />
    );
}

export type Cost = {
    total: number | null;
    from: string;
    photo?: string;
    /** The photo is the one the purchase was filled in from, shown above. */
    read?: boolean;
};

type CostProps = {
    value: Cost;
    onChange: (change: Partial<Cost>) => void;
    /** Skippable: the pocket and receipt show once there is a total. */
    optional?: boolean;
    /** The total is the whole receipt's, with things on it that are left out. */
    whole?: boolean;
};

/** What it cost: the total, then where it was paid from and the receipt. */
export function CostCard(props: CostProps) {
    return (
        <Card>
            <CostRows {...props} />
        </Card>
    );
}

/** The same as rows of a card. */
function CostRows({ value, onChange, optional = false, whole = false }: CostProps) {
    const t = useT();
    const places = useFinance().data?.places ?? [];
    return (
        <>
            <div className="py-3">
                <p className="text-[15px] font-semibold text-gray-900">{t("supply.total")}</p>
                <NumberInput
                    bare
                    currency
                    label={t("supply.total")}
                    value={value.total}
                    onChange={(total) => onChange({ total })}
                />
                <p className="text-sm text-gray-700">
                    {t(
                        optional && !value.total
                            ? "supply.totalSkip"
                            : whole
                              ? "supply.totalWhole"
                              : "supply.totalNeeded",
                    )}
                </p>
            </div>
            {(!optional || !!value.total) && (
                <div className="py-1">
                    <PocketInput
                        places={places}
                        label={t("finance.from")}
                        value={value.from || (places[0]?.id ?? "")}
                        onChange={(from) => onChange({ from })}
                    />
                    {!value.read && <ReceiptInput onChange={(photo) => onChange({ photo })} />}
                </div>
            )}
        </>
    );
}

/** The cost as sent; none without a total. The first pocket (the cash) unless another was picked. */
export function useCostBody() {
    // The Tea-Center may not ask Finance.
    const places = useFinance(useSeesPrices()).data?.places;
    return (c: Cost) => {
        const from = c.from || places?.[0]?.id;
        return c.total && from ? { total: c.total, from, photo: c.photo } : undefined;
    };
}

/** A question with two short answers. */
export function YesNo({
    question,
    yes,
    no,
    value,
    onChange,
}: {
    question: string;
    yes: string;
    no: string;
    value: boolean;
    onChange: (v: boolean) => void;
}) {
    return (
        <div className="space-y-2 py-3">
            <p className="text-[15px] text-gray-900">{question}</p>
            <Segmented
                choices={[
                    { value: "yes", label: yes },
                    { value: "no", label: no },
                ]}
                value={value ? "yes" : "no"}
                onChange={(v) => onChange(v === "yes")}
            />
        </div>
    );
}

/** Whether a pocket's missing money was this cost, so it is not counted twice. */
export function MissingQuestion({
    missing,
    value,
    onChange,
}: {
    missing: { at: string; amount: number };
    value: boolean;
    onChange: (v: boolean) => void;
}) {
    const t = useT();
    const locale = useLocale();
    return (
        <YesNo
            question={t("supply.askMissing")
                .replace("{amount}", formatMoney(missing.amount))
                .replace("{date}", formatDate(missing.at, locale))}
            yes={t("supply.yes")}
            no={t("supply.no")}
            value={value}
            onChange={onChange}
        />
    );
}
