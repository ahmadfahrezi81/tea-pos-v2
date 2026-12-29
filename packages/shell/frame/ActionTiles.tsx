import { Link } from "@tanstack/react-router";
import type { LucideIcon } from "lucide-react";

/** What a tab is for, as two or three big buttons in a row: a large icon over its word. */
export function ActionTiles({
    tiles,
}: {
    tiles: { to: string; search?: Record<string, string>; icon: LucideIcon; label: string }[];
}) {
    return (
        <div className={`grid gap-2 ${tiles.length === 2 ? "grid-cols-2" : "grid-cols-3"}`}>
            {tiles.map(({ to, search, icon: Icon, label }) => (
                <Link
                    key={to}
                    to={to}
                    search={search as never}
                    className="flex min-w-0 flex-col items-center justify-center gap-2 rounded-2xl bg-white px-1 py-4 text-center text-[13px] leading-tight font-semibold text-gray-900 active:bg-slate-100"
                >
                    <Icon size={28} strokeWidth={2} className="text-brand" />
                    {label}
                </Link>
            ))}
        </div>
    );
}
