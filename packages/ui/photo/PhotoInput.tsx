import { Camera, CircleMinus, ImageIcon, RotateCcw, type LucideIcon } from "lucide-react";
import { useEffect, useRef, useState, type ReactNode } from "react";

import { ImagePreview } from "../feedback/ImagePreview";
import { Picture } from "../feedback/Picture";
import { PickRow } from "../form/PickRow";
import { Sheet, SheetChoice } from "../layout/Sheet";
import { cameraCameBackEmpty, openCamera } from "../lib/permissions";

type State =
    | { at: "idle" }
    | { at: "shrinking" }
    | { at: "uploading"; progress: number }
    | { at: "done"; preview: string }
    | { at: "failed"; photo: Blob };

/**
 * Takes a photo, shrinks it on the phone and uploads it, showing where it is. Once in, it shows on
 * black (a tap opens it full screen) with Retake and Remove below it, never on it. `upload` is the
 * caller's (api-client's uploadPhoto with the screen's purpose); the shrinking code loads only
 * when a photo is taken. With `row`, a row of a form card instead: this icon and an × to remove the
 * photo, which shows as a square under it (a tap opens it whole).
 */
export function PhotoInput({
    upload,
    onRemove,
    children,
    failedLabel,
    retakeLabel,
    removeLabel,
    title = "",
    screenshot = false,
    preview,
    row,
    choose,
}: {
    upload: (photo: Blob, onProgress: (fraction: number) => void) => Promise<unknown>;
    /** The photo was removed, or a new one is being taken: the caller forgets the old one. */
    onRemove: () => void;
    /** What the empty tile says (already translated). */
    children: ReactNode;
    /** What a failed upload says, tap to try again (already translated). */
    failedLabel: ReactNode;
    retakeLabel: string;
    removeLabel: string;
    /** The full screen view's title (already translated). */
    title?: string;
    /** A screenshot (a transfer receipt): from the gallery, never cropped. */
    screenshot?: boolean;
    /** A photo already saved: shown until another is taken. */
    preview?: string;
    row?: LucideIcon;
    /** A sheet first: take a photo, or pick one from the gallery (a gallery pick is never cropped). */
    choose?: { title: string; camera: string; gallery: string };
}) {
    const input = useRef<HTMLInputElement>(null);
    const gallery = useRef<HTMLInputElement>(null);
    const [choosing, setChoosing] = useState(false);
    const [state, setState] = useState<State>(preview ? { at: "done", preview } : { at: "idle" });
    const [open, setOpen] = useState(false);
    // A cheap phone keeps every preview in memory until it is let go.
    const blob = state.at === "done" && state.preview.startsWith("blob:") ? state.preview : null;
    useEffect(() => (blob ? () => URL.revokeObjectURL(blob) : undefined), [blob]);

    const send = async (photo: Blob) => {
        setState({ at: "uploading", progress: 0 });
        try {
            await upload(photo, (progress) => setState({ at: "uploading", progress }));
            setState({ at: "done", preview: URL.createObjectURL(photo) });
        } catch {
            setState({ at: "failed", photo });
        }
    };

    // The camera checks its permission first, as v1's task 030; a screenshot needs none.
    const pickPhoto = () =>
        choose
            ? setChoosing(true)
            : screenshot
              ? input.current?.click()
              : openCamera(input.current);

    const take = async (file: File | undefined, camera: boolean) => {
        if (!file) {
            if (camera) cameraCameBackEmpty();
            return;
        }
        onRemove();
        setState({ at: "shrinking" });
        const { shrinkPhoto } = await import("./shrink");
        try {
            await send(await shrinkPhoto(file, camera));
        } catch {
            setState({ at: "idle" });
        }
    };

    const busy = state.at === "shrinking" || state.at === "uploading";
    const remove = () => {
        onRemove();
        setState({ at: "idle" });
    };
    const progress = (
        <span className="h-1 w-2/3 overflow-hidden rounded-full bg-gray-200">
            <span
                className="block h-full bg-brand transition-[width]"
                style={{
                    width: `${state.at === "uploading" ? Math.round(state.progress * 100) : 5}%`,
                }}
            />
        </span>
    );
    const extras = (
        <>
            <input
                ref={input}
                type="file"
                accept="image/*"
                capture={screenshot && !choose ? undefined : "environment"}
                className="hidden"
                onChange={(e) => {
                    void take(e.target.files?.[0], !screenshot || !!choose);
                    e.target.value = "";
                }}
            />
            {choose && (
                <>
                    <input
                        ref={gallery}
                        type="file"
                        accept="image/*"
                        className="hidden"
                        onChange={(e) => {
                            void take(e.target.files?.[0], false);
                            e.target.value = "";
                        }}
                    />
                    <Sheet open={choosing} onClose={() => setChoosing(false)} title={choose.title}>
                        <div className="space-y-2 pb-2">
                            <SheetChoice
                                icon={Camera}
                                label={choose.camera}
                                onClick={() => {
                                    setChoosing(false);
                                    openCamera(input.current);
                                }}
                            />
                            <SheetChoice
                                icon={ImageIcon}
                                label={choose.gallery}
                                onClick={() => {
                                    setChoosing(false);
                                    gallery.current?.click();
                                }}
                            />
                        </div>
                    </Sheet>
                </>
            )}
            {state.at === "done" && (
                <ImagePreview
                    open={open}
                    onClose={() => setOpen(false)}
                    src={state.preview}
                    title={title}
                />
            )}
        </>
    );

    if (row) {
        return (
            <>
                <PickRow
                    icon={row}
                    muted={state.at === "idle"}
                    onClick={() =>
                        busy
                            ? undefined
                            : state.at === "done"
                              ? setOpen(true)
                              : state.at === "failed"
                                ? void send(state.photo)
                                : pickPhoto()
                    }
                    onClear={state.at === "done" || state.at === "failed" ? remove : undefined}
                    clearLabel={removeLabel}
                >
                    {state.at === "done"
                        ? title
                        : state.at === "failed"
                          ? failedLabel
                          : state.at === "idle"
                            ? children
                            : progress}
                </PickRow>
                {state.at === "done" && (
                    // Under the row, in line with its words; a tap opens it full screen.
                    <button
                        type="button"
                        onClick={() => setOpen(true)}
                        className="mb-3 ml-[34px] block size-32 overflow-hidden rounded-xl bg-gray-100"
                    >
                        <Picture src={state.preview} alt={title} className="size-full" />
                    </button>
                )}
                {extras}
            </>
        );
    }
    const button =
        "flex items-center justify-center gap-2 rounded-xl bg-gray-100 py-3 text-sm font-semibold text-gray-900 active:opacity-70 disabled:opacity-50";

    return (
        <div className="space-y-2">
            <button
                type="button"
                disabled={busy}
                className={`relative flex aspect-[2/1] w-full items-center justify-center overflow-hidden rounded-xl text-sm text-gray-500 ${
                    state.at === "done"
                        ? "bg-black"
                        : "border border-dashed border-gray-300 bg-gray-50"
                }`}
                onClick={() =>
                    state.at === "done"
                        ? setOpen(true)
                        : state.at === "failed"
                          ? void send(state.photo)
                          : pickPhoto()
                }
            >
                {state.at === "done" ? (
                    <Picture
                        src={state.preview}
                        alt={title}
                        fit="contain"
                        className="size-full bg-black"
                    />
                ) : state.at === "failed" ? (
                    failedLabel
                ) : state.at === "idle" ? (
                    children
                ) : (
                    progress
                )}
            </button>
            {(state.at === "done" || state.at === "failed") && (
                <div className="grid grid-cols-2 gap-2">
                    <button type="button" className={button} onClick={pickPhoto}>
                        <RotateCcw size={18} strokeWidth={2.5} />
                        {retakeLabel}
                    </button>
                    <button type="button" className={button} onClick={remove}>
                        <CircleMinus size={18} strokeWidth={2.5} />
                        {removeLabel}
                    </button>
                </div>
            )}
            {extras}
        </div>
    );
}
