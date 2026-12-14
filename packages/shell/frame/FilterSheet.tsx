import { useT } from "@tea-pos/i18n/react";
import { ChoiceList, type Choice } from "@tea-pos/ui/ChoiceList";
import { Sheet } from "@tea-pos/ui/Sheet";
import { useState, type ReactNode } from "react";

import { SettingsGroup, SettingsRow } from "./Settings";

export type FilterQuestion = {
    key: string;
    label: string;
    icon: ReactNode;
    value: string;
    /** The first is the answer shown when the value matches none. */
    choices: Choice<string>[];
};

/** A filter of a few questions, as People's: a row each shows its answer and opens its choices. */
export function FilterSheet({
    open,
    onClose,
    questions,
    onPick,
    onReset,
    children,
}: {
    open: boolean;
    onClose: () => void;
    questions: FilterQuestion[];
    onPick: (key: string, value: string) => void;
    /** Shown while anything is filtered. */
    onReset?: () => void;
    /** More rows after the questions', such as a switch. */
    children?: ReactNode;
}) {
    const t = useT();
    const [pick, setPick] = useState<string | null>(null);
    const q = questions.find((x) => x.key === pick);
    const close = () => {
        setPick(null);
        onClose();
    };
    return (
        <Sheet
            open={open}
            onClose={close}
            title={q?.label ?? t("common.filter")}
            onBack={q ? () => setPick(null) : undefined}
        >
            {q ? (
                <ChoiceList
                    value={q.value}
                    onChange={(v) => {
                        onPick(q.key, v);
                        setPick(null);
                    }}
                    choices={q.choices}
                />
            ) : (
                <div className="space-y-4">
                    <SettingsGroup>
                        {questions.map((x) => (
                            <SettingsRow
                                key={x.key}
                                icon={x.icon}
                                label={x.label}
                                sublabel={
                                    (x.choices.find((c) => c.value === x.value) ?? x.choices[0])
                                        ?.label
                                }
                                onClick={() => setPick(x.key)}
                            />
                        ))}
                        {children}
                    </SettingsGroup>
                    {onReset && (
                        <button
                            onClick={onReset}
                            className="w-full rounded-xl bg-gray-100 py-3 font-semibold text-gray-900 active:bg-gray-200"
                        >
                            {t("common.reset")}
                        </button>
                    )}
                </div>
            )}
        </Sheet>
    );
}
