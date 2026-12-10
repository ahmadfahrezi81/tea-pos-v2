import { formatDate, formatTime, localDate } from "@tea-pos/format";
import { useDueTasks } from "@tea-pos/shell/tasks";
import type { MessageKey } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { ConfirmSheet, FormFooter } from "@tea-pos/shell/FormFooter";
import { HeaderActions } from "@tea-pos/shell/HeaderActions";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { useTenant } from "@tea-pos/shell/tenant";
import { Avatar } from "@tea-pos/ui/Avatar";
import { Badge } from "@tea-pos/ui/Badge";
import { Callout } from "@tea-pos/ui/Callout";
import { PickInput, type PickOption } from "@tea-pos/ui/form/PickInput";
import { Switch } from "@tea-pos/ui/form/Switch";
import { Sheet } from "@tea-pos/ui/Sheet";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { useRouter } from "@tanstack/react-router";
import {
    CalendarDays,
    Circle,
    CircleCheck,
    ChevronRight,
    Clock,
    LayoutGrid,
    ListTodo,
    Repeat,
    Store,
    Trash2,
    User,
    Users,
    X,
    type LucideIcon,
} from "lucide-react";
import { useRef, useState } from "react";

import { useUac } from "../uac/uac";
import { DAYS } from "./Today";
import { useAllTasks, useDeleteTask, useSaveTask, type Task, type TaskChange } from "./tasks";

type Form = {
    title: string;
    details: string;
    forStore: boolean;
    assigneeId: string;
    /** A store's task: the store, or "every". */
    storeId: string;
    repeat: Task["repeat"];
    weekdays: number;
    startsOn: string;
    at: string;
};

const EVERY = "every";

const toForm = (x?: Task): Form => ({
    title: x?.title ?? "",
    details: x?.details ?? "",
    forStore: x ? !x.assigneeId : false,
    assigneeId: x?.assigneeId ?? "",
    storeId: x?.everyStore ? EVERY : (x?.storeId ?? ""),
    repeat: x?.repeat ?? "none",
    weekdays: x?.weekdays ?? 0,
    startsOn: x?.startsOn ?? localDate(),
    at: x?.at ?? "",
});

/** What the API takes, or null while something needed is missing. */
function toChange(f: Form): TaskChange | null {
    const title = f.title.trim();
    if (!title || (f.repeat === "weekly" && !f.weekdays)) return null;
    if (f.forStore ? !f.storeId : !f.assigneeId) return null;
    const every = f.forStore && f.storeId === EVERY;
    return {
        title,
        details: f.details.trim() || undefined,
        assigneeId: f.forStore ? undefined : f.assigneeId,
        storeId: every || !f.forStore ? undefined : f.storeId,
        everyStore: every,
        repeat: f.repeat,
        weekdays: f.repeat === "weekly" ? f.weekdays : 0,
        startsOn: f.startsOn,
        at: f.at || undefined,
    };
}

/** A store's icon, or another row's, in the same tinted box. */
function IconBox({ icon: Icon }: { icon: LucideIcon }) {
    return (
        <span className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-brand/10">
            <Icon size={20} className="text-brand" />
        </span>
    );
}

function Fields({ form, set }: { form: Form; set: (f: Form) => void }) {
    const t = useT();
    const locale = useLocale();
    // As v1: demo stores only once the switch beside the sheet's title is on (or one is picked).
    const [showDemo, setShowDemo] = useState(false);
    const stores = (useTenant()?.tenant.stores ?? []).filter(
        (s) =>
            s.status === "active" || (s.status === "fake" && (showDemo || s.id === form.storeId)),
    );
    const people = (useUac().data?.people ?? []).filter((p) => p.active);
    const field =
        <K extends keyof Form>(k: K) =>
        (v: Form[K]) =>
            set({ ...form, [k]: v });
    const storeOptions: PickOption[] = stores.map((s) => ({
        value: s.id,
        label: s.name,
        leading: <IconBox icon={Store} />,
        badge: s.status === "fake" && <Badge tone="amber">{t("shell.demo")}</Badge>,
    }));
    const pill = (on: boolean) =>
        `flex items-center gap-2 rounded-full px-4 py-2.5 text-[16px] font-semibold ${on ? "bg-brand text-white" : "bg-slate-100 text-gray-900"}`;
    const date = formatDate(form.startsOn, locale);
    return (
        <div className="divide-y-2 divide-slate-100 rounded-2xl bg-white px-4">
            <div className="py-3">
                <input
                    value={form.title}
                    onChange={(e) => field("title")(e.target.value)}
                    placeholder={t("tasks.addTitle")}
                    maxLength={120}
                    aria-label={t("tasks.addTitle")}
                    className="w-full py-1 text-[22px] font-semibold text-gray-900 placeholder:text-gray-600 focus:outline-none"
                />
                <textarea
                    value={form.details}
                    onChange={(e) => field("details")(e.target.value)}
                    placeholder={t("tasks.addDetails")}
                    maxLength={1000}
                    rows={2}
                    aria-label={t("tasks.addDetails")}
                    className="w-full resize-none py-1 text-[16px] text-gray-900 placeholder:text-gray-600 focus:outline-none"
                />
            </div>
            <div className="space-y-1 py-3">
                <div className="flex gap-2">
                    {(
                        [
                            [false, User, "tasks.person"],
                            [true, Store, "tasks.store"],
                        ] as const
                    ).map(([store, Icon, key]) => (
                        <button
                            key={key}
                            type="button"
                            aria-pressed={form.forStore === store}
                            onClick={() =>
                                form.forStore !== store &&
                                set({ ...form, forStore: store, assigneeId: "", storeId: "" })
                            }
                            className={pill(form.forStore === store)}
                        >
                            <Icon size={18} />
                            {t(key)}
                        </button>
                    ))}
                </div>
                {form.forStore ? (
                    <>
                        <PickInput
                            rowIcon={Store}
                            title={t("tasks.pickStore")}
                            beside={
                                <span className="flex items-center gap-2 text-[15px] font-semibold text-gray-700">
                                    {t("tasks.demo")}
                                    <Switch
                                        on={showDemo}
                                        onChange={setShowDemo}
                                        label={t("tasks.showDemo")}
                                    />
                                </span>
                            }
                            value={form.storeId}
                            onChange={field("storeId")}
                            placeholder={t("tasks.pickStore")}
                            options={[
                                {
                                    value: EVERY,
                                    label: t("tasks.everyStore"),
                                    leading: <IconBox icon={LayoutGrid} />,
                                },
                                ...storeOptions,
                            ]}
                        />
                        <div className="pb-2">
                            <Callout icon={<Users size={18} className="text-gray-700" />}>
                                {t("tasks.anyoneOnShift")}
                            </Callout>
                        </div>
                    </>
                ) : (
                    <PickInput
                        rowIcon={User}
                        title={t("tasks.pickPerson")}
                        value={form.assigneeId}
                        onChange={field("assigneeId")}
                        placeholder={t("tasks.pickPerson")}
                        search={{
                            placeholder: t("tasks.searchPeople"),
                            clearLabel: t("common.close"),
                            noMatch: t("tasks.noPerson"),
                        }}
                        options={people.map((p) => ({
                            value: p.id,
                            label: p.name,
                            leading: <Avatar url={p.avatarUrl} size={36} />,
                        }))}
                    />
                )}
            </div>
            <div className="py-1">
                <PickInput
                    rowIcon={Repeat}
                    title={t("tasks.repeat")}
                    value={form.repeat}
                    onChange={(v) => field("repeat")(v as Form["repeat"])}
                    placeholder={t("tasks.noRepeat")}
                    options={[
                        { value: "none", label: t("tasks.noRepeat") },
                        { value: "daily", label: t("tasks.daily") },
                        { value: "weekly", label: t("tasks.weekly") },
                    ]}
                />
                {form.repeat === "weekly" && (
                    <div className="grid grid-cols-7 gap-1.5 pb-3">
                        {DAYS.map((d, i) => {
                            const on = !!(form.weekdays & (1 << i));
                            return (
                                <button
                                    key={d}
                                    type="button"
                                    aria-pressed={on}
                                    onClick={() =>
                                        set({ ...form, weekdays: form.weekdays ^ (1 << i) })
                                    }
                                    className={`rounded-xl py-3 text-[15px] font-semibold ${on ? "bg-brand text-white" : "bg-gray-100 text-gray-900"}`}
                                >
                                    {t(`common.weekdays.${d}` as MessageKey)}
                                </button>
                            );
                        })}
                    </div>
                )}
                <NativeRow
                    icon={CalendarDays}
                    type="date"
                    value={form.startsOn}
                    onChange={(v) => v && field("startsOn")(v)}
                    text={
                        form.repeat === "none" ? date : t("tasks.fromDate").replace("{date}", date)
                    }
                />
                <NativeRow
                    icon={Clock}
                    type="time"
                    value={form.at}
                    onChange={field("at")}
                    text={form.at || t("tasks.addTime")}
                    muted={!form.at}
                    onClear={form.at ? () => field("at")("") : undefined}
                    clearLabel={t("tasks.removeTime")}
                />
            </div>
        </div>
    );
}

/**
 * A row that opens the phone's own date or time picker: the input lies over the row, unseen,
 * so a tap anywhere on it opens the picker.
 */
function NativeRow({
    icon: Icon,
    type,
    value,
    onChange,
    text,
    muted = false,
    onClear,
    clearLabel,
}: {
    icon: LucideIcon;
    type: "date" | "time";
    value: string;
    onChange: (v: string) => void;
    text: string;
    muted?: boolean;
    onClear?: () => void;
    clearLabel?: string;
}) {
    const input = useRef<HTMLInputElement>(null);
    // The whole row opens the picker; a see-through input only does where its own icon is.
    const open = () => {
        try {
            input.current?.showPicker();
        } catch {
            input.current?.focus();
        }
    };
    return (
        <div className="relative flex min-h-14 items-center">
            <button
                type="button"
                onClick={open}
                className="flex min-h-14 flex-1 items-center gap-3 py-2 text-left active:bg-gray-50"
            >
                <Icon size={22} className="shrink-0 text-gray-700" />
                <span className={`text-base ${muted ? "text-gray-600" : "text-gray-900"}`}>
                    {text}
                </span>
                {!onClear && <ChevronRight size={20} className="ml-auto shrink-0 text-gray-600" />}
            </button>
            <input
                ref={input}
                type={type}
                value={value}
                onChange={(e) => onChange(e.target.value)}
                tabIndex={-1}
                aria-hidden
                className="pointer-events-none absolute bottom-0 left-8 size-px opacity-0"
            />
            {onClear && (
                <button
                    type="button"
                    onClick={onClear}
                    aria-label={clearLabel}
                    className="flex size-9 shrink-0 items-center justify-center rounded-full text-gray-700 active:bg-gray-100"
                >
                    <X size={20} />
                </button>
            )}
        </div>
    );
}

const note = (t: (k: MessageKey) => string) => ({
    title: t("tasks.noteTitle"),
    body: t("tasks.noteBody"),
});

export function TaskAdd() {
    const t = useT();
    const router = useRouter();
    // From a store's routine (?store=<id> or every): the form starts on that store.
    const [store] = useSearchParam("store");
    const [form, setForm] = useState(() =>
        store ? { ...toForm(), forStore: true, storeId: store } : toForm(),
    );
    const save = useSaveTask();
    const change = toChange(form);
    return (
        <div className="space-y-4">
            <Fields form={form} set={setForm} />
            <FormFooter
                label={t("tasks.add")}
                busyLabel={t("tasks.adding")}
                disabled={!change}
                confirmTitle={t("tasks.confirmAdd").replace("{title}", form.title.trim())}
                confirmMessage={t("tasks.confirmAddBody")}
                note={note(t)}
                emoji="alarmClock"
                onSubmit={async () => {
                    if (!change) return false;
                    await save.mutateAsync(change);
                    router.history.back();
                }}
            />
        </div>
    );
}

/** On a task's page: today's ticks, each store's for a store's task, and who did it when. */
function TodayTicks({ id }: { id: string }) {
    const t = useT();
    const locale = useLocale();
    const due = useDueTasks(undefined, "everyone").data?.tasks.filter((x) => x.id === id) ?? [];
    if (due.length === 0) return null;
    return (
        <div className="space-y-1.5">
            <SectionLabel>{t("tasks.today")}</SectionLabel>
            <div className="divide-y-2 divide-slate-100 rounded-2xl bg-white px-4">
                {due.map((x) => (
                    <div key={x.storeId ?? ""} className="flex items-center gap-3 py-3.5">
                        {x.tick ? (
                            <CircleCheck size={22} className="shrink-0 text-brand" />
                        ) : (
                            <Circle size={22} className="shrink-0 text-gray-400" />
                        )}
                        <span className="min-w-0 text-[16px] text-gray-900">
                            {[
                                x.assigneeId ? "" : x.storeName,
                                x.tick
                                    ? t("tasks.done")
                                          .replace("{name}", x.tick.doneBy)
                                          .replace("{time}", formatTime(x.tick.doneAt, locale))
                                    : t("tasks.notDone"),
                            ]
                                .filter(Boolean)
                                .join(" · ")}
                        </span>
                    </div>
                ))}
            </div>
        </div>
    );
}

export function TaskEdit({ id }: { id: string }) {
    const t = useT();
    const router = useRouter();
    const { data } = useAllTasks();
    const task = data?.tasks.find((x) => x.id === id);
    const [form, setForm] = useState<(Form & { id: string }) | null>(null);
    const [menu, setMenu] = useState(false);
    const [deleting, setDeleting] = useState(false);
    const save = useSaveTask(id);
    const remove = useDeleteTask(id);
    // Seeded during render once the task arrives, so the form never paints empty first.
    if (task && form?.id !== task.id) setForm({ id: task.id, ...toForm(task) });
    if (!data) return <Skeleton className="h-96 rounded-2xl" />;
    if (!task || !form) return <EmptyState icon={ListTodo} title={t("tasks.notFound")} />;
    const change = toChange(form);
    return (
        <div className="space-y-4">
            <HeaderActions actions={[{ kind: "more", onClick: () => setMenu(true) }]} />
            <Fields form={form} set={(f) => setForm({ ...f, id })} />
            <TodayTicks id={id} />
            <Sheet open={menu} onClose={() => setMenu(false)} title={task.title}>
                <div className="overflow-hidden rounded-2xl bg-slate-100">
                    <button
                        type="button"
                        onClick={() => {
                            setMenu(false);
                            setDeleting(true);
                        }}
                        className="flex w-full items-center gap-3 px-4 py-3.5 text-left text-[16px] font-medium text-red-600 active:bg-slate-200"
                    >
                        <Trash2 size={20} />
                        {t("tasks.delete")}
                    </button>
                </div>
                <div className="h-3" />
            </Sheet>
            {deleting && (
                <ConfirmSheet
                    title={t("tasks.deleteConfirm").replace("{title}", task.title)}
                    message={t("tasks.deleteBody")}
                    emoji="alarmClock"
                    tone="red"
                    label={t("tasks.delete")}
                    busyLabel={t("tasks.deleting")}
                    onConfirm={async () => {
                        await remove.mutateAsync({});
                        router.history.back();
                    }}
                    onCancel={() => setDeleting(false)}
                />
            )}
            <FormFooter
                label={t("tasks.save")}
                busyLabel={t("tasks.saving")}
                disabled={!change}
                confirmTitle={t("tasks.confirmSave").replace("{title}", form.title.trim())}
                confirmMessage={t("tasks.confirmSaveBody")}
                note={note(t)}
                emoji="alarmClock"
                onSubmit={async () => {
                    if (!change) return false;
                    await save.mutateAsync(change);
                    router.history.back();
                }}
            />
        </div>
    );
}
