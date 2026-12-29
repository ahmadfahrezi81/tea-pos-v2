import { uploadPhoto } from "@tea-pos/api-client/files";
import { useT } from "@tea-pos/i18n/react";
import { useSlug } from "@tea-pos/shell/tenant";
import { PhotoInput } from "@tea-pos/ui/PhotoInput";
import { ScanLine } from "lucide-react";
import { useEffect, useEffectEvent, useRef, useState } from "react";

import { useReadReceipt, useReceipt, type SupplyReceipt } from "./supply";

/** A receipt's photo that fills in the list under it; everything can still be changed, and nothing is saved. */
export function ReceiptReader({
    onRead,
    onRemove,
}: {
    onRead: (r: SupplyReceipt, photo: string) => void;
    onRemove: () => void;
}) {
    const t = useT();
    const tenant = useSlug();
    const ask = useReadReceipt();
    const [asked, setAsked] = useState<{
        id: string;
        photo: string;
    }>();
    const { data } = useReceipt(asked?.id);
    const status = asked && (data?.status ?? "reading");
    const fill = useEffectEvent((r: SupplyReceipt) => asked && onRead(r, asked.photo));
    const done = data?.status === "done" ? data : undefined;
    const filled = useRef<string>(undefined);
    useEffect(() => {
        if (!done || filled.current === done.id) return;
        filled.current = done.id;
        fill(done);
    }, [done]);
    return (
        <div className="rounded-2xl bg-white px-4 py-1">
            <PhotoInput
                row={ScanLine}
                choose={{
                    title: t("finance.receipt"),
                    camera: t("finance.takePhoto"),
                    gallery: t("finance.fromGallery"),
                }}
                upload={async (blob, onProgress) => {
                    const { url } = await uploadPhoto(
                        { tenant, purpose: "reimbursement" },
                        blob,
                        onProgress,
                    );
                    const { id } = await ask.mutateAsync({ photo: url });
                    setAsked({ id, photo: url });
                }}
                onRemove={() => {
                    setAsked(undefined);
                    onRemove();
                }}
                failedLabel={t("finance.photoFailed")}
                retakeLabel={t("common.retake")}
                removeLabel={t("common.remove")}
                title={t("finance.receipt")}
            >
                {t("supply.fromPhoto")}
            </PhotoInput>
            {status && (
                <p
                    role="status"
                    className={`pb-3 text-[15px] ${status === "failed" ? "text-red-700" : "text-gray-900"} ${status === "reading" ? "animate-pulse" : ""}`}
                >
                    {t(
                        status === "reading"
                            ? "supply.photoReading"
                            : status === "failed"
                              ? "supply.photoFailed"
                              : data?.lines.length
                                ? "supply.photoDone"
                                : "supply.photoNothing",
                    )}
                </p>
            )}
        </div>
    );
}
