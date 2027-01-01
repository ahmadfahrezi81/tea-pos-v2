import { loadArea } from "@tea-pos/i18n";
import { BuyScreen } from "@tea-pos/supply/BuyScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/bought")({
    loader: () => Promise.all([loadArea("supply"), loadArea("finance")]),
    staticData: { shell: { titleKey: "supply.addPurchase", parent: ".." } },
    component: BuyScreen,
});
