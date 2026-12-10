import { $api, api, type components } from "@tea-pos/api-client";
import { STALE } from "@tea-pos/api-client/query";
import type { MessageKey } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { ConfirmSheet, FormFooter } from "@tea-pos/shell/FormFooter";
import { Fab } from "@tea-pos/shell/Fab";
import { HeaderActions, HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { useListFilter } from "@tea-pos/shell/ListFilter";
import { rowIcon, SettingsGroup, SettingsRow } from "@tea-pos/shell/Settings";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { Badge } from "@tea-pos/ui/Badge";
import { ChoiceList } from "@tea-pos/ui/ChoiceList";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Field } from "@tea-pos/ui/form/Field";
import { TextInput } from "@tea-pos/ui/form/TextInput";
import { TimeInput } from "@tea-pos/ui/form/TimeInput";
import { ListCard, ListRow, ListRowSkeleton } from "@tea-pos/ui/ListRow";
import { Panel } from "@tea-pos/ui/Panel";
import { Sheet } from "@tea-pos/ui/Sheet";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate, useRouter } from "@tanstack/react-router";
import { ListChecks, Pencil, Trash2 } from "lucide-react";
import { useState } from "react";

type Store = components["schemas"]["StoreSettings"];
type Change = components["schemas"]["StoreChange"];
type Status = Store["status"];

const STATUSES: { value: Status; label: MessageKey; hint: MessageKey }[] = [
    { value: "active", label: "storeSettings.active", hint: "storeSettings.activeHint" },
    { value: "fake", label: "storeSettings.demo", hint: "storeSettings.demoHint" },
    { value: "inactive", label: "storeSettings.inactive", hint: "storeSettings.inactiveHint" },
];
const LABEL = Object.fromEntries(STATUSES.map((s) => [s.value, s.label])) as Record<
    Status,
    MessageKey
>;

// Each status its own colour (task 078): active green, demo amber, inactive grey.
const TONE: Record<Status, "green" | "amber" | "slate"> = {
    active: "green",
    fake: "amber",
    inactive: "slate",
};

const listPath = "/tenants/{tenant}/store-settings";
const onePath = "/tenants/{tenant}/store-settings/{storeId}";

function useStores() {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        listPath,
        { params: { path: { tenant } } },
        { enabled: !!tenant, staleTime: STALE.QUICK, meta: { live: ["stores"] } },
    );
}

function useStore(storeId: string) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        onePath,
        { params: { path: { tenant, storeId } } },
        { enabled: !!tenant, staleTime: STALE.QUICK, meta: { live: ["stores"] } },
    );
}

// "08:00 – 22:00 · Jl. Pagelaran 12": a store's hours and address on one line.
const hoursAndAddress = (s: Store) =>
    [`${s.openTime} – ${s.closeTime}`, s.address].filter(Boolean).join(" · ");

/** After a write: the settings, and /me, whose stores every picker shows. */
function useRefetch() {
    const queryClient = useQueryClient();
    return () =>
        void queryClient.invalidateQueries({
            predicate: (q) =>
                String(q.queryKey[1] ?? "").includes("/store-settings") || q.queryKey[0] === "me",
        });
}

/** The Store area: every store, active, then demo, then inactive; a tap opens its page. */
export function StoreSettingsList() {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    const { canWrite } = useAccess();
    const tasks = !!useAccess("tasks").level;
    const { data } = useStores();
    const { q, filter, bar } = useListFilter({
        placeholder: t("storeSettings.search"),
        title: t("storeSettings.status"),
        choices: STATUSES.map((s) => ({ value: s.value, label: t(s.label) })),
    });
    if (data?.stores.length === 0) return <EmptyState title={t("storeSettings.none")} />;
    const stores = (data?.stores ?? []).filter(
        (s) =>
            (!filter || s.status === filter) &&
            (!q || `${s.name} ${s.address}`.toLowerCase().includes(q)),
    );
    return (
        <div className="space-y-3 pb-20">
            {canWrite && <Fab to={`/${slug}/stores/add`} label={t("storeSettings.new")} />}
            {tasks && (
                <SettingsGroup>
                    <SettingsRow
                        to={`/${slug}/stores/routine`}
                        icon={<ListChecks {...rowIcon} />}
                        label={t("storeSettings.everyRoutine")}
                        sublabel={t("storeSettings.everyRoutineHint")}
                    />
                </SettingsGroup>
            )}
            {bar}
            {data && stores.length === 0 ? (
                <EmptyState title={t("common.noMatch")} body={t("common.noMatchBody")} />
            ) : (
                <ListCard>
                    {!data
                        ? [1, 2, 3].map((i) => <ListRowSkeleton key={i} />)
                        : stores.map((s) => (
                              <ListRow
                                  key={s.id}
                                  top
                                  title={s.name}
                                  subtitle={
                                      <span className="block space-y-1 pt-1">
                                          <Badge tone={TONE[s.status]}>{t(LABEL[s.status])}</Badge>
                                          <span className="block text-gray-900 truncate">
                                              {hoursAndAddress(s)}
                                          </span>
                                      </span>
                                  }
                                  onClick={() => void navigate({ to: `/${slug}/stores/${s.id}` })}
                              />
                          ))}
                </ListCard>
            )}
        </div>
    );
}

/** The top of a store's page: its status, hours and address, and the way to change them. */
export function StoreDetails({ storeId }: { storeId: string }) {
    const t = useT();
    const slug = useSlug();
    const { canWrite } = useAccess();
    const { data } = useStore(storeId);
    if (!data) return <Skeleton className="h-32 rounded-2xl" />;
    return (
        <div className="space-y-3">
            <HeaderTitle>{data.name}</HeaderTitle>
            <div className="space-y-1.5 rounded-2xl bg-white p-4">
                <Badge tone={TONE[data.status]}>{t(LABEL[data.status])}</Badge>
                <p className="text-base text-gray-900">{hoursAndAddress(data)}</p>
            </div>
            <SettingsGroup>
                <SettingsRow
                    to={`/${slug}/stores/${storeId}/edit`}
                    icon={<Pencil {...rowIcon} />}
                    label={t(canWrite ? "storeSettings.editDetails" : "storeSettings.details")}
                />
            </SettingsGroup>
        </div>
    );
}

type Form = {
    name: string;
    address: string;
    openTime: string;
    closeTime: string;
    status: Status;
    latitude: string;
    longitude: string;
};

const toForm = (s?: Store): Form => ({
    name: s?.name ?? "",
    address: s?.address ?? "",
    openTime: s?.openTime ?? "08:00",
    closeTime: s?.closeTime ?? "22:00",
    status: s?.status ?? "active",
    latitude: s?.latitude?.toString() ?? "",
    longitude: s?.longitude?.toString() ?? "",
});

/** A coordinate typed in, or undefined when left empty; NaN when it is not a number. */
const coordinate = (v: string) => (v.trim() === "" ? undefined : Number(v.replace(",", ".")));

function toChange(f: Form): Change | null {
    const latitude = coordinate(f.latitude);
    const longitude = coordinate(f.longitude);
    if (Number.isNaN(latitude) || Number.isNaN(longitude)) return null;
    return {
        name: f.name.trim(),
        address: f.address.trim(),
        openTime: f.openTime,
        closeTime: f.closeTime,
        status: f.status,
        latitude,
        longitude,
    };
}

function Fields({
    form,
    set,
    disabled,
}: {
    form: Form;
    set: (f: Form) => void;
    disabled: boolean;
}) {
    const t = useT();
    const field = (key: keyof Form) => (v: string) => set({ ...form, [key]: v });
    return (
        // A panel, as UAC's: the status list inside turns grey instead of a white card on white.
        <Panel>
            <Field label={t("storeSettings.name")} required>
                <TextInput value={form.name} onChange={field("name")} />
            </Field>
            <Field label={t("storeSettings.address")}>
                <TextInput value={form.address} onChange={field("address")} />
            </Field>
            <div className="grid grid-cols-2 gap-3">
                <Field label={t("storeSettings.latitude")}>
                    <TextInput
                        value={form.latitude}
                        onChange={field("latitude")}
                        inputMode="decimal"
                        placeholder="-6.2088"
                    />
                </Field>
                <Field label={t("storeSettings.longitude")}>
                    <TextInput
                        value={form.longitude}
                        onChange={field("longitude")}
                        inputMode="decimal"
                        placeholder="106.8456"
                    />
                </Field>
            </div>
            <div className="grid grid-cols-2 gap-3">
                <Field label={t("storeSettings.opens")} required>
                    <TimeInput
                        value={form.openTime}
                        onChange={field("openTime")}
                        text={form.openTime || "—"}
                        title={t("storeSettings.opens")}
                    />
                </Field>
                <Field label={t("storeSettings.closes")} required>
                    <TimeInput
                        value={form.closeTime}
                        onChange={field("closeTime")}
                        text={form.closeTime || "—"}
                        title={t("storeSettings.closes")}
                    />
                </Field>
            </div>
            <Field label={t("storeSettings.status")} required>
                <ChoiceList
                    value={form.status}
                    onChange={(v) => set({ ...form, status: v as Status })}
                    choices={STATUSES.map((s) => ({
                        value: s.value,
                        label: t(s.label),
                        sublabel: t(s.hint),
                        disabled,
                    }))}
                />
            </Field>
        </Panel>
    );
}

/** One store's details; Save asks first. */
export function StoreSettingsEdit({ storeId }: { storeId: string }) {
    const t = useT();
    const tenant = useSlug();
    const router = useRouter();
    const refetch = useRefetch();
    const { canWrite } = useAccess();
    const { data } = useStore(storeId);
    const [form, setForm] = useState<(Form & { id: string }) | null>(null);
    const [deleting, setDeleting] = useState(false);
    const [menu, setMenu] = useState(false);
    // Soft (task 084): hidden everywhere, its history kept; inactive in v1.
    const remove = useApiMutation<unknown, object>(async (_, headers) => {
        const res = await api.DELETE(onePath, { params: { path: { tenant, storeId } }, headers });
        if (res.error) throw res.error;
    });
    // Seeded during render once the store arrives, so the form never paints empty first.
    if (data && form?.id !== data.id) setForm({ id: data.id, ...toForm(data) });
    const save = useApiMutation<unknown, Change>(
        async (body, headers) => {
            const res = await api.PUT(onePath, {
                params: { path: { tenant, storeId } },
                body,
                headers,
            });
            if (res.error) throw res.error;
            return res.data;
        },
        { onSuccess: refetch },
    );
    if (!data || !form) return <Skeleton className="h-96 rounded-2xl" />;
    const change = toChange(form);
    const changed = (Object.keys(form) as (keyof Form | "id")[]).some(
        (k) => k !== "id" && form[k] !== toForm(data)[k],
    );
    return (
        <div className="space-y-4">
            <HeaderTitle>{data.name}</HeaderTitle>
            <Fields form={form} set={(f) => setForm({ ...f, id: data.id })} disabled={!canWrite} />
            {/* Delete in the header's ⋯, as chat's menu: the page keeps only the form and Save (task 085). */}
            {canWrite && (
                <HeaderActions actions={[{ kind: "more", onClick: () => setMenu(true) }]} />
            )}
            <Sheet open={menu} onClose={() => setMenu(false)} title={data.name}>
                <div className="overflow-hidden rounded-2xl bg-slate-100 pb-0">
                    <button
                        type="button"
                        onClick={() => {
                            setMenu(false);
                            setDeleting(true);
                        }}
                        className="flex w-full items-center gap-3 px-4 py-3.5 text-left text-[16px] font-medium text-red-600 active:bg-slate-200"
                    >
                        <Trash2 size={20} />
                        {t("storeSettings.delete")}
                    </button>
                </div>
                <div className="h-3" />
            </Sheet>
            {deleting && (
                <ConfirmSheet
                    title={t("storeSettings.deleteConfirm").replace("{name}", data.name)}
                    message={t("storeSettings.deleteBody")}
                    emoji="convenienceStore"
                    tone="red"
                    label={t("storeSettings.delete")}
                    busyLabel={t("storeSettings.deleting")}
                    onConfirm={async () => {
                        await remove.mutateAsync({});
                        refetch();
                        router.history.back();
                    }}
                    onCancel={() => setDeleting(false)}
                />
            )}
            {canWrite && (
                <FormFooter
                    label={t("storeSettings.save")}
                    busyLabel={t("storeSettings.saving")}
                    disabled={!changed || !change || !form.name.trim()}
                    confirmTitle={t("storeSettings.confirmSave").replace(
                        "{name}",
                        form.name.trim(),
                    )}
                    confirmMessage={t("storeSettings.confirmSaveBody")}
                    note={{
                        title: t("storeSettings.noteTitle"),
                        body: t("storeSettings.noteBody"),
                    }}
                    onSubmit={async () => {
                        if (!change) return false;
                        await save.mutateAsync(change);
                        router.history.back();
                    }}
                />
            )}
        </div>
    );
}

/** A new store, with the same fields; who works there is set in UAC. */
export function StoreSettingsAdd() {
    const t = useT();
    const tenant = useSlug();
    const router = useRouter();
    const refetch = useRefetch();
    const [form, setForm] = useState<Form>(toForm());
    const create = useApiMutation<unknown, Change>(
        async (body, headers) => {
            const res = await api.POST(listPath, { params: { path: { tenant } }, body, headers });
            if (res.error) throw res.error;
            return res.data;
        },
        { onSuccess: refetch },
    );
    const change = toChange(form);
    return (
        <div className="space-y-4">
            <Fields form={form} set={setForm} disabled={false} />
            <FormFooter
                label={t("storeSettings.create")}
                busyLabel={t("storeSettings.saving")}
                disabled={!change || !form.name.trim()}
                confirmTitle={t("storeSettings.confirmCreate").replace("{name}", form.name.trim())}
                confirmMessage={t("storeSettings.confirmCreateBody")}
                note={{ title: t("storeSettings.noteTitle"), body: t("storeSettings.noteBody") }}
                onSubmit={async () => {
                    if (!change) return false;
                    await create.mutateAsync(change);
                    router.history.back();
                }}
            />
        </div>
    );
}
