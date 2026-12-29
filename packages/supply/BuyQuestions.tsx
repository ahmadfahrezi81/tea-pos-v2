import { formatDate, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useState } from "react";

import { AskSheet } from "./AskSheet";
import { MissingQuestion, YesNo } from "./fields";
import { useBuy, usePreviewBuy, type SupplyBought, type SupplyBuy } from "./supply";
import { useAmount } from "./words";

/** Saves a purchase; what looks odd is asked in a sheet first. */
export function useAskedBuy(onDone: () => void) {
    const preview = usePreviewBuy();
    const save = useBuy();
    const [asking, setAsking] = useState<{ body: SupplyBuy; seen: SupplyBought }>();
    const put = (body: SupplyBuy) => save.mutateAsync(body).then(onDone);
    const submit = async (body: SupplyBuy) => {
        const seen = await preview.mutateAsync(body);
        if (!seen.cost?.missing && !seen.lines.some((l) => l.same || l.ask || l.counted))
            return put(body);
        setAsking({ body, seen });
        return false;
    };
    const questions = asking && (
        <BuyQuestions
            seen={asking.seen}
            body={asking.body}
            onClose={() => setAsking(undefined)}
            onSave={put}
        />
    );
    return [submit, questions] as const;
}

/** Lines last counted the same day are asked about together, once. */
function countGroups(lines: SupplyBought["lines"]) {
    const groups: {
        key: string;
        countedOn: string;
        counted: boolean;
        names: string[];
        lines: number[];
    }[] = [];
    lines.forEach((l, n) => {
        if (!(l.ask || l.counted) || !l.countedOn) return;
        const key = `${l.countedOn}:${!!l.counted}`;
        let g = groups.find((x) => x.key === key);
        if (!g) {
            g = { key, countedOn: l.countedOn, counted: !!l.counted, names: [], lines: [] };
            groups.push(g);
        }
        g.names.push(l.name);
        g.lines.push(n);
    });
    return groups;
}

/** The same purchase twice, one the last count may have seen, money already missing: asked, never refused. */
function BuyQuestions({
    seen,
    body,
    onClose,
    onSave,
}: {
    seen: SupplyBought;
    body: SupplyBuy;
    onClose: () => void;
    onSave: (body: SupplyBuy) => Promise<unknown>;
}) {
    const t = useT();
    const locale = useLocale();
    const amount = useAmount();
    const [counted, setCounted] = useState<Record<string, boolean>>({});
    const [wasIt, setWasIt] = useState(false);
    const missing = seen.cost?.missing;
    const groups = countGroups(seen.lines);
    return (
        <AskSheet
            open
            onClose={onClose}
            onSave={() =>
                onSave({
                    ...body,
                    lines: body.lines.map((l, n) => {
                        const g = groups.find((x) => x.lines.includes(n));
                        return g ? { ...l, inCount: counted[g.key] ?? g.counted } : l;
                    }),
                    cost: body.cost && {
                        ...body.cost,
                        checkId: wasIt ? missing?.checkId : undefined,
                    },
                })
            }
        >
            {seen.lines.map((l, n) =>
                l.same ? (
                    <p key={`same:${n}`} className="py-3 text-[15px] text-gray-900">
                        {t("supply.askSame")
                            .replace("{item}", l.name)
                            .replace("{amount}", amount(l.amount, l.unit))
                            .replace("{date}", formatDate(body.date ?? localDate(), locale))}
                    </p>
                ) : null,
            )}
            {groups.map((g) => (
                <YesNo
                    key={g.key}
                    question={t("supply.askCount")
                        .replace("{items}", g.names.join(", "))
                        .replace("{date}", formatDate(g.countedOn, locale))}
                    yes={t("supply.wasThere")}
                    no={t("supply.cameAfter")}
                    value={counted[g.key] ?? g.counted}
                    onChange={(v) => setCounted((c) => ({ ...c, [g.key]: v }))}
                />
            ))}
            {missing && <MissingQuestion missing={missing} value={wasIt} onChange={setWasIt} />}
        </AskSheet>
    );
}
