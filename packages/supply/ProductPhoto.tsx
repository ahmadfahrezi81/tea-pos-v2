import { Picture } from "@tea-pos/ui/Picture";
import { CupSoda } from "lucide-react";

/** A product's photo, or a cup while it has none. */
export function ProductPhoto({ url, className }: { url?: string; className: string }) {
    return url ? (
        <Picture src={url} className={`rounded-xl ${className}`} />
    ) : (
        <span
            className={`flex shrink-0 items-center justify-center rounded-xl bg-slate-100 text-gray-600 ${className}`}
        >
            <CupSoda size={24} />
        </span>
    );
}
