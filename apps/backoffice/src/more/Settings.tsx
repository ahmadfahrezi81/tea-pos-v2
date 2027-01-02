import { useT } from "@tea-pos/i18n/react";
import { rowIcon, SettingsGroup, SettingsRow } from "@tea-pos/shell/Settings";
import { useSlug, useTenant } from "@tea-pos/shell/tenant";
import { Callout } from "@tea-pos/ui/Callout";
import { BatteryLow, CalendarClock, Hash } from "lucide-react";

/** Rare settings with wide effects, out of everyday screens' way. */
export function Settings() {
    const t = useT();
    const slug = useSlug();
    const chatAdmin = useTenant()?.tenant.access.chat === "admin";
    return (
        <div className="space-y-4">
            <Callout>{t("pay.settingsNote")}</Callout>
            <SettingsGroup>
                <SettingsRow
                    to={`/${slug}/settings/schedule`}
                    icon={<CalendarClock {...rowIcon} />}
                    label={t("pay.schedule")}
                />
                <SettingsRow
                    to={`/${slug}/supply/low`}
                    icon={<BatteryLow {...rowIcon} />}
                    label={t("pay.lowStock")}
                />
                {chatAdmin && (
                    <SettingsRow
                        to={`/${slug}/settings/channels`}
                        icon={<Hash {...rowIcon} />}
                        label={t("pay.chatChannels")}
                    />
                )}
            </SettingsGroup>
        </div>
    );
}
