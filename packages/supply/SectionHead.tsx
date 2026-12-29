import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Link } from "@tanstack/react-router";

/** A card's heading, with the way to all of it, or to change it, on the right. */
export function SectionHead({
    title,
    link,
}: {
    title: string;
    link?: { label: string; to: string; search?: object };
}) {
    return (
        <div className="flex items-center justify-between">
            <SectionLabel>{title}</SectionLabel>
            {link && (
                <Link
                    to={link.to as string}
                    search={link.search as never}
                    className="px-1 text-sm font-semibold text-brand active:opacity-70"
                >
                    {link.label} ›
                </Link>
            )}
        </div>
    );
}
