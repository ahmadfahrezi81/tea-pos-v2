import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { Flags } from "../../../../more/Flags";

export const Route = createFileRoute("/_shell/$tenant/more/flags")({
    loader: () => loadArea("seller"),
    staticData: { shell: { titleKey: "more.flags", parent: ".." } },
    component: Flags,
});
