import { usePermissionHelp } from "@tea-pos/ui/permissions";
import { lazy, Suspense } from "react";

const PermissionHelpView = lazy(() =>
    import("./PermissionHelpView").then((m) => ({ default: m.PermissionHelpView })),
);

/** Mounted once by the shell; the sheet loads the first time it opens. */
export function PermissionHelpHost() {
    const help = usePermissionHelp();
    if (!help) return null;
    return (
        <Suspense fallback={null}>
            <PermissionHelpView help={help} />
        </Suspense>
    );
}
