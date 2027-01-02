import { $api, api, type components } from "@tea-pos/api-client";
import { STALE } from "@tea-pos/api-client/query";
import { formatCalendarDay } from "@tea-pos/format";
import type { MessageKey } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useSlug } from "@tea-pos/shell/tenant";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { useQueryClient } from "@tanstack/react-query";

type Schemas = components["schemas"];
export type Schedule = Schemas["Schedule"];
export type ScheduleRun = Schemas["ScheduleRun"];
export type ScheduleChange = Schemas["ScheduleChange"];

const LIST = "/tenants/{tenant}/schedules";
const ONE = "/tenants/{tenant}/schedules/{id}";

const listInit = (tenant: string) => ({ params: { path: { tenant } } });
const oneInit = (tenant: string, id: string) => ({ params: { path: { tenant, id } } });

export function useSchedules() {
    const tenant = useSlug();
    return $api.useQuery("get", LIST, listInit(tenant), { staleTime: STALE.HOT });
}

export function useSchedule(id: string) {
    const tenant = useSlug();
    return $api.useQuery("get", ONE, oneInit(tenant, id), { staleTime: STALE.HOT });
}

export function useSaveSchedule(id: string) {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useApiMutation(
        async (body: ScheduleChange, headers) => {
            const { data } = await api.PUT(ONE, { ...oneInit(tenant, id), body, headers });
            return data!;
        },
        {
            onSuccess: (data) => {
                queryClient.setQueryData(
                    $api.queryOptions("get", ONE, oneInit(tenant, id)).queryKey,
                    data,
                );
                void queryClient.invalidateQueries({
                    queryKey: $api.queryOptions("get", LIST, listInit(tenant)).queryKey,
                });
            },
        },
    );
}

/** Who reads each one; none: nobody, it is the app's own work. */
export const TO: Record<Schedule["id"], MessageKey | undefined> = {
    day_summary: "schedules.to.stores",
    pay_total: "schedules.to.vip",
    supply_warning: "schedules.to.vip",
    supply_low: "schedules.to.vip",
    supply_reminder: "schedules.to.vip",
    weather: "schedules.to.stores",
    developer: "schedules.to.inbox",
    release: "schedules.to.general",
    cleanup: undefined,
    backup: undefined,
};

/** A schedule's and its runs' words. */
export function useScheduleWords() {
    const t = useT();
    const locale = useLocale();
    const fill = (key: MessageKey, n: number) => t(key).replace("{n}", String(n));
    /** `Mon, Tue`; 3 January 2027 is a Sunday. */
    const days = (s: Schedule) =>
        s.days.map((d) => formatCalendarDay(`2027-01-0${3 + d}`, locale, "weekday")).join(", ");
    return {
        days,
        name: (s: Schedule) => t(`schedules.name.${s.id}`),
        /** As the list says it: `23:30`, `Mon, Tue 08:00`, `every 2 hours`. */
        when: (s: Schedule) =>
            s.every === 0
                ? `${days(s)} ${s.from}`.trim()
                : s.every === 60
                  ? t("schedules.everyHour")
                  : s.every % 60 === 0
                    ? fill("schedules.everyHours", s.every / 60)
                    : fill("schedules.everyMinutes", s.every),
        /** How long between two: `2 hours`. */
        step: (minutes: number) =>
            minutes === 60
                ? t("schedules.hour")
                : minutes % 60 === 0
                  ? fill("schedules.hours", minutes / 60)
                  : fill("schedules.minutes", minutes),
        /** What a run did, short: `2 sent`. */
        did: (s: Schedule, r: ScheduleRun) =>
            r.state !== "ok"
                ? t(`schedules.${r.state}`)
                : s.system
                  ? t("schedules.ran")
                  : r.sent === 0
                    ? t("schedules.nothing")
                    : r.sent === 1
                      ? t("schedules.sentOne")
                      : fill("schedules.sent", r.sent),
    };
}
