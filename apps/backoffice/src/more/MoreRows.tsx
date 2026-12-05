import { useT } from "@tea-pos/i18n/react";
import { rowIcon, SettingsRow } from "@tea-pos/shell/Settings";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { SlidersHorizontal } from "lucide-react";

/** The backoffice's own App rows: Settings, for admins. Rain comes through chat. */
export function MoreRows() {
    const t = useT();
    const slug = useSlug();
    const { canWrite } = useAccess();
    if (!canWrite) return null;
    return (
        <SettingsRow
            to={`/${slug}/settings`}
            icon={<SlidersHorizontal {...rowIcon} />}
            label={t("moreRows.settings")}
        />
    );
}
