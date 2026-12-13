import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { OrderDelete } from "../../../../../../../store/fix/FixPages";

export const Route = createFileRoute("/_shell/$tenant/store/$storeId/orders/$orderId/delete")({
    loader: () => loadArea("store"),
    staticData: { shell: { titleKey: "nav.deleteOrder", parent: "../.." } },
    component: function Fix() {
        return <OrderDelete orderId={Route.useParams().orderId} />;
    },
});
