import { $api, type components } from "@tea-pos/api-client";
import { uploadPhoto } from "@tea-pos/api-client/files";
import { STALE } from "@tea-pos/api-client/query";
import { formatMoney } from "@tea-pos/format";
import type { MessageKey } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { PickInput } from "@tea-pos/ui/form/PickInput";
import { PhotoInput } from "@tea-pos/ui/PhotoInput";
import { Camera, Landmark, PiggyBank, Wallet, type LucideIcon } from "lucide-react";

import { useSlug } from "../session/tenant";

// Finance's pockets, for its own screens and for a cost typed in Supply. Words: the finance area.

export type FinancePlace = components["schemas"]["FinancePlace"];

export const PLACE_WORD = {
    cash: "finance.cash",
    bank: "finance.bank",
    savings: "finance.savings",
} as const satisfies Record<FinancePlace["kind"], MessageKey>;

export const POCKET_COLOR = {
    cash: "bg-emerald-700",
    bank: "bg-sky-800",
    savings: "bg-violet-800",
} as const;
export const POCKET_ICON = { cash: Wallet, bank: Landmark, savings: PiggyBank } as const;

/** The places and this month. A closed day changes the balance too. */
export function useFinance(enabled = true) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/finance",
        { params: { path: { tenant } } },
        { enabled: enabled && !!tenant, staleTime: STALE.WARM, meta: { live: ["finance", "day"] } },
    );
}

/** A pocket's own name, else the app's word for it. */
export function usePlaceName() {
    const t = useT();
    return (p: FinancePlace | undefined) => (p ? p.name || t(PLACE_WORD[p.kind]) : "");
}

/** A form's row that picks a pocket: its icon in its colour, its name, its balance. */
export function PocketInput({
    places,
    value,
    onChange,
    label,
    rowIcon = Wallet,
}: {
    places: FinancePlace[];
    value: string;
    onChange: (id: string) => void;
    label: string;
    rowIcon?: LucideIcon;
}) {
    const t = useT();
    const placeName = usePlaceName();
    return (
        <PickInput
            rowIcon={rowIcon}
            title={t("finance.pickPocket")}
            label={label}
            placeholder={t("finance.pickPocket")}
            value={value}
            onChange={onChange}
            options={places.map((p) => ({
                value: p.id,
                label: placeName(p),
                icon: POCKET_ICON[p.kind],
                tone: `${POCKET_COLOR[p.kind]} text-white`,
                detail: formatMoney(p.balance),
            }))}
        />
    );
}

/** A form's row for the receipt's photo; `onChange` gets its address, or nothing once removed. */
export function ReceiptInput({
    preview,
    onChange,
}: {
    /** The photo already saved. */
    preview?: string;
    onChange: (url: string | undefined) => void;
}) {
    const t = useT();
    const slug = useSlug();
    return (
        <PhotoInput
            row={Camera}
            choose={{
                title: t("finance.receipt"),
                camera: t("finance.takePhoto"),
                gallery: t("finance.fromGallery"),
            }}
            preview={preview}
            upload={async (photo, onProgress) => {
                const { url } = await uploadPhoto(
                    { tenant: slug, purpose: "reimbursement" },
                    photo,
                    onProgress,
                );
                onChange(url);
            }}
            onRemove={() => onChange(undefined)}
            failedLabel={t("finance.photoFailed")}
            retakeLabel={t("common.retake")}
            removeLabel={t("common.remove")}
            title={t("finance.receipt")}
        >
            {t("finance.receipt")}
        </PhotoInput>
    );
}
