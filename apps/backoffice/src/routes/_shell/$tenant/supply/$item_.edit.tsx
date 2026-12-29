import { loadArea } from "@tea-pos/i18n";
import { ItemFormScreen } from "@tea-pos/supply/ItemFormScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/$item_/edit")({
    loader: () => loadArea("supply"),
    staticData: { shell: { titleKey: "supply.editItem", parent: ".." } },
    component: function ItemFormRoute() {
        return <ItemFormScreen id={Route.useParams().item} />;
    },
});
