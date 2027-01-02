import { formatCalendarDay, formatCount, formatMoney, formatTime } from "@tea-pos/format";
import type { Locale, MessageKey } from "@tea-pos/i18n";

type T = (key: MessageKey) => string;
type Data = Record<string, unknown> | undefined;

const num = (v: unknown) => (typeof v === "number" ? v : 0);
const str = (v: unknown) => (typeof v === "string" ? v : "");
const clock = (h: number) => `${String(h % 24).padStart(2, "0")}:00`;

/** `17–23 Nov`, or `28 Oct–3 Nov` across a month. */
export function period(start: string, end: string, locale: Locale): string {
    if (!start || !end) return "";
    const same = start.slice(0, 7) === end.slice(0, 7);
    return `${formatCalendarDay(start, locale, same ? "day" : "dayMonth")}–${formatCalendarDay(end, locale, "dayMonth")}`;
}

/** `1 person`, `5 people`. */
export const peopleCount = (n: number, t: T) =>
    n === 1 ? t("chat.onePerson") : t("chat.people").replace("{n}", formatCount(n));

// What a fix to a day changed (task 106).
const FIX_KIND: Record<string, MessageKey> = {
    opening: "chat.evFixOpening",
    counted: "chat.evFixCounted",
    expense_added: "chat.evFixExpenseAdded",
    expense_changed: "chat.evFixExpenseChanged",
    expense_removed: "chat.evFixExpenseRemoved",
    order_changed: "chat.evFixOrderChanged",
    order_deleted: "chat.evFixOrderDeleted",
};

// Supply's words (task 151): one of them, and more.
const UNIT: Record<string, [MessageKey, MessageKey]> = {
    pack: ["chat.unitPack", "chat.unitPacks"],
    bottle: ["chat.unitBottle", "chat.unitBottles"],
    box: ["chat.unitBox", "chat.unitBoxes"],
    sack: ["chat.unitSack", "chat.unitSacks"],
};
const HOLIDAY: Record<string, MessageKey> = {
    ramadan: "chat.holidayRamadan",
    eid_al_fitr: "chat.holidayFitr",
    eid_al_adha: "chat.holidayAdha",
    christmas: "chat.holidayChristmas",
};
const rows = (v: unknown) => (Array.isArray(v) ? (v as Record<string, unknown>[]) : []);

/** `Sugar: about 15 packs left, 3 days.`, a line per item. */
function supplyLow(d: Data, t: T, locale: Locale): string {
    const amount = (n: number, unit: string) => {
        const word = UNIT[unit]?.[n === 1 ? 0 : 1];
        return `${formatCount(n)} ${word ? t(word) : unit === "gram" ? "g" : unit}`;
    };
    const days = (n: number) =>
        n === 0
            ? t("chat.evLessDay")
            : n === 1
              ? t("chat.evOneDay")
              : t("chat.evDays").replace("{n}", String(n));
    const holiday = d?.holiday as { name?: string; date?: string } | undefined;
    const name = HOLIDAY[holiday?.name ?? ""];
    return rows(d?.items)
        .map((i) => {
            const parts: string[] = [];
            if (typeof i.left === "number")
                parts.push(
                    i.left <= 0 && !i.open
                        ? t("chat.evSupplyOut")
                        : `${[
                              i.left <= 0
                                  ? t("chat.evSupplyLast1").replace("{one}", amount(1, str(i.unit)))
                                  : t("chat.evSupplyLeft").replace(
                                        "{left}",
                                        amount(i.left, str(i.unit)),
                                    ),
                              typeof i.days === "number" ? days(i.days) : "",
                          ]
                              .filter(Boolean)
                              .join(", ")}.`,
                );
            if (i.holiday && name && holiday?.date)
                parts.push(
                    t("chat.evSupplyHoliday")
                        .replace("{holiday}", t(name))
                        .replace("{day}", formatCalendarDay(holiday.date, locale, "short")),
                );
            if (num(i.market) > 0)
                parts.push(t("chat.evSupplyMarket").replace("{n}", formatCount(num(i.market))));
            if (num(i.last) > 0)
                parts.push(t("chat.evSupplyLast").replace("{n}", formatCount(num(i.last))));
            return `${str(i.name)}: ${parts.join(" ")}`;
        })
        .join("\n");
}

/**
 * The app's own message in the reader's language (Step 74; Go's twin is chatevent/text.go,
 * for the push). An event this build does not know shows its body, Go's English.
 */
export function eventText(
    m: { event?: string; data?: Data; body: string },
    t: T,
    locale: Locale,
): string {
    const d = m.data;
    const fill = (key: MessageKey, vars: Record<string, string>) =>
        Object.entries(vars).reduce((s, [k, v]) => s.replace(`{${k}}`, v), t(key));
    switch (m.event) {
        case "day_summary": {
            const cups = num(d?.cups);
            if (!d?.date) return m.body;
            const parts = [
                fill("chat.evDay", {
                    day: formatCalendarDay(str(d.date), locale, "short"),
                    cups: formatCount(cups),
                    sales: formatMoney(num(d?.sales)),
                }),
            ];
            if (typeof d?.prevCups === "number") {
                const diff = cups - d.prevCups;
                const n =
                    diff > 0 ? `+${formatCount(diff)}` : diff < 0 ? `−${formatCount(-diff)}` : "±0";
                parts.push(fill("chat.evDayPrev", { n }));
            }
            const avg = num(d?.avgCups);
            if (avg > 0) {
                const pct = Math.round(((cups - avg) / avg) * 100);
                parts.push(
                    pct > 0
                        ? fill("chat.evDayAbove", { n: formatCount(pct) })
                        : pct < 0
                          ? fill("chat.evDayBelow", { n: formatCount(-pct) })
                          : t("chat.evDayAvg"),
                );
            }
            return parts.join(" · ");
        }
        // Today's weather card and the lines in its thread (task 081).
        case "weather_day":
            // The day it is for, simply (task 082); its rain is on the card.
            if (!d?.date) return m.body;
            return fill("chat.evWeatherDay", {
                day: formatCalendarDay(str(d.date), locale, "short"),
            });
        case "weather_line": {
            const from = clock(num(d?.from));
            const to = clock(num(d?.to));
            switch (d?.kind) {
                case "coming": {
                    const n = num(d?.to) - num(d?.from);
                    return fill("chat.evLineComing", {
                        from,
                        long:
                            n <= 1
                                ? t("chat.evAboutHour")
                                : t("chat.evAboutHours").replace("{n}", String(n)),
                        n: formatCount(num(d?.chance)),
                    });
                }
                case "until":
                    return d?.raining
                        ? fill("chat.evLineUntilNow", { to })
                        : fill("chat.evLineUntil", { from, to });
                case "stopping":
                    return fill("chat.evLineStopping", { to });
                case "off":
                    return t("chat.evLineOff");
            }
            return m.body;
        }
        case "rain_started":
            // With its hours (task 078): when it starts, ends and peaks.
            if (typeof d?.from === "number")
                return fill("chat.evRainFrom", {
                    from: clock(d.from),
                    to: clock(num(d.to)),
                    peak: clock(num(d.peak)),
                    n: formatCount(num(d.peakChance)),
                });
            return fill("chat.evRainStarted", { n: formatCount(num(d?.chance)) });
        case "rain_stopped":
            if (Array.isArray(d?.hours))
                return fill("chat.evRainNone", { n: formatCount(num(d?.chance)) });
            return fill("chat.evRainStopped", { n: formatCount(num(d?.chance)) });
        case "payout_paid": {
            const vars = {
                period: period(str(d?.start), str(d?.end), locale),
                total: formatMoney(num(d?.total)),
                payer: str(d?.payer),
                name: str(d?.name),
            };
            return fill(d?.vip ? "chat.evPayoutVip" : "chat.evPayoutMine", vars);
        }
        case "payout_changed":
            return fill("chat.evPayoutChanged", {
                period: period(str(d?.start), str(d?.end), locale),
                before: formatMoney(num(d?.before)),
                total: formatMoney(num(d?.total)),
                payer: str(d?.payer),
                name: str(d?.name),
            });
        case "pay_total":
            return fill("chat.evPayTotal", {
                period: period(str(d?.start), str(d?.end), locale),
                total: formatMoney(num(d?.total)),
                who: peopleCount(num(d?.people), t),
            });
        case "pay_all_paid":
            return fill("chat.evPayAllPaid", {
                period: period(str(d?.start), str(d?.end), locale),
                total: formatMoney(num(d?.total)),
            });
        case "release":
            return fill("chat.evRelease", { version: str(d?.version) });
        case "day_fixed": {
            const key = FIX_KIND[str(d?.kind)];
            if (!key) return m.body;
            const what = fill(key, {
                before: formatMoney(num(d?.before)),
                after: formatMoney(num(d?.after)),
                type: str(d?.type),
                at: d?.at ? formatTime(str(d.at), locale) : "",
            });
            return [
                fill("chat.evFixed", {
                    by: str(d?.by),
                    day: formatCalendarDay(str(d?.date), locale, "short"),
                    what,
                }),
                str(d?.note),
            ]
                .filter(Boolean)
                .join(" · ");
        }
        case "supply_low":
            return supplyLow(d, t, locale);
        case "supply_check":
            return t(d?.again ? "chat.evSupplyCheckAgain" : "chat.evSupplyCheck");
        case "balance_check":
            return t("chat.evBalanceCheck");
        case "push_reminder":
            return t("chat.evPushReminder");
        case "dev_join":
            return t("chat.evDevJoin");
        case "dev_backup":
            return t(
                d?.step === "never"
                    ? "chat.evDevBackupNever"
                    : d?.step === "late"
                      ? "chat.evDevBackupLate"
                      : "chat.evDevBackupFailed",
            );
        case "dev_day_open":
            return t("chat.evDevDayOpen");
        case "dev_totals_off":
            return t("chat.evDevTotalsOff");
        case "dev_supabase":
            return t("chat.evDevSupabase");
    }
    return m.body || m.event || "";
}

const bytes = (n: number) =>
    n >= 1e9 ? `${(n / 1e9).toFixed(1)} GB` : `${Math.round(n / 1e6)} MB`;

/**
 * A Developer card's lines under its title (task 123), label and value; undefined for any
 * other message.
 */
export function devRows(
    m: { event?: string; data?: Data },
    t: T,
    locale: Locale,
): [string, string][] | undefined {
    const d = m.data;
    const oc = (orders: unknown, cups: unknown) =>
        t("chat.devOrdersCups")
            .replace("{orders}", formatCount(num(orders)))
            .replace("{cups}", formatCount(num(cups)));
    switch (m.event) {
        case "dev_join":
            return [
                [t("chat.devName"), str(d?.name)],
                [t("chat.devEmail"), str(d?.email)],
            ];
        case "dev_backup": {
            const rows: [string, string][] = [];
            if (!["never", "late"].includes(str(d?.step)))
                rows.push([t("chat.devStep"), str(d?.step)]);
            if (d?.lastOk)
                rows.push([t("chat.devLastOk"), formatCalendarDay(str(d.lastOk), locale, "short")]);
            return rows;
        }
        // The day's own card under it shows its store, date and who opened it.
        case "dev_day_open":
            return [];
        case "dev_totals_off":
            return [
                [t("chat.devSaved"), oc(d?.savedOrders, d?.savedCups)],
                [t("chat.devFound"), oc(d?.orders, d?.cups)],
            ];
        case "dev_supabase":
            return [
                [t("chat.devDatabase"), bytes(num(d?.db))],
                [t("chat.devFiles"), bytes(num(d?.files))],
            ];
    }
    return undefined;
}

/** Today's weather card's rain, under its title: when, and how likely (task 082). */
export function weatherSummary(d: Data, t: T): string {
    if (typeof d?.from !== "number") return t("chat.evWeatherNone");
    return t("chat.evWeatherRain")
        .replace("{from}", clock(d.from))
        .replace("{to}", clock(num(d.to)))
        .replace("{n}", formatCount(num(d.peakChance)));
}

/** A day that is over (task 083): the hours it rained, or none; nothing for a card from before it. */
export function weatherRecap(d: Data, t: T): { text: string; rained: boolean } | undefined {
    if (!Array.isArray(d?.rained)) return undefined;
    const rained = d.rained as [number, number][];
    if (!rained.length) return { text: t("chat.noRainToday"), rained: false };
    return {
        text: t("chat.rainedAt").replace(
            "{hours}",
            rained.map(([a, b]) => `${clock(a)}–${clock(b)}`).join(", "),
        ),
        rained: true,
    };
}
