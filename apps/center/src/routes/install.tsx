import { loadArea } from "@tea-pos/i18n";
import { createFileRoute, redirect } from "@tanstack/react-router";
import { InstallScreen } from "@tea-pos/shell/InstallScreen";
import { isInstalled } from "@tea-pos/ui/permissions";

export const Route = createFileRoute("/install")({
    // Inside the installed app there is nothing to install.
    beforeLoad: () => {
        if (isInstalled()) throw redirect({ to: "/" });
    },
    loader: () => loadArea("install"),
    component: InstallScreen,
});
