import { PushNotOn, pushState, turnPushOn, type PushState } from "@tea-pos/api-client/push";
import { useT } from "@tea-pos/i18n/react";
import { showPermissionHelp } from "@tea-pos/ui/permissions";
import { toast } from "@tea-pos/ui/toast";
import { useState } from "react";

import { reportError } from "../lib/events";

/**
 * Turn on, for the daily sheet, the Chats card and Account → Permissions. A toast says how it went,
 * with the steps one tap away when the phone did not say yes: nothing opens over the screen
 * (task 176). The reason goes to PostHog (task 077).
 */
export function useTurnPushOn(onState?: (s: PushState) => void) {
    const t = useT();
    const [busy, setBusy] = useState(false);
    const turnOn = async () => {
        if (busy) return;
        setBusy(true);
        try {
            await turnPushOn();
            toast(t("pushAsk.done"), { kind: "success" });
        } catch (e) {
            reportError(e);
            const reason = e instanceof PushNotOn ? e.reason : "failed";
            if (reason === "failed")
                toast(t("pushAsk.failed"), { kind: "error", detail: t("pushAsk.failedDetail") });
            else
                toast(t("pushAsk.stillOff"), {
                    kind: "error",
                    action: {
                        label: t("pushAsk.how"),
                        onClick: () => showPermissionHelp("notifications", reason),
                    },
                });
        }
        onState?.(await pushState().catch(() => "off" as const));
        setBusy(false);
    };
    return { turnOn, busy };
}
