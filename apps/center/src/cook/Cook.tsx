import type { components } from "@tea-pos/api-client";
import { useT } from "@tea-pos/i18n/react";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useDueTasks, useToggleTask } from "@tea-pos/shell/tasks";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Check, ListTodo } from "lucide-react";

type DueTask = components["schemas"]["DueTask"];

/** Cook, for now: my tasks for today, each a big row that ticks. Stoves and timers come later. */
export function Cook() {
    const t = useT();
    const tasks = useDueTasks();
    if (tasks.isError) return <LoadFailed error={tasks.error} />;
    const list = tasks.data?.tasks;
    return (
        <div className="space-y-2">
            <SectionLabel>{t("cook.today")}</SectionLabel>
            {!list ? (
                <Skeleton className="h-40 rounded-2xl" />
            ) : list.length === 0 ? (
                <EmptyState
                    icon={ListTodo}
                    title={t("cook.nothing")}
                    body={t("cook.nothingBody")}
                />
            ) : (
                <div className="divide-y divide-gray-100 overflow-hidden rounded-2xl bg-white">
                    {list.map((x) => (
                        <Row key={`${x.id}:${x.storeId ?? ""}`} task={x} />
                    ))}
                </div>
            )}
        </div>
    );
}

function Row({ task }: { task: DueTask }) {
    const toggle = useToggleTask();
    const done = !!task.tick;
    return (
        <button
            type="button"
            aria-pressed={done}
            onClick={() => toggle(task)}
            className="flex w-full items-center gap-4 px-4 py-4 text-left active:bg-slate-100"
        >
            <span
                className={`flex size-9 shrink-0 items-center justify-center rounded-xl border-2 ${done ? "border-brand bg-brand text-white" : "border-gray-400 bg-white"}`}
            >
                {done && <Check size={22} strokeWidth={3} />}
            </span>
            <span className={`min-w-0 flex-1 ${done ? "opacity-60" : ""}`}>
                <span
                    className={`block text-lg font-semibold ${done ? "text-gray-600 line-through" : "text-gray-900"}`}
                >
                    {task.title}
                </span>
                {task.at && <span className="block text-base text-gray-700">{task.at}</span>}
            </span>
        </button>
    );
}
