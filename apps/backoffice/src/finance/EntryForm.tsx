import { uploadPhoto } from "@tea-pos/api-client/files";
import { formatDateTime, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useSlug, useTenant } from "@tea-pos/shell/tenant";
import { ActionButton } from "@tea-pos/ui/ActionButton";
import { Field } from "@tea-pos/ui/form/Field";
import { NumberInput } from "@tea-pos/ui/form/NumberInput";
import { SelectInput } from "@tea-pos/ui/form/SelectInput";
import { Textarea } from "@tea-pos/ui/form/Textarea";
import { PhotoInput } from "@tea-pos/ui/PhotoInput";
import { Sheet } from "@tea-pos/ui/Sheet";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useRouter } from "@tanstack/react-router";
import { Trash2 } from "lucide-react";
import { useState } from "react";

import {
    SPENDING_TYPES,
    TYPE_WORD,
    useDeleteEntry,
    useFinance,
    useFinanceEntry,
    usePlaceName,
    useSaveEntry,
    type FinanceEntryChange,
    type FinancePlace,
    type SpendingType,
} from "./finance";

type Form = {
    amount: number | null;
    type: SpendingType | "";
    from: string;
    to: string;
    storeId: string;
    date: string;
    note: string;
    photo?: string;
};

const pill = (on: boolean) =>
    `rounded-xl px-3 py-3 text-[16px] font-semibold text-left ${on ? "bg-brand text-white" : "bg-slate-100 text-gray-900"}`;

function Pills<T extends string>({
    choices,
    value,
    onChange,
}: {
    choices: { value: T; label: string }[];
    value: string;
    onChange: (v: T) => void;
}) {
    return (
        <div className="grid grid-cols-2 gap-2">
            {choices.map((c) => (
                <button
                    key={c.value}
                    type="button"
                    aria-pressed={value === c.value}
                    onClick={() => onChange(c.value)}
                    className={pill(value === c.value)}
                >
                    {c.label}
                </button>
            ))}
        </div>
    );
}

/** New spending (`move` false) or money moved between places. */
export function NewEntry({ move }: { move: boolean }) {
    const places = useFinance().data?.places;
    if (!places) return <Skeleton className="h-96 rounded-2xl" />;
    const cash = places.find((p) => p.kind === "cash");
    const bank = places.find((p) => p.kind === "bank");
    return (
        <EntryFields
            move={move}
            places={places}
            initial={{
                amount: null,
                type: "",
                from: cash?.id ?? "",
                to: move ? (bank?.id ?? "") : "",
                storeId: "",
                date: localDate(),
                note: "",
            }}
        />
    );
}

/** A typed spending or move, to change (with a reason) or remove. */
export function EditEntry({ id }: { id: string }) {
    const places = useFinance().data?.places;
    const { data: entry, error } = useFinanceEntry(id);
    if (error && !entry) return <LoadFailed error={error} />;
    if (!places || !entry) return <Skeleton className="h-96 rounded-2xl" />;
    return (
        <EntryFields
            id={id}
            move={!!entry.to}
            places={places}
            entry={entry}
            initial={{
                amount: entry.amount,
                type: entry.type ?? "",
                from: entry.from,
                to: entry.to ?? "",
                storeId: entry.storeId ?? "",
                date: entry.date,
                note: entry.note ?? "",
                photo: entry.photo,
            }}
        />
    );
}

function EntryFields({
    id,
    move,
    places,
    initial,
    entry,
}: {
    id?: string;
    move: boolean;
    places: FinancePlace[];
    initial: Form;
    entry?: {
        createdBy: string;
        createdAt: string;
        changedBy?: string;
        changeReason?: string;
        fromCheck: boolean;
        photoUrl?: string;
    };
}) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const router = useRouter();
    const stores = (useTenant()?.tenant.stores ?? []).filter((s) => s.status === "active");
    const save = useSaveEntry(id);
    const [form, setForm] = useState(initial);
    const [reason, setReason] = useState("");
    const set = <K extends keyof Form>(k: K, v: Form[K]) => setForm({ ...form, [k]: v });
    const placeName = usePlaceName();
    const placeChoices = places.map((p) => ({ value: p.id, label: placeName(p) }));
    const other = (id: string) => places.find((p) => p.id !== id)?.id ?? "";
    const ready =
        !!form.amount &&
        !!form.from &&
        (move ? !!form.to && form.to !== form.from : !!form.type) &&
        (!id || !!reason.trim());
    const body = (): FinanceEntryChange => ({
        date: form.date,
        amount: form.amount ?? 0,
        from: form.from,
        to: move ? form.to : undefined,
        type: move || !form.type ? undefined : form.type,
        storeId: move ? undefined : form.storeId || undefined,
        note: form.note.trim() || undefined,
        photo: form.photo,
        reason: id ? reason.trim() : undefined,
    });
    return (
        <div className="space-y-3">
            <div className="space-y-4 rounded-2xl bg-white p-4">
                <Field label={t("finance.howMuch")} required>
                    <NumberInput value={form.amount} onChange={(v) => set("amount", v)} currency />
                </Field>
                {!move && (
                    <Field label={t("finance.whatFor")} required>
                        <Pills
                            choices={SPENDING_TYPES.map((x) => ({
                                value: x,
                                label: t(TYPE_WORD[x]),
                            }))}
                            value={form.type}
                            onChange={(v) => set("type", v)}
                        />
                    </Field>
                )}
                {move ? (
                    <Field label={t("finance.whichWay")} required>
                        <Pills
                            choices={placeChoices.map((p) => ({
                                value: p.value,
                                label: t("finance.lineMove")
                                    .replace("{from}", p.label)
                                    .replace(
                                        "{to}",
                                        placeChoices.find((q) => q.value !== p.value)?.label ?? "",
                                    ),
                            }))}
                            value={form.from}
                            onChange={(v) => setForm({ ...form, from: v, to: other(v) })}
                        />
                    </Field>
                ) : (
                    <Field label={t("finance.from")} required>
                        <Pills
                            choices={placeChoices}
                            value={form.from}
                            onChange={(v) => set("from", v)}
                        />
                    </Field>
                )}
                {!move && stores.length > 0 && (
                    <Field label={t("finance.store")}>
                        <SelectInput
                            options={[
                                { value: "", label: t("finance.noStore") },
                                ...stores.map((s) => ({ value: s.id, label: s.name })),
                            ]}
                            value={form.storeId}
                            onChange={(v) => set("storeId", v)}
                        />
                    </Field>
                )}
                <Field label={t("finance.date")} required>
                    <input
                        type="date"
                        value={form.date}
                        max={localDate()}
                        onChange={(e) => e.target.value && set("date", e.target.value)}
                        className="w-full rounded-xl border border-gray-200 bg-white p-3 text-base text-gray-900"
                    />
                </Field>
                <Field label={t("finance.note")}>
                    <Textarea
                        value={form.note}
                        onChange={(v) => set("note", v)}
                        placeholder={t("finance.notePlaceholder")}
                        rows={2}
                        maxLength={500}
                    />
                </Field>
                {!move && (
                    <Field label={t("finance.receipt")}>
                        <PhotoInput
                            screenshot
                            preview={entry?.photoUrl}
                            upload={async (photo, onProgress) => {
                                const { url } = await uploadPhoto(
                                    { tenant: slug, purpose: "reimbursement" },
                                    photo,
                                    onProgress,
                                );
                                setForm((f) => ({ ...f, photo: url }));
                            }}
                            onRemove={() => setForm((f) => ({ ...f, photo: undefined }))}
                            failedLabel={t("manage.photoProcessFailed")}
                            retakeLabel={t("common.retake")}
                            removeLabel={t("common.remove")}
                            title={t("finance.receipt")}
                        >
                            {t("finance.tapToAdd")}
                        </PhotoInput>
                    </Field>
                )}
                {id && (
                    <Field label={t("finance.reason")} required>
                        <Textarea
                            value={reason}
                            onChange={setReason}
                            placeholder={t("finance.reasonPlaceholder")}
                            rows={2}
                            maxLength={200}
                        />
                    </Field>
                )}
            </div>
            {entry && (
                <div className="space-y-1 px-1 text-sm text-gray-700">
                    {entry.fromCheck && <p>{t("finance.fromCheck")}</p>}
                    <p>
                        {t("finance.createdBy").replace("{name}", entry.createdBy)} ·{" "}
                        {formatDateTime(entry.createdAt, locale)}
                    </p>
                    {entry.changedBy && (
                        <p>
                            {t("finance.changedBy")
                                .replace("{name}", entry.changedBy)
                                .replace("{reason}", entry.changeReason ?? "")}
                        </p>
                    )}
                </div>
            )}
            {id && <RemoveEntry id={id} />}
            <FormFooter
                label={t("finance.save")}
                busyLabel={t("finance.saving")}
                disabled={!ready}
                onSubmit={async () => {
                    await save.mutateAsync(body());
                    router.history.back();
                }}
            />
        </div>
    );
}

function RemoveEntry({ id }: { id: string }) {
    const t = useT();
    const router = useRouter();
    const remove = useDeleteEntry(id);
    const [open, setOpen] = useState(false);
    const [reason, setReason] = useState("");
    return (
        <>
            <button
                type="button"
                onClick={() => setOpen(true)}
                className="flex w-full items-center justify-center gap-2 rounded-2xl bg-white py-4 text-[16px] font-semibold text-red-600 active:bg-red-50"
            >
                <Trash2 size={20} />
                {t("finance.remove")}
            </button>
            <Sheet open={open} onClose={() => setOpen(false)} title={t("finance.removeTitle")}>
                <div className="space-y-3">
                    <p className="text-[16px] text-gray-900">{t("finance.removeBody")}</p>
                    <Textarea
                        value={reason}
                        onChange={setReason}
                        placeholder={t("finance.removeReason")}
                        rows={2}
                        maxLength={200}
                    />
                    <ActionButton
                        disabled={!reason.trim()}
                        action={async () => {
                            await remove.mutateAsync({ reason: reason.trim() });
                            setOpen(false);
                            router.history.back();
                        }}
                        className="flex w-full items-center justify-center rounded-xl bg-red-600 py-4 text-base font-semibold text-white disabled:opacity-50"
                    >
                        {t("finance.remove")}
                    </ActionButton>
                </div>
            </Sheet>
        </>
    );
}
