import { useT } from "@tea-pos/i18n/react";
import { Badge } from "@tea-pos/ui/Badge";
import { Asterisk } from "lucide-react";

/** The Assistant's photo, in the AI badge's own colour; `bare` is its sign alone. */
export function AssistantFace({ size = 36, bare }: { size?: number; bare?: boolean }) {
    return (
        <span
            className={`flex shrink-0 items-center justify-center rounded-[28.6%] ${bare ? "text-violet-600" : "bg-violet-600 text-white"}`}
            style={{ width: size, height: size }}
        >
            <Asterisk size={bare ? size : Math.round(size * 0.72)} strokeWidth={2.75} />
        </span>
    );
}

/** AI beside its name, so everyone knows it is not a person. */
export function AiBadge() {
    const t = useT();
    return (
        <Badge tone="ai" size="sm">
            {t("chat.ai")}
        </Badge>
    );
}
