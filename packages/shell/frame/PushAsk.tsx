import type { PushState } from "@tea-pos/api-client/push";
import { localDate } from "@tea-pos/format";
import { lazySheet } from "@tea-pos/ui/lazySheet";
import { onlineManager, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import { useTenant } from "../session/tenant";
import { busy } from "./update/hold";

const PushAskView = lazySheet(() => import("./PushAskView").then((m) => m.PushAskView));

/** The day this phone was last asked. */
const DAY_KEY = "tea-pos:push-asked";
const askedToday = () => {
    try {
        return localStorage.getItem(DAY_KEY) === localDate();
    } catch {
        // No storage: it would ask on every open.
        return true;
    }
};

/** Once the app is open, looked at this often and this many times for a quiet moment. */
const LOOK_MS = 1_000;
const LOOKS = 10;

/**
 * Asks to turn notifications on, once a day until they are (task 175): when the app is opened or come
 * back to, on a tab's own screen, never in the middle of something. Mounted once by the shell.
 */
export function PushAskHost() {
    const tenant = useTenant()?.tenant;
    const here = !!tenant;
    const offByManager = !!tenant?.pushOff;
    const queryClient = useQueryClient();
    const [open, setOpen] = useState(false);
    const [state, setState] = useState<PushState>("off");

    useEffect(() => {
        if (!here) return;
        let timer: ReturnType<typeof setTimeout> | undefined;
        let gone = false;
        // This phone's sign-up made again first: an iPhone that lost it is not off.
        const push = import("@tea-pos/api-client/push").then(async (m) => {
            await m.renewPush();
            return m;
        });
        const look = async (left: number) => {
            if (gone || askedToday() || !onlineManager.isOnline()) return;
            const now = await (await push).pushState();
            if (gone || (now !== "off" && now !== "blocked")) return;
            if (busy(queryClient) || document.querySelector("header[data-inner]")) {
                if (left > 1) again(left - 1);
                return;
            }
            try {
                localStorage.setItem(DAY_KEY, localDate());
            } catch {
                return;
            }
            setState(now);
            setOpen(true);
        };
        const again = (left: number) => {
            clearTimeout(timer);
            timer = setTimeout(() => void look(left).catch(() => {}), LOOK_MS);
        };
        const start = () => {
            if (!offByManager && document.visibilityState === "visible") again(LOOKS);
        };
        push.catch(() => {});
        start();
        document.addEventListener("visibilitychange", start);
        return () => {
            gone = true;
            clearTimeout(timer);
            document.removeEventListener("visibilitychange", start);
        };
    }, [here, offByManager, queryClient]);

    return <PushAskView open={open} state={state} onClose={() => setOpen(false)} />;
}
