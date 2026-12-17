import type { Locale, MessageKey } from "@tea-pos/i18n";

/** Everything that makes one app differ from another, in one file per app (`app.config.ts`). */
export interface AppConfig {
    /** Which app this is, as the API knows it. */
    id: "seller" | "backoffice" | "center";
    /** Its own port locally, so each keeps its sign-in address (Supabase allows only these). */
    port: 5173 | 5174 | 5175;
    /** Home-screen and window title. */
    name: string;
    shortName: string;
    description: string;
    /** Brand colour: buttons, the active tab, the loading bar. Any CSS colour. */
    brand: string;
    signIn: {
        logo?: string;
        titleKey: MessageKey;
        subtitleKey: MessageKey;
    };
    /** Languages offered; the first is the default. */
    locales: readonly [Locale, ...Locale[]];
    /**
     * The store picker: "one" works in one store and must pick it (seller sells from it);
     * "all" looks at stores and also offers All stores, its default (backoffice).
     */
    stores: "one" | "all";
    /** More offers Install app while it runs in a browser (task 115). */
    install?: boolean;
}

export const defineApp = (app: AppConfig) => app;
