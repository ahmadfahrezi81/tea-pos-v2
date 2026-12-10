import { useT } from "@tea-pos/i18n/react";
import { ImagePreview } from "@tea-pos/ui/ImagePreview";
import { useState } from "react";

/**
 * Photos as attachments under the text (task 079), as Slack: one full width up to a set height;
 * two or more under "2 attachments", side by side in a row that scrolls. Square: small square
 * tiles, the count said even for one (a payslip's receipt, owner 2026-12-10).
 */
export function PhotoGrid({
    photos,
    onOpen,
    square,
    label,
}: {
    photos: { src: string; width: number; height: number }[];
    onOpen?: (i: number) => void;
    square?: boolean;
    /** What a screen reader says for each tile. */
    label?: string;
}) {
    const t = useT();
    const one = photos.length === 1 && !square;
    const tile = (p: (typeof photos)[number], i: number) => (
        <button
            key={i}
            type="button"
            aria-label={label}
            onClick={(e) => {
                e.stopPropagation();
                onOpen?.(i);
            }}
            className={`overflow-hidden rounded-xl border border-slate-200 bg-slate-100 active:opacity-80 ${one ? "block w-full" : square ? "size-32 shrink-0" : "h-44 w-36 shrink-0"}`}
        >
            <img
                src={p.src || undefined}
                width={p.width || undefined}
                height={p.height || undefined}
                loading="lazy"
                decoding="async"
                alt=""
                className={`block w-full object-cover ${one ? "max-h-72" : "h-full"} ${square ? "object-top" : ""}`}
                style={one && p.width ? { aspectRatio: `${p.width} / ${p.height}` } : undefined}
            />
        </button>
    );
    if (one) return tile(photos[0]!, 0);
    return (
        <div>
            <p className="text-[14px] text-gray-600">
                {photos.length === 1
                    ? t("chat.attachment")
                    : t("chat.attachments").replace("{n}", String(photos.length))}
            </p>
            <div className="-mr-4 mt-1 flex gap-2 overflow-x-auto pr-4 pb-1">
                {photos.map(tile)}
            </div>
        </div>
    );
}

/** A message's photos: previews only, the space kept before they load; a tap opens the full one. */
export function Photos({
    photos,
    title,
    square,
}: {
    photos: { url: string; previewUrl: string; width: number; height: number }[];
    /** The full view's title; "Photo" if none. */
    title?: string;
    square?: boolean;
}) {
    const t = useT();
    const [open, setOpen] = useState<string | null>(null);
    return (
        <>
            <PhotoGrid
                photos={photos.map((p) => ({
                    src: p.previewUrl,
                    width: p.width,
                    height: p.height,
                }))}
                onOpen={(i) => photos[i]?.url && setOpen(photos[i]!.url)}
                square={square}
                label={title}
            />
            {open && (
                <ImagePreview
                    open
                    onClose={() => setOpen(null)}
                    src={open}
                    title={title ?? t("chat.photo")}
                />
            )}
        </>
    );
}
