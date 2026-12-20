import { useConnection, type Level } from "@tea-pos/api-client/connection";
import type { MessageKey } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { useEffect, useRef, useState } from "react";

const BACK_ONLINE_MS = 2000;

const LOOK: Partial<Record<Level, [MessageKey, string]>> = {
    offline: ["connection.offline", "bg-gray-900"],
    failing: ["connection.failing", "bg-gray-900"],
    slow: ["connection.slow", "bg-amber-700"],
};

/** Only when the connection is in trouble, then "Back online" briefly; last in the footer, at the very bottom,
 *  its colour under the home line (the room and the keyboard: .connection-banner in globals.css, task 128). */
export function OfflineBanner() {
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
        LOOK[level] ?? (back ? ["connection.backOnline", "bg-green-700"] : undefined);
    if (!look) return null;
    const [key, color] = look;
    return (
        <div
            role="status"
            className={`connection-banner px-4 pt-1.5 text-center text-sm font-semibold text-white ${color}`}
        >
            {t(key)}
        </div>
    );
}
