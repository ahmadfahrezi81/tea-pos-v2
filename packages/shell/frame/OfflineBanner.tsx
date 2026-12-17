import { useConnection, type Level } from "@tea-pos/api-client/connection";
import type { MessageKey } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { useEffect, useRef, useState } from "react";

const BACK_ONLINE_MS = 2000;

const LOOK: Partial<Record<Level, [MessageKey, string]>> = {
    offline: ["connection.offline", "bg-gray-900"],
    failing: ["connection.failing", "bg-gray-900"],
    slow: ["connection.slow", "bg-amber-600"],
};

/** Over the tabs, only when the connection is in trouble, as Spotify and YouTube do; then "Back online" briefly.
 *  edge: no tabs below, so it sits at the very bottom, its colour filling the gap by the home line (task 116). */
export function OfflineBanner({ edge = false }: { edge?: boolean }) {
    const t = useT();
    const level = useConnection();
    const [back, setBack] = useState(false);
    const was = useRef(level);

    useEffect(() => {
        const cut = was.current === "offline" || was.current === "failing";
        was.current = level;
        if (!cut || level === "offline" || level === "failing") return;
        setBack(true);
        const timer = setTimeout(() => setBack(false), BACK_ONLINE_MS);
        return () => clearTimeout(timer);
    }, [level]);

    const look: [MessageKey, string] | undefined =
        LOOK[level] ?? (back ? ["connection.backOnline", "bg-green-600"] : undefined);
    if (!look) return null;
    const [key, color] = look;
    return (
        <div
            role="status"
            data-edge={edge || undefined}
            className={`px-4 pt-1.5 text-center text-sm font-semibold text-white ${color} ${edge ? "pb-[calc(0.375rem+env(safe-area-inset-bottom)*0.75)]" : "pb-1.5"}`}
        >
            {t(key)}
        </div>
    );
}
