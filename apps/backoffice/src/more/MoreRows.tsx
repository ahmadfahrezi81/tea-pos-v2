import { useT } from "@tea-pos/i18n/react";
import { rowIcon, SettingsRow } from "@tea-pos/shell/Settings";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { Share2, SlidersHorizontal } from "lucide-react";

/** The backoffice's own App rows: Settings and Get the apps, for admins. Rain comes through chat. */
export function MoreRows() {
    const t = useT();
    const slug = useSlug();
    const { canWrite, level, owner } = useAccess();
    return (
        <>
            {canWrite && (
                <SettingsRow
                    to={`/${slug}/settings`}
                    icon={<SlidersHorizontal {...rowIcon} />}
                    label={t("moreRows.settings")}
                />
            )}
            {(level === "admin" || owner) && (
                <SettingsRow
                    to={`/${slug}/get-apps`}
                    icon={<Share2 {...rowIcon} />}
                    label={t("moreRows.getApps")}
                />
            )}
        </>
    );
}
