import { loadArea } from "@tea-pos/i18n";
import { AdjustScreen } from "@tea-pos/supply/AdjustScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/$item_/adjust")({
    loader: () => loadArea("supply"),
    staticData: { shell: { titleKey: "supply.adjust", parent: ".." } },
    component: function AdjustRoute() {
        return <AdjustScreen id={Route.useParams().item} />;
    },
});
