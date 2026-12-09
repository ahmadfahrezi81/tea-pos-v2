import { useT } from "@tea-pos/i18n/react";
import { useAccess } from "@tea-pos/shell/tenant";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Outlet } from "@tanstack/react-router";
import { Lock } from "lucide-react";

/** Shown in Tasks or Finance to someone not given it in UAC (task 100). */
export function AreaLock() {
    const t = useT();
    return (
        <EmptyState
            title={t("shell.notOpen")}
            body={t("shell.notOpenSub")}
            icon={Lock}
            className="min-h-full py-24"
        />
    );
}

/** Every screen of an area, or the lock: nothing in it asks Go for what it would refuse. */
export function AreaGate({ area }: { area: "tasks" | "finance" }) {
    return useAccess(area).level ? <Outlet /> : <AreaLock />;
}
