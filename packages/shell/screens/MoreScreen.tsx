import { useT } from "@tea-pos/i18n/react";
import { CircleHelp, Info, Ruler, ScrollText } from "lucide-react";
import { useEffect, type ReactNode } from "react";

import { currentVersion, useAppUpdate, useUpdateState } from "../frame/update/AppUpdate";
import { rowIcon, SettingsGroup, SettingsRow } from "../frame/Settings";
import { UpdateNow } from "../frame/update/UpdateNow";
import { useUpdateText } from "../frame/update/useUpdateText";
import { useSlug } from "../session/tenant";
import { APP_VERSION } from "../lib/version";

/**
 * The More tab in both apps: what the app puts `before`, then You (the person's own), App (the
 * app's own rows first, then Patch Notes and App info), then Owner. Account is the avatar's.
 */
export function MoreScreen({
    before,
    you,
    app,
    owner,
    help = false,
}: {
    before?: ReactNode;
    you?: ReactNode;
    app?: ReactNode;
    owner?: ReactNode;
    /** The app has Help pages: a Help row first in App. */
    help?: boolean;
}) {
    const t = useT();
    const slug = useSlug();
    const { peek } = useAppUpdate();
    const state = useUpdateState();
    const stateText = useUpdateText(state);
    // eslint-disable-next-line react-hooks/exhaustive-deps
    useEffect(() => peek(), []);
    if (!slug) return null;
    return (
        <div className="space-y-4">
            {before}
            {you && <SettingsGroup title={t("more.you")}>{you}</SettingsGroup>}
            <SettingsGroup title={t("more.app")}>
                {help && (
                    <SettingsRow
                        to={`/${slug}/help`}
                        icon={<CircleHelp {...rowIcon} />}
                        label={t("help.title")}
                    />
                )}
                {app}
                <SettingsRow
                    to={`/${slug}/whats-new`}
                    icon={<ScrollText {...rowIcon} />}
                    label={t("more.patchNotes")}
                />
                <SettingsRow
                    to={`/${slug}/app-info`}
                    icon={<Info {...rowIcon} />}
                    label={t("status.title")}
                    sublabel={[currentVersion(), stateText].filter(Boolean).join(" · ")}
                    below={state === "available" ? <UpdateNow /> : undefined}
                />
                {/* The Screen lab (task 073): staging, previews and the dev server only. */}
                {["staging", "preview", "dev"].includes(APP_VERSION) && (
                    <SettingsRow
                        to={`/${slug}/screen-lab`}
                        icon={<Ruler {...rowIcon} />}
                        label={t("more.screenLab")}
                    />
                )}
            </SettingsGroup>
            {owner && <SettingsGroup title={t("more.owner")}>{owner}</SettingsGroup>}
        </div>
    );
}
