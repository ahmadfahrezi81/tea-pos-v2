import { activeLocale, once, type Locale } from "./index";

/** One Help topic: its heading, one point a line, and what goes wrong most, last. */
export type HelpTopic = { id: string; title: string; points: string[]; if?: string };
export type HelpGroup = { id: string; title: string; topics: HelpTopic[] };
type HelpFiles = Record<Locale, () => Promise<{ default: HelpGroup[] }>>;

// One loader per app: the service worker precaches every chunk a build has, so each app's
// build carries only its own files.
const seller: HelpFiles = {
    en: () => import("./help/seller.en.json"),
    id: () => import("./help/seller.id.json"),
};
const backoffice: HelpFiles = {
    en: () => import("./help/backoffice.en.json"),
    id: () => import("./help/backoffice.id.json"),
};
const center: HelpFiles = {
    en: () => import("./help/center.en.json"),
    id: () => import("./help/center.id.json"),
};

const loaded = new Map<string, Promise<HelpGroup[]>>();

function load(app: string, files: HelpFiles): Promise<HelpGroup[]> {
    const locale = activeLocale();
    return once(loaded, `${app}.${locale}`, () => files[locale]().then((m) => m.default));
}

/** An app's Help in the active language, downloaded once. */
export const loadSellerHelp = () => load("seller", seller);
export const loadBackofficeHelp = () => load("backoffice", backoffice);
export const loadCenterHelp = () => load("center", center);

/** A topic by its address, `/help/<group>/<topic>`. */
export const helpTopic = (groups: HelpGroup[], group: string, topic: string) =>
    groups.find((g) => g.id === group)?.topics.find((x) => x.id === topic);
