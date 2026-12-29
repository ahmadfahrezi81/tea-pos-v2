import type { MessageKey } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { Sheet } from "@tea-pos/ui/Sheet";
import {
    BottleWine,
    Cherry,
    Bubbles,
    Citrus,
    Coffee,
    Cuboid,
    CupSoda,
    Disc,
    Droplet,
    Flame,
    Leaf,
    Milk,
    Package,
    Pencil,
    Scroll,
    ShoppingBag,
    Snowflake,
    SprayCan,
    Utensils,
    Wheat,
    type LucideIcon,
} from "lucide-react";
import { useState } from "react";

import { levelOf, type SupplyItem } from "./supply";

type Picture = { icon: LucideIcon; color: string; word: MessageKey; names?: RegExp };

/** An item's pictures, each its own colour; `names`: what an item is called that gets it unasked, first match wins. */
const PICTURES = {
    boba: {
        icon: Bubbles,
        color: "bg-stone-700",
        word: "supply.icons.boba",
        names: /\b(boba|pearls?|jelly|topping|bubble)\b/i,
    },
    syrup: {
        icon: BottleWine,
        color: "bg-pink-700",
        word: "supply.icons.syrup",
        names: /\b(syrup|sirup|sirop|sauce|saus)\b/i,
    },
    milk: {
        icon: Milk,
        color: "bg-indigo-600",
        word: "supply.icons.milk",
        names: /\b(milk|susu|creamer|cream|krim|krimer)\b/i,
    },
    bag: {
        icon: ShoppingBag,
        color: "bg-green-700",
        word: "supply.icons.bag",
        names: /\b(bags?|plastic|plastik|kantong|kresek)\b/i,
    },
    leaf: {
        icon: Leaf,
        color: "bg-emerald-700",
        word: "supply.icons.leaf",
        names: /\b(tea|teh|matcha|leaf|leaves|daun|mint)\b/i,
    },
    cup: {
        icon: CupSoda,
        color: "bg-teal-700",
        word: "supply.icons.cup",
        names: /\b(cups?|gelas)\b/i,
    },
    lid: {
        icon: Disc,
        color: "bg-slate-600",
        word: "supply.icons.lid",
        names: /\b(lids?|tutup|seal|sealer)\b/i,
    },
    straw: {
        icon: Utensils,
        color: "bg-violet-700",
        word: "supply.icons.straw",
        names: /\b(straws?|sedotan|spoons?|sendok|forks?|garpu)\b/i,
    },
    sugar: {
        icon: Cuboid,
        color: "bg-amber-700",
        word: "supply.icons.sugar",
        names: /\b(sugar|gula|salt|garam)\b/i,
    },
    ice: {
        icon: Snowflake,
        color: "bg-sky-600",
        word: "supply.icons.ice",
        names: /\b(ice|es)\b/i,
    },
    citrus: {
        icon: Citrus,
        color: "bg-lime-700",
        word: "supply.icons.citrus",
        names: /\b(lemon|lime|jeruk|orange|nipis)\b/i,
    },
    fruit: {
        icon: Cherry,
        color: "bg-rose-700",
        word: "supply.icons.fruit",
        names: /\b(lychee|leci|fruit|buah|peach|mango|mangga|strawberry|stroberi)\b/i,
    },
    coffee: {
        icon: Coffee,
        color: "bg-amber-900",
        word: "supply.icons.coffee",
        names: /\b(coffee|kopi)\b/i,
    },
    powder: {
        icon: Wheat,
        color: "bg-yellow-700",
        word: "supply.icons.powder",
        names: /\b(powder|bubuk|flour|tepung)\b/i,
    },
    water: {
        icon: Droplet,
        color: "bg-blue-700",
        word: "supply.icons.water",
        names: /\b(water|air|galon|gallon)\b/i,
    },
    gas: {
        icon: Flame,
        color: "bg-orange-700",
        word: "supply.icons.gas",
        names: /\b(gas|elpiji|lpg)\b/i,
    },
    paper: {
        icon: Scroll,
        color: "bg-stone-500",
        word: "supply.icons.paper",
        names: /\b(napkins?|tissues?|tisu|paper|kertas|labels?|stickers?|stiker)\b/i,
    },
    clean: {
        icon: SprayCan,
        color: "bg-cyan-700",
        word: "supply.icons.clean",
        names: /\b(soap|sabun|cleaner|detergent|deterjen|sponge|spons)\b/i,
    },
    box: { icon: Package, color: "bg-slate-500", word: "supply.icons.box" },
} satisfies Record<string, Picture>;

type PictureKey = keyof typeof PICTURES;
const KEYS = Object.keys(PICTURES) as PictureKey[];

type Shown = Pick<SupplyItem, "name" | "icon">;

/** The picture an item was given, else the one its name asks for, else a box. */
function pictureOf({ name, icon }: Shown): PictureKey {
    if (icon && icon in PICTURES) return icon as PictureKey;
    return KEYS.find((k) => (PICTURES[k] as Picture).names?.test(name)) ?? "box";
}

export const iconOf = (item: Shown): LucideIcon => PICTURES[pictureOf(item)].icon;

/** An item's picture as a chat's: white on its own colour. */
export function ItemIcon({ item, size = 40 }: { item: Shown; size?: number }) {
    const { icon: Icon, color } = PICTURES[pictureOf(item)];
    return (
        <span
            className={`flex shrink-0 items-center justify-center rounded-[28.6%] text-white ${color}`}
            style={{ width: size, height: size }}
        >
            <Icon size={Math.round(size * 0.54)} strokeWidth={2.1} />
        </span>
    );
}

const TONES = {
    red: ["text-red-600", "text-red-100"],
    green: ["text-green-600", "text-slate-100"],
} as const;

/** A ring that empties as a battery; full is two weeks. */
function Ring({ full, track }: { full: number; track: string }) {
    return (
        <svg viewBox="0 0 56 56" className="absolute inset-0 -rotate-90" aria-hidden="true">
            <g fill="none" strokeWidth={6}>
                <circle cx={28} cy={28} r={25} stroke="currentColor" className={track} />
                {full > 0 && (
                    <circle
                        cx={28}
                        cy={28}
                        r={25}
                        stroke="currentColor"
                        strokeLinecap="round"
                        pathLength={100}
                        strokeDasharray={`${Math.max(2, full * 100)} 100`}
                    />
                )}
            </g>
        </svg>
    );
}

/** An item's picture in its ring; grey and without a level when that is not known. */
export function ItemBattery({ item }: { item: SupplyItem }) {
    const { icon: Icon } = PICTURES[pictureOf(item)];
    const level = levelOf(item);
    const [color, track] = level ? TONES[level.tone] : ["text-slate-500", "text-slate-100"];
    return (
        <span
            className={`relative flex size-14 shrink-0 items-center justify-center max-[379px]:size-12 ${color}`}
        >
            <Ring full={level?.full ?? 0} track={track} />
            <Icon className="size-[42%]" strokeWidth={2.2} />
        </span>
    );
}

/** The days an item still lasts, in its ring; nothing when that is not known. */
export function DaysRing({ item }: { item: SupplyItem }) {
    const t = useT();
    const level = levelOf(item);
    if (!level || item.daysLeft === undefined) return null;
    const [color, track] = TONES[level.tone];
    const low = level.tone === "red";
    return (
        <span
            className={`relative flex size-15 shrink-0 flex-col items-center justify-center ${color}`}
        >
            <Ring full={level.full} track={track} />
            <span
                className={`text-[21px] leading-none font-bold tracking-tight ${low ? "text-red-700" : "text-gray-900"}`}
            >
                {item.daysLeft}
            </span>
            <span
                className={`text-[12px] leading-tight font-semibold ${low ? "text-red-700" : "text-gray-900"}`}
            >
                {t(item.daysLeft === 1 ? "supply.dayWord" : "supply.daysWord")}
            </span>
        </span>
    );
}

/** The item's icon on top of its form; a tap opens all of them. */
export function IconInput({ item, onChange }: { item: Shown; onChange: (icon: string) => void }) {
    const t = useT();
    const [open, setOpen] = useState(false);
    const now = pictureOf(item);
    return (
        <>
            <button
                type="button"
                onClick={() => setOpen(true)}
                aria-label={t("supply.icon")}
                className="relative mx-auto block active:opacity-70"
            >
                <ItemIcon item={item} size={84} />
                <span className="absolute -right-2 -bottom-2 flex size-8 items-center justify-center rounded-full border-2 border-slate-100 bg-white text-gray-900">
                    <Pencil size={16} strokeWidth={2.4} />
                </span>
            </button>
            <Sheet open={open} onClose={() => setOpen(false)} title={t("supply.icon")}>
                <div className="grid grid-cols-4 gap-x-1 gap-y-3 pb-2">
                    {KEYS.map((k) => (
                        <button
                            key={k}
                            type="button"
                            aria-pressed={k === now}
                            onClick={() => {
                                onChange(k);
                                setOpen(false);
                            }}
                            className={`flex min-w-0 flex-col items-center gap-1.5 rounded-2xl py-2.5 text-[13px] font-medium text-gray-900 active:bg-slate-100 ${k === now ? "bg-slate-100" : ""}`}
                        >
                            <ItemIcon item={{ name: "", icon: k }} size={48} />
                            {t(PICTURES[k].word)}
                        </button>
                    ))}
                </div>
            </Sheet>
        </>
    );
}
