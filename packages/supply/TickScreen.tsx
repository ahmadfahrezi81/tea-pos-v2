import { useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { TickMark } from "@tea-pos/ui/TickMark";
import { useRouter } from "@tanstack/react-router";
import { useState, type ReactNode } from "react";

import { Card } from "./fields";

export type TickOption = { id: string; label: string; leading: ReactNode };

type TickListProps = {
    options: TickOption[];
    ids: string[];
    onChange: (change: (was: string[]) => string[]) => void;
    /** Over the ticked ones, with how many. */
    title: string;
    /** The search box's words. */
    search: string;
    /** A row on top that ticks all of these. */
    all?: { label: string; ids: string[] };
};

/** Many to tick, with a search: what was ticked on opening on top, so nothing jumps while ticking. */
export function TickList({ options, ids, onChange, title, search, all }: TickListProps) {
    const t = useT();
    const [first] = useState(ids);
    const [typed, setTyped] = useState("");
    const q = typed.trim().toLowerCase();
    const sorted = options.toSorted((a, b) => a.label.localeCompare(b.label));
    const found = sorted.filter((o) => o.label.toLowerCase().includes(q));
    const top = sorted.filter((o) => first.includes(o.id));
    const rest = sorted.filter((o) => !first.includes(o.id));
    const allOn = !!all && all.ids.every((id) => ids.includes(id));
    const rows = (list: TickOption[]) => (
        <Card>
            {list.map((o) => (
                <TickRow
                    key={o.id}
                    label={o.label}
                    leading={o.leading}
                    on={ids.includes(o.id)}
                    onChange={(on) =>
                        onChange((was) => (on ? [...was, o.id] : was.filter((id) => id !== o.id)))
                    }
                />
            ))}
        </Card>
    );
    return (
        <>
            <SearchBox
                value={typed}
                onChange={setTyped}
                placeholder={search}
                clearLabel={t("common.close")}
            />
            {q ? (
                found.length ? (
                    rows(found)
                ) : (
                    <EmptyState title={t("common.noMatch")} />
                )
            ) : (
                <>
                    {all && all.ids.length > 1 && (
                        <Card>
                            <TickRow
                                label={all.label}
                                on={allOn}
                                onChange={(on) =>
                                    onChange((was) => [
                                        // One no longer sold is not among all of them: its tick stays.
                                        ...was.filter((id) => !all.ids.includes(id)),
                                        ...(on ? all.ids : []),
                                    ])
                                }
                            />
                        </Card>
                    )}
                    {top.length > 0 && (
                        <section className="space-y-2">
                            <SectionLabel>{`${title} · ${ids.length}`}</SectionLabel>
                            {rows(top)}
                        </section>
                    )}
                    {rest.length > 0 && (
                        <section className="space-y-2">
                            {top.length > 0 && (
                                <SectionLabel>{t("supply.everythingElse")}</SectionLabel>
                            )}
                            {rows(rest)}
                        </section>
                    )}
                </>
            )}
        </>
    );
}

/** A page of its own to tick many in. */
export function TickScreen({
    initial,
    onSave,
    ...list
}: Omit<TickListProps, "ids" | "onChange"> & {
    initial: string[];
    onSave: (ids: string[]) => Promise<unknown>;
}) {
    const t = useT();
    const router = useRouter();
    const [first] = useState(initial);
    const [ids, setIds] = useState(initial);
    const same = ids.length === first.length && ids.every((id) => first.includes(id));
    return (
        <div className="space-y-3">
            <TickList {...list} ids={ids} onChange={setIds} />
            <FormFooter
                label={t("common.save")}
                busyLabel={t("supply.saving")}
                disabled={same}
                onSubmit={async () => {
                    await onSave(ids);
                    router.history.back();
                }}
            />
        </div>
    );
}

function TickRow({
    label,
    leading,
    on,
    onChange,
}: {
    label: string;
    leading?: ReactNode;
    on: boolean;
    onChange: (on: boolean) => void;
}) {
    return (
        <button
            type="button"
            role="checkbox"
            aria-checked={on}
            onClick={() => onChange(!on)}
            className="flex min-h-14 w-full items-center gap-3 py-2 text-left active:opacity-70"
        >
            {leading}
            <span className="min-w-0 flex-1 truncate text-[17px] font-medium text-gray-900">
                {label}
            </span>
            <TickMark on={on} />
        </button>
    );
}
