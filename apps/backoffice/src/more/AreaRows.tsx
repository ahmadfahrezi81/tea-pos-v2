import { useT } from "@tea-pos/i18n/react";
import { rowIcon, SettingsGroup, SettingsRow } from "@tea-pos/shell/Settings";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { ClipboardList, CupSoda, Store } from "lucide-react";

import { AREAS, AUTOMATIONS } from "../areas";

/** More's first card: the areas outside the footer, as on Home, then what is rarely changed: the stores, what we sell, the recipe for admins, and what the app sends by itself. */
export function AreaRows() {
    const t = useT();
    const slug = useSlug();
    const { admin } = useAccess();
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
            <SettingsRow
                to={`/${slug}/stores`}
                icon={<Store {...rowIcon} />}
                label={t("store.title")}
            />
            <SettingsRow
                to={`/${slug}/products`}
                icon={<CupSoda {...rowIcon} />}
                label={t("nav.products")}
            />
            {admin && (
                <SettingsRow
                    to={`/${slug}/supply/recipe`}
                    icon={<ClipboardList {...rowIcon} />}
                    label={t("moreRows.recipe")}
                />
            )}
            <SettingsRow
                to={`/${slug}/${AUTOMATIONS.path}`}
                icon={<AUTOMATIONS.icon {...rowIcon} />}
                label={t(AUTOMATIONS.labelKey)}
            />
        </SettingsGroup>
    );
}
