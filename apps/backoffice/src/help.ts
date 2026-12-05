import type { HelpPage } from "@tea-pos/shell/Help";

/** The backoffice's Help pages, in More → Help; each screen's ⓘ opens its own. */
export const HELP: HelpPage[] = [
    {
        id: "store",
        group: "help.groupStores",
        title: "store.helpTitle",
        area: "store",
        prefix: "storeHelp",
        topics: ["Range", "Home", "Store", "Fresh"],
    },
    {
        id: "pay",
        group: "help.groupPay",
        title: "pay.helpTitle",
        area: "pay",
        prefix: "pay",
        topics: ["Period", "Review", "Paying", "Setup"],
    },
    {
        id: "access",
        group: "help.groupPeople",
        title: "uac.helpTitle",
        area: "uac",
        prefix: "uac",
        topics: ["OneAccount", "Seller", "Office", "Owner", "Stores", "Inactive", "Requests"],
    },
    {
        id: "chat",
        group: "help.groupChats",
        title: "chatHelp.helpTitle",
        area: "chat",
        prefix: "chatHelp",
        topics: ["Threads", "Reactions", "Mentions", "Forward", "Photos", "System"],
    },
];
