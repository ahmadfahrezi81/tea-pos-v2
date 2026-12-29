import { loadArea } from "@tea-pos/i18n";
import { BuyScreen } from "@tea-pos/supply/BuyScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/bought")({
    // Finance's: the words of a receipt's photo.
    loader: () => Promise.all([loadArea("supply"), loadArea("finance")]),
    staticData: { shell: { titleKey: "supply.addPurchase", parent: ".." } },
    component: BuyScreen,
});
