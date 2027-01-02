import { useT } from "@tea-pos/i18n/react";
import { cameraCameBackEmpty, isIPhone, openCamera } from "@tea-pos/ui/permissions";
import { Sheet, SheetChoice } from "@tea-pos/ui/Sheet";
import { AtSign, Camera, Image as ImageIcon, Plus, Store, X } from "lucide-react";
import { useRef, useState, type ReactNode } from "react";

import { askingAt } from "./asking";
import { useGrowingBox } from "./messages";
import type { OutPhoto } from "./outbox";

// What a message box is made of (task 143): a channel's and the Assistant's.

/** A tool's round button, under the text. */
export const TOOL =
    "flex size-9 shrink-0 items-center justify-center rounded-full bg-slate-100 text-gray-700 active:opacity-60 disabled:opacity-40";

/**
 * The text, what it asks for at the caret, and putting things in there. The caret itself is no state:
 * moving it, or dragging a selection, draws nothing again.
 */
export function useTyped(initial: () => string) {
    const [text, setTyped] = useState(initial);
    const [asking, setAsking] = useState("");
    const caret = useRef(0);
    const box = useGrowingBox(text);
    const setText: typeof setTyped = (next) => {
        setTyped(next);
        setAsking("");
        // Words that come by themselves: what is put in next goes after them.
        caret.current = Infinity;
    };
    /** The caret moved; the text stays as it is. */
    const moved = (now: string, at: number) => {
        caret.current = at;
        setAsking(askingAt(now, at));
    };
    const type = (now: string, at: number) => {
        setTyped(now);
        moved(now, at);
    };
    // Puts `add` at `at`, in place of the `cut` characters before it, and the caret after it.
    const insert = (add: string, where: number, cut = 0) => {
        const at = Math.min(where, text.length);
        const next = text.slice(0, at - cut) + add + text.slice(at);
        const to = at - cut + add.length;
        type(next, to);
        box.current?.focus();
        requestAnimationFrame(() => box.current?.setSelectionRange(to, to));
    };
    return {
        text,
        setText,
        asking,
        caret,
        moved,
        type,
        box,
        insert,
        mention: (name: string) =>
            insert(
                `@${name} `,
                caret.current,
                caret.current - text.slice(0, caret.current).lastIndexOf("@"),
            ),
        /** A word of its own where the caret last was, a space on both sides. */
        word: (add: string) => {
            const at = caret.current || text.length;
            insert(`${/(^|\s)$/.test(text.slice(0, at)) ? "" : " "}${add} `, at);
        },
        // The @ button: an @ where the caret is (a space before it if needed), and the names show.
        atSign: () => {
            const el = box.current;
            if (!el) return;
            el.focus();
            const at = document.activeElement === el ? caret.current : text.length;
            const before = text.slice(0, at);
            insert(before === "" || /\s$/.test(before) ? "@" : " @", at);
        },
    };
}

/**
 * The phone's own text box, its letters drawn by the phone: typing, selecting and scrolling never wait
 * for the app. `lit` is the same text with a tint behind each @name, drawn under it only when there is
 * one (a textarea cannot colour part of itself); while talking it is the text itself, its new words
 * fading in.
 */
export function BoxText({
    typed: { text, moved, type, box },
    lit,
    placeholder,
    maxLength,
    readOnly,
    onType,
}: {
    typed: ReturnType<typeof useTyped>;
    lit: ReactNode;
    placeholder: string;
    maxLength: number;
    /** While talking: the words come by themselves, the newest in sight. */
    readOnly?: boolean;
    onType?: (text: string) => void;
}) {
    const under = useRef<HTMLDivElement>(null);
    return (
        <div className="relative">
            {(readOnly || typeof lit !== "string") && (
                <div
                    ref={(el) => {
                        under.current = el;
                        if (el && box.current) el.scrollTop = box.current.scrollTop;
                    }}
                    aria-hidden
                    className={`pointer-events-none absolute inset-0 overflow-hidden whitespace-pre-wrap break-words px-1 py-2.5 text-[16px] leading-5 ${readOnly ? "text-gray-900" : "text-transparent"}`}
                >
                    {lit}
                    {"\u200b"}
                </div>
            )}
            <textarea
                ref={box}
                data-chat-box
                rows={1}
                value={text}
                maxLength={maxLength}
                readOnly={readOnly}
                onSelect={(e) => moved(e.currentTarget.value, e.currentTarget.selectionStart)}
                onScroll={(e) => {
                    if (under.current) under.current.scrollTop = e.currentTarget.scrollTop;
                }}
                onChange={(e) => {
                    type(e.target.value, e.target.selectionStart);
                    onType?.(e.target.value);
                }}
                placeholder={placeholder}
                className={`relative block max-h-32 w-full resize-none bg-transparent px-1 py-2.5 text-[16px] leading-5 caret-gray-900 outline-none placeholder:text-gray-600 ${text ? "field-sizing-content min-h-10" : "h-10"} ${readOnly ? "text-transparent" : "text-gray-900"}`}
            />
        </div>
    );
}

/** What the box's @ or : could be, in a card above the bar; a tap keeps the keyboard up. */
export function Suggestions({
    rows,
    onPick,
}: {
    /** A name, or an emoji; `more` tells two people with one name apart. */
    rows: { key: string; icon: ReactNode; label: string; more?: string; badge?: ReactNode }[];
    onPick: (key: string) => void;
}) {
    if (rows.length === 0) return null;
    return (
        <div className="absolute inset-x-1 bottom-full z-20 mb-1 overflow-hidden rounded-2xl bg-white shadow-lg ring-1 ring-black/5">
            {rows.map((x) => (
                <button
                    key={x.key}
                    onPointerDown={(e) => e.preventDefault()}
                    onClick={() => onPick(x.key)}
                    className="flex w-full items-center gap-3 border-b border-slate-100 px-3 py-2 text-left last:border-b-0 active:bg-slate-100"
                >
                    {x.icon}
                    <span className="min-w-0">
                        <span className="flex items-center gap-1.5 text-[15px] text-gray-900">
                            <span className="truncate">{x.label}</span>
                            {x.badge}
                        </span>
                        {x.more && (
                            <span className="block truncate text-[13px] text-gray-600">
                                {x.more}
                            </span>
                        )}
                    </span>
                </button>
            ))}
        </div>
    );
}

export function MentionButton({ onClick }: { onClick: () => void }) {
    const t = useT();
    return (
        <button
            onPointerDown={(e) => e.preventDefault()}
            onClick={onClick}
            aria-label={t("chat.mention")}
            className={TOOL}
        >
            <AtSign size={19} />
        </button>
    );
}

/** The store button (task 148): the business's stores in a sheet; a pick writes its name. */
export function StoreButton<S extends { id: string; name: string }>({
    stores,
    onPick,
}: {
    stores: S[];
    onPick: (store: S) => void;
}) {
    const t = useT();
    const [open, setOpen] = useState(false);
    return (
        <>
            <button
                onPointerDown={(e) => e.preventDefault()}
                onClick={() => setOpen(true)}
                disabled={stores.length === 0}
                aria-label={t("chat.pickStore")}
                className={TOOL}
            >
                <Store size={19} />
            </button>
            <Sheet open={open} onClose={() => setOpen(false)} title={t("chat.pickStore")}>
                <div className="chat space-y-2 pb-2">
                    {stores.map((s) => (
                        <SheetChoice
                            key={s.id}
                            icon={Store}
                            label={s.name}
                            onClick={() => {
                                setOpen(false);
                                onPick(s);
                            }}
                        />
                    ))}
                </div>
            </Sheet>
        </>
    );
}

/** The photos picked and not sent yet, over the text. */
export function PickedPhotos({
    photos,
    onDrop,
}: {
    photos: OutPhoto[];
    onDrop: (photo: OutPhoto) => void;
}) {
    const t = useT();
    if (photos.length === 0) return null;
    return (
        <div data-hold-update className="flex gap-2 pt-1.5 pb-2">
            {photos.map((p) => (
                <span key={p.local} className="relative size-16 shrink-0">
                    <img src={p.local} alt="" className="size-16 rounded-xl object-cover" />
                    <button
                        onClick={() => onDrop(p)}
                        aria-label={t("chat.delete")}
                        className="absolute -right-1.5 -top-1.5 flex size-6 items-center justify-center rounded-full bg-gray-900 text-white"
                    >
                        <X size={14} strokeWidth={3} />
                    </button>
                </span>
            ))}
        </div>
    );
}

/** A picked photo: its preview only ever the phone's own blob: address, never text from the page. */
function picked(file: File): OutPhoto[] {
    const local = URL.createObjectURL(file);
    return local.startsWith("blob:") ? [{ file, local }] : [];
}

/** The + button: the camera or the gallery, at most `room` photos more. */
export function AddPhotos({
    room,
    disabled,
    onAdd,
}: {
    room: number;
    disabled?: boolean;
    onAdd: (photos: OutPhoto[]) => void;
}) {
    const t = useT();
    const camera = useRef<HTMLInputElement>(null);
    const gallery = useRef<HTMLInputElement>(null);
    const [adding, setAdding] = useState(false);
    const pick = (files: FileList | null) =>
        onAdd(
            [...(files ?? [])]
                .filter((file) => file.type.startsWith("image/"))
                .slice(0, Math.max(0, room))
                .flatMap(picked),
        );
    return (
        <>
            <input
                ref={camera}
                type="file"
                accept="image/*"
                capture="environment"
                hidden
                onChange={(e) => {
                    if (!e.target.files?.length) cameraCameBackEmpty();
                    pick(e.target.files);
                    e.target.value = "";
                }}
            />
            <input
                ref={gallery}
                type="file"
                accept="image/*"
                multiple
                hidden
                onChange={(e) => {
                    pick(e.target.files);
                    e.target.value = "";
                }}
            />
            <button
                onPointerDown={(e) => e.preventDefault()}
                // iPhone's own photo menu already offers the camera: one menu, not two.
                onClick={() => (isIPhone() ? gallery.current?.click() : setAdding(true))}
                disabled={room <= 0 || disabled}
                aria-label={t("chat.add")}
                className={TOOL}
            >
                <Plus size={20} />
            </button>
            <Sheet open={adding} onClose={() => setAdding(false)} title={t("chat.add")}>
                <div className="chat space-y-2 pb-2">
                    {(
                        [
                            [camera, Camera, "chat.camera"],
                            [gallery, ImageIcon, "chat.gallery"],
                        ] as const
                    ).map(([input, icon, key]) => (
                        <SheetChoice
                            key={key}
                            icon={icon}
                            label={t(key)}
                            onClick={() => {
                                setAdding(false);
                                // The camera checks its permission first; the gallery needs none.
                                if (input === camera) openCamera(input.current);
                                else input.current?.click();
                            }}
                        />
                    ))}
                </div>
            </Sheet>
        </>
    );
}
