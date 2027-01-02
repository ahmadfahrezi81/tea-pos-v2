import { pushState, turnPushOff, type PushState } from "@tea-pos/api-client/push";
import { useT } from "@tea-pos/i18n/react";
import { Switch } from "@tea-pos/ui/form/Switch";
import {
    askFor,
    isInstalled,
    isIPhone,
    permissionState,
    showPermissionHelp,
    type PermissionState,
} from "@tea-pos/ui/permissions";
import { Bell, Camera, Mic } from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";

import { rowIcon, SettingsRow } from "../frame/Settings";
import { useTurnPushOn } from "../session/push";
import { useTenant } from "../session/tenant";

const SUBLABEL = {
    on: "account.onThisPhone",
    off: "account.offThisPhone",
    blocked: "account.notificationsBlocked",
    unsupported: "account.notificationsUnsupported",
} as const;

/**
 * Account → Permissions (task 077): what this phone allows the app, each in one row. Notifications
 * turn on in Chats and off here; a blocked one opens the help sheet with the steps.
 */
export function PermissionsScreen() {
    const t = useT();
    const tenant = useTenant()?.tenant;
    const offByManager = !!tenant?.pushOff;
    const [push, setPush] = useState<PushState | null>(null);
    const [busy, setBusy] = useState(false);
    const on = useTurnPushOn(setPush);
    useEffect(() => {
        void pushState().then(setPush);
    }, []);
    return (
        <div className="bg-white rounded-2xl px-4 py-1">
            {tenant && (
                <SettingsRow
                    icon={<Bell {...rowIcon} />}
                    label={t("account.chatNotifications")}
                    sublabel={
                        offByManager
                            ? t("account.offByManager")
                            : push
                              ? t(SUBLABEL[push])
                              : undefined
                    }
                    onClick={
                        push === "blocked" && !offByManager
                            ? () => showPermissionHelp("notifications", "blocked")
                            : undefined
                    }
                    right={
                        !offByManager && (push === "on" || push === "off") ? (
                            <Switch
                                on={push === "on"}
                                label={t("account.chatNotifications")}
                                onChange={(want) => {
                                    if (want) return void on.turnOn();
                                    if (busy) return;
                                    setBusy(true);
                                    void turnPushOff()
                                        .catch(() => {})
                                        .then(pushState)
                                        .then(setPush)
                                        .finally(() => setBusy(false));
                                }}
                            />
                        ) : push === "blocked" && !offByManager ? undefined : (
                            <span />
                        )
                    }
                />
            )}
            <DeviceRow kind="camera" icon={<Camera {...rowIcon} />} />
            <DeviceRow kind="microphone" icon={<Mic {...rowIcon} />} />
        </div>
    );
}

/** The camera or the microphone: what the phone says, and a tap asks for it or shows how to allow it. */
function DeviceRow({ kind, icon }: { kind: "camera" | "microphone"; icon: ReactNode }) {
    const t = useT();
    const [state, setState] = useState<PermissionState | null>(null);
    useEffect(() => {
        void permissionState(kind).then(setState);
    }, [kind]);
    const ask = async () => {
        if (!(await askFor(kind))) showPermissionHelp(kind, "notAsked");
        setState(await permissionState(kind));
    };
    const taps = {
        granted: undefined,
        unsupported: undefined,
        denied: () => showPermissionHelp(kind, "blocked"),
        prompt: () => void ask(),
    };
    // An iPhone forgets it each time a Home Screen app closes (WebKit bug 327237).
    const eachTime = kind === "microphone" && state === "prompt" && isIPhone() && isInstalled();
    return (
        <SettingsRow
            icon={icon}
            label={t(`account.${kind}`)}
            sublabel={
                eachTime
                    ? t("account.microphoneEachTime")
                    : state
                      ? t(`account.${kind}State.${state}`)
                      : undefined
            }
            onClick={state ? taps[state] : undefined}
            right={state === "granted" || state === "unsupported" ? <span /> : undefined}
        />
    );
}
