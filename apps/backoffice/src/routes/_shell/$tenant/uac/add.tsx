import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { AddPersonPage } from "../../../../uac/AddPersonPage";

export const Route = createFileRoute("/_shell/$tenant/uac/add")({
    loader: () => loadArea("uac"),
    staticData: { shell: { titleKey: "uac.addPerson", parent: ".." } },
    component: AddPersonPage,
});
