import type en from "./en.json";
import type moreArea from "./areas/more.en.json";
import type payArea from "./areas/pay.en.json";
import type sellerArea from "./areas/seller.en.json";
import type storeArea from "./areas/store.en.json";
import type uacArea from "./areas/uac.en.json";
import type chatArea from "./areas/chat.en.json";
import type tasksArea from "./areas/tasks.en.json";
import type financeArea from "./areas/finance.en.json";
import type supplyArea from "./areas/supply.en.json";
import type productsArea from "./areas/products.en.json";
import type installArea from "./areas/install.en.json";
import type automationsArea from "./areas/automations.en.json";

export type Locale = "en" | "id";

/**
 * Every message: the core file (the shell and each app's first screen, loaded at start) and
 * the areas, each loaded with the screens that use it (`loadArea`), so the first open carries
 * only what it draws.
 */
export type Messages = typeof en &
    typeof storeArea &
    typeof payArea &
    typeof moreArea &
    typeof sellerArea &
    typeof uacArea &
    typeof chatArea &
    typeof tasksArea &
    typeof financeArea &
    typeof supplyArea &
    typeof productsArea &
    typeof installArea &
    typeof automationsArea;
export type Area =
    | "store"
    | "pay"
    | "more"
    | "seller"
    | "uac"
    | "chat"
    | "tasks"
    | "finance"
    | "supply"
    | "products"
    | "install"
    | "automations";

type Leaves<T, P extends string = ""> = {
    [K in keyof T & string]: T[K] extends string ? `${P}${K}` : Leaves<T[K], `${P}${K}.`>;
}[keyof T & string];

export type MessageKey = Leaves<Messages>;

// Typing each language's import as its English twin keeps their keys in step.
const areas: Record<Area, Record<Locale, () => Promise<{ default: object }>>> = {
    store: {
        en: () => import("./areas/store.en.json"),
        id: (): Promise<{ default: typeof storeArea }> => import("./areas/store.id.json"),
    },
    pay: {
        en: () => import("./areas/pay.en.json"),
        id: (): Promise<{ default: typeof payArea }> => import("./areas/pay.id.json"),
    },
    more: {
        en: () => import("./areas/more.en.json"),
        id: (): Promise<{ default: typeof moreArea }> => import("./areas/more.id.json"),
    },
    seller: {
        en: () => import("./areas/seller.en.json"),
        id: (): Promise<{ default: typeof sellerArea }> => import("./areas/seller.id.json"),
    },
    uac: {
        en: () => import("./areas/uac.en.json"),
        id: (): Promise<{ default: typeof uacArea }> => import("./areas/uac.id.json"),
    },
    chat: {
        en: () => import("./areas/chat.en.json"),
        id: (): Promise<{ default: typeof chatArea }> => import("./areas/chat.id.json"),
    },
    tasks: {
        en: () => import("./areas/tasks.en.json"),
        id: (): Promise<{ default: typeof tasksArea }> => import("./areas/tasks.id.json"),
    },
    finance: {
        en: () => import("./areas/finance.en.json"),
        id: (): Promise<{ default: typeof financeArea }> => import("./areas/finance.id.json"),
    },
    supply: {
        en: () => import("./areas/supply.en.json"),
        id: (): Promise<{ default: typeof supplyArea }> => import("./areas/supply.id.json"),
    },
    products: {
        en: () => import("./areas/products.en.json"),
        id: (): Promise<{ default: typeof productsArea }> => import("./areas/products.id.json"),
    },
    install: {
        en: () => import("./areas/install.en.json"),
        id: (): Promise<{ default: typeof installArea }> => import("./areas/install.id.json"),
    },
    automations: {
        en: () => import("./areas/automations.en.json"),
        id: (): Promise<{ default: typeof automationsArea }> =>
            import("./areas/automations.id.json"),
    },
};

let active: { locale: Locale; messages: Messages } | null = null;

/** The language loaded now. */
export const activeLocale = (): Locale => active?.locale ?? "en";
const loaded = new Map<Area, Promise<void>>();

// Only the active language is downloaded.
export async function loadMessages(locale: Locale): Promise<Messages> {
    const mod: { default: typeof en } =
        locale === "id" ? await import("./id.json") : await import("./en.json");
    // A copy: areas are merged into it as they load.
    const messages = structuredClone(mod.default) as Messages;
    active = { locale, messages };
    return messages;
}

function merge(messages: Messages, part: object) {
    const target = messages as unknown as Record<string, Record<string, unknown>>;
    for (const [section, values] of Object.entries(part as Record<string, object>)) {
        target[section] = { ...target[section], ...values };
    }
}

/**
 * Loads an area's messages into the active language, once; a route awaits it in its `loader`,
 * so its screen never draws a key before its words.
 */
export function loadArea(area: Area): Promise<void> {
    return once(loaded, area, async () => {
        if (!active) throw new Error("loadMessages first");
        const { messages, locale } = active;
        merge(messages, (await areas[area][locale]()).default);
    });
}

/** `load()` once per key; a failed download (no signal) is tried again next time. */
export function once<K, T>(cache: Map<K, Promise<T>>, key: K, load: () => Promise<T>): Promise<T> {
    let done = cache.get(key);
    if (!done) {
        done = load();
        cache.set(key, done);
        done.catch(() => cache.delete(key));
    }
    return done;
}

/** Another language's words, with every area already loaded: nothing changes until `activate`. */
export async function messagesFor(locale: Locale): Promise<Messages> {
    const mod: { default: typeof en } =
        locale === "id" ? await import("./id.json") : await import("./en.json");
    const messages = structuredClone(mod.default) as Messages;
    const parts = await Promise.all([...loaded.keys()].map((area) => areas[area][locale]()));
    for (const part of parts) merge(messages, part.default);
    return messages;
}

/** Makes `messages` (from `messagesFor`) the active language; areas load into it from now on. */
export function activate(locale: Locale, messages: Messages) {
    active = { locale, messages };
    for (const area of loaded.keys()) loaded.set(area, Promise.resolve());
}

export function t(messages: Messages, key: MessageKey): string {
    let value: unknown = messages;
    for (const part of key.split(".")) value = (value as Record<string, unknown>)?.[part];
    return typeof value === "string" ? value : key;
}
