import { formatMoney, formatTime } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { ListCard, ListRow } from "@tea-pos/ui/ListRow";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { PickInput } from "@tea-pos/ui/form/PickInput";
import { NumberInput } from "@tea-pos/ui/form/NumberInput";
import { Segmented } from "@tea-pos/ui/form/Segmented";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useNavigate } from "@tanstack/react-router";
import { ChevronRight, CircleHelp, Minus, Plus, Tag } from "lucide-react";
import { useState, type ReactNode } from "react";

import {
    fixReady,
    REASONS,
    reasonWord,
    useAddExpense,
    useFixDay,
    useFixExpense,
    useFixOrder,
    useOrderFix,
    useRemoveExpense,
    useRemoveOrder,
    type OrderFix,
    type Reason,
} from "./fix";
import { useDay } from "../sales";

type FixState = { reason?: Reason; note: string };

/** Why, picked in a sheet, and what happened, typed on the page: every fix ends with these two rows. */
function WhyRows({
    reasons,
    fix,
    onChange,
}: {
    reasons: Reason[];
    fix: FixState;
    onChange: (fix: FixState) => void;
}) {
    const t = useT();
    return (
        <>
            <PickInput
                rowIcon={CircleHelp}
                label={t("fix.why")}
                title={t("fix.pickWhy")}
                placeholder={t("fix.pickWhy")}
                value={fix.reason ?? ""}
                onChange={(v) => onChange({ ...fix, reason: v as Reason })}
                options={reasons.map((r) => ({ value: r, label: t(reasonWord(r)) }))}
            />
            <textarea
                value={fix.note}
                onChange={(e) => onChange({ ...fix, note: e.target.value })}
                placeholder={`${t("fix.note")}: ${t("fix.notePlaceholder")}`}
                maxLength={200}
                rows={2}
                aria-label={t("fix.note")}
                className="w-full resize-none py-3 text-[16px] text-gray-900 placeholder:text-gray-600 focus:outline-none"
            />
        </>
    );
}

const body = (fix: FixState) => ({ reason: fix.reason!, note: fix.note.trim() || undefined });

function Card({ children }: { children: ReactNode }) {
    return <div className="divide-y-2 divide-slate-100 rounded-2xl bg-white px-4">{children}</div>;
}

/** What can be fixed on a day, each row opening its page: the cash, then every expense (task 106). */
export function DayEdit({ dayId, address }: { dayId: string; address: string }) {
    const t = useT();
    const navigate = useNavigate();
    const { data: day, error } = useDay(dayId);
    if (error && !day) return <LoadFailed error={error} />;
    if (!day) return <Skeleton className="h-64 rounded-2xl" />;
    const go = (page: string, id?: string) =>
        void navigate({ to: `${address}/${page}` as never, search: (id ? { id } : {}) as never });
    // A value where the chevron goes, the chevron kept after it: every row opens a page.
    const money = (v: number) => (
        <span className="flex items-center gap-1.5 text-[16px] font-semibold text-gray-900">
            {formatMoney(v)}
            <ChevronRight size={20} className="text-gray-500" />
        </span>
    );
    return (
        <div className="space-y-4">
            <section className="space-y-2">
                <SectionLabel>{t("fix.cash")}</SectionLabel>
                <ListCard>
                    <ListRow
                        title={t("nav.fixOpening")}
                        trailing={money(day.openingBalance)}
                        onClick={() => go("opening")}
                    />
                    {day.closedAt && (
                        <ListRow
                            title={t("nav.fixCounted")}
                            trailing={money(day.actualCash ?? 0)}
                            onClick={() => go("counted")}
                        />
                    )}
                </ListCard>
                {!day.closedAt && (
                    <p className="px-1 text-sm text-gray-700">{t("fix.countedOpen")}</p>
                )}
            </section>
            <section className="space-y-2">
                <SectionLabel>{t("fix.expenses")}</SectionLabel>
                <ListCard>
                    {day.expenseItems.map((e) => (
                        <ListRow
                            key={e.id}
                            title={e.type}
                            trailing={money(e.amount)}
                            onClick={() => go("expense", e.id)}
                        />
                    ))}
                    <ListRow
                        leading={<Plus size={22} className="text-brand" />}
                        title={<span className="text-brand">{t("fix.addExpenseRow")}</span>}
                        onClick={() => go("expense")}
                    />
                </ListCard>
            </section>
        </div>
    );
}

/** The day's opening balance or the cash counted at closing, put right. */
export function CashFix({ dayId, field }: { dayId: string; field: "opening" | "counted" }) {
    const { data: day, error } = useDay(dayId);
    if (error && !day) return <LoadFailed error={error} />;
    if (!day) return <Skeleton className="h-64 rounded-2xl" />;
    return (
        <CashForm
            dayId={dayId}
            field={field}
            was={field === "opening" ? day.openingBalance : (day.actualCash ?? 0)}
        />
    );
}

function CashForm({
    dayId,
    field,
    was,
}: {
    dayId: string;
    field: "opening" | "counted";
    was: number;
}) {
    const t = useT();
    const save = useFixDay(dayId);
    const [amount, setAmount] = useState<number | null>(was);
    const [fix, setFix] = useState<FixState>({ note: "" });
    return (
        <>
            <Card>
                <div className="space-y-0.5 py-3">
                    <NumberInput
                        bare
                        currency
                        label={t(field === "opening" ? "nav.fixOpening" : "nav.fixCounted")}
                        value={amount}
                        onChange={setAmount}
                    />
                    <p className="text-[15px] text-gray-700">
                        {t("fix.was").replace("{amount}", formatMoney(was))}
                    </p>
                </div>
                <div className="py-1">
                    <WhyRows reasons={REASONS.cash} fix={fix} onChange={setFix} />
                </div>
            </Card>
            <FormFooter
                label={t("fix.save")}
                busyLabel={t("fix.saving")}
                disabled={amount === null || amount === was || !fixReady(fix)}
                onSubmit={() => save.mutateAsync({ field, amount: amount ?? 0, ...body(fix) })}
            />
        </>
    );
}

const TYPES = ["Ice", "Electricity"] as const;
const OTHER = "other";

/** An expense put right or taken off, or one the seller forgot; `expenseId` empty adds one. */
export function ExpenseFix({ dayId, expenseId }: { dayId: string; expenseId?: string }) {
    const { data: day, error } = useDay(dayId);
    if (error && !day) return <LoadFailed error={error} />;
    if (!day) return <Skeleton className="h-64 rounded-2xl" />;
    const expense = day.expenseItems.find((e) => e.id === expenseId);
    if (expenseId && !expense) return <LoadFailed error={{ code: "expense_not_found" }} />;
    return <ExpenseForm key={expenseId} dayId={dayId} expense={expense} />;
}

function ExpenseForm({
    dayId,
    expense,
}: {
    dayId: string;
    expense?: { id: string; type: string; amount: number };
}) {
    const t = useT();
    const id = expense?.id ?? "";
    const add = useAddExpense(dayId);
    const change = useFixExpense(id);
    const remove = useRemoveExpense(id);
    const [mode, setMode] = useState<"change" | "remove">("change");
    const [amount, setAmount] = useState<number | null>(expense?.amount ?? null);
    const known = TYPES.find((x) => x === expense?.type);
    const [kind, setKind] = useState<string>(expense ? (known ?? OTHER) : "");
    const [name, setName] = useState(expense && !known ? expense.type : "");
    const [fix, setFix] = useState<FixState>({ note: "" });
    const type = kind === OTHER ? name.trim() : kind;
    const removing = mode === "remove";
    const same = !!expense && amount === expense.amount && type === expense.type;
    return (
        <div className="space-y-3">
            {expense && (
                <Segmented
                    value={mode}
                    onChange={setMode}
                    choices={[
                        { value: "change", label: t("fix.change") },
                        { value: "remove", label: t("fix.remove") },
                    ]}
                />
            )}
            <Card>
                {removing && expense ? (
                    <div className="flex min-h-14 items-center justify-between gap-3 py-3">
                        <span className="text-base text-gray-900">{expense.type}</span>
                        <span className="text-[16px] font-bold text-gray-900">
                            {formatMoney(expense.amount)}
                        </span>
                    </div>
                ) : (
                    <>
                        <div className="space-y-0.5 py-3">
                            <NumberInput
                                bare
                                currency
                                label={t("fix.addExpense")}
                                value={amount}
                                onChange={setAmount}
                            />
                            {expense && (
                                <p className="text-[15px] text-gray-700">
                                    {t("fix.was").replace("{amount}", formatMoney(expense.amount))}
                                </p>
                            )}
                        </div>
                        <div className="py-1">
                            <PickInput
                                rowIcon={Tag}
                                label={t("fix.type")}
                                title={t("fix.pickType")}
                                placeholder={t("fix.pickType")}
                                value={kind}
                                onChange={setKind}
                                options={[
                                    { value: "Ice", label: t("fix.ice") },
                                    { value: "Electricity", label: t("fix.electricity") },
                                    { value: OTHER, label: t("fix.otherType") },
                                ]}
                            />
                            {kind === OTHER && (
                                <input
                                    value={name}
                                    onChange={(e) => setName(e.target.value)}
                                    placeholder={t("fix.typeName")}
                                    aria-label={t("fix.typeName")}
                                    maxLength={100}
                                    className="w-full py-3 text-[16px] text-gray-900 placeholder:text-gray-600 focus:outline-none"
                                />
                            )}
                        </div>
                    </>
                )}
                <div className="py-1">
                    <WhyRows reasons={REASONS.expense} fix={fix} onChange={setFix} />
                </div>
            </Card>
            {removing ? (
                <FormFooter
                    tone="red"
                    emoji="moneyWithWings"
                    label={t("fix.removeExpense")}
                    busyLabel={t("fix.removing")}
                    disabled={!fixReady(fix)}
                    confirmTitle={t("fix.removeExpense")}
                    confirmMessage={t("fix.removeBody")}
                    onSubmit={() => remove.mutateAsync(body(fix))}
                />
            ) : (
                <FormFooter
                    label={t("fix.save")}
                    busyLabel={t("fix.saving")}
                    disabled={!amount || !type || same || !fixReady(fix)}
                    onSubmit={() =>
                        (expense ? change : add).mutateAsync({
                            type,
                            amount: amount ?? 0,
                            ...body(fix),
                        })
                    }
                />
            )}
        </div>
    );
}

function useOrder(orderId: string) {
    const { data, error } = useOrderFix(orderId);
    return {
        error: error && !data ? <LoadFailed error={error} /> : null,
        order: data,
    };
}

/** An order's items put right: − and + per item, Add item; kept items keep the price they sold at. */
export function OrderEdit({ orderId }: { orderId: string }) {
    const { error, order } = useOrder(orderId);
    if (error) return error;
    if (!order) return <Skeleton className="h-64 rounded-2xl" />;
    return <OrderForm order={order} />;
}

function OrderForm({ order }: { order: OrderFix }) {
    const t = useT();
    const locale = useLocale();
    const save = useFixOrder(order.id);
    const [lines, setLines] = useState(order.items);
    const [fix, setFix] = useState<FixState>({ note: "" });
    const total = lines.reduce((s, l) => s + l.quantity * l.unitPrice, 0);
    const set = (productId: string, quantity: number) =>
        setLines((ls) =>
            ls
                .map((l) => (l.productId === productId ? { ...l, quantity } : l))
                .filter((l) => l.quantity > 0),
        );
    const same =
        lines.length === order.items.length &&
        lines.every(
            (l, i) =>
                l.productId === order.items[i]?.productId &&
                l.quantity === order.items[i]?.quantity,
        );
    const addable = order.products.filter((p) => !lines.some((l) => l.productId === p.productId));
    return (
        <>
            <Card>
                <div className="py-3">
                    <p className="text-[15px] text-gray-700">
                        {[formatTime(order.at, locale), order.storeName].join(" · ")}
                    </p>
                    {lines.map((l) => (
                        <div key={l.productId} className="flex items-center gap-3 py-2">
                            <div className="min-w-0 flex-1">
                                <p className="truncate text-base font-medium text-gray-900">
                                    {l.name}
                                </p>
                                <p className="text-sm text-gray-700">{formatMoney(l.unitPrice)}</p>
                            </div>
                            <button
                                type="button"
                                onClick={() => set(l.productId, l.quantity - 1)}
                                aria-label={t("fix.less")}
                                className="flex size-11 items-center justify-center rounded-xl bg-slate-100 text-gray-900 active:opacity-60"
                            >
                                <Minus size={20} />
                            </button>
                            <span className="w-7 text-center text-lg font-bold text-gray-900">
                                {l.quantity}
                            </span>
                            <button
                                type="button"
                                onClick={() => set(l.productId, l.quantity + 1)}
                                aria-label={t("fix.more")}
                                className="flex size-11 items-center justify-center rounded-xl bg-slate-100 text-gray-900 active:opacity-60"
                            >
                                <Plus size={20} />
                            </button>
                        </div>
                    ))}
                    {lines.length === 0 && (
                        <p className="py-2 text-[15px] text-red-700">{t("fix.noItems")}</p>
                    )}
                </div>
                {addable.length > 0 && (
                    <div className="py-1">
                        <PickInput
                            rowIcon={Plus}
                            title={t("fix.pickProduct")}
                            placeholder={t("fix.addItem")}
                            value=""
                            onChange={(id) => {
                                const p = addable.find((x) => x.productId === id);
                                if (p) setLines((ls) => [...ls, { ...p, quantity: 1 }]);
                            }}
                            options={addable.map((p) => ({
                                value: p.productId,
                                label: p.name,
                                detail: formatMoney(p.unitPrice),
                            }))}
                        />
                    </div>
                )}
                <div className="flex min-h-14 items-center justify-between gap-3 py-2">
                    <span className="text-base font-semibold text-gray-900">{t("fix.total")}</span>
                    <span className="text-right">
                        <span className="block text-[16px] font-bold text-gray-900">
                            {formatMoney(total)}
                        </span>
                        {total !== order.total && (
                            <span className="block text-sm text-gray-700">
                                {t("fix.was").replace("{amount}", formatMoney(order.total))}
                            </span>
                        )}
                    </span>
                </div>
                <div className="py-1">
                    <WhyRows reasons={REASONS.order} fix={fix} onChange={setFix} />
                </div>
            </Card>
            <FormFooter
                label={t("fix.save")}
                busyLabel={t("fix.saving")}
                disabled={lines.length === 0 || same || !fixReady(fix)}
                onSubmit={() =>
                    save.mutateAsync({
                        items: lines.map((l) => ({ productId: l.productId, quantity: l.quantity })),
                        ...body(fix),
                    })
                }
            />
        </>
    );
}

/** An order taken off its day, with why; it stays in the table, marked deleted. */
export function OrderDelete({ orderId }: { orderId: string }) {
    const t = useT();
    const locale = useLocale();
    const { error, order } = useOrder(orderId);
    const remove = useRemoveOrder(orderId);
    const [fix, setFix] = useState<FixState>({ note: "" });
    if (error) return error;
    if (!order) return <Skeleton className="h-64 rounded-2xl" />;
    return (
        <>
            <Card>
                <div className="py-3">
                    <p className="text-[15px] text-gray-700">
                        {[formatTime(order.at, locale), order.storeName].join(" · ")}
                    </p>
                    {order.items.map((l) => (
                        <div
                            key={l.productId}
                            className="flex justify-between gap-3 py-1 text-base"
                        >
                            <span className="text-gray-900">
                                {l.quantity}× {l.name}
                            </span>
                            <span className="text-gray-900">
                                {formatMoney(l.quantity * l.unitPrice)}
                            </span>
                        </div>
                    ))}
                    <div className="mt-1 flex justify-between gap-3 text-base font-bold text-gray-900">
                        <span>{t("fix.total")}</span>
                        <span>{formatMoney(order.total)}</span>
                    </div>
                </div>
                <div className="py-1">
                    <WhyRows reasons={REASONS.order} fix={fix} onChange={setFix} />
                </div>
            </Card>
            <p className="px-1 pt-3 text-[15px] text-gray-700">{t("fix.deleteBody")}</p>
            <FormFooter
                tone="red"
                emoji="receipt"
                label={t("fix.deleteOrder")}
                busyLabel={t("fix.deleting")}
                disabled={!fixReady(fix)}
                confirmTitle={t("fix.deleteOrder")}
                confirmMessage={t("fix.deleteBody")}
                onSubmit={() => remove.mutateAsync(body(fix))}
            />
        </>
    );
}
