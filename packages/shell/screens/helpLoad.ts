import { loadArea, type Area, type MessageKey } from "@tea-pos/i18n";

/**
 * One Help page: its title, the area its words live in, and its topics, each a heading
 * (`<prefix>.help<Topic>`) and points (`…Body`, one a line).
 */
export type HelpPage = {
    id: string;
    group: MessageKey;
    title: MessageKey;
    area: Area;
    prefix: string;
    topics: string[];
};

/** The words of every page, for the Help centre's search. Apart from the screen: route loaders load at start. */
export const loadHelp = (pages: HelpPage[]) =>
    Promise.all([...new Set(pages.map((p) => p.area))].map(loadArea));
