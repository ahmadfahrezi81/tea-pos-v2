import { formatRelative } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useSlug } from "@tea-pos/shell/tenant";
import { ICON } from "@tea-pos/ui/icon";
import { ListCard, ListRow, ListRowSkeleton } from "@tea-pos/ui/ListRow";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { useNavigate } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";

import { useSchedules, useScheduleWords, type Schedule } from "./data";
import { StateMark } from "./StateMark";

/** Everything the app does by itself: the messages it sends, then its own work. */
export function ScheduleList() {
    const t = useT();
    const { data, error } = useSchedules();
    if (error && !data) return <LoadFailed error={error} />;
    if (!data)
        return (
            <ListCard>
                {Array.from({ length: 6 }, (_, i) => (
                    <ListRowSkeleton key={i} />
                ))}
            </ListCard>
        );
    return (
        <div className="space-y-5">
            <Group
                title={t("schedules.messages")}
                schedules={data.schedules.filter((s) => !s.system)}
            />
            <div className="space-y-2">
                <Group
                    title={t("schedules.system")}
                    schedules={data.schedules.filter((s) => s.system)}
                />
                <p className="px-3 text-sm text-gray-700">{t("schedules.systemNote")}</p>
            </div>
        </div>
    );
}

function Group({ title, schedules }: { title: string; schedules: Schedule[] }) {
    return (
        <section className="space-y-2">
            <SectionLabel>{title}</SectionLabel>
            <ListCard>
                {schedules.map((s) => (
                    <Row key={s.id} schedule={s} />
                ))}
            </ListCard>
        </section>
    );
}

function Row({ schedule: s }: { schedule: Schedule }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const navigate = useNavigate();
    const words = useScheduleWords();
    const did = !s.on ? t("schedules.off") : s.last ? words.did(s, s.last) : t("schedules.noRuns");
    return (
        <ListRow
            top
            leading={
                <span className="flex h-[25.5px] items-center">
                    <StateMark state={s.on ? s.last?.state : undefined} label={did} />
                </span>
            }
            title={words.name(s)}
            subtitle={s.on && s.last ? `${formatRelative(s.last.at, locale)} · ${did}` : did}
            trailing={
                <span className="flex h-[25.5px] shrink-0 items-center gap-1.5 text-sm text-gray-700 tabular-nums">
                    {words.when(s)}
                    <ChevronRight size={ICON} strokeWidth={2.5} className="text-brand/90" />
                </span>
            }
            onClick={() => void navigate({ to: `/${slug}/settings/schedules/${s.id}` })}
        />
    );
}
