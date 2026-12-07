import type { HelpGroup, HelpTopic } from "@tea-pos/i18n/help";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { Callout } from "@tea-pos/ui/Callout";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { useState } from "react";

import { HeaderTitle } from "../frame/HeaderActions";
import { useSlug } from "../session/tenant";

/**
 * The Help centre (More → Help): a search, then every topic under its group; while searching,
 * the topics whose heading, points or "If…" line match.
 */
export function HelpCentre({ groups }: { groups: HelpGroup[] }) {
    const t = useT();
    const locale = useLocale();
    const [q, setQ] = useState("");
    const needle = q.trim().toLocaleLowerCase(locale);
    // Built once per file, not per key typed.
    const text = new Map(
        groups
            .flatMap((g) => g.topics)
            .map((x) => [
                x,
                [x.title, ...x.points, x.if ?? ""].join(" ").toLocaleLowerCase(locale),
            ]),
    );
    const matches = (x: HelpTopic) => !!text.get(x)?.includes(needle);
    const shown = groups
        .map((g) => ({ g, topics: needle ? g.topics.filter(matches) : g.topics }))
        .filter((s) => s.topics.length > 0);
    return (
        <div className="space-y-5">
            <SearchBox
                value={q}
                onChange={setQ}
                placeholder={t("help.search")}
                clearLabel={t("common.close")}
            />
            {shown.length === 0 && (
                <EmptyState title={t("common.noMatch")} body={t("common.noMatchBody")} />
            )}
            {shown.map(({ g, topics }) => (
                <section key={g.id} className="space-y-1.5">
                    <SectionLabel>{`${g.title} · ${topics.length}`}</SectionLabel>
                    <TopicList group={g} topics={topics} />
                </section>
            ))}
        </div>
    );
}

/** One group's topics as rows, each opening its own page. */
function TopicList({ group, topics }: { group: HelpGroup; topics: HelpTopic[] }) {
    const slug = useSlug();
    return (
        <div className="divide-y divide-slate-100 rounded-2xl bg-white px-4">
            {topics.map((x) => (
                <Link
                    key={x.id}
                    to="/$tenant/help/$page/$topic"
                    params={{ tenant: slug, page: group.id, topic: x.id }}
                    className="flex items-center gap-3 py-3.5 active:opacity-70"
                >
                    <span className="min-w-0 flex-1 text-[16px] text-gray-900">{x.title}</span>
                    <ChevronRight size={18} className="shrink-0 text-gray-600" />
                </Link>
            ))}
        </div>
    );
}

/** One topic: its heading as the title, its points, then its "If…" line. */
export function HelpTopicScreen({ topic }: { topic: HelpTopic | undefined }) {
    const t = useT();
    if (!topic) return <EmptyState title={t("help.notFound")} />;
    return (
        <>
            <HeaderTitle>{topic.title}</HeaderTitle>
            <div className="space-y-3 rounded-2xl bg-white px-4 py-4">
                <ul className="space-y-2">
                    {topic.points.map((line) => (
                        <Line key={line} text={line} />
                    ))}
                </ul>
                {topic.if && <Callout>{topic.if}</Callout>}
            </div>
        </>
    );
}

/** One point; a `Label: text` line shows its label in bold. */
function Line({ text }: { text: string }) {
    const at = text.indexOf(": ");
    return (
        <li className="flex gap-2 text-sm text-gray-900">
            <span className="text-gray-900">•</span>
            <span>
                {at > 0 && at < 20 ? (
                    <>
                        <span className="font-semibold">{text.slice(0, at)}:</span>
                        {text.slice(at + 1)}
                    </>
                ) : (
                    text
                )}
            </span>
        </li>
    );
}
