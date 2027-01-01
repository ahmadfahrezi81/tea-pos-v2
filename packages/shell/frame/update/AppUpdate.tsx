/// <reference types="vite-plugin-pwa/client" />

import { APP_TAG, onAppTooOld } from "@tea-pos/api-client/status";
import { useT } from "@tea-pos/i18n/react";
import { createContext, useContext, useEffect, useRef, useState, type ReactNode } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { registerSW } from "virtual:pwa-register";

import { busy, watchHands } from "./hold";
import { whenIdle } from "../../lib/idle";
import { useApp } from "../../session/AppContext";

/** Taps can fire in bursts; one check a minute is plenty for a deploy. */
const CHECK_THROTTLE_MS = 60_000;
/** A download with no file more in this long is left for later. */
const STALLED_MS = 60_000;
/** The phone's worker gives up at the first file that fails: asked to go on this often. */
const RESUME_MS = 4_000;
/** A finished download goes in as soon as nothing is lost by it, asked this often. */
const FREE_MS = 300;
/**
 * All files saved, but the phone never says a worker is waiting (seen on iPhone): how long to give it
 * before calling the download done anyway.
 */
const SETTLE_MS = 5_000;
/** How often the download's progress is read. */
const PROGRESS_MS = 400;
/** A longer gap between progress reads means the phone slept. */
const PAUSED_MS = 5_000;
/** After the new worker is told to take over, how long to wait for it before reloading anyway. */
const TAKE_OVER_MS = 3_000;

/**
 * The build this origin serves now. Null when the server could not be reached, undefined when it
 * answered without one (locally, in dev); either way no reason to ask.
 */
async function servedBuild(): Promise<string | null | undefined> {
    let res: Response;
    try {
        res = await fetch("/version.json", { cache: "no-store" });
    } catch {
        return null;
    }
    try {
        const { version } = (await res.json()) as { version?: unknown };
        return res.ok && typeof version === "string" ? version : undefined;
    } catch {
        return undefined;
    }
}

const ATTEMPT_KEY = "tea-pos:update-attempt";

/** Tries this old count no more: whatever was wrong may be right by now. */
const REST_MS = 10 * 60_000;

/** How many times this phone has just tried to reach `build`; survives the reload that follows. */
function attempts(build: string | null): number {
    if (!build) return 0;
    try {
        const saved = JSON.parse(localStorage.getItem(ATTEMPT_KEY) ?? "{}") as {
            build?: string;
            count?: number;
            at?: number;
        };
        const recent = Date.now() - (saved.at ?? 0) < REST_MS;
        return saved.build === build && recent ? (saved.count ?? 0) : 0;
    } catch {
        return 0;
    }
}

function markAttempt(build: string | null) {
    if (!build) return;
    try {
        localStorage.setItem(
            ATTEMPT_KEY,
            JSON.stringify({ build, count: attempts(build) + 1, at: Date.now() }),
        );
    } catch {
        // Not remembered: one reload more, and the file count still limits nothing worse.
    }
}

/** Tried this many times and still behind: rest a while; More has Update app. */
const MAX_ATTEMPTS = 2;

/** `backoffice@2026.10.8+a1b2c3d` as `2026.10.8`. */
const versionOf = (build: string) => build.split("@")[1]?.split("+")[0] ?? "";

async function currentRegistration(
    known: ServiceWorkerRegistration | undefined,
): Promise<ServiceWorkerRegistration | undefined> {
    try {
        return (await navigator.serviceWorker.getRegistration()) ?? known;
    } catch {
        return known;
    }
}

/** Which build a worker is; undefined from one older than the question (before task 160). */
function workerBuild(worker: ServiceWorker): Promise<string | undefined> {
    return new Promise((resolve) => {
        const { port1, port2 } = new MessageChannel();
        const timer = setTimeout(() => resolve(undefined), 500);
        port1.onmessage = (e) => {
            clearTimeout(timer);
            resolve(e.data as string);
        };
        worker.postMessage({ type: "BUILD" }, [port2]);
    });
}

/** Tells the waiting worker to take over and waits until it has, or `ms` has passed. */
function takeOver(worker: ServiceWorker, ms: number): Promise<void> {
    return new Promise((resolve) => {
        const timer = setTimeout(resolve, ms);
        worker.addEventListener("statechange", () => {
            if (worker.state !== "activated") return;
            clearTimeout(timer);
            resolve();
        });
        worker.postMessage({ type: "SKIP_WAITING" });
    });
}

async function clearCaches(): Promise<void> {
    try {
        await Promise.all((await caches.keys()).map((key) => caches.delete(key)));
    } catch {
        // No caches to clear: the reload still goes ahead.
    }
}

/**
 * The way out when the normal flow fails: no worker and no saved files, so the reload comes straight
 * from the network. Kept apart from it on purpose. False, changing nothing, when the new build cannot
 * be fetched: without saved files the app could not open again.
 */
async function forceUpdate(): Promise<boolean> {
    if (!(await servedBuild())) return false;
    try {
        const entry = (await newWorker()).files.find((f) => /\/assets\/index-.*\.js/.test(f));
        if (entry) {
            const file = await fetch(entry, { cache: "no-store" });
            if (!file.ok || file.headers.get("Content-Type")?.includes("html")) return false;
        }
    } catch {
        return false;
    }
    const registrations = await navigator.serviceWorker?.getRegistrations().catch(() => []);
    await Promise.all((registrations ?? []).map((r) => r.unregister().catch(() => false)));
    await clearCaches();
    location.reload();
    return true;
}

/** A build for showing: its release, or its commit where the version is a word (staging, preview). */
const buildLabel = (build: string) => {
    const version = versionOf(build);
    const commit = build.split("+")[1]?.slice(0, 7) ?? "";
    return /^\d/.test(version) || !commit ? version : commit;
};

/** This build, for showing: `2026.11.8 (a3238a0)`, `staging (a3238a0)`. */
export const currentVersion = () =>
    `${versionOf(APP_TAG)} (${APP_TAG.split("+")[1]?.slice(0, 7) ?? ""})`;

/**
 * Where this build stands against the server's: on the latest, a newer one there (and not already
 * downloading: the header shows that), or the server not reached; undefined until asked.
 */
export function useUpdateState(): "latest" | "available" | "offline" | undefined {
    const { served, phase } = useAppUpdate();
    if (served === null) return "offline";
    if (served === undefined) return undefined;
    if (served === APP_TAG) return "latest";
    return phase === "idle" ? "available" : undefined;
}

/** Every address the precache holds, whichever cache the worker is writing to. */
async function savedFiles(): Promise<Set<string>> {
    const saved = new Set<string>();
    for (const name of await caches.keys()) {
        if (!name.includes("precache")) continue;
        const requests = await (await caches.open(name)).keys();
        for (const r of requests) saved.add(new URL(r.url).pathname + new URL(r.url).search);
    }
    return saved;
}

/** The worker the server has: its build (undefined before task 160), and what it will save, read from its script. */
async function newWorker(): Promise<{ build: string | undefined; files: string[] }> {
    const text = await (await fetch("/sw.js", { cache: "no-store" })).text();
    const build = new RegExp(`${APP_TAG.split("@")[0]}@[\\w.-]+\\+\\w+`).exec(text)?.[0];
    // Each entry is {url, revision} in either order, keys quoted (sw.ts's injected list) or not.
    const files = [...text.matchAll(/\{([^{}]*?\burl"?:"[^"]+"[^{}]*?)\}/g)].map(([, entry]) => {
        const url = /\burl"?:"([^"]+)"/.exec(entry ?? "")?.[1] ?? "";
        const rev = /\brevision"?:"([^"]+)"/.exec(entry ?? "")?.[1];
        const path = `/${url.replace(/^\//, "")}`;
        return rev ? `${path}?__WB_REVISION__=${rev}` : path;
    });
    return { build, files };
}

/**
 * How the update is going. `downloading` runs behind the app, `ready` goes in as soon as nothing is
 * lost by it (`hold.ts`); `blocking` is the full page.
 */
type Phase = "idle" | "downloading" | "ready";

interface AppUpdate {
    phase: Phase;
    /** 0 to 100; null until it can be told. */
    percent: number | null;
    /** Reloads into the new build, which has finished downloading. */
    apply: () => Promise<void>;
    /** The Update app row: asks now, whatever was decided before. */
    checkNow: () => Promise<"latest" | "offline" | "started">;
    /** The build being downloaded, for showing. */
    next: string;
    /** The build the server has: undefined until asked, null when it could not be reached. */
    served: string | null | undefined;
    /** Asks which build the server has, without starting anything. */
    peek: () => void;
    /** A screen could not open: fetches the new build if there is one, else says there is none. */
    repair: () => Promise<boolean>;
}

const AppUpdateContext = createContext<AppUpdate | null>(null);

/**
 * An update is a download: the app lives on the phone, and a reload alone is answered by the old
 * worker with the old files. A tiny version file is the question, asked on opening, on coming back
 * (a page woken from memory too, as iPhones do) and on a tap, at most once a minute. A new build
 * always downloads behind the app and goes in by itself, on every screen, once nothing is lost by it
 * (`hold.ts`); a tab's root shows how it goes. Only after a 426, when this build is too old to be
 * safe, a full page with no way out. `pnpm update-test` tries every way this can go wrong (task 160).
 * Intended: an iPhone opened afresh shows no download, only Update ready. iOS fetches the new build
 * itself on launch, and registerSW waits behind it (task 058).
 */
export function AppUpdateProvider({ children }: { children: ReactNode }) {
    const queryClient = useQueryClient();
    const [phase, setPhase] = useState<Phase>("idle");
    const [leaving, setLeaving] = useState(false);
    const [percent, setPercent] = useState<number | null>(null);
    const [blocking, setBlocking] = useState(false);
    const forced = useRef(false);
    const [version, setVersion] = useState("");
    const [served, setServed] = useState<string | null | undefined>(undefined);
    // Every question about the served build also tells More where this phone stands.
    const ask = async () => {
        const build = await servedBuild();
        setServed(build);
        return build;
    };
    const updateSW = useRef<(reload?: boolean) => Promise<void>>(async () => {});
    const registration = useRef<ServiceWorkerRegistration>(undefined);
    const blockingRef = useRef(false);
    const stopWatching = useRef<() => void>(() => {});
    const applying = useRef(false);
    const target = useRef<string | null>(null);
    const phaseRef = useRef<Phase>("idle");
    useEffect(() => {
        phaseRef.current = phase;
    }, [phase]);

    const block = (on: boolean) => {
        blockingRef.current = on;
        setBlocking(on);
    };

    const apply = async () => {
        if (applying.current) return;
        applying.current = true;
        setLeaving(true);
        // The second try gets past whatever kept the first on the old build.
        const again = attempts(target.current) > 0;
        markAttempt(target.current);
        if (again && (await forceUpdate())) return;
        const reg = await currentRegistration(registration.current);
        if (reg?.waiting) {
            await takeOver(reg.waiting, TAKE_OVER_MS);
            location.reload();
            return;
        }
        // Another open page let it in already: this one is only behind.
        const active = reg?.active && (await workerBuild(reg.active));
        if (active && active !== APP_TAG) return location.reload();
        // No worker to hand over to: only leaving the old one behind reaches the new build.
        if (!(await forceUpdate())) location.reload();
    };

    // No file more in a minute: left for the next check, in this visit too.
    const giveUp = async () => {
        if (forced.current) {
            const tries = attempts(target.current);
            markAttempt(target.current);
            if (tries >= MAX_ATTEMPTS || !(await forceUpdate())) download();
            return;
        }
        setPhase("idle");
    };

    // Follows the new worker until it waits to take over, or the limit passes.
    const download = () => {
        stopWatching.current();
        setPhase("downloading");
        setPercent(null);
        let movedAt = 0;
        let resumedAt = 0;
        let lastTick = 0;
        let pending: string[] | null = null;
        let left = Infinity;
        let stopped = false;
        let savedAt = 0;
        const stop = () => {
            stopped = true;
        };
        const finish = () => {
            stop();
            setPercent(100);
            setPhase("ready");
        };
        const tick = async () => {
            if (stopped) return;
            // Asked afresh each time: a phone may not update the object it handed out.
            const reg = await currentRegistration(registration.current);
            registration.current = reg;
            if (stopped) return;
            if (reg?.waiting) return finish();
            if (savedAt && Date.now() - savedAt > SETTLE_MS) return finish();
            // Time behind a locked screen is not the download's.
            const now = Date.now();
            movedAt ||= now;
            resumedAt ||= now;
            lastTick ||= now;
            if (now - lastTick > PAUSED_MS) movedAt += now - lastTick;
            lastTick = now;
            if (now - movedAt > STALLED_MS) {
                stop();
                return void giveUp();
            }
            if (!reg?.installing && now - resumedAt > RESUME_MS) {
                resumedAt = now;
                const active = reg?.active && (await workerBuild(reg.active));
                if (active && active !== APP_TAG) return finish();
                reg?.update().catch(() => {});
            }
            try {
                const saved = await savedFiles();
                if (!pending) {
                    const next = await newWorker();
                    // Half out: the server says a new build and still serves this one's files.
                    if (next.build === APP_TAG) {
                        stop();
                        return setPhase("idle");
                    }
                    pending = next.files.filter((f) => !saved.has(f));
                }
                const total = pending.length;
                const now = pending.filter((f) => !saved.has(f)).length;
                if (now < left) movedAt = Date.now();
                left = now;
                // Only ever forward: the worker may move files between caches as it goes.
                if (total > 0)
                    setPercent((was) =>
                        Math.max(was ?? 0, Math.round(((total - now) / total) * 100)),
                    );
                if (now === 0) savedAt ||= Date.now();
            } catch {
                // Progress unknown: the bar just keeps moving.
            }
            setTimeout(() => void tick(), PROGRESS_MS);
        };
        stopWatching.current = stop;
        registration.current?.update().catch(() => {});
        void tick();
    };

    // Finished: in, the moment nothing is lost by it. Too old to be safe, at once.
    useEffect(() => {
        if (phase !== "ready") return;
        const timer = setInterval(() => {
            if (blockingRef.current || !busy(queryClient)) void apply();
        }, FREE_MS);
        return () => clearInterval(timer);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [phase]);

    const start = (build: string) => {
        target.current = build;
        setVersion(buildLabel(build));
        if (phaseRef.current === "idle") download();
    };

    const repair = async () => {
        const build = await ask();
        if (!build || build === APP_TAG || attempts(build) >= MAX_ATTEMPTS) return false;
        start(build);
        return true;
    };

    useEffect(() => {
        let lastCheckedAt = 0;
        const check = async () => {
            if (document.visibilityState !== "visible") return;
            if (phaseRef.current !== "idle" || !registration.current) return;
            if (Date.now() - lastCheckedAt < CHECK_THROTTLE_MS) return;
            lastCheckedAt = Date.now();
            const build = await ask();
            if (!build || build === APP_TAG) return;
            if (attempts(build) < MAX_ATTEMPTS) start(build);
        };
        const stop = whenIdle(() => {
            updateSW.current = registerSW({
                immediate: true,
                // Only apply reloads; a worker changing behind a current page must not.
                onNeedReload: () => {},
                // A worker already waiting, or found by the browser itself.
                onNeedRefresh: () => {
                    void ask().then(async (build) => {
                        // This page already runs that build: nothing to offer, just let the worker in;
                        // unless it is one the server took back.
                        if (build === APP_TAG) {
                            const waiting = registration.current?.waiting;
                            const its = waiting && (await workerBuild(waiting));
                            if (!its || its === APP_TAG) void updateSW.current(false);
                            return;
                        }
                        if (build && attempts(build) < MAX_ATTEMPTS) start(build);
                    });
                },
                onRegisteredSW(_url, sw) {
                    registration.current = sw;
                    void check();
                },
            });
        });
        // A screen's code from the build this page started on is gone: only the new build can open it.
        // The screen itself says so (ScreenFailed); this fetches it.
        const onChunkGone = (e: Event) => {
            // Prevented, or the router reloads the same page by itself.
            e.preventDefault();
            const { message } = (e as Event & { payload: Error }).payload;
            globalThis.__events?.push({
                type: "error",
                name: "ScreenFileGone",
                message,
                stack: "",
                path: location.pathname,
                at: new Date().toISOString(),
            });
            void repair();
        };
        const offHands = watchHands();
        window.addEventListener("vite:preloadError", onChunkGone);
        const onVisible = () => void check();
        // An iPhone often wakes the old page from memory instead of opening it: pageshow says so.
        const onShow = (e: PageTransitionEvent) => e.persisted && void check();
        const onTap = () => void check();
        document.addEventListener("visibilitychange", onVisible);
        window.addEventListener("pageshow", onShow);
        document.addEventListener("pointerdown", onTap, { passive: true });
        return () => {
            stop();
            offHands();
            stopWatching.current();
            document.removeEventListener("visibilitychange", onVisible);
            window.removeEventListener("pageshow", onShow);
            document.removeEventListener("pointerdown", onTap);
            window.removeEventListener("vite:preloadError", onChunkGone);
        };
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    useEffect(
        () =>
            onAppTooOld(() => {
                forced.current = true;
                block(true);
                // Asked first: this build must not keep reloading if the server stays ahead of it.
                void ask().then((build) => {
                    target.current = build ?? null;
                    if (build) setVersion(buildLabel(build));
                    download();
                });
            }),
        // eslint-disable-next-line react-hooks/exhaustive-deps
        [],
    );

    const value: AppUpdate = {
        phase,
        percent,
        apply,
        next: version,
        served,
        repair,
        peek: () => void ask(),
        checkNow: async () => {
            const build = await ask();
            if (!build) return "offline";
            if (build === APP_TAG) return "latest";
            start(build);
            return "started";
        },
    };
    return (
        <AppUpdateContext value={value}>
            {children}
            {blocking && <UpdateScreen version={version} phase={phase} percent={percent} />}
            {leaving && !blocking && <Leaving />}
        </AppUpdateContext>
    );
}

export function useAppUpdate(): AppUpdate {
    const update = useContext(AppUpdateContext);
    if (!update) throw new Error("AppUpdateProvider is missing");
    return update;
}

/** The splash's own look while the new build takes over, so the restart reads as one. */
function Leaving() {
    const app = useApp();
    return (
        <div className="boot" style={{ zIndex: 100 }}>
            <img
                className="boot-logo"
                src={app.signIn.logo ?? "/icons/icon-192x192.png"}
                alt=""
                width={70}
                height={70}
            />
            <div className="boot-track">
                <div className="boot-bar" />
            </div>
        </div>
    );
}

/** A bar for the download: filled to `percent`, or sweeping while that is unknown. */
export function UpdateBar({ percent, dark = false }: { percent: number | null; dark?: boolean }) {
    return (
        <div
            className={`h-1.5 overflow-hidden rounded-full ${dark ? "bg-white/25" : "bg-gray-200"}`}
        >
            {percent === null ? (
                <div className="sweep h-full w-full" />
            ) : (
                <div
                    className={`h-full rounded-full transition-[width] duration-300 ${dark ? "bg-white" : "bg-brand"}`}
                    style={{ width: `${percent}%` }}
                />
            )}
        </div>
    );
}

/** The full page, only after a 426: this build is too old to keep using, so the new one comes in first. */
function UpdateScreen({
    version,
    phase,
    percent,
}: {
    version: string;
    phase: Phase;
    percent: number | null;
}) {
    const t = useT();
    const app = useApp();
    const logo = app.signIn.logo ?? "/icons/icon-192x192.png";
    const done = phase === "ready";
    return (
        <div className="fixed inset-0 z-[100] flex flex-col items-center justify-center gap-6 bg-white p-8 text-center animate-fade-in">
            <img
                src={logo}
                alt=""
                width={88}
                height={88}
                className={`rounded-[28.6%] ${done ? "" : "animate-pulse"}`}
            />
            <div className="space-y-1">
                <p className="text-xl font-bold text-gray-900">
                    {t("shell.updating").replace("{app}", app.shortName)}
                </p>
                {version && <p className="text-sm text-gray-900">{version}</p>}
            </div>
            <div className="w-full max-w-xs space-y-2">
                <UpdateBar percent={percent} />
                <p className="text-sm font-medium text-gray-900">
                    {done
                        ? t("shell.updateDone")
                        : percent === null
                          ? t("shell.updateDownloading")
                          : `${t("shell.updateDownloading")} ${percent}%`}
                </p>
            </div>
            <p className="text-sm text-gray-900">{t("shell.updateKeepOpen")}</p>
        </div>
    );
}
