import type { MessageKey } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { Sheet } from "@tea-pos/ui/Sheet";
import { useNavigate } from "@tanstack/react-router";
import type { LucideIcon } from "lucide-react";

import { rowIcon, SettingsGroup, SettingsRow } from "./Settings";

type Item = { path: string; labelKey: MessageKey; icon: LucideIcon };

/** More as a sheet: the areas not in the footer, then Settings, as More's own rows. */
export function MoreSheet({
    open,
    onClose,
    items,
}: {
    open: boolean;
    onClose: () => void;
    items: Item[];
}) {
    const t = useT();
    const navigate = useNavigate();
    return (
        <Sheet open={open} onClose={onClose} title={t("nav.more")}>
            <SettingsGroup>
                {items.map(({ path, labelKey, icon: Icon }) => (
                    <SettingsRow
                        key={path}
                        icon={<Icon {...rowIcon} />}
                        label={t(labelKey)}
                        onClick={() => {
                            onClose();
                            void navigate({ to: path });
                        }}
                    />
                ))}
            </SettingsGroup>
        </Sheet>
    );
}
