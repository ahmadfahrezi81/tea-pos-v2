import { formatMoney } from "@tea-pos/format";
import { useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { NumberInput } from "@tea-pos/ui/form/NumberInput";
import { PickInput } from "@tea-pos/ui/form/PickInput";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useRouter } from "@tanstack/react-router";
import { CircleHelp, CirclePlus, Scale, Tag, Wallet } from "lucide-react";
import { useState, type ReactNode } from "react";

import { blank, EntryFields } from "./EntryForm";
import {
    pocketKind,
    OURS,
    SPENDING_TYPES,
    TYPE_WORD,
    useFinance,
    usePlaceName,
    useSaveCheck,
    type FinancePlace,
    type SpendingType,
} from "./finance";
import { POCKET_ICON, POCKET_TONE, TYPE_ICON } from "./Pockets";

const NOT_SURE = "notSure";

/**
 * One card, as Move money: the amount, then the pocket and what to do as rows. Set balance (what is
 * really there now; a gap later on is spending nobody typed, given a type in a tap, or Not recorded) or
 * Add money (money from outside, like the owner's). The amount stays when either changes.
 */
export function BalanceCheck() {
    const t = useT();
    const placeName = usePlaceName();
    const { data, error } = useFinance();
    const [pocket] = useSearchParam("pocket");
    const [kind, setKind] = useState(pocketKind(pocket));
    const [mode, setMode] = useState<"set" | "add">("set");
    const [amount, setAmount] = useState<number | null>(null);
    if (error && !data) return <LoadFailed error={error} />;
    const place = data?.places.find((p) => p.kind === kind) ?? data?.places[0];
    if (!data || !place) return <Skeleton className="h-96 rounded-2xl" />;
    const head = (
        <>
            <PickInput
                rowIcon={Wallet}
                title={t("finance.pickPocket")}
                label={t("finance.pocket")}
                placeholder={t("finance.pickPocket")}
                value={place.kind}
                onChange={(v) => setKind(v as typeof kind)}
                options={data.places.map((p) => ({
                    value: p.kind,
                    label: placeName(p),
                    icon: POCKET_ICON[p.kind],
                    tone: POCKET_TONE[p.kind],
                    detail: formatMoney(p.balance),
                }))}
            />
            <PickInput
                rowIcon={Scale}
                title={t("finance.whatToDo")}
                placeholder={t("finance.whatToDo")}
                value={mode}
                onChange={(v) => setMode(v as typeof mode)}
                options={[
                    {
                        value: "set",
                        label: t("finance.setBalance"),
                        sub: t("finance.setBalanceHelp"),
                        icon: Scale,
                    },
                    {
                        value: "add",
                        label: t("finance.addMoney"),
                        sub: t("finance.addMoneyHelp"),
                        icon: CirclePlus,
                    },
                ]}
            />
        </>
    );
    return mode === "set" ? (
        <SetBalance
            key={place.id}
            place={place}
            head={head}
            counted={amount}
            setCounted={setAmount}
        />
    ) : (
        <EntryFields
            mode="in"
            fixed
            head={head}
            places={data.places}
            initial={{ ...blank("in", data.places, place), amount }}
            onAmount={setAmount}
            saveLabel={t("finance.saveIn")}
        />
    );
}

function SetBalance({
    place,
    head,
    counted,
    setCounted,
}: {
    place: FinancePlace;
    head: ReactNode;
    counted: number | null;
    setCounted: (v: number | null) => void;
}) {
    const t = useT();
    const router = useRouter();
    const save = useSaveCheck();
    const [type, setType] = useState<SpendingType | typeof NOT_SURE>(NOT_SURE);
    // The first count only sets where the pocket starts: no gap to explain.
    const first = !place.checkedAt;
    const gap = counted === null || first ? 0 : place.balance - counted;
    return (
        <>
            <div className="divide-y-2 divide-slate-100 rounded-2xl bg-white px-4">
                <div className="space-y-0.5 py-3">
                    <NumberInput bare currency value={counted} onChange={setCounted} />
                    <p className="text-[15px] text-gray-900">
                        {first
                            ? t("finance.firstSet")
                            : t("finance.appSays").replace("{amount}", formatMoney(place.balance))}
                    </p>
                </div>
                <div className="py-1">
                    {head}
                    {counted !== null && !first && (
                        <>
                            <div className="flex min-h-14 items-center justify-between gap-3">
                                <span className="text-base text-gray-900">{t("finance.gap")}</span>
                                <span
                                    className={`text-[16px] font-bold ${gap > 0 ? "text-red-700" : gap < 0 ? "text-green-700" : "text-gray-900"}`}
                                >
                                    {gap > 0
                                        ? t("finance.missing").replace("{amount}", formatMoney(gap))
                                        : gap < 0
                                          ? t("finance.extra").replace(
                                                "{amount}",
                                                formatMoney(-gap),
                                            )
                                          : t("finance.matched")}
                                </span>
                            </div>
                            {gap > 0 && (
                                <PickInput
                                    rowIcon={Tag}
                                    title={t("finance.gapType")}
                                    label={t("finance.gapType")}
                                    placeholder={t("finance.notSure")}
                                    value={type}
                                    onChange={(v) => setType(v as SpendingType | typeof NOT_SURE)}
                                    options={[
                                        {
                                            value: NOT_SURE,
                                            label: t("finance.notSure"),
                                            icon: CircleHelp,
                                        },
                                        // Something else needs its own name; Not sure covers it here.
                                        ...[
                                            ...SPENDING_TYPES.filter((x) => x !== "other"),
                                            OURS,
                                        ].map((x) => ({
                                            value: x,
                                            label: t(TYPE_WORD[x]),
                                            icon: TYPE_ICON[x],
                                        })),
                                    ]}
                                />
                            )}
                        </>
                    )}
                </div>
            </div>
            <FormFooter
                label={t("finance.saveCheck")}
                busyLabel={t("finance.saving")}
                disabled={counted === null}
                onSubmit={async () => {
                    await save.mutateAsync([
                        {
                            placeId: place.id,
                            counted: counted ?? 0,
                            // Not sure: the gap goes to Not recorded.
                            explained: gap > 0 && type !== NOT_SURE ? [{ type, amount: gap }] : [],
                        },
                    ]);
                    router.history.back();
                }}
            />
        </>
    );
}
