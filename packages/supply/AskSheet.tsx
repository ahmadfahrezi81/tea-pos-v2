import { useT } from "@tea-pos/i18n/react";
import { ActionButton } from "@tea-pos/ui/ActionButton";
import { Sheet } from "@tea-pos/ui/Sheet";
import type { ReactNode } from "react";

/** What only the person knows, asked once before a save; closing it saves nothing. */
export function AskSheet({
    open,
    onClose,
    onSave,
    children,
}: {
    open: boolean;
    onClose: () => void;
    onSave: () => Promise<unknown>;
    children: ReactNode;
}) {
    const t = useT();
    return (
        <Sheet open={open} onClose={onClose} title={t("supply.askTitle")}>
            <div className="divide-y-2 divide-slate-100">{children}</div>
            <ActionButton
                action={onSave}
                // useApiMutation shows what went wrong.
                onError={() => {}}
                busyLabel={t("supply.saving")}
                className="mt-3 flex w-full items-center justify-center gap-2 rounded-xl bg-brand py-4 text-base font-semibold text-white disabled:opacity-50"
            >
                {t("supply.saveAnyway")}
            </ActionButton>
        </Sheet>
    );
}
