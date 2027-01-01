import { loadArea } from "@tea-pos/i18n";
import { UsedInScreen } from "@tea-pos/supply/UsedInScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/$item_/uses")({
    loader: () => loadArea("supply"),
    staticData: { shell: { titleKey: "supply.usedIn", parent: ".." } },
    component: function UsedInRoute() {
        return <UsedInScreen id={Route.useParams().item} />;
    },
});
