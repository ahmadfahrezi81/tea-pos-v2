import { useT } from "@tea-pos/i18n/react";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { NameForm } from "@tea-pos/shell/NameForm";
import { PLACE_WORD, useFinance, type FinancePlace } from "@tea-pos/shell/pockets";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useRouter } from "@tanstack/react-router";

import { useRenamePlace } from "./finance";

/** The cash's or the bank's own name, like BCA; empty goes back to the app's word. */
export function PlaceName({ kind }: { kind: FinancePlace["kind"] }) {
    const { data, error } = useFinance();
    const place = data?.places.find((p) => p.kind === kind);
    if (error && !data) return <LoadFailed error={error} />;
    if (!place) return <Skeleton className="h-16 rounded-2xl" />;
    return <Form place={place} />;
}

function Form({ place }: { place: FinancePlace }) {
    const t = useT();
    const router = useRouter();
    const rename = useRenamePlace(place.id);
    const word = t(PLACE_WORD[place.kind]);
    return (
        <>
            <HeaderTitle>{place.name || word}</HeaderTitle>
            <NameForm
                initial={place.name ?? ""}
                placeholder={word}
                hint={t("finance.renameBody").replace("{word}", word)}
                allowEmpty
                onSave={async (name) => {
                    await rename.mutateAsync({ name });
                    router.history.back();
                }}
            />
        </>
    );
}
