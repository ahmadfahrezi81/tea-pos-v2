import type { MessageKey } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { Badge } from "@tea-pos/ui/Badge";

import { APP_LABEL, APPS, type Change } from "./uac";

/** What someone reaches, one badge per app with its level: `Seller · Member`, `Office · Admin`, `Chat · VIP`. */
export function AppBadges({ access, owner }: { access: Change["access"]; owner?: boolean }) {
    const t = useT();
    const apps = APPS.filter((a) => access[a]);
    return (
        <span className="flex flex-wrap gap-1.5">
            {owner && <Badge>{t("uac.owner")}</Badge>}
            {!owner && apps.length === 0 && <Badge>{t("uac.noAccess")}</Badge>}
            {!owner &&
                apps.map((a) => (
                    <Badge key={a}>
                        {t(APP_LABEL[a])} · {t(`uac.${access[a]}` as MessageKey)}
                    </Badge>
                ))}
        </span>
    );
}
