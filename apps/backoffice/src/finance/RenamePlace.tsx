import { useT } from "@tea-pos/i18n/react";
import { ActionButton } from "@tea-pos/ui/ActionButton";
import { TextInput } from "@tea-pos/ui/form/TextInput";
import { Sheet } from "@tea-pos/ui/Sheet";
import { useState } from "react";

import { PLACE_WORD, useRenamePlace, type FinancePlace } from "./finance";

/** The cash's or the bank's own name, like BCA; empty goes back to the app's word. */
export function RenamePlace({
    place,
    open,
    onClose,
}: {
    place: FinancePlace;
    open: boolean;
    onClose: () => void;
}) {
    const t = useT();
    const word = t(PLACE_WORD[place.kind]);
    return (
        <Sheet open={open} onClose={onClose} title={place.name || word}>
            <NameForm key={place.id} place={place} word={word} onDone={onClose} />
        </Sheet>
    );
}

function NameForm({
    place,
    word,
    onDone,
}: {
    place: FinancePlace;
    word: string;
    onDone: () => void;
}) {
    const t = useT();
    const rename = useRenamePlace(place.id);
    const [name, setName] = useState(place.name ?? "");
    return (
        <div className="space-y-3">
            <p className="text-[16px] text-gray-900">
                {t("finance.renameBody").replace("{word}", word)}
            </p>
            <TextInput value={name} onChange={setName} placeholder={word} />
            <ActionButton
                disabled={name.trim() === (place.name ?? "")}
                action={async () => {
                    await rename.mutateAsync({ name: name.trim() });
                    onDone();
                }}
                className="flex w-full items-center justify-center rounded-xl bg-brand py-4 text-base font-semibold text-white disabled:opacity-50"
            >
                {t("finance.save")}
            </ActionButton>
        </div>
    );
}
