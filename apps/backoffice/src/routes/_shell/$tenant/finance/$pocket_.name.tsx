import { loadArea } from "@tea-pos/i18n";
import { createFileRoute, notFound } from "@tanstack/react-router";

import { PlaceName } from "../../../../finance/PlaceName";

export const Route = createFileRoute("/_shell/$tenant/finance/$pocket_/name")({
    params: {
        parse: ({ pocket }) => {
            if (pocket !== "cash" && pocket !== "bank" && pocket !== "savings") throw notFound();
            return { pocket: pocket as "cash" | "bank" | "savings" };
        },
        stringify: ({ pocket }) => ({ pocket }),
    },
    loader: () => loadArea("finance"),
    staticData: { shell: { titleKey: "nav.finance", parent: ".." } },
    component: function PlaceNameRoute() {
        return <PlaceName kind={Route.useParams().pocket} />;
    },
});
