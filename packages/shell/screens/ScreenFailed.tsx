import { useT } from "@tea-pos/i18n/react";
import { useEffect } from "react";

import { useAppUpdate } from "../frame/update/AppUpdate";
import { hideSplash } from "../lib/splash";
import { Failed } from "./LoadFailed";

/**
 * In place of a screen that could not open; the tabs stay. Usually its file is gone because a newer
 * version is out: that is fetched and goes in by itself. Else Retry loads the page again, the only
 * thing that asks for a failed file a second time.
 */
export function ScreenFailed() {
    const t = useT();
    const { phase, percent, repair } = useAppUpdate();
    useEffect(() => {
        hideSplash();
        void repair();
        // eslint-disable-next-line react-hooks/exhaustive-deps -- once, when it shows
    }, []);
    if (phase !== "idle")
        return (
            <p className="bg-white rounded-2xl p-6 text-center text-sm text-gray-600">
                {t("shell.updateDownloading")}
                {percent !== null && ` ${percent}%`}
            </p>
        );
    return (
        <Failed
            message={t("shell.screenFailed")}
            onRetry={() => void repair().then((updating) => !updating && location.reload())}
        />
    );
}
