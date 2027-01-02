import { formatCount } from "@tea-pos/format";
import { useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Navigate, useRouter } from "@tanstack/react-router";
import { useState } from "react";

import { CountRow } from "./CountRow";
import { SubLine } from "./ItemRow";
import { guessOf, isBelow, useSaveCheck, useSupply, type SupplyItem } from "./supply";
import { useUnitWord } from "./words";

/** What the app thinks; nothing when more was sold than it knew of: 0 would be saved unseen. */
const filledIn = (i: SupplyItem) => (isBelow(i) ? null : guessOf(i));

/** The stock check: how many are left of every item, filled in with what the app thinks, one Save. */
export function CheckScreen() {
    const t = useT();
    const slug = useSlug();
    const { canWrite } = useAccess();
    const { data, error } = useSupply();
    // VIP's message opens this for a guest too.
    if (!canWrite) return <Navigate to={`/${slug}/supply` as string} replace />;
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-96 rounded-2xl" />;
    if (data.items.length === 0) return <EmptyState title={t("supply.emptyTitle")} />;
    return <CheckForm items={data.items} />;
}

function CheckForm({ items }: { items: SupplyItem[] }) {
    const t = useT();
    const router = useRouter();
    const word = useUnitWord();
    const save = useSaveCheck();
    // Something sold meanwhile must not move the rows under a finger.
    const [order] = useState(() => items.map((i) => i.id));
    /** What was typed; the rest follows the app's own number. */
    const [typed, setTyped] = useState<Record<string, number | null>>({});
    const rows = order.flatMap((id) => items.find((i) => i.id === id) ?? []);
    const valueOf = (i: SupplyItem) => (i.id in typed ? typed[i.id]! : filledIn(i));
    // One without a guess stays empty, and is left out until it has a number.
    const lines = rows.flatMap((i) => {
        const counted = valueOf(i);
        return counted === null ? [] : [{ itemId: i.id, counted }];
    });
    const changed = rows.filter((i) => valueOf(i) !== null && valueOf(i) !== filledIn(i)).length;
    return (
        <div className="space-y-3">
            <p className="px-1 text-[15px] text-gray-900">{t("supply.checkHelp")}</p>
            <div className="divide-y-2 divide-slate-100 rounded-2xl bg-white px-3">
                {rows.map((i) => {
                    const guess = filledIn(i);
                    const value = valueOf(i);
                    return (
                        <CountRow
                            key={i.id}
                            item={i}
                            value={value}
                            onChange={(v) => setTyped((all) => ({ ...all, [i.id]: v }))}
                            sub={
                                guess !== null && value !== guess ? (
                                    <SubLine tone="brand">
                                        {t("supply.guessed").replace("{n}", formatCount(guess))}
                                    </SubLine>
                                ) : value === null && isBelow(i) ? (
                                    <SubLine tone="brand">{t("supply.countIt")}</SubLine>
                                ) : (
                                    <SubLine>
                                        {guess === null && value === null
                                            ? t("supply.neverCounted")
                                            : word(i.unit, value ?? 0)}
                                    </SubLine>
                                )
                            }
                        />
                    );
                })}
            </div>
            <FormFooter
                label={
                    changed
                        ? t("supply.saveChanged").replace("{n}", String(changed))
                        : t("supply.saveCheck")
                }
                busyLabel={t("supply.saving")}
                disabled={lines.length === 0}
                onSubmit={async () => {
                    await save.mutateAsync({ stockCheck: true, lines });
                    router.history.back();
                }}
            />
        </div>
    );
}
