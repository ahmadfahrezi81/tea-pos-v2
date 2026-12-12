import { uploadPhoto } from "@tea-pos/api-client/files";
import { addDays, formatDate, formatDateTime, formatMoney, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { RemoveMenu } from "@tea-pos/shell/RemoveMenu";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { useFirstMonth, useSlug, useTenant } from "@tea-pos/shell/tenant";
import { DateInput } from "@tea-pos/ui/form/DateInput";
import { NumberInput } from "@tea-pos/ui/form/NumberInput";
import { PickInput, PickOptionButton } from "@tea-pos/ui/form/PickInput";
import { PickRow } from "@tea-pos/ui/form/PickRow";
import { TextInput } from "@tea-pos/ui/form/TextInput";
import { PhotoInput } from "@tea-pos/ui/PhotoInput";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Sheet } from "@tea-pos/ui/Sheet";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useRouter } from "@tanstack/react-router";
import { ArrowDownToLine, CalendarDays, Camera, Store, Tag, Wallet } from "lucide-react";
import { useState, type ReactNode } from "react";

import {
    OURS,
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
import { POCKET_ICON, POCKET_TONE, TYPE_ICON } from "./Pockets";

/** Spending leaves a pocket; a move goes from one to another; money in comes from outside. */
export type EntryMode = "spending" | "move" | "in";

type Form = {
    amount: number | null;
    type: SpendingType | "";
    /** Other's own name. */
    title: string;
    from: string;
    to: string;
    storeId: string;
    date: string;
    note: string;
    photo?: string;
};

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
        title: "",
        from: mode === "in" ? "" : (start?.id ?? ""),
        to: mode === "move" ? (next?.id ?? "") : mode === "in" ? (start?.id ?? "") : "",
        storeId: "",
        date: localDate(),
        note: "",
    };
}

/** A typed entry, to change or remove. */
export function EditEntry({ id }: { id: string }) {
    const t = useT();
    const places = useFinance().data?.places;
    const { data: entry, error } = useFinanceEntry(id);
    if (error && !entry) return <LoadFailed error={error} />;
    if (!places || !entry) return <Skeleton className="h-96 rounded-2xl" />;
    const mode = !entry.from ? "in" : entry.to ? "move" : "spending";
    return (
        <>
            <HeaderTitle>{t(`finance.kinds.${mode}`)}</HeaderTitle>
            <EntryFields
                mode={mode}
                places={places}
                entry={entry}
                initial={{
                    amount: entry.amount,
                    type: entry.type ?? "",
                    title: entry.title ?? "",
                    from: entry.from ?? "",
                    to: entry.to ?? "",
                    storeId: entry.storeId ?? "",
                    date: entry.date,
                    note: entry.note ?? "",
                    photo: entry.photo,
                }}
            />
        </>
    );
}

/**
 * One white card of rows, as New task: the amount large with its note under it, then each choice a row
 * opening its own sheet. `fixed`: money in from the balance check, whose rows (`head`) pick the pocket.
 */
export function EntryFields({
    mode,
    places,
    initial,
    entry,
    fixed = false,
    saveLabel,
    head,
    onAmount,
}: {
    mode: EntryMode;
    places: FinancePlace[];
    initial: Form;
    entry?: FinanceEntry;
    fixed?: boolean;
    saveLabel?: string;
    /** The first rows of the card. */
    head?: ReactNode;
    onAmount?: (amount: number | null) => void;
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
                icon: POCKET_ICON[p.kind],
                tone: POCKET_TONE[p.kind],
                detail: formatMoney(p.balance),
            }));
    const today = localDate();
    const yesterday = addDays(today, -1);
    // At most three months back: this month and the two before.
    const [year, month] = today.split("-").map(Number);
    const back = new Date(Date.UTC(year!, month! - 3, 1)).toISOString().slice(0, 7);
    // An older line keeps its own month open, to be changed at all.
    const earliest = entry && entry.date.slice(0, 7) < back ? entry.date.slice(0, 7) : back;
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
              : !!form.to && !!form.type);
    // While changing the amount, and after: what it was.
    const was =
        id && form.amount !== initial.amount ? initial.amount : (entry?.amountBefore ?? null);
    const body = (): FinanceEntryChange => ({
        date: form.date,
        amount: form.amount ?? 0,
        from: mode === "in" ? undefined : form.from,
        to: mode === "spending" ? undefined : form.to,
        type: mode === "move" || !form.type ? undefined : form.type,
        title:
            mode === "spending" && form.type === "other"
                ? form.title.trim() || undefined
                : undefined,
        storeId: mode === "spending" ? form.storeId || undefined : undefined,
        note: form.note.trim() || undefined,
        photo: mode === "spending" ? form.photo : undefined,
    });
    return (
        <div className="space-y-3">
            <div className="divide-y-2 divide-slate-100 rounded-2xl bg-white px-4">
                <div className="py-3">
                    <NumberInput
                        bare
                        currency
                        label={t("finance.howMuch")}
                        value={form.amount}
                        onChange={(v) => {
                            set("amount", v);
                            onAmount?.(v);
                        }}
                    />
                    {!!was && (
                        <p className="text-[15px] text-gray-700">
                            {t("finance.was")}{" "}
                            <span className="line-through">{formatMoney(was)}</span>
                        </p>
                    )}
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
                    {head}
                    {mode === "spending" && (
                        <WhatFor
                            type={form.type}
                            title={form.title}
                            onChange={(type, title) => setForm({ ...form, type, title })}
                        />
                    )}
                    {mode !== "in" && (
                        <PickInput
                            rowIcon={Wallet}
                            title={t("finance.pickPocket")}
                            label={t("finance.from")}
                            placeholder={t("finance.pickPocket")}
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
                            label={t(mode === "move" ? "finance.to" : "finance.into")}
                            placeholder={t("finance.pickPocket")}
                            value={form.to}
                            onChange={(v) => set("to", v)}
                            options={pockets(mode === "move" ? form.from : undefined)}
                        />
                    )}
                    {mode === "in" && (
                        <PickInput
                            rowIcon={Wallet}
                            title={t("finance.pickSource")}
                            label={t("finance.from")}
                            placeholder={t("finance.pickSource")}
                            value={form.type}
                            onChange={(v) => set("type", v as SpendingType)}
                            options={SOURCES.map((x) => ({
                                value: x,
                                label: t(`finance.sources.${x}`),
                                icon: TYPE_ICON[x],
                            }))}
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
                        firstMonth={earliest > firstMonth ? earliest : firstMonth}
                        locale={locale}
                    />
                    {mode === "spending" && (
                        <PhotoInput
                            row={Camera}
                            choose={{
                                title: t("finance.receipt"),
                                camera: t("finance.takePhoto"),
                                gallery: t("finance.fromGallery"),
                            }}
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
                            {t("finance.receipt")}
                        </PhotoInput>
                    )}
                    {mode === "spending" && stores.length > 0 && (
                        <PickInput
                            rowIcon={Store}
                            title={t("finance.pickStore")}
                            placeholder={t("finance.storeOptional")}
                            value={form.storeId}
                            onChange={(v) => set("storeId", v)}
                            onClear={() => set("storeId", "")}
                            clearLabel={t("common.remove")}
                            options={stores.map((s) => ({
                                value: s.id,
                                label: s.name,
                                icon: Store,
                            }))}
                        />
                    )}
                </div>
            </div>
            {entry && (
                <div className="space-y-1 px-1 text-sm text-gray-700">
                    {entry.fromCheck && <p>{t("finance.fromCheck")}</p>}
                    <p>
                        {t("finance.createdBy").replace("{name}", entry.createdBy)} ·{" "}
                        {formatDateTime(entry.createdAt, locale)}
                    </p>
                    {entry.changedBy && entry.changedAt && (
                        <p>
                            {t("finance.changedBy").replace("{name}", entry.changedBy)} ·{" "}
                            {formatDateTime(entry.changedAt, locale)}
                            {entry.changeReason && `: ${entry.changeReason}`}
                        </p>
                    )}
                </div>
            )}
            {id && entry && (
                <RemoveEntry
                    id={id}
                    name={[
                        mode === "move"
                            ? t("finance.kinds.move")
                            : mode === "in"
                              ? t("finance.lineIn").replace(
                                    "{source}",
                                    t(
                                        `finance.sources.${entry.type === "owner" ? "owner" : "other"}`,
                                    ),
                                )
                              : entry.title || (entry.type ? t(TYPE_WORD[entry.type]) : ""),
                        formatMoney(entry.amount),
                    ]
                        .filter(Boolean)
                        .join(" · ")}
                />
            )}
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

/**
 * What for, as a picker of its own: the business costs (Something else takes its own name), then apart
 * For ourselves. An old line keeps its old type on top.
 */
function WhatFor({
    type,
    title,
    onChange,
}: {
    type: SpendingType | "";
    title: string;
    onChange: (type: SpendingType | "", title: string) => void;
}) {
    const t = useT();
    const [open, setOpen] = useState(false);
    const [typing, setTyping] = useState<string | null>(null);
    const option = (x: SpendingType) => ({
        value: x,
        label: t(TYPE_WORD[x]),
        icon: TYPE_ICON[x],
        tone: x === OURS ? "bg-violet-100 text-violet-700" : undefined,
    });
    const old = type && type !== OURS && !SPENDING_TYPES.includes(type) ? [type] : [];
    const close = () => {
        setOpen(false);
        setTyping(null);
    };
    const pick = (x: SpendingType) => {
        onChange(x, "");
        close();
    };
    const Icon = type ? TYPE_ICON[type] : Tag;
    return (
        <>
            <PickRow icon={Icon} muted={!type} onClick={() => setOpen(true)}>
                <span className="min-w-0 truncate">
                    {type === "other" && title
                        ? title
                        : type
                          ? t(TYPE_WORD[type])
                          : t("finance.whatFor")}
                </span>
            </PickRow>
            <Sheet open={open} onClose={close} title={t("finance.pickType")}>
                <div className="space-y-4">
                    <div>
                        {[...old, ...SPENDING_TYPES.filter((x) => x !== "other")].map((x) => (
                            <PickOptionButton
                                key={x}
                                option={option(x)}
                                on={type === x && typing === null}
                                onClick={() => pick(x)}
                            />
                        ))}
                        <PickOptionButton
                            option={{ ...option("other"), label: t("finance.somethingElse") }}
                            on={type === "other" || typing !== null}
                            onClick={() => setTyping(type === "other" ? title : "")}
                        />
                        {typing !== null && (
                            <div className="flex gap-2 pt-3">
                                <div className="min-w-0 flex-1">
                                    <TextInput
                                        value={typing}
                                        onChange={setTyping}
                                        placeholder={t("finance.ownName")}
                                        maxLength={60}
                                        autoFocus
                                    />
                                </div>
                                <button
                                    type="button"
                                    disabled={!typing.trim()}
                                    onClick={() => {
                                        onChange("other", typing.trim());
                                        close();
                                    }}
                                    className="shrink-0 rounded-xl bg-brand px-4 text-[16px] font-semibold text-white disabled:opacity-50"
                                >
                                    {t("finance.done")}
                                </button>
                            </div>
                        )}
                    </div>
                    <div className="space-y-1">
                        <SectionLabel inset={false}>{t("finance.notACost")}</SectionLabel>
                        <PickOptionButton
                            option={option(OURS)}
                            on={type === OURS}
                            onClick={() => pick(OURS)}
                        />
                    </div>
                </div>
            </Sheet>
        </>
    );
}

/** The menu is named after the line (Supply · Rp 340.000). */
function RemoveEntry({ id, name }: { id: string; name: string }) {
    const t = useT();
    const router = useRouter();
    const remove = useDeleteEntry(id);
    return (
        <RemoveMenu
            title={name}
            label={t("common.remove")}
            confirmTitle={t("finance.removeTitle")}
            confirmMessage={t("finance.removeBody")}
            emoji="receipt"
            onConfirm={async () => {
                await remove.mutateAsync({});
                router.history.back();
            }}
        />
    );
}
