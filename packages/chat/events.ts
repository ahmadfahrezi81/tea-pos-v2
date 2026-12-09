import { formatCalendarDay, formatCount, formatMoney, isoWeek } from "@tea-pos/format";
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

/**
 * The app's own message in the reader's language (Step 74; Go's twin is chatevent/text.go,
 * for the push). An event this build does not know shows its body, Go's English.
 */
export function eventText(
    m: { event?: string; data?: Data; body: string },
    t: T,
    locale: Locale,
): string {
    // System tags the lines that should reach everyone (task 102): shown as a mention, in the reader's language.
    const tag = "@everyone ";
    if (!m.body.startsWith(tag)) return eventLine(m, t, locale);
    return `@${t("chat.everyone")} ${eventLine({ ...m, body: m.body.slice(tag.length) }, t, locale)}`;
}

function eventLine(m: { event?: string; data?: Data; body: string }, t: T, locale: Locale): string {
    const d = m.data;
    const fill = (key: MessageKey, vars: Record<string, string>) =>
        Object.entries(vars).reduce((s, [k, v]) => s.replace(`{${k}}`, v), t(key));
    switch (m.event) {
        case "day_summary": {
            const cups = num(d?.cups);
            const parts = [
                fill("chat.evDay", { cups: formatCount(cups), sales: formatMoney(num(d?.sales)) }),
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
            return `${formatCalendarDay(str(d?.date), locale, "short")} · ${t("chat.week")} ${isoWeek(str(d?.date))}`;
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
        case "pay_total":
            return fill("chat.evPayTotal", {
                period: period(str(d?.start), str(d?.end), locale),
                total: formatMoney(num(d?.total)),
                n: formatCount(num(d?.people)),
            });
        case "pay_all_paid":
            return fill("chat.evPayAllPaid", {
                period: period(str(d?.start), str(d?.end), locale),
                total: formatMoney(num(d?.total)),
            });
        case "release":
            return fill("chat.evRelease", { version: str(d?.version) });
    }
    return m.body || m.event || "";
}

/** Today's weather card's rain, under its title: when, and how likely (task 082). */
export function weatherSummary(d: Data, t: T): string {
    if (typeof d?.from !== "number") return t("chat.evWeatherNone");
    return t("chat.evWeatherRain")
        .replace("{from}", clock(d.from))
        .replace("{to}", clock(num(d.to)))
        .replace("{n}", formatCount(num(d.peakChance)));
}

/** A weather day that is over (task 083): the hours it rained, or none. */
export function weatherRecap(d: Data, t: T): string {
    // A card from before task 083 did not keep its rain.
    if (!Array.isArray(d?.rained)) return t("chat.weatherOver");
    const rained = d.rained as [number, number][];
    if (!rained.length) return t("chat.noRainToday");
    return t("chat.rainedAt").replace(
        "{hours}",
        rained.map(([a, b]) => `${clock(a)}–${clock(b)}`).join(", "),
    );
}
