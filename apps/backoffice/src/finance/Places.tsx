import { useT } from "@tea-pos/i18n/react";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { ActionButton } from "@tea-pos/ui/ActionButton";
import { Segmented } from "@tea-pos/ui/form/Segmented";
import { Switch } from "@tea-pos/ui/form/Switch";
import { TextInput } from "@tea-pos/ui/form/TextInput";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useState } from "react";

import { useFinance, useSavePlace, type FinancePlace } from "./finance";

const button =
    "flex w-full items-center justify-center rounded-xl bg-brand py-3.5 text-base font-semibold text-white disabled:opacity-50";

/** The places money sits: rename one, choose where closed days go and where pay comes from, add one. */
export function Places() {
    const t = useT();
    const { data, error } = useFinance();
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-64 rounded-2xl" />;
    return (
        <div className="space-y-4">
            <p className="px-1 text-[16px] text-gray-900">{t("finance.placesHint")}</p>
            {data.places.map((p) => (
                <PlaceEdit key={p.id} place={p} />
            ))}
            <AddPlace />
        </div>
    );
}

function PlaceEdit({ place }: { place: FinancePlace }) {
    const t = useT();
    const save = useSavePlace();
    const [name, setName] = useState(place.name);
    const [getsDays, setGetsDays] = useState(place.getsDays);
    const [paysPayouts, setPaysPayouts] = useState(place.paysPayouts);
    const changed =
        name.trim() !== place.name ||
        getsDays !== place.getsDays ||
        paysPayouts !== place.paysPayouts;
    return (
        <div className="space-y-3 rounded-2xl bg-white p-4">
            <div className="space-y-1.5">
                <SectionLabel inset={false}>
                    {t("finance.name")} ·{" "}
                    {t(place.kind === "cash" ? "finance.cash" : "finance.bank")}
                </SectionLabel>
                <TextInput value={name} onChange={setName} />
            </div>
            <Switch on={getsDays} onChange={setGetsDays} label={t("finance.getsDays")} />
            <Switch on={paysPayouts} onChange={setPaysPayouts} label={t("finance.paysPayouts")} />
            {changed && (
                <ActionButton
                    resetOnSuccess
                    disabled={!name.trim()}
                    action={() =>
                        save.mutateAsync({
                            id: place.id,
                            name: name.trim(),
                            kind: place.kind,
                            getsDays,
                            paysPayouts,
                        })
                    }
                    className={button}
                >
                    {t("finance.save")}
                </ActionButton>
            )}
        </div>
    );
}

function AddPlace() {
    const t = useT();
    const save = useSavePlace();
    const [name, setName] = useState("");
    const [kind, setKind] = useState<FinancePlace["kind"]>("bank");
    return (
        <div className="space-y-3 rounded-2xl bg-white p-4">
            <p className="text-[17px] font-semibold text-gray-900">{t("finance.addPlace")}</p>
            <Segmented
                choices={[
                    { value: "bank", label: t("finance.bank") },
                    { value: "cash", label: t("finance.cash") },
                ]}
                value={kind}
                onChange={setKind}
            />
            <TextInput value={name} onChange={setName} placeholder={t("finance.name")} />
            <ActionButton
                resetOnSuccess
                disabled={!name.trim()}
                action={async () => {
                    await save.mutateAsync({ name: name.trim(), kind });
                    setName("");
                }}
                className={button}
            >
                {t("finance.addPlace")}
            </ActionButton>
        </div>
    );
}
