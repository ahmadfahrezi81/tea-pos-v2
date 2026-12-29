import { loadArea } from "@tea-pos/i18n";
import { ItemScreen } from "@tea-pos/supply/ItemScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/$item")({
    loader: () => Promise.all([loadArea("supply"), loadArea("finance")]),
    staticData: { shell: { titleKey: "nav.supply", parent: "..", refreshable: true } },
    component: function ItemRoute() {
        return <ItemScreen id={Route.useParams().item} />;
    },
});
