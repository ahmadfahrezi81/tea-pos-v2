import { useT } from "@tea-pos/i18n/react";
import { ArrowDown, PackageCheck } from "lucide-react";

import { UpdateBar, useAppUpdate } from "./AppUpdate";

/**
 * The update where a tab's title goes, the same height, so nothing moves. Finished, it goes in by
 * itself; Restart shows only while something holds it back (a sheet, the cart).
 */
export function UpdateHeader() {
    const t = useT();
    const update = useAppUpdate();
    return (
        <div
            role="status"
            className="flex h-[42px] min-w-0 flex-1 items-center gap-2.5 rounded-xl bg-gray-900 px-3 text-white"
        >
            {update.phase === "ready" ? (
                <PackageCheck size={20} strokeWidth={2.5} className="shrink-0" />
            ) : (
                <span className="update-drop relative block size-[22px] shrink-0 overflow-hidden">
                    <ArrowDown size={18} strokeWidth={2.75} className="absolute left-0.5 top-0" />
                    <span className="absolute inset-x-0.5 bottom-0 h-0.5 rounded-full bg-white" />
                </span>
            )}
            {update.phase === "ready" ? (
                <>
                    <p className="min-w-0 flex-1 truncate text-sm font-semibold">
                        {t("shell.updateReady")}
                    </p>
                    <button
                        onClick={() => void update.apply()}
                        className="shrink-0 rounded-lg bg-white px-2.5 py-1 text-xs font-bold text-gray-900 active:opacity-70"
                    >
                        {t("shell.updateRestart")}
                    </button>
                </>
            ) : (
                <div className="min-w-0 flex-1 space-y-1">
                    <div className="flex items-center justify-between gap-2 text-xs font-semibold">
                        <span className="truncate">{t("shell.updateDownloading")}</span>
                        {update.percent !== null && <span>{update.percent}%</span>}
                    </div>
                    <UpdateBar percent={update.percent} dark />
                </div>
            )}
        </div>
    );
}
