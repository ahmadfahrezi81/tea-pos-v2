import { useSyncExternalStore } from "react";

// Installing the app (task 115): Chrome's own dialog where it offers one, our steps where not.

type InstallOffer = Event & {
    prompt(): Promise<void>;
    userChoice: Promise<{ outcome: "accepted" | "dismissed" }>;
};

let offer: InstallOffer | null = null;
let installed = false;
const listeners = new Set<() => void>();
const tell = () => listeners.forEach((l) => l());

/** Chrome offers once per load, often before React draws: startApp calls this first. */
export function catchInstallOffer() {
    addEventListener("beforeinstallprompt", (e) => {
        e.preventDefault();
        offer = e as InstallOffer;
        tell();
    });
    addEventListener("appinstalled", () => {
        offer = null;
        installed = true;
        tell();
    });
}

/** ready: one tap shows Chrome's dialog; steps: the phone's own menu; done: installed just now. */
export type InstallState = "ready" | "steps" | "done";
const state = (): InstallState => (installed ? "done" : offer ? "ready" : "steps");

export function useInstall(): InstallState {
    return useSyncExternalStore((l) => {
        listeners.add(l);
        return () => listeners.delete(l);
    }, state);
}

/** Chrome's dialog. It can show once: after a cancel the button opens the steps instead. */
export async function install() {
    const o = offer;
    if (!o) return;
    offer = null;
    tell();
    await o.prompt();
    if ((await o.userChoice).outcome === "accepted") {
        installed = true;
        tell();
    }
}

export type Browser = "chrome" | "samsung" | "iphone" | "android" | "other";

/** Whose menu the steps describe; android is any other Android browser or a chat app's tab. */
export function browserOf(ua: string, touchScreen: boolean): Browser {
    if (/iPhone|iPad|iPod/.test(ua) || (/Macintosh/.test(ua) && touchScreen)) return "iphone";
    if (!/Android/.test(ua)) return "other";
    if (/SamsungBrowser/.test(ua)) return "samsung";
    // Edge, Opera, Firefox and app webviews ("; wv)") are not Chrome, though most say Chrome.
    if (/Chrome\//.test(ua) && !/EdgA|OPR|Firefox|; wv\)/.test(ua)) return "chrome";
    return "android";
}
