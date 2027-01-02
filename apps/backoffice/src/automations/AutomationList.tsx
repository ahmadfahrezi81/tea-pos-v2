import { formatRelative } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useSlug } from "@tea-pos/shell/tenant";
import { ICON } from "@tea-pos/ui/icon";
import { ListCard, ListRow, ListRowSkeleton } from "@tea-pos/ui/ListRow";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { useNavigate } from "@tanstack/react-router";
import { ChevronRight, Zap } from "lucide-react";
import type { ReactNode } from "react";

import { useSchedules, useScheduleWords, type Schedule, type Trigger } from "./data";
import { StateMark } from "./StateMark";

/** Everything the app does by itself: messages at a time, messages something starts, its own work. */
export function AutomationList() {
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
            <Group title={t("automations.messages")}>
                {data.schedules
                    .filter((s) => !s.system)
                    .map((s) => (
                        <ScheduleRow key={s.id} schedule={s} />
                    ))}
            </Group>
            <Group title={t("automations.happens")}>
                {data.triggers.map((g) => (
                    <TriggerRow key={g.id} trigger={g} />
                ))}
            </Group>
            <div className="space-y-2">
                <Group title={t("automations.system")}>
                    {data.schedules
                        .filter((s) => s.system)
                        .map((s) => (
                            <ScheduleRow key={s.id} schedule={s} />
                        ))}
                </Group>
                <p className="px-3 text-sm text-gray-700">{t("automations.systemNote")}</p>
            </div>
        </div>
    );
}

function Group({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section className="space-y-2">
            <SectionLabel>{title}</SectionLabel>
            <ListCard>{children}</ListCard>
        </section>
    );
}

function ScheduleRow({ schedule: s }: { schedule: Schedule }) {
    const t = useT();
    const locale = useLocale();
    const words = useScheduleWords();
    const did = !s.on
        ? t("automations.off")
        : s.last
          ? words.did(s, s.last)
          : t("automations.noRuns");
    return (
        <AutomationRow
            id={s.id}
            mark={<StateMark state={s.on ? s.last?.state : undefined} label={did} />}
            title={words.name(s)}
            subtitle={s.on && s.last ? `${formatRelative(s.last.at, locale)} · ${did}` : did}
            side={words.when(s)}
        />
    );
}

function TriggerRow({ trigger: g }: { trigger: Trigger }) {
    const t = useT();
    const locale = useLocale();
    return (
        <AutomationRow
            id={g.id}
            mark={<Zap size={20} className="fill-amber-400 text-amber-500" aria-hidden />}
            title={t(`automations.trigger.${g.id}.name`)}
            subtitle={g.last ? formatRelative(g.last, locale) : t("automations.notSent")}
            side={t(`automations.trigger.${g.id}.short`)}
        />
    );
}

function AutomationRow({
    id,
    mark,
    title,
    subtitle,
    side,
}: {
    id: string;
    mark: ReactNode;
    title: string;
    subtitle: string;
    side: string;
}) {
    const slug = useSlug();
    const navigate = useNavigate();
    return (
        <ListRow
            top
            leading={<span className="flex h-[25.5px] items-center">{mark}</span>}
            title={title}
            subtitle={subtitle}
            trailing={
                <span className="flex h-[25.5px] shrink-0 items-center gap-1.5 text-sm text-gray-700 tabular-nums">
                    {side}
                    <ChevronRight size={ICON} strokeWidth={2.5} className="text-brand/90" />
                </span>
            }
            onClick={() => void navigate({ to: `/${slug}/settings/automations/${id}` })}
        />
    );
}
