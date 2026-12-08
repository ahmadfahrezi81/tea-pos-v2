import { createFileRoute } from "@tanstack/react-router";

import { Home } from "../../../home/Home";
import { rangeSearch } from "../../../store/range";

export const Route = createFileRoute("/_shell/$tenant/home")({
    validateSearch: rangeSearch,
    staticData: { shell: { titleKey: "nav.home", parent: null, refreshable: true } },
    component: Home,
});
