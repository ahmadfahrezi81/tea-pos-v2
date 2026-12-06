import { loadArea, type Area, type MessageKey } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { useState } from "react";

import { HeaderTitle } from "../frame/HeaderActions";
import { useSlug } from "../session/tenant";

/**
 * One Help page: its title, the area its words live in, and its topics, each a heading
 * (`<prefix>.help<Topic>`) and points (`…Body`, one a line).
 */
export type HelpPage = {
    id: string;
    group: MessageKey;
    title: MessageKey;
    area: Area;
    prefix: string;
    topics: string[];
};

/** The words of every page, for the Help centre's search. */
export const loadHelp = (pages: HelpPage[]) =>
    Promise.all([...new Set(pages.map((p) => p.area))].map(loadArea));

const topicKey = (p: HelpPage, topic: string) => `${p.prefix}.help${topic}` as MessageKey;
const bodyKey = (p: HelpPage, topic: string) => `${p.prefix}.help${topic}Body` as MessageKey;

const topicPath = (slug: string, p: HelpPage, topic: string) =>
    `/${slug}/help/${p.id}/${topic.toLowerCase()}`;

/**
 * The Help centre (More → Help): a search, then every topic under its area; while searching,
 * the topics whose heading or points match.
 */
export function HelpCentre({ pages }: { pages: HelpPage[] }) {
    const t = useT();
    const locale = useLocale();
    const [q, setQ] = useState("");
    const needle = q.trim().toLocaleLowerCase(locale);
    const matches = (p: HelpPage, x: string) =>
        `${t(topicKey(p, x))} ${t(bodyKey(p, x))}`.toLocaleLowerCase(locale).includes(needle);
    const shown = pages
        .map((p) => ({ p, topics: needle ? p.topics.filter((x) => matches(p, x)) : p.topics }))
        .filter((g) => g.topics.length > 0);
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
            {shown.map(({ p, topics }) => (
                <section key={p.id} className="space-y-1.5">
                    <SectionLabel>{`${t(p.group)} · ${topics.length}`}</SectionLabel>
                    <TopicList page={p} topics={topics} />
                </section>
            ))}
        </div>
    );
}

/** One area's topics as rows, each opening its own page. */
function TopicList({ page, topics }: { page: HelpPage; topics: string[] }) {
    const t = useT();
    const slug = useSlug();
    return (
        <div className="divide-y divide-slate-100 rounded-2xl bg-white px-4">
            {topics.map((x) => (
                <Link
                    key={x}
                    to={topicPath(slug, page, x)}
                    className="flex items-center gap-3 py-3.5 active:opacity-70"
                >
                    <span className="min-w-0 flex-1 text-[16px] text-gray-900">
                        {t(topicKey(page, x))}
                    </span>
                    <ChevronRight size={18} className="shrink-0 text-gray-600" />
                </Link>
            ))}
        </div>
    );
}

/** One topic: its heading as the title, its points. */
export function HelpTopicScreen({ page, topic }: { page: HelpPage | undefined; topic: string }) {
    const t = useT();
    const x = page?.topics.find((y) => y.toLowerCase() === topic);
    if (!page || !x) return <EmptyState title={t("help.notFound")} />;
    return (
        <>
            <HeaderTitle>{t(topicKey(page, x))}</HeaderTitle>
            <div className="rounded-2xl bg-white px-4 py-4">
                <ul className="space-y-2">
                    {t(bodyKey(page, x))
                        .split("\n")
                        .map((line) => (
                            <Line key={line} text={line} />
                        ))}
                </ul>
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
