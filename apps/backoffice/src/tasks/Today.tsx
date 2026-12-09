import { formatDate, localDate } from "@tea-pos/format";
import type { MessageKey } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { rowIcon, SettingsGroup, SettingsRow } from "@tea-pos/shell/Settings";
import { Fab } from "@tea-pos/shell/Fab";
import { useSearchParam, useSearchText } from "@tea-pos/shell/searchParam";
import { useTick } from "@tea-pos/shell/tasks";
import { useAccess, useSlug, useTenant } from "@tea-pos/shell/tenant";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { ListCard, ListRow, ListRowSkeleton } from "@tea-pos/ui/ListRow";
import { Avatar } from "@tea-pos/ui/Avatar";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { viewRange, WeekCalendar, type CalendarView } from "@tea-pos/ui/WeekCalendar";
import { useNavigate } from "@tanstack/react-router";
import { Check, ChevronRight, LayoutGrid, ListTodo, Repeat, Search, Store } from "lucide-react";

import { useState } from "react";

import { AreaLock } from "../access/AreaGate";
import { useAllTasks, useDueTasks, useTaskDays, type DueTask, type Task } from "./tasks";

/** "Every day", "Mon, Thu", or nothing for a one-off. */
function useRepeatLabel() {
    const t = useT();
    return (task: { repeat: string; weekdays: number }) => {
        if (task.repeat === "daily") return t("tasks.daily");
        if (task.repeat !== "weekly") return "";
        return DAYS.filter((_, i) => task.weekdays & (1 << i))
            .map((d) => t(`common.weekdays.${d}` as MessageKey))
            .join(", ");
    };
}

export const DAYS = ["mon", "tue", "wed", "thu", "fri", "sat", "sun"] as const;

/** Who a task is for: their photo and name, or a store's icon and name. */
function Who({ task, size }: { task: Task; size: "sm" | "md" }) {
    const t = useT();
    const name = task.assigneeId
        ? task.assigneeName
        : task.storeName || (task.everyStore ? t("tasks.everyStore") : "");
    if (size === "md")
        return task.assigneeId ? (
            <Avatar url={task.assigneeAvatar} size={36} />
        ) : (
            <span className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-brand/10">
                {task.everyStore && !task.storeName ? (
                    <LayoutGrid size={20} className="text-brand" />
                ) : (
                    <Store size={20} className="text-brand" />
                )}
            </span>
        );
    return (
        <span className="mt-1 flex items-center gap-1.5 text-[15px] font-medium text-gray-900">
            {task.assigneeId ? (
                <Avatar url={task.assigneeAvatar} size={20} />
            ) : (
                <span className="flex size-5 shrink-0 items-center justify-center rounded-md bg-brand/10">
                    <Store size={14} className="text-brand" />
                </span>
            )}
            <span className="truncate">{name}</span>
        </span>
    );
}

/**
 * One row of the list, as Google Tasks: the box ticks; the rest opens the task to change it. A
 * ticked one stays, struck through, with who and when under it.
 */
function TaskRow({ task, date }: { task: DueTask; date: string }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const navigate = useNavigate();
    const { canWrite } = useAccess("tasks");
    const repeat = useRepeatLabel()(task);
    const tick = useTick();
    const done = !!task.tick;
    // Only today's list ticks; another day's shows what happened, or what is coming.
    const canTick = date === localDate();
    const line = [
        task.at,
        repeat,
        task.repeat === "none" && task.startsOn < date
            ? t("tasks.since").replace("{date}", formatDate(task.startsOn, locale))
            : "",
    ].filter(Boolean);
    // A tick still on its way has no id to undo yet.
    const toggle = () => (done && !task.tick?.id ? undefined : tick.mutate({ task, done: !done }));
    return (
        <div className="flex w-full items-stretch">
            <button
                type="button"
                aria-pressed={done}
                aria-label={task.title}
                onClick={toggle}
                disabled={!canTick}
                className="flex shrink-0 items-start py-3.5 pr-3 pl-4 active:bg-slate-100 disabled:active:bg-transparent"
            >
                <span
                    className={`flex size-7 items-center justify-center rounded-lg border-2 ${done ? "border-brand bg-brand text-white" : "border-gray-400 bg-white"}`}
                >
                    {done && <Check size={18} strokeWidth={3} />}
                </span>
            </button>
            <button
                type="button"
                onClick={
                    canWrite
                        ? () => void navigate({ to: `/${slug}/tasks/${task.id}/edit` })
                        : canTick
                          ? toggle
                          : undefined
                }
                className="flex min-w-0 flex-1 items-center gap-2 py-3.5 pr-4 text-left active:bg-slate-100"
            >
                <span className={`min-w-0 flex-1 ${done ? "opacity-60" : ""}`}>
                    <span
                        className={`block text-[17px] font-semibold ${done ? "text-gray-600 line-through" : "text-gray-900"}`}
                    >
                        {task.title}
                    </span>
                    <Who task={task} size="sm" />
                    {line.length > 0 && (
                        <span className="mt-0.5 flex items-center gap-1 text-[15px] text-gray-700">
                            {task.repeat !== "none" && <Repeat size={14} className="shrink-0" />}
                            <span className="truncate">{line.join(" · ")}</span>
                        </span>
                    )}
                </span>
                {canWrite && <ChevronRight size={20} className="shrink-0 text-gray-600" />}
            </button>
        </div>
    );
}

/** A day's list in one card, by time: the timed ones first, then the rest. */
function Card({ tasks, date }: { tasks: DueTask[]; date: string }) {
    return (
        <div className="divide-y divide-gray-100 overflow-hidden rounded-2xl bg-white">
            {tasks.map((x) => (
                <TaskRow key={`${x.id}:${x.storeId ?? ""}`} task={x} date={date} />
            ))}
        </div>
    );
}

const matches = (q: string, ...names: (string | undefined)[]) =>
    !q || names.some((s) => s?.toLowerCase().includes(q));

const forPerson = (x: { assigneeId?: string }) => !!x.assigneeId;

/** The Tasks tab: people's tasks (office and Center) on a week calendar; stores' routines live in Store settings. */
export function TasksTab() {
    const t = useT();
    const slug = useSlug();
    const locale = useLocale();
    const { canWrite } = useAccess("tasks");
    const today = localDate();
    const [param, setDate] = useSearchParam("date");
    const date = /^\d{4}-\d{2}-\d{2}$/.test(param) ? param : today;
    const [view, setView] = useState<CalendarView>({ anchor: date, month: false });
    const range = viewRange(view);
    const days = useTaskDays(range.from, range.to).data?.days ?? [];
    const marks = Object.fromEntries(
        days.map((d) => [d.date, d.done < d.due ? "open" : "done"] as const),
    );
    const [search, setSearch] = useSearchText();
    const { data: all } = useAllTasks();
    const label = canWrite ? "tasks.manage" : "tasks.allTasks";
    return (
        <div className="space-y-3 pb-20">
            {canWrite && <Fab to={`/${slug}/tasks/add`} label={t("tasks.newTask")} />}
            <SearchBox
                value={search}
                onChange={setSearch}
                placeholder={t("tasks.search")}
                clearLabel={t("common.close")}
            />
            <WeekCalendar
                value={date}
                today={today}
                locale={locale}
                view={view}
                onView={setView}
                onPick={(d) => setDate(d === today ? "" : d)}
                marks={marks}
            />
            <DayList date={date} q={search.trim().toLowerCase()} show={forPerson} />
            <SettingsGroup>
                <SettingsRow
                    to={`/${slug}/tasks/all`}
                    icon={<ListTodo {...rowIcon} />}
                    label={all ? `${t(label)} (${all.tasks.filter(forPerson).length})` : t(label)}
                />
            </SettingsGroup>
        </div>
    );
}

/** A day's people's tasks, by time; ticked ones move down under Done. */
function DayList({ date, q, show }: { date: string; q: string; show: (x: DueTask) => boolean }) {
    const t = useT();
    const locale = useLocale();
    const { data } = useDueTasks(date);
    if (!data || data.date !== date) return <Skeleton className="h-48 rounded-2xl" />;
    const tasks = data.tasks.filter((x) => show(x) && matches(q, x.title, x.assigneeName));
    const title =
        date === localDate()
            ? t("tasks.today")
            : new Intl.DateTimeFormat(locale, {
                  weekday: "long",
                  day: "numeric",
                  month: "long",
                  timeZone: "UTC",
              }).format(new Date(`${date}T00:00:00Z`));
    if (tasks.length === 0)
        return (
            <div className="space-y-1.5">
                <SectionLabel>{title}</SectionLabel>
                {q ? (
                    <EmptyState title={t("tasks.noMatch")} icon={Search} className="py-12" />
                ) : (
                    <EmptyState icon={ListTodo} title={t("tasks.nothingOnDay")} />
                )}
            </div>
        );
    const open = tasks.filter((x) => !x.tick);
    const done = tasks.filter((x) => x.tick);
    return (
        <>
            {open.length > 0 && (
                <div className="space-y-1.5">
                    <SectionLabel>{title}</SectionLabel>
                    <Card tasks={open} date={data.date} />
                </div>
            )}
            {done.length > 0 && (
                <div className="space-y-1.5 pt-2">
                    <SectionLabel>{`${t("tasks.doneToday")} (${done.length})`}</SectionLabel>
                    <Card tasks={done} date={data.date} />
                </div>
            )}
        </>
    );
}

/** Managing people's tasks: every one, due today or not; a tap changes it. */
export function ManageTasks() {
    const t = useT();
    const slug = useSlug();
    const { canWrite } = useAccess("tasks");
    return (
        <div className="pb-20">
            {canWrite && <Fab to={`/${slug}/tasks/add`} label={t("tasks.newTask")} />}
            <TaskList show={forPerson} />
        </div>
    );
}

/** Every task `show` keeps, with a search over them; a tap changes one. */
function TaskList({
    show,
    searchable = true,
}: {
    show: (x: Task) => boolean;
    searchable?: boolean;
}) {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    const { canWrite } = useAccess("tasks");
    const repeat = useRepeatLabel();
    const [search, setSearch] = useSearchText();
    const q = search.trim().toLowerCase();
    const { data } = useAllTasks();
    const tasks = data?.tasks.filter(
        (x) => show(x) && matches(q, x.title, x.assigneeName, x.storeName),
    );
    return (
        <div className="space-y-3">
            {searchable && (
                <SearchBox
                    value={search}
                    onChange={setSearch}
                    placeholder={t("tasks.search")}
                    clearLabel={t("common.close")}
                />
            )}
            {!tasks ? (
                <ListCard>
                    {[1, 2, 3].map((i) => (
                        <ListRowSkeleton key={i} />
                    ))}
                </ListCard>
            ) : tasks.length === 0 ? (
                q ? (
                    <EmptyState title={t("tasks.noMatch")} icon={Search} className="py-16" />
                ) : (
                    <EmptyState
                        icon={ListTodo}
                        title={t("tasks.noTasksYet")}
                        body={t("tasks.noTasksYetBody")}
                    />
                )
            ) : (
                <ListCard>
                    {tasks.map((x) => (
                        <ListRow
                            key={x.id}
                            leading={<Who task={x} size="md" />}
                            title={x.title}
                            subtitle={[
                                x.at,
                                repeat(x) || t("tasks.noRepeat"),
                                x.assigneeName ||
                                    (x.everyStore ? t("tasks.everyStore") : x.storeName),
                            ]
                                .filter(Boolean)
                                .join(" · ")}
                            onClick={
                                canWrite
                                    ? () => void navigate({ to: `/${slug}/tasks/${x.id}/edit` })
                                    : undefined
                            }
                        />
                    ))}
                </ListCard>
            )}
        </div>
    );
}

/** A store's routine on its page: today's ticks, then the list to change; the + starts on it. */
export function StoreRoutine({ storeId }: { storeId: string }) {
    const t = useT();
    // Every store's tasks land only on open stores, never a demo or closed one.
    const open = useTenant()?.tenant.stores.find((s) => s.id === storeId)?.status === "active";
    if (!useAccess("tasks").level) return null;
    return (
        <div className="space-y-3 pb-20">
            <AddToRoutine store={storeId} />
            <DayList date={localDate()} q="" show={(x) => x.storeId === storeId} />
            <SectionLabel>{t("tasks.routine")}</SectionLabel>
            <TaskList
                show={(x) => (open && x.everyStore) || x.storeId === storeId}
                searchable={false}
            />
        </div>
    );
}

/** Every open store's routine: the tasks on each of their lists, with a search. */
export function EveryStoreRoutine() {
    if (!useAccess("tasks").level) return <AreaLock />;
    return (
        <div className="pb-20">
            <AddToRoutine store="every" />
            <TaskList show={(x) => x.everyStore} />
        </div>
    );
}

function AddToRoutine({ store }: { store: string }) {
    const t = useT();
    const slug = useSlug();
    const { canWrite } = useAccess("tasks");
    return canWrite ? (
        <Fab to={`/${slug}/tasks/add`} search={{ store }} label={t("tasks.newTask")} />
    ) : null;
}
