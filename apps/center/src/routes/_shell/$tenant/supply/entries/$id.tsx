import { loadArea } from "@tea-pos/i18n";
import { EntryScreen } from "@tea-pos/supply/EntryScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/entries/$id")({
    loader: () => loadArea("supply"),
    staticData: { shell: { titleKey: "supply.editPurchase", parent: "../.." } },
    component: function EntryRoute() {
        return <EntryScreen id={Route.useParams().id} />;
    },
});
