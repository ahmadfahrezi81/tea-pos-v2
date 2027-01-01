import type { LucideIcon } from "lucide-react";

import { KIND_ICON } from "./labels";

type Kind = keyof typeof KIND_ICON;

/** A colour per kind of chat; VIP is a group. */
const COLOR: Record<Kind, string> = {
    personal: "bg-sky-600",
    general: "bg-amber-600",
    store: "bg-emerald-600",
    group: "bg-pink-600",
    admin: "bg-pink-600",
};

/** A chat's picture: its kind's icon in white on its kind's colour. */
export function ChannelFace({
    kind,
    size,
    icon: Icon = KIND_ICON[kind],
}: {
    kind: Kind;
    size: number;
    icon?: LucideIcon;
}) {
    return (
        <span
            className={`flex shrink-0 items-center justify-center rounded-[28.6%] text-white ${COLOR[kind]}`}
            style={{ width: size, height: size }}
        >
            <Icon size={Math.round(size * 0.54)} strokeWidth={2.1} />
        </span>
    );
}
