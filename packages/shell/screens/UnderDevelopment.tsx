import { useT } from "@tea-pos/i18n/react";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Hammer } from "lucide-react";

/** A root whose area is not built yet. */
export function UnderDevelopment() {
    const t = useT();
    return (
        <EmptyState
            icon={Hammer}
            title={t("shell.underDev")}
            body={t("shell.underDevBody")}
            className="min-h-full py-24"
        />
    );
}
