import { createFileRoute } from "@tanstack/react-router";

import { Home } from "../../../home/Home";

export const Route = createFileRoute("/_shell/$tenant/home")({
    staticData: { shell: { titleKey: "nav.home", parent: null } },
    component: Home,
});
