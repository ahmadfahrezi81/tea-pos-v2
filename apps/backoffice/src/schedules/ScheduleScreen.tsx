import { formatDateTime, formatDay, formatTime } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useAccess } from "@tea-pos/shell/tenant";
import { ChoiceList } from "@tea-pos/ui/ChoiceList";
import { ICON } from "@tea-pos/ui/icon";
import { ListCard } from "@tea-pos/ui/ListRow";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Sheet } from "@tea-pos/ui/Sheet";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Switch } from "@tea-pos/ui/form/Switch";
import { TimeSheet } from "@tea-pos/ui/form/TimeInput";
import { ChevronRight } from "lucide-react";
import { useState, type ReactNode } from "react";

import {
    TO,
    useSaveSchedule,
    useSchedule,
    useScheduleWords,
    type Schedule,
    type ScheduleChange,
    type ScheduleRun,
} from "./data";
import { StateMark } from "./StateMark";

/** One schedule: what it does, when (an admin changes a message's), and how its last runs went. */
export function ScheduleScreen({ id }: { id: string }) {
    const words = useScheduleWords();
    const { data, error } = useSchedule(id);
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-96 rounded-2xl" />;
    return (
        <div className="space-y-5">
            <HeaderTitle>{words.name(data)}</HeaderTitle>
            <When schedule={data} />
            <Runs schedule={data} runs={data.runs} />
        </div>
    );
}

const EVERY = [60, 120, 180, 240, 360];

function When({ schedule }: { schedule: Schedule }) {
    const t = useT();
    const locale = useLocale();
    const words = useScheduleWords();
    const { admin } = useAccess();
    const save = useSaveSchedule(schedule.id);
    const [picking, setPicking] = useState<"from" | "until" | "every">();
    // What was just picked shows at once.
    const s = save.isPending ? { ...schedule, ...save.variables } : schedule;
    const change = (c: Partial<ScheduleChange>) =>
        save.mutate({ on: s.on, from: s.from, until: s.until, every: s.every, ...c });
    const edits = admin && !s.system;
    const to = TO[s.id];
    const daily = s.every === 0;
    const pick = (what: typeof picking) => (edits ? () => setPicking(what) : undefined);
    return (
        <section className="space-y-2">
            <p className="px-3 text-[15px] text-gray-900">{t(`schedules.about.${s.id}`)}</p>
            <div className="rounded-2xl bg-white px-4 py-1">
                {edits ? (
                    <Row label={t(s.on ? "schedules.on" : "schedules.off")}>
                        <Switch
                            on={s.on}
                            onChange={(on) => change({ on })}
                            label={t("schedules.on")}
                        />
                    </Row>
                ) : (
                    !s.on && <Row label={t("schedules.off")} />
                )}
                {to && <Row label={t("schedules.sendsTo")}>{t(to)}</Row>}
                {s.days.length > 0 && <Row label={t("schedules.days")}>{words.days(s)}</Row>}
                {(daily || !s.system) && (
                    <Row
                        label={t(daily ? "schedules.time" : "schedules.from")}
                        onClick={pick("from")}
                    >
                        {s.from}
                    </Row>
                )}
                {!daily && !s.system && (
                    <Row label={t("schedules.until")} onClick={pick("until")}>
                        {s.until}
                    </Row>
                )}
                {!daily && (
                    <Row label={t("schedules.every")} onClick={pick("every")}>
                        {words.step(s.every)}
                    </Row>
                )}
                {s.on && schedule.next && !save.isPending && (
                    <Row label={t("schedules.next")}>
                        {formatDay(schedule.next, locale)} {formatTime(schedule.next, locale)}
                    </Row>
                )}
            </div>
            {!edits && (
                <p className="px-3 text-sm text-gray-700">
                    {t(s.system ? "schedules.systemNote" : "schedules.adminsOnly")}
                </p>
            )}
            {edits && (
                <>
                    <TimeSheet
                        open={picking === "from"}
                        onClose={() => setPicking(undefined)}
                        title={t(daily ? "schedules.time" : "schedules.from")}
                        value={s.from}
                        from={s.earliest}
                        to={daily ? s.latest : s.until}
                        onChange={(from) => from !== s.from && change({ from })}
                    />
                    <TimeSheet
                        open={picking === "until"}
                        onClose={() => setPicking(undefined)}
                        title={t("schedules.until")}
                        value={s.until}
                        from={s.from}
                        to={s.latest}
                        onChange={(until) => until !== s.until && change({ until })}
                    />
                    <Sheet
                        open={picking === "every"}
                        onClose={() => setPicking(undefined)}
                        title={t("schedules.every")}
                    >
                        <ChoiceList
                            choices={EVERY.map((m) => ({
                                value: String(m),
                                label: words.step(m),
                            }))}
                            value={String(s.every)}
                            onChange={(m) => {
                                change({ every: Number(m) });
                                setPicking(undefined);
                            }}
                        />
                    </Sheet>
                </>
            )}
        </section>
    );
}

/** A label and its value on one line; with `onClick`, one to change. */
function Row({
    label,
    children,
    onClick,
}: {
    label: string;
    children?: ReactNode;
    onClick?: () => void;
}) {
    const inner = (
        <>
            <span className="shrink-0 text-gray-900">{label}</span>
            <span className="flex min-w-0 items-center gap-1.5 text-right font-medium text-gray-900 tabular-nums">
                {children}
                {onClick && (
                    <ChevronRight
                        size={ICON}
                        strokeWidth={2.5}
                        className="shrink-0 text-brand/90"
                    />
                )}
            </span>
        </>
    );
    const className =
        "flex min-h-14 w-full items-center justify-between gap-4 border-b-2 border-slate-100 text-left text-[17px] last:border-b-0";
    return onClick ? (
        <button onClick={onClick} className={`${className} active:bg-gray-50`}>
            {inner}
        </button>
    ) : (
        <div className={className}>{inner}</div>
    );
}

function Runs({ schedule, runs }: { schedule: Schedule; runs: ScheduleRun[] }) {
    const t = useT();
    const locale = useLocale();
    const words = useScheduleWords();
    return (
        <section className="space-y-2">
            <SectionLabel>{t("schedules.runs")}</SectionLabel>
            <ListCard>
                {runs.length === 0 && (
                    <p className="py-4 text-[17px] text-gray-700">{t("schedules.noRuns")}</p>
                )}
                {runs.map((r) => {
                    const did = words.did(schedule, r);
                    return (
                        <div
                            key={r.id}
                            className="flex gap-3 border-b-2 border-slate-100 py-3 last:border-b-0"
                        >
                            <span className="flex h-6 items-center">
                                <StateMark state={r.state} label={did} />
                            </span>
                            <div className="min-w-0 flex-1">
                                <p className="text-base text-gray-900">
                                    {r.names.length > 0
                                        ? t("schedules.sentAbout").replace(
                                              "{names}",
                                              r.names.join(", "),
                                          )
                                        : did}
                                </p>
                                <p className="text-sm text-gray-700 tabular-nums">
                                    {formatDateTime(r.at, locale)}
                                    {r.ms !== undefined && ` · ${seconds(r.ms)}`}
                                </p>
                            </div>
                        </div>
                    );
                })}
            </ListCard>
            {runs[0]?.state === "failed" && !schedule.system && (
                <p className="px-3 text-sm text-gray-700">{t("schedules.failedHelp")}</p>
            )}
        </section>
    );
}

/** `1.7 s`, never 0. */
const seconds = (ms: number) => `${Math.max(0.1, ms / 1000).toFixed(1)} s`;
