import { loadArea, type Area, type MessageKey } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { DetailList } from "@tea-pos/ui/DetailList";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { BookOpen } from "lucide-react";
import { useState } from "react";

import { HeaderTitle } from "../frame/HeaderActions";
import { rowIcon, SettingsGroup, SettingsRow } from "../frame/Settings";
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

/** The Help centre (More → Help): a search, then each page under its area. */
export function HelpCentre({ pages }: { pages: HelpPage[] }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const [q, setQ] = useState("");
    const needle = q.trim().toLocaleLowerCase(locale);
    const words = (p: HelpPage) =>
        [t(p.title), ...p.topics.flatMap((x) => [t(topicKey(p, x)), t(bodyKey(p, x))])]
            .join(" ")
            .toLocaleLowerCase(locale);
    const shown = needle ? pages.filter((p) => words(p).includes(needle)) : pages;
    const groups = [...new Set(shown.map((p) => p.group))];
    return (
        <div className="space-y-4">
            <SearchBox
                value={q}
                onChange={setQ}
                placeholder={t("help.search")}
                clearLabel={t("common.close")}
            />
            {shown.length === 0 && (
                <EmptyState title={t("common.noMatch")} body={t("common.noMatchBody")} />
            )}
            {groups.map((g) => (
                <SettingsGroup key={g} title={t(g)}>
                    {shown
                        .filter((p) => p.group === g)
                        .map((p) => (
                            <SettingsRow
                                key={p.id}
                                to={`/${slug}/help/${p.id}`}
                                icon={<BookOpen {...rowIcon} />}
                                label={t(p.title)}
                            />
                        ))}
                </SettingsGroup>
            ))}
        </div>
    );
}

/** One Help page: its topics, each a heading and its points. */
export function HelpPageScreen({ page }: { page: HelpPage | undefined }) {
    const t = useT();
    if (!page) return <EmptyState title={t("help.notFound")} />;
    return (
        <>
            <HeaderTitle>{t(page.title)}</HeaderTitle>
            <HelpTopics area={page.prefix} topics={page.topics} />
        </>
    );
}

/** A page's topics, each a heading (`<area>.help<Topic>`) and points (`…Body`, one a line). */
export function HelpTopics({ area, topics }: { area: string; topics: string[] }) {
    const t = useT();
    return (
        <DetailList>
            {topics.map((topic) => (
                <div
                    key={topic}
                    className="py-4 border-b border-gray-100 last:border-none space-y-2"
                >
                    <p className="text-base font-semibold text-gray-900">
                        {t(`${area}.help${topic}` as MessageKey)}
                    </p>
                    <ul className="space-y-1">
                        {t(`${area}.help${topic}Body` as MessageKey)
                            .split("\n")
                            .map((line) => (
                                <Line key={line} text={line} />
                            ))}
                    </ul>
                </div>
            ))}
        </DetailList>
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
