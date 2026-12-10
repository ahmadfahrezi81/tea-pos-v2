import { formatMoney } from "@tea-pos/format";
import { useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { NumberInput } from "@tea-pos/ui/form/NumberInput";
import { IconBox, PickInput } from "@tea-pos/ui/form/PickInput";
import { Segmented } from "@tea-pos/ui/form/Segmented";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useRouter } from "@tanstack/react-router";
import { CircleHelp, Tag } from "lucide-react";
import { useState } from "react";

import { blank, EntryFields } from "./EntryForm";
import {
    pocketKind,
    SPENDING_TYPES,
    TYPE_WORD,
    useFinance,
    usePlaceName,
    useSaveCheck,
    type FinancePlace,
    type SpendingType,
} from "./finance";
import { POCKET_ICON, TYPE_ICON } from "./Pockets";

const NOT_SURE = "notSure";

/**
 * One pocket at a time, two ways: Set balance (what is really there now; a gap later on is spending nobody
 * typed, given a type in a tap, or Not recorded) or Add money (money from outside, like the owner's).
 */
export function BalanceCheck() {
    const t = useT();
    const placeName = usePlaceName();
    const { data, error } = useFinance();
    const [pocket] = useSearchParam("pocket");
    const [kind, setKind] = useState(pocketKind(pocket));
    const [mode, setMode] = useState<"set" | "add">("set");
    if (error && !data) return <LoadFailed error={error} />;
    const place = data?.places.find((p) => p.kind === kind) ?? data?.places[0];
    if (!data || !place) return <Skeleton className="h-96 rounded-2xl" />;
    return (
        <div className="space-y-3">
            <p className="px-1 text-[16px] text-gray-900">{t("finance.checkHelp")}</p>
            <div className="space-y-2 rounded-2xl bg-white p-3">
                <Segmented
                    value={place.kind}
                    onChange={setKind}
                    choices={data.places.map((p) => ({
                        value: p.kind,
                        label: placeName(p),
                        icon: POCKET_ICON[p.kind],
                    }))}
                />
                <Segmented
                    value={mode}
                    onChange={setMode}
                    choices={[
                        { value: "set", label: t("finance.setBalance") },
                        { value: "add", label: t("finance.addMoney") },
                    ]}
                />
            </div>
            {mode === "set" ? (
                <SetBalance key={place.id} place={place} />
            ) : (
                <EntryFields
                    mode="in"
                    fixed
                    places={data.places}
                    initial={blank("in", data.places, place)}
                    saveLabel={t("finance.saveIn")}
                />
            )}
        </div>
    );
}

function SetBalance({ place }: { place: FinancePlace }) {
    const t = useT();
    const router = useRouter();
    const save = useSaveCheck();
    const [counted, setCounted] = useState<number | null>(null);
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
                {counted !== null && !first && (
                    <div className="py-1">
                        <div className="flex min-h-14 items-center justify-between gap-3">
                            <span className="text-base text-gray-900">{t("finance.gap")}</span>
                            <span
                                className={`text-[16px] font-bold ${gap > 0 ? "text-red-700" : gap < 0 ? "text-green-700" : "text-gray-900"}`}
                            >
                                {gap > 0
                                    ? t("finance.missing").replace("{amount}", formatMoney(gap))
                                    : gap < 0
                                      ? t("finance.extra").replace("{amount}", formatMoney(-gap))
                                      : t("finance.matched")}
                            </span>
                        </div>
                        {gap > 0 && (
                            <PickInput
                                rowIcon={Tag}
                                title={t("finance.gapType")}
                                placeholder={t("finance.gapType")}
                                value={type}
                                onChange={(v) => setType(v as SpendingType | typeof NOT_SURE)}
                                options={[
                                    {
                                        value: NOT_SURE,
                                        label: t("finance.notSure"),
                                        leading: <IconBox icon={CircleHelp} />,
                                    },
                                    ...SPENDING_TYPES.map((x) => ({
                                        value: x,
                                        label: t(TYPE_WORD[x]),
                                        leading: <IconBox icon={TYPE_ICON[x]} />,
                                    })),
                                ]}
                            />
                        )}
                    </div>
                )}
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
