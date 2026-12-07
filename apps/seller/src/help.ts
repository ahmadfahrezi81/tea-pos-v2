import type { HelpPage } from "@tea-pos/shell/loadHelp";

/** The seller app's Help pages, in More → Help. */
export const HELP: HelpPage[] = [
    {
        id: "chat",
        group: "help.groupChats",
        title: "chatHelp.helpTitle",
        area: "chat",
        prefix: "chatHelp",
        topics: ["Threads", "Reactions", "Mentions", "Forward", "Photos", "System"],
    },
];
