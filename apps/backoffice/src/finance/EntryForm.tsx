import { uploadPhoto } from "@tea-pos/api-client/files";
import { addDays, formatDate, formatDateTime, formatMoney, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { useFirstMonth, useSlug, useTenant } from "@tea-pos/shell/tenant";
import { ActionButton } from "@tea-pos/ui/ActionButton";
import { DateInput } from "@tea-pos/ui/form/DateInput";
import { Field } from "@tea-pos/ui/form/Field";
import { NumberInput } from "@tea-pos/ui/form/NumberInput";
import { IconBox, PickInput } from "@tea-pos/ui/form/PickInput";
import { Textarea } from "@tea-pos/ui/form/Textarea";
import { PhotoInput } from "@tea-pos/ui/PhotoInput";
import { Sheet } from "@tea-pos/ui/Sheet";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useRouter } from "@tanstack/react-router";
import { ArrowDownToLine, CalendarDays, Store, Tag, Trash2, Wallet } from "lucide-react";
import { useState } from "react";

import {
    pocketKind,
    SOURCES,
    SPENDING_TYPES,
    TYPE_WORD,
    useDeleteEntry,
    useFinance,
    useFinanceEntry,
    usePlaceName,
    useSaveEntry,
    type FinanceEntry,
    type FinanceEntryChange,
    type FinancePlace,
    type SpendingType,
} from "./finance";
import { POCKET_ICON, TYPE_ICON } from "./Pockets";

/** Spending leaves a pocket; a move goes from one to another; money in comes from outside. */
export type EntryMode = "spending" | "move" | "in";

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

const NO_STORE = "none";

/** A new entry, starting from the pocket in the address (`?pocket=bank`), else the cash. */
export function NewEntry({ mode }: { mode: EntryMode }) {
    const places = useFinance().data?.places;
    const [pocket] = useSearchParam("pocket");
    if (!places) return <Skeleton className="h-96 rounded-2xl" />;
    const start = places.find((p) => p.kind === pocketKind(pocket)) ?? places[0];
    return <EntryFields mode={mode} places={places} initial={blank(mode, places, start)} />;
}

/** An empty form; a move goes to the next pocket, money in from the owner. */
export function blank(mode: EntryMode, places: FinancePlace[], start?: FinancePlace): Form {
    const next = places.find((p) => p.id !== start?.id);
    return {
        amount: null,
        type: mode === "in" ? "owner" : "",
        from: mode === "in" ? "" : (start?.id ?? ""),
        to: mode === "move" ? (next?.id ?? "") : mode === "in" ? (start?.id ?? "") : "",
        storeId: "",
        date: localDate(),
        note: "",
    };
}

/** A typed entry, to change (with a reason) or remove. */
export function EditEntry({ id }: { id: string }) {
    const places = useFinance().data?.places;
    const { data: entry, error } = useFinanceEntry(id);
    if (error && !entry) return <LoadFailed error={error} />;
    if (!places || !entry) return <Skeleton className="h-96 rounded-2xl" />;
    return (
        <EntryFields
            mode={!entry.from ? "in" : entry.to ? "move" : "spending"}
            places={places}
            entry={entry}
            initial={{
                amount: entry.amount,
                type: entry.type ?? "",
                from: entry.from ?? "",
                to: entry.to ?? "",
                storeId: entry.storeId ?? "",
                date: entry.date,
                note: entry.note ?? "",
                photo: entry.photo,
            }}
        />
    );
}

/**
 * One white card of rows, as New task: the amount large with its note under it, then each choice a row
 * opening its own sheet. `fixed`: money in from the balance check, whose pocket is picked above.
 */
export function EntryFields({
    mode,
    places,
    initial,
    entry,
    fixed = false,
    saveLabel,
}: {
    mode: EntryMode;
    places: FinancePlace[];
    initial: Form;
    entry?: FinanceEntry;
    fixed?: boolean;
    saveLabel?: string;
}) {
    const id = entry?.id;
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const router = useRouter();
    const firstMonth = useFirstMonth();
    const stores = (useTenant()?.tenant.stores ?? []).filter((s) => s.status === "active");
    const save = useSaveEntry(id);
    const [form, setForm] = useState(initial);
    const [reason, setReason] = useState("");
    // The pocket picked above can change under a fixed form.
    if (fixed && form.to !== initial.to) setForm({ ...form, to: initial.to });
    const set = <K extends keyof Form>(k: K, v: Form[K]) => setForm({ ...form, [k]: v });
    const placeName = usePlaceName();
    const pockets = (except?: string) =>
        places
            .filter((p) => p.id !== except)
            .map((p) => ({
                value: p.id,
                label: placeName(p),
                leading: <IconBox icon={POCKET_ICON[p.kind]} />,
                detail: formatMoney(p.balance),
            }));
    const today = localDate();
    const yesterday = addDays(today, -1);
    const dayText =
        form.date === today
            ? t("store.today")
            : form.date === yesterday
              ? t("store.yesterday")
              : formatDate(form.date, locale);
    const ready =
        !!form.amount &&
        (mode === "spending"
            ? !!form.from && !!form.type
            : mode === "move"
              ? !!form.from && !!form.to && form.from !== form.to
              : !!form.to && !!form.type) &&
        (!id || !!reason.trim());
    const body = (): FinanceEntryChange => ({
        date: form.date,
        amount: form.amount ?? 0,
        from: mode === "in" ? undefined : form.from,
        to: mode === "spending" ? undefined : form.to,
        type: mode === "move" || !form.type ? undefined : form.type,
        storeId: mode === "spending" ? form.storeId || undefined : undefined,
        note: form.note.trim() || undefined,
        photo: mode === "spending" ? form.photo : undefined,
        reason: id ? reason.trim() : undefined,
    });
    return (
        <div className="space-y-3">
            <div className="divide-y-2 divide-slate-100 rounded-2xl bg-white px-4">
                <div className="py-3">
                    <NumberInput
                        bare
                        currency
                        value={form.amount}
                        onChange={(v) => set("amount", v)}
                    />
                    <textarea
                        value={form.note}
                        onChange={(e) => set("note", e.target.value)}
                        placeholder={t("finance.notePlaceholder")}
                        maxLength={500}
                        rows={2}
                        aria-label={t("finance.note")}
                        className="w-full resize-none py-1 text-[16px] text-gray-900 placeholder:text-gray-600 focus:outline-none"
                    />
                </div>
                <div className="py-1">
                    {mode === "spending" && (
                        <PickInput
                            rowIcon={Tag}
                            title={t("finance.pickType")}
                            placeholder={t("finance.whatFor")}
                            value={form.type}
                            onChange={(v) => set("type", v as SpendingType)}
                            options={SPENDING_TYPES.map((x) => ({
                                value: x,
                                label: t(TYPE_WORD[x]),
                                leading: <IconBox icon={TYPE_ICON[x]} />,
                            }))}
                        />
                    )}
                    {mode !== "in" && (
                        <PickInput
                            rowIcon={Wallet}
                            title={t("finance.pickPocket")}
                            placeholder={t("finance.from")}
                            value={form.from}
                            onChange={(v) =>
                                setForm({
                                    ...form,
                                    from: v,
                                    // A move never goes to where it left.
                                    to:
                                        mode === "move" && v === form.to
                                            ? (places.find((p) => p.id !== v)?.id ?? "")
                                            : form.to,
                                })
                            }
                            options={pockets()}
                        />
                    )}
                    {(mode === "move" || (mode === "in" && !fixed)) && (
                        <PickInput
                            rowIcon={ArrowDownToLine}
                            title={t("finance.pickPocket")}
                            placeholder={t(mode === "move" ? "finance.to" : "finance.into")}
                            value={form.to}
                            onChange={(v) => set("to", v)}
                            options={pockets(mode === "move" ? form.from : undefined)}
                        />
                    )}
                    {mode === "in" && (
                        <PickInput
                            rowIcon={Wallet}
                            title={t("finance.pickSource")}
                            placeholder={t("finance.from")}
                            value={form.type}
                            onChange={(v) => set("type", v as SpendingType)}
                            options={SOURCES.map((x) => ({
                                value: x,
                                label: t(`finance.sources.${x}`),
                                leading: <IconBox icon={TYPE_ICON[x]} />,
                            }))}
                        />
                    )}
                    {mode === "spending" && stores.length > 0 && (
                        <PickInput
                            rowIcon={Store}
                            title={t("finance.pickStore")}
                            placeholder={t("finance.noStore")}
                            value={form.storeId || NO_STORE}
                            onChange={(v) => set("storeId", v === NO_STORE ? "" : v)}
                            options={[
                                { value: NO_STORE, label: t("finance.noStore") },
                                ...stores.map((s) => ({
                                    value: s.id,
                                    label: s.name,
                                    leading: <IconBox icon={Store} />,
                                })),
                            ]}
                        />
                    )}
                    <DateInput
                        rowIcon={CalendarDays}
                        title={t("finance.pickDate")}
                        value={form.date}
                        onChange={(v) => set("date", v)}
                        text={dayText}
                        quick={[
                            { label: t("store.today"), value: today },
                            { label: t("store.yesterday"), value: yesterday },
                        ]}
                        max={today}
                        firstMonth={firstMonth}
                        locale={locale}
                    />
                </div>
            </div>
            {mode === "spending" && (
                <div className="rounded-2xl bg-white p-4">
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
                </div>
            )}
            {id && (
                <div className="rounded-2xl bg-white p-4">
                    <Field label={t("finance.reason")} required>
                        <Textarea
                            value={reason}
                            onChange={setReason}
                            placeholder={t("finance.reasonPlaceholder")}
                            rows={2}
                            maxLength={200}
                        />
                    </Field>
                </div>
            )}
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
                label={saveLabel ?? t("common.save")}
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
                {t("common.remove")}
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
                        {t("common.remove")}
                    </ActionButton>
                </div>
            </Sheet>
        </>
    );
}
