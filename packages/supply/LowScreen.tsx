import { useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useAccess } from "@tea-pos/shell/tenant";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useRouter } from "@tanstack/react-router";
import { useState } from "react";

import { Stepper } from "./Stepper";
import { useSaveLow, useSupply } from "./supply";

const MOST = 14;

/** Under how many days an item is low: one number for every item, set by an admin in the Office. */
export function LowScreen() {
    const t = useT();
    const router = useRouter();
    const { admin } = useAccess();
    const { data, error } = useSupply();
    const save = useSaveLow();
    /** Unset: not touched. */
    const [typed, setTyped] = useState<number | null>();
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-48 rounded-2xl" />;
    const days = typed === undefined ? data.lowDays : typed;
    const label = t("supply.lowUnder");
    return (
        <div className="space-y-3">
            <div className="space-y-3 rounded-2xl bg-white p-4">
                <p className="text-base font-semibold text-gray-900">{label}</p>
                {admin ? (
                    <Stepper
                        unit={t(days === 1 ? "supply.dayWord" : "supply.daysWord")}
                        label={label}
                        value={days}
                        onChange={(v) => setTyped(v && Math.min(MOST, v))}
                    />
                ) : (
                    <p className="text-xl font-bold text-gray-900">
                        {days} {t(days === 1 ? "supply.dayWord" : "supply.daysWord")}
                    </p>
                )}
            </div>
            <p className="px-1 text-[15px] text-gray-900">{t("supply.lowHelp")}</p>
            {admin && (
                <FormFooter
                    label={t("common.save")}
                    busyLabel={t("supply.saving")}
                    disabled={!days || days === data.lowDays}
                    onSubmit={async () => {
                        if (!days) return false;
                        await save.mutateAsync({ days });
                        router.history.back();
                    }}
                />
            )}
        </div>
    );
}
