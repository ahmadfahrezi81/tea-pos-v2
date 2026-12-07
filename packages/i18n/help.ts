import { activeLocale, type Locale } from "./index";

/** One Help topic: its heading, one point a line, and what goes wrong most, last. */
export type HelpTopic = { id: string; title: string; points: string[]; if?: string };
export type HelpGroup = { id: string; title: string; topics: HelpTopic[] };
type HelpFile = { default: { groups: HelpGroup[] } };
type HelpFiles = Record<Locale, () => Promise<HelpFile>>;

// One loader per app, so each app's build carries only its own files.
const seller: HelpFiles = {
    en: () => import("./help/seller.en.json"),
    id: () => import("./help/seller.id.json"),
};
const backoffice: HelpFiles = {
    en: () => import("./help/backoffice.en.json"),
    id: () => import("./help/backoffice.id.json"),
};

const loaded = new Map<string, Promise<HelpGroup[]>>();

/** An app's Help in the active language, downloaded once; a failed download is tried again next time. */
function load(app: string, files: HelpFiles): Promise<HelpGroup[]> {
    const locale = activeLocale();
    const key = `${app}.${locale}`;
    let done = loaded.get(key);
    if (!done) {
        done = files[locale]().then((m) => m.default.groups);
        loaded.set(key, done);
        done.catch(() => loaded.delete(key));
    }
    return done;
}

export const loadSellerHelp = () => load("seller", seller);
export const loadBackofficeHelp = () => load("backoffice", backoffice);
