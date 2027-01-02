import type { PushState } from "@tea-pos/api-client/push";
import { useT } from "@tea-pos/i18n/react";
import { Drawer, DrawerHandle } from "@tea-pos/ui/Drawer";
import { showPermissionHelp } from "@tea-pos/ui/permissions";
import { toast } from "@tea-pos/ui/toast";
import { Bell, BellOff } from "lucide-react";

import { useTurnPushOn } from "../session/push";

/** Why, one big button and Not now; a phone that blocks them gets the steps instead. */
export function PushAskView({
    open,
    state,
    onClose,
}: {
    open: boolean;
    state: PushState;
    onClose: () => void;
}) {
    const t = useT();
    const { turnOn, busy } = useTurnPushOn((now) => {
        onClose();
        if (now === "on") toast(t("pushAsk.done"), { kind: "success" });
    });
    const blocked = state === "blocked";
    const Icon = blocked ? BellOff : Bell;
    const title = t(blocked ? "pushAsk.blockedTitle" : "pushAsk.title");
    return (
        <Drawer open={open} onClose={onClose} label={title} className="px-5 pt-8 pb-2.5">
            <DrawerHandle />
            <div className="flex flex-col items-center text-center">
                <span className="flex size-16 items-center justify-center rounded-full bg-brand/10 text-brand">
                    <Icon size={32} />
                </span>
                <p className="mt-4 text-xl font-bold text-gray-900">{title}</p>
                <p className="mt-1.5 text-[16px] text-gray-700">
                    {t(blocked ? "pushAsk.blockedBody" : "pushAsk.body")}
                </p>
            </div>
            <button
                type="button"
                disabled={busy}
                onClick={() => {
                    if (!blocked) return void turnOn();
                    onClose();
                    showPermissionHelp("notifications", "blocked");
                }}
                className="mt-6 w-full rounded-xl bg-brand py-4 text-[17px] font-semibold text-white active:opacity-80 disabled:opacity-50"
            >
                {t(blocked ? "pushAsk.how" : "pushAsk.turnOn")}
            </button>
            <button
                type="button"
                onClick={onClose}
                className="mt-1 w-full rounded-xl py-3.5 text-[16px] font-semibold text-gray-700 active:bg-slate-100"
            >
                {t("pushAsk.notNow")}
            </button>
        </Drawer>
    );
}
