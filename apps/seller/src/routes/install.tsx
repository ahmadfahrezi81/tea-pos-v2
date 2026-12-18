import { loadArea } from "@tea-pos/i18n";
import { createFileRoute, redirect } from "@tanstack/react-router";
import { InstallScreen } from "@tea-pos/shell/InstallScreen";
import { isInstalled } from "@tea-pos/ui/permissions";

export const Route = createFileRoute("/install")({
    validateSearch: (search: Record<string, unknown>): { from?: "v1" } =>
        search.from === "v1" ? { from: "v1" } : {},
    // Inside the installed app there is nothing to install. The old app (task 127) opens this page inside
    // itself, where it looks installed too, so it says so.
    beforeLoad: ({ search }) => {
        if (isInstalled() && search.from !== "v1") throw redirect({ to: "/" });
    },
    loader: () => loadArea("install"),
    component: InstallScreen,
});
