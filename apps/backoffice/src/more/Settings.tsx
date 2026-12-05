import { useT } from "@tea-pos/i18n/react";
import { rowIcon, SettingsGroup, SettingsRow } from "@tea-pos/shell/Settings";
import { useSlug } from "@tea-pos/shell/tenant";
import { Callout } from "@tea-pos/ui/Callout";
import { CalendarClock } from "lucide-react";

/** Rare settings with wide effects, out of everyday screens' way. */
export function Settings() {
    const t = useT();
    const slug = useSlug();
    return (
        <div className="space-y-4">
            <Callout>{t("pay.settingsNote")}</Callout>
            <SettingsGroup>
                <SettingsRow
                    to={`/${slug}/settings/schedule`}
                    icon={<CalendarClock {...rowIcon} />}
                    label={t("pay.schedule")}
                />
            </SettingsGroup>
        </div>
    );
}
