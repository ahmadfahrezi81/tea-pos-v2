import { loadArea } from "@tea-pos/i18n";
import { createFileRoute, notFound } from "@tanstack/react-router";

import { Pocket } from "../../../../finance/Pocket";

export const Route = createFileRoute("/_shell/$tenant/finance/$pocket")({
    params: {
        parse: ({ pocket }) => {
            if (pocket !== "cash" && pocket !== "bank" && pocket !== "savings") throw notFound();
            return { pocket: pocket as "cash" | "bank" | "savings" };
        },
        stringify: ({ pocket }) => ({ pocket }),
    },
    loader: () => loadArea("finance"),
    staticData: { shell: { titleKey: "nav.finance", parent: "..", refreshable: true } },
    component: function PocketRoute() {
        return <Pocket kind={Route.useParams().pocket} />;
    },
});
