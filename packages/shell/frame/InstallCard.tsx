import type { MessageKey } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { browserOf, openInChrome, type Browser } from "@tea-pos/ui/permissions";
import { Sheet } from "@tea-pos/ui/Sheet";
import { CircleCheck } from "lucide-react";
import { useState } from "react";

import { install, useInstall } from "../lib/install";
import { useApp } from "../session/AppContext";

const STEPS: Record<Browser, MessageKey[]> = {
    chrome: ["install.chrome1", "install.chrome2", "install.chrome3"],
    samsung: ["install.samsung1", "install.samsung2"],
    iphone: ["install.iphone1", "install.iphone2"],
    android: ["install.android"],
};

/** The install button: Chrome's dialog where it offers one, else this phone's steps (task 115). */
export function InstallCard() {
    const t = useT();
    const { name } = useApp();
    const state = useInstall();
    const [steps, setSteps] = useState(false);
    if (state === "done")
        return (
            <p className="flex items-start gap-2 text-[16px] text-gray-900">
                <CircleCheck size={22} className="mt-0.5 shrink-0 text-green-600" />
                {t("install.done").replace("{app}", name)}
            </p>
        );
    return (
        <div className="space-y-3">
            <button
                type="button"
                onClick={() => (state === "ready" ? void install() : setSteps(true))}
                className="w-full rounded-2xl bg-brand py-4 text-[17px] font-semibold text-white active:opacity-80"
            >
                {t("install.button")}
            </button>
            <p className="text-center text-[14px] text-gray-600">{t("install.already")}</p>
            <InstallSteps open={steps} onClose={() => setSteps(false)} />
        </div>
    );
}

/** Where Chrome cannot ask by itself: Chrome first on Android, then the phone's own menu. */
export function InstallSteps({ open, onClose }: { open: boolean; onClose: () => void }) {
    const t = useT();
    const ua = navigator.userAgent;
    const browser = browserOf(ua, navigator.maxTouchPoints > 1);
    // intent:// opens Chrome only on Android.
    const chromeFirst = browser !== "chrome" && /Android/.test(ua);
    return (
        <Sheet open={open} onClose={onClose} title={t("install.stepsTitle")}>
            <div className="space-y-4 pb-2">
                {chromeFirst && (
                    <>
                        <div className="space-y-1.5">
                            <button
                                type="button"
                                onClick={openInChrome}
                                className="w-full rounded-xl bg-brand py-3 text-[16px] font-semibold text-white active:opacity-80"
                            >
                                {t("permission.openInChrome")}
                            </button>
                            <p className="text-center text-[13px] text-gray-600">
                                {t("install.chromeEasiest")}
                            </p>
                        </div>
                        <p className="text-center text-[14px] text-gray-600">{t("install.or")}</p>
                    </>
                )}
                <ol className="list-decimal space-y-2 pl-5 text-[16px] text-gray-900">
                    {STEPS[browser].map((k) => (
                        <li key={k}>{t(k)}</li>
                    ))}
                </ol>
                <button
                    type="button"
                    onClick={onClose}
                    className="w-full rounded-xl bg-slate-100 py-3 text-[16px] font-semibold text-gray-900 active:opacity-80"
                >
                    {t("permission.gotIt")}
                </button>
            </div>
        </Sheet>
    );
}
