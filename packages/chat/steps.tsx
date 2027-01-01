import type { components } from "@tea-pos/api-client";
import { addDays, formatDate, formatDay, formatMonth } from "@tea-pos/format";
import type { Locale, MessageKey } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { Check } from "lucide-react";
import { useEffect, useState } from "react";

import { AssistantFace } from "./AssistantFace";

export type Step = components["schemas"]["AssistantStep"];

/** After this long, Thinking says it is still at it. */
const SLOW_MS = 10_000;
/** The newest steps; a big question has more than a phone has room for. */
const SHOWN = 8;

/** A tool in words; one this build does not know is only "Looking". */
const TOOLS: Record<string, MessageKey> = {
    sales: "chat.steps.sales",
    day: "chat.steps.day",
    orders: "chat.steps.orders",
    pay: "chat.steps.pay",
    waiting: "chat.steps.waiting",
    finance: "chat.steps.finance",
    supply: "chat.steps.supply",
    tasks: "chat.steps.tasks",
    chats: "chat.steps.chats",
    find: "chat.steps.find",
    help: "chat.steps.help",
    mine: "chat.steps.mine",
    products: "chat.steps.products",
    pay_settings: "chat.steps.paySettings",
    weather: "chat.steps.weather",
    approve: "chat.steps.approve",
    post: "chat.steps.post",
    buy: "chat.steps.buy",
    check: "chat.steps.check",
    cost: "chat.steps.cost",
};

const TIMES: Record<string, MessageKey> = {
    today: "chat.steps.today",
    yesterday: "chat.steps.yesterday",
    tomorrow: "chat.steps.tomorrow",
    this_week: "chat.steps.thisWeek",
    last_week: "chat.steps.lastWeek",
    this_month: "chat.steps.thisMonth",
    last_month: "chat.steps.lastMonth",
    this_pay_period: "chat.steps.thisPayPeriod",
    last_pay_period: "chat.steps.lastPayPeriod",
};

const lastOfMonth = (date: string) => addDays(date, 1).endsWith("-01");

/** `last_month`, `2026-12`, `2026-12-20` or two dates, as people say it; anything else is left out. */
export function whenWords(when: string, t: (key: MessageKey) => string, locale: Locale): string {
    if (TIMES[when]) return t(TIMES[when]);
    if (/^\d{4}-\d{2}$/.test(when)) return formatMonth(when, locale);
    const [from, to = from] = when.split("..").map((d) => d.trim());
    if (![from, to].every((d) => /^\d{4}-\d{2}-\d{2}$/.test(d!) && !isNaN(Date.parse(d!))))
        return "";
    if (from === to) return formatDay(from!, locale);
    // A whole month is its name.
    if (from!.endsWith("-01") && from!.slice(0, 7) === to!.slice(0, 7) && lastOfMonth(to!))
        return formatMonth(from!, locale);
    return `${formatDate(from!, locale)} – ${formatDate(to!, locale)}`;
}

/** The same look-up about the same thing is one line, however many days it took. */
export function together(steps: Step[]): (Step & { times: number })[] {
    const out = new Map<string, Step & { times: number }>();
    for (const s of steps) {
        const key = `${s.tool} ${s.about ?? ""}`;
        const first = out.get(key);
        if (first) first.times++;
        else out.set(key, { ...s, times: 1 });
    }
    return [...out.values()];
}

/** What it does, one line under another as it goes, until the answer takes their place. */
export function Working({ since, steps }: { since: string; steps: Step[] }) {
    const t = useT();
    const locale = useLocale();
    const [slow, setSlow] = useState(false);
    useEffect(() => {
        const left = SLOW_MS - (Date.now() - Date.parse(since));
        const timer = setTimeout(() => setSlow(true), Math.max(0, left));
        return () => clearTimeout(timer);
    }, [since]);
    const line = (s: Step, times = 1) =>
        [
            t(
                TOOLS[s.tool] ??
                    (s.tool.startsWith("change_") ? "chat.steps.change" : "chat.steps.other"),
            ),
            s.about,
            times > 1
                ? t("chat.steps.times").replace("{n}", String(times))
                : s.when && whenWords(s.when, t, locale),
        ]
            .filter(Boolean)
            .join(" · ");
    const now = steps.find((s) => !s.done);
    return (
        <div role="status" className="space-y-1 py-0.5 text-[16px] text-gray-700">
            {together(steps.filter((s) => s.done))
                .slice(-SHOWN)
                .map((s) => (
                    <p
                        key={`${s.tool} ${s.about ?? ""}`}
                        className="flex animate-slide-from-left items-start gap-2"
                    >
                        <Check
                            size={18}
                            strokeWidth={3}
                            className="mt-0.5 shrink-0 animate-check-pop text-green-700"
                        />
                        <span className="min-w-0 wrap-anywhere">{line(s, s.times)}</span>
                    </p>
                ))}
            <p className="flex items-start gap-2">
                <span className="mt-0.5 shrink-0 animate-spin [animation-duration:2.4s]">
                    <AssistantFace size={18} bare />
                </span>
                <span
                    key={now ? line(now) : ""}
                    className="min-w-0 animate-slide-from-left wrap-anywhere"
                >
                    {now ? `${line(now)}…` : t(slow ? "chat.stillWorking" : "chat.thinking")}
                </span>
            </p>
        </div>
    );
}
