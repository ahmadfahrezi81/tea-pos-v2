import { useT } from "@tea-pos/i18n/react";
import { TextInput } from "@tea-pos/ui/form/TextInput";
import { useState } from "react";

import { FormFooter } from "../frame/FormFooter";

/**
 * A name typed on its own page, never in a sheet (typing in a sheet lags on slow phones):
 * the field at the top, a line under it, Save in the footer.
 */
export function NameForm({
    initial,
    placeholder,
    hint,
    allowEmpty = false,
    onSave,
}: {
    initial: string;
    placeholder: string;
    hint?: string;
    /** Empty clears the name (a pocket goes back to the app's word). */
    allowEmpty?: boolean;
    onSave: (name: string) => Promise<unknown>;
}) {
    const t = useT();
    const [name, setName] = useState(initial);
    const trimmed = name.trim();
    return (
        <div className="space-y-2">
            <TextInput
                value={name}
                onChange={setName}
                placeholder={placeholder}
                maxLength={60}
                autoFocus
            />
            {hint && <p className="px-1 text-sm text-gray-700">{hint}</p>}
            <FormFooter
                label={t("common.save")}
                disabled={trimmed === initial || (!allowEmpty && !trimmed)}
                onSubmit={() => onSave(trimmed)}
            />
        </div>
    );
}
