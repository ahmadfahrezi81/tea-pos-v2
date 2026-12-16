import { useT } from "@tea-pos/i18n/react";
import { isInstalled } from "@tea-pos/ui/permissions";
import { CircleHelp, Info, Ruler, ScrollText, Smartphone } from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";

import { currentVersion, useAppUpdate, useUpdateState } from "../frame/update/AppUpdate";
import { rowIcon, SettingsGroup, SettingsRow } from "../frame/Settings";
import { InstallSteps } from "../frame/InstallCard";
import { install, useInstall } from "../lib/install";
import { UpdateNow } from "../frame/update/UpdateNow";
import { useUpdateText } from "../frame/update/useUpdateText";
import { useApp } from "../session/AppContext";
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
                <InstallRow />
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

/** Only while the app runs in a browser, where the app has `install` (task 115). */
function InstallRow() {
    const t = useT();
    const { install: offered, name } = useApp();
    const state = useInstall();
    const [steps, setSteps] = useState(false);
    if (!offered || isInstalled()) return null;
    return (
        <>
            <SettingsRow
                onClick={() => (state === "ready" ? void install() : setSteps(true))}
                icon={<Smartphone {...rowIcon} />}
                label={t("install.button")}
                sublabel={state === "done" ? t("install.done").replace("{app}", name) : undefined}
            />
            <InstallSteps open={steps} onClose={() => setSteps(false)} />
        </>
    );
}
