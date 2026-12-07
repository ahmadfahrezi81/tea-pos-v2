import { useT } from "@tea-pos/i18n/react";
import { rowIcon, SettingsGroup, SettingsRow } from "@tea-pos/shell/Settings";
import { useSlug } from "@tea-pos/shell/tenant";

import { AREAS } from "../areas";

/** More's first card: the areas outside the footer, as on Home. */
export function AreaRows() {
    const t = useT();
    const slug = useSlug();
    return (
        <SettingsGroup>
            {AREAS.map(({ path, labelKey, icon: Icon }) => (
                <SettingsRow
                    key={path}
                    to={`/${slug}/${path}`}
                    icon={<Icon {...rowIcon} />}
                    label={t(labelKey)}
                />
            ))}
        </SettingsGroup>
    );
}
