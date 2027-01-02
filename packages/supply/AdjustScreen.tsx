import { useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useRouter } from "@tanstack/react-router";
import { useState } from "react";

import { ItemIcon } from "./icons";
import { Stepper } from "./Stepper";
import { guessOf, isBelow, useSaveCheck, useSupply, type SupplyItem } from "./supply";
import { stepOf, useAmount, useUnitWord } from "./words";

/** How many are left of one item, to put right, up or down; never a purchase. */
export function AdjustScreen({ id }: { id: string }) {
    const t = useT();
    const { data, error } = useSupply();
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-48 rounded-2xl" />;
    const item = data.items.find((i) => i.id === id);
    if (!item) return <EmptyState title={t("errors.supply_item_not_found")} />;
    return (
        <>
            <HeaderTitle>{item.name}</HeaderTitle>
            <Adjust item={item} />
        </>
    );
}

function Adjust({ item: i }: { item: SupplyItem }) {
    const t = useT();
    const router = useRouter();
    const amount = useAmount();
    const word = useUnitWord();
    const save = useSaveCheck();
    /** Unset: not touched, so it follows what is left. */
    const [typed, setTyped] = useState<number | null>();
    // Below zero: the number is what is missing.
    const now = isBelow(i) ? null : guessOf(i);
    const value = typed === undefined ? now : typed;
    const question = t("supply.howManyLeft").replace("{unit}", word(i.unit, 2));
    return (
        <div className="space-y-3">
            <div className="space-y-3 rounded-2xl bg-white p-4">
                <div className="flex items-center gap-3">
                    <ItemIcon item={i} size={44} />
                    <div className="min-w-0">
                        <p className="text-[15px] font-semibold text-gray-900">{i.name}</p>
                        <p className="text-base text-gray-900">{question}</p>
                    </div>
                </div>
                <Stepper step={stepOf(i.unit)} label={question} value={value} onChange={setTyped} />
            </div>
            {now !== null && value !== now && (
                <p className="px-1 text-[15px] text-gray-900">
                    {t("supply.guessed").replace("{n}", amount(now, i.unit))}
                </p>
            )}
            <FormFooter
                label={t("common.save")}
                busyLabel={t("supply.saving")}
                disabled={value === null || value === now}
                onSubmit={async () => {
                    if (value === null) return false;
                    await save.mutateAsync({ lines: [{ itemId: i.id, counted: value }] });
                    router.history.back();
                }}
            />
        </div>
    );
}
