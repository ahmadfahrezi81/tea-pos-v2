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
    const choice = await o.prompt().then(
        () => o.userChoice,
        () => null,
    );
    if (choice?.outcome === "accepted") {
        installed = true;
        tell();
    }
}
