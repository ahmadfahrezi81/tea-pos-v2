import { lazySheet } from "@tea-pos/ui/lazySheet";
import { usePermissionHelp } from "@tea-pos/ui/permissions";

const PermissionHelpView = lazySheet(() =>
    import("./PermissionHelpView").then((m) => m.PermissionHelpView),
);

/** Mounted once by the shell. */
export function PermissionHelpHost() {
    const help = usePermissionHelp();
    if (!help) return null;
    return <PermissionHelpView open help={help} />;
}
