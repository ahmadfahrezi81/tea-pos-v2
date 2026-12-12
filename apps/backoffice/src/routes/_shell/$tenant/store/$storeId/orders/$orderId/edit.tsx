import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { OrderEdit } from "../../../../../../../store/fix/FixPages";

export const Route = createFileRoute("/_shell/$tenant/store/$storeId/orders/$orderId/edit")({
    loader: () => loadArea("store"),
    staticData: { shell: { titleKey: "nav.editOrder", parent: "../.." } },
    component: function Fix() {
        return <OrderEdit orderId={Route.useParams().orderId} />;
    },
});
