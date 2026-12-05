import { useT } from "@tea-pos/i18n/react";
import { rowIcon, SettingsGroup, SettingsRow } from "@tea-pos/shell/Settings";
import { Callout } from "@tea-pos/ui/Callout";
import { Switch } from "@tea-pos/ui/form/Switch";
import { Eye } from "lucide-react";

import { useLookSwitch } from "../home/lookOnly";

/** The owner's switches, on this phone only. */
export function Flags() {
    const t = useT();
    const look = useLookSwitch();
    return (
        <div className="space-y-4">
            <Callout>{t("more.flagsNote")}</Callout>
            <SettingsGroup>
                <SettingsRow
                    icon={<Eye {...rowIcon} />}
                    label={t("gate.lookSwitch")}
                    sublabel={t("gate.lookSwitchSub")}
                    right={<Switch on={look.on} onChange={look.set} label={t("gate.lookSwitch")} />}
                />
            </SettingsGroup>
        </div>
    );
}
