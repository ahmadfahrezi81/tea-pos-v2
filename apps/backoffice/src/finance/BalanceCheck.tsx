import { formatMoney } from "@tea-pos/format";
import { useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { NumberInput } from "@tea-pos/ui/form/NumberInput";
import { SelectInput } from "@tea-pos/ui/form/SelectInput";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useRouter } from "@tanstack/react-router";
import { X } from "lucide-react";
import { useState } from "react";

import {
    SPENDING_TYPES,
    TYPE_WORD,
    useFinance,
    usePlaceName,
    useSaveCheck,
    type FinancePlace,
    type SpendingType,
} from "./finance";

type Explanation = { type: SpendingType; amount: number | null };
type Count = { counted: number | null; explained: Explanation[] };

/** A balance check: count each place; a gap can be explained in a tap, the rest is Not recorded. */
export function BalanceCheck() {
    const t = useT();
    const router = useRouter();
    const { data, error } = useFinance();
    const save = useSaveCheck();
    const [pocket] = useSearchParam("pocket");
    const [counts, setCounts] = useState<Record<string, Count>>({});
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-96 rounded-2xl" />;
    // Opened from a pocket: only that one is counted.
    const places = data.places.filter((p) => !pocket || p.kind === pocket);
    const counted = places.filter((p) => counts[p.id]?.counted != null);
    return (
        <div className="space-y-3">
            <p className="px-1 text-[16px] text-gray-900">{t("finance.checkHelp")}</p>
            {places.map((p) => (
                <PlaceCount
                    key={p.id}
                    place={p}
                    count={counts[p.id] ?? { counted: null, explained: [] }}
                    onChange={(c) => setCounts({ ...counts, [p.id]: c })}
                />
            ))}
            <FormFooter
                label={t("finance.saveCheck")}
                busyLabel={t("finance.saving")}
                disabled={counted.length === 0}
                onSubmit={async () => {
                    await save.mutateAsync(
                        counted.map((p) => {
                            const c = counts[p.id]!;
                            // Explanations count only while something is missing (they hide otherwise).
                            const missing = p.balance !== undefined && p.balance > (c.counted ?? 0);
                            return {
                                placeId: p.id,
                                counted: c.counted ?? 0,
                                explained: missing
                                    ? c.explained
                                          .filter((x) => x.amount)
                                          .map((x) => ({ type: x.type, amount: x.amount ?? 0 }))
                                    : [],
                            };
                        }),
                    );
                    router.history.back();
                }}
            />
        </div>
    );
}

function PlaceCount({
    place,
    count,
    onChange,
}: {
    place: FinancePlace;
    count: Count;
    onChange: (c: Count) => void;
}) {
    const t = useT();
    const name = usePlaceName()(place);
    const expected = place.balance;
    const gap = expected !== undefined && count.counted !== null ? expected - count.counted : 0;
    const explained = count.explained.reduce((n, x) => n + (x.amount ?? 0), 0);
    const setExplained = (explained: Explanation[]) => onChange({ ...count, explained });
    return (
        <div className="space-y-3 rounded-2xl bg-white p-4">
            <div className="space-y-0.5">
                <p className="text-[18px] font-bold text-gray-900">{name}</p>
                <p className="text-[15px] text-gray-700">
                    {expected === undefined
                        ? t("finance.firstCount")
                        : t("finance.expected").replace("{amount}", formatMoney(expected))}
                </p>
            </div>
            <NumberInput
                value={count.counted}
                onChange={(counted) => onChange({ ...count, counted })}
                currency
            />
            {count.counted !== null && expected !== undefined && (
                <p
                    className={`text-[16px] font-bold ${gap > 0 ? "text-red-700" : gap < 0 ? "text-green-700" : "text-gray-900"}`}
                >
                    {gap > 0
                        ? t("finance.missing").replace("{amount}", formatMoney(gap))
                        : gap < 0
                          ? t("finance.extra").replace("{amount}", formatMoney(-gap))
                          : t("finance.matched")}
                </p>
            )}
            {gap > 0 && (
                <div className="space-y-2 border-t-2 border-slate-100 pt-3">
                    <p className="text-[15px] font-semibold text-gray-900">
                        {t("finance.explain")}
                    </p>
                    {count.explained.map((x, i) => (
                        <div key={i} className="flex items-center gap-2">
                            <div className="w-36 shrink-0">
                                <SelectInput
                                    options={SPENDING_TYPES.map((s) => ({
                                        value: s,
                                        label: t(TYPE_WORD[s]),
                                    }))}
                                    value={x.type}
                                    onChange={(type) =>
                                        setExplained(
                                            count.explained.map((y, j) =>
                                                j === i ? { ...y, type: type as SpendingType } : y,
                                            ),
                                        )
                                    }
                                />
                            </div>
                            <div className="min-w-0 flex-1">
                                <NumberInput
                                    value={x.amount}
                                    onChange={(amount) =>
                                        setExplained(
                                            count.explained.map((y, j) =>
                                                j === i ? { ...y, amount } : y,
                                            ),
                                        )
                                    }
                                />
                            </div>
                            <button
                                type="button"
                                aria-label={t("common.remove")}
                                onClick={() =>
                                    setExplained(count.explained.filter((_, j) => j !== i))
                                }
                                className="flex size-10 shrink-0 items-center justify-center rounded-full text-gray-700 active:bg-slate-100"
                            >
                                <X size={20} />
                            </button>
                        </div>
                    ))}
                    <button
                        type="button"
                        onClick={() =>
                            setExplained([...count.explained, { type: "other", amount: null }])
                        }
                        className="rounded-xl bg-slate-100 px-4 py-2.5 text-[15px] font-semibold text-gray-900"
                    >
                        {t("finance.addExplain")}
                    </button>
                    {gap - explained > 0 && (
                        <p className="text-[15px] text-gray-900">
                            {t("finance.rest").replace("{amount}", formatMoney(gap - explained))}
                        </p>
                    )}
                </div>
            )}
        </div>
    );
}
