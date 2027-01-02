import { localDate } from "@tea-pos/format";
import { useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Sheet } from "@tea-pos/ui/Sheet";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Navigate, useRouter } from "@tanstack/react-router";
import { Plus } from "lucide-react";
import { useRef, useState } from "react";

import { useAskedBuy } from "./BuyQuestions";
import { CountRow } from "./CountRow";
import { Card, CostCard, DayInput, TextRow, UnitInput, useCostBody, type Cost } from "./fields";
import { ItemIcon } from "./icons";
import { SubLine } from "./ItemRow";
import { ReceiptReader } from "./ReceiptReader";
import {
    useSeesPrices,
    useSupply,
    type SupplyBuy,
    type SupplyItem,
    type SupplyReceipt,
} from "./supply";
import { stepOf, useAmount, useLeftAmount, useUnitWord, type Unit } from "./words";

/** Something bought that is not on our list yet. */
type NewLine = { key: string; name: string; unit: Unit; amount: number | null };

/** Something bought: one of our items (its id is the key), or a new one. */
type Line = NewLine & { ours: boolean };

/** Add purchase: what was bought on top, every other item under it to add, by hand or from a receipt's photo. */
export function BuyScreen() {
    const slug = useSlug();
    const { canWrite } = useAccess();
    const { data, error } = useSupply();
    if (!canWrite) return <Navigate to={`/${slug}/supply` as string} replace />;
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-96 rounded-2xl" />;
    return <BuyForm items={data.items} />;
}

function BuyForm({ items }: { items: SupplyItem[] }) {
    const t = useT();
    const router = useRouter();
    const left = useLeftAmount();
    const word = useUnitWord();
    const seesPrices = useSeesPrices();
    const costBody = useCostBody();
    const [buy, questions] = useAskedBuy(() => router.history.back());
    // Something sold meanwhile must not move the rows under a finger.
    const [order] = useState(() => items.map((i) => i.id));
    const [bought, setBought] = useState<Line[]>([]);
    const [typed, setTyped] = useState("");
    const tapped = useRef(0);
    /** What the receipt has and our list doesn't. */
    const [unknown, setUnknown] = useState<NewLine[]>([]);
    const [naming, setNaming] = useState({ n: 0, open: false });
    const [day, setDay] = useState(localDate());
    const [cost, setCost] = useState<Cost>({ total: null, from: "" });
    /** The total as the receipt has it. */
    const [readTotal, setReadTotal] = useState(0);

    const rows = order.flatMap((id) => items.find((i) => i.id === id) ?? []);
    const q = typed.trim().toLowerCase();
    const rest = rows.filter(
        (i) => !bought.some((l) => l.key === i.id) && i.name.toLowerCase().includes(q),
    );
    /** Left out unless it is added, and back here at 0. */
    const leftOut = unknown.filter((l) => !bought.some((b) => b.key === l.key));
    const paid = seesPrices ? costBody(cost) : undefined;
    // The whole receipt was paid: what is left out is in that total, not in the price of the rest.
    const money = paid && {
        ...paid,
        also:
            cost.read && cost.total === readTotal && leftOut.length
                ? leftOut
                      .map((l) => l.name)
                      .join(", ")
                      .slice(0, 300)
                : undefined,
    };
    const lines: SupplyBuy["lines"] = bought.flatMap(({ key, name, unit, amount, ours }) =>
        amount
            ? [ours ? { itemId: key, amount } : { new: { name, unit, watched: true }, amount }]
            : [],
    );
    /** Lines added, or their number changed; at 0 one goes back to the list. */
    const put = (some: Line[]) =>
        setBought((all) =>
            [
                ...all.map((l) => some.find((x) => x.key === l.key) ?? l),
                ...some.filter((x) => !all.some((l) => l.key === x.key)),
            ].filter((l) => l.amount !== 0),
        );
    const line = (i: SupplyItem, amount: number | null): Line => ({
        key: i.id,
        name: i.name,
        unit: i.unit as Unit,
        amount,
        ours: true,
    });
    const add = (i: SupplyItem, at: number) => {
        // The next item slides under the finger: a double tap must not add that one too.
        if (at - tapped.current < 400) return;
        tapped.current = at;
        put([line(i, stepOf(i.unit))]);
        setTyped("");
    };
    const fill = (r: SupplyReceipt, photo: string) => {
        const ours = r.lines.filter((l) => l.itemId && order.includes(l.itemId));
        const read = new Map(ours.map((l) => [l.itemId!, l.amount]));
        put(rows.flatMap((i) => (read.has(i.id) ? [line(i, read.get(i.id) || null)] : [])));
        setUnknown(
            r.lines.filter((l) => !ours.includes(l)).map((l, n) => ({ key: `${r.id}:${n}`, ...l })),
        );
        if (r.date && r.date <= localDate()) setDay(r.date);
        setReadTotal(r.total ?? 0);
        if (seesPrices) setCost((c) => ({ ...c, total: r.total || c.total, photo, read: true }));
    };
    return (
        <div className="space-y-3">
            <ReceiptReader
                onRead={fill}
                onRemove={() =>
                    setCost((c) => (c.read ? { ...c, photo: undefined, read: false } : c))
                }
            />
            {bought.length > 0 && (
                <section className="space-y-2">
                    <SectionLabel>{`${t("supply.bought")} · ${bought.length}`}</SectionLabel>
                    <div className="divide-y-2 divide-slate-100 rounded-2xl bg-white px-3">
                        {bought.map((l) => (
                            <CountRow
                                key={l.key}
                                item={(l.ours && items.find((i) => i.id === l.key)) || l}
                                value={l.amount}
                                onChange={(amount) => put([{ ...l, amount }])}
                                sub={
                                    <SubLine tone={l.ours ? undefined : "brand"}>
                                        {!l.ours && `${t("supply.newItem")}, `}
                                        {word(l.unit, l.amount ?? 0)}
                                    </SubLine>
                                }
                            />
                        ))}
                    </div>
                </section>
            )}
            {leftOut.length > 0 && (
                <Unknown lines={leftOut} onAdd={(l) => put([{ ...l, ours: false }])} />
            )}
            {bought.length > 0 && (
                <>
                    {seesPrices && (
                        <CostCard
                            optional
                            whole={cost.read && leftOut.length > 0}
                            value={cost}
                            onChange={(change) => setCost((c) => ({ ...c, ...change }))}
                        />
                    )}
                    <Card>
                        <DayInput value={day} onChange={setDay} />
                    </Card>
                </>
            )}
            <section className="space-y-2">
                {bought.length > 0 && <SectionLabel>{t("supply.addMore")}</SectionLabel>}
                <SearchBox
                    value={typed}
                    onChange={setTyped}
                    placeholder={t("supply.find")}
                    clearLabel={t("common.close")}
                />
                {q && rest.length === 0 && <EmptyState title={t("common.noMatch")} />}
                <div className="divide-y-2 divide-slate-100 rounded-2xl bg-white px-3">
                    {rest.map((i) => (
                        <button
                            key={i.id}
                            type="button"
                            onClick={(e) => add(i, e.timeStamp)}
                            aria-label={`${t("supply.add")}, ${i.name}`}
                            className="flex w-full items-center gap-2.5 py-2.5 text-left active:opacity-60"
                        >
                            <ItemIcon item={i} size={36} />
                            <span className="min-w-0 flex-1">
                                <span className="block text-[15px] leading-tight font-semibold wrap-anywhere text-gray-900">
                                    {i.name}
                                </span>
                                <SubLine>
                                    {i.left === undefined
                                        ? word(i.unit, 2)
                                        : t("supply.left").replace("{amount}", left(i))}
                                </SubLine>
                            </span>
                            <span className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-brand/10 text-brand">
                                <Plus size={20} strokeWidth={2.5} />
                            </span>
                        </button>
                    ))}
                    <button
                        type="button"
                        onClick={() => setNaming((s) => ({ n: s.n + 1, open: true }))}
                        className="flex min-h-14 w-full items-center gap-2.5 text-left text-[16px] font-semibold text-brand active:opacity-60"
                    >
                        <span className="flex size-9 shrink-0 items-center justify-center rounded-[28.6%] bg-brand/10">
                            <Plus size={20} strokeWidth={2.5} />
                        </span>
                        {t("supply.newItem")}
                    </button>
                </div>
            </section>
            <NewSheet
                key={naming.n}
                open={naming.open}
                onClose={() => setNaming((s) => ({ ...s, open: false }))}
                initial={typed.trim()}
                onAdd={(name, unit) => {
                    put([
                        { key: crypto.randomUUID(), name, unit, amount: stepOf(unit), ours: false },
                    ]);
                    setTyped("");
                    setNaming((s) => ({ ...s, open: false }));
                }}
            />
            <FormFooter
                label={
                    lines.length > 0
                        ? t("supply.saveItems").replace("{n}", String(lines.length))
                        : t("common.save")
                }
                busyLabel={t("supply.saving")}
                // A total without its pocket (Finance not loaded yet) would be left out unseen.
                disabled={lines.length === 0 || (!!cost.total && !money)}
                onSubmit={() => buy({ date: day, lines, cost: money })}
            />
            {questions}
        </div>
    );
}

function Unknown({ lines, onAdd }: { lines: NewLine[]; onAdd: (l: NewLine) => void }) {
    const t = useT();
    const amount = useAmount();
    return (
        <section className="space-y-2">
            <SectionLabel>{t("supply.notOnList")}</SectionLabel>
            <Card>
                {lines.map((l) => (
                    <div key={l.key} className="flex items-center gap-3 py-2.5">
                        <span className="min-w-0 flex-1">
                            <span className="block text-[15px] leading-tight font-semibold wrap-anywhere text-gray-900">
                                {l.name}
                            </span>
                            <SubLine>{amount(l.amount ?? 0, l.unit)}</SubLine>
                        </span>
                        <button
                            type="button"
                            onClick={() => onAdd(l)}
                            className="shrink-0 rounded-xl bg-brand/10 px-5 py-2.5 text-[15px] font-semibold text-brand active:opacity-70"
                        >
                            {t("supply.add")}
                        </button>
                    </div>
                ))}
                <p className="py-3 text-[14px] text-gray-700">{t("supply.notOnListHelp")}</p>
            </Card>
        </section>
    );
}

/** A name and what it is counted in; how many is typed in the list. */
function NewSheet({
    open,
    initial,
    onClose,
    onAdd,
}: {
    open: boolean;
    /** What was searched for and not found. */
    initial: string;
    onClose: () => void;
    onAdd: (name: string, unit: Unit) => void;
}) {
    const t = useT();
    const [name, setName] = useState(initial);
    const [unit, setUnit] = useState<Unit>("pack");
    return (
        <Sheet open={open} onClose={onClose} title={t("supply.newItem")}>
            <div className="space-y-3 pb-1">
                <div className="divide-y-2 divide-slate-100">
                    <TextRow
                        value={name}
                        onChange={setName}
                        placeholder={t("supply.itemName")}
                        maxLength={60}
                    />
                    <div>
                        <UnitInput value={unit} onChange={setUnit} />
                    </div>
                </div>
                <button
                    type="button"
                    onClick={() => onAdd(name.trim(), unit)}
                    disabled={!name.trim()}
                    className="w-full rounded-xl bg-brand py-4 text-base font-semibold text-white active:scale-[0.98] disabled:opacity-50"
                >
                    {t("supply.add")}
                </button>
            </div>
        </Sheet>
    );
}
