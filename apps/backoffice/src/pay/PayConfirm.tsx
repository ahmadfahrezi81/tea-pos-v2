import { api } from "@tea-pos/api-client";
import { uploadPhoto } from "@tea-pos/api-client/files";
import { formatCalendarDay, formatMoney, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { Callout } from "@tea-pos/ui/Callout";
import { CopyButton } from "@tea-pos/ui/CopyButton";
import { Field } from "@tea-pos/ui/form/Field";
import { NumberInput } from "@tea-pos/ui/form/NumberInput";
import { Textarea } from "@tea-pos/ui/form/Textarea";
import { PhotoInput } from "@tea-pos/ui/PhotoInput";
import { Link, useLocation, useRouter } from "@tanstack/react-router";
import { useState, type ReactNode } from "react";

import { daysLeft, daysLeftText } from "./dates";
import { usePayslip, usePayStaff, usePayWrite } from "./pay";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useSlug } from "@tea-pos/shell/tenant";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";

function Copyable({
    value,
    prefix,
    className = "text-base font-medium text-gray-900",
}: {
    value: string;
    prefix?: string;
    className?: string;
}) {
    return (
        <CopyButton
            value={value}
            className={`flex items-center gap-1.5 active:opacity-70 ${className}`}
        >
            {prefix}
            {value}
        </CopyButton>
    );
}

/**
 * Pays a payout (the amount and bank details to copy, the transfer screenshot, a note for the
 * staff member) or, with nothing owed, closes it as skipped; as the old backoffice.
 */
export function PayConfirm({ id, change = false }: { id: string; change?: boolean }) {
    const t = useT();
    const locale = useLocale();
    const router = useRouter();
    const slug = useSlug();
    const pathname = useLocation({ select: (l) => l.pathname });
    const { data: slip } = usePayslip(id);
    const { data: staff } = usePayStaff();
    const [proof, setProof] = useState<string | null>(null);
    const [notes, setNotes] = useState<string>();
    // undefined: not touched, so the total; null: emptied while typing.
    const [sent, setSent] = useState<number | null>();
    // Our own settle in flight: the guard below must not read it as a stale tab.
    const [settlingHere, setSettlingHere] = useState(false);
    // Paying settles the payout; changing sets a paid one's payment right (task 108).
    const settle = usePayWrite(
        (
            tenant: string,
            body: {
                status?: "paid" | "skipped";
                paymentProofUrl?: string;
                notes?: string;
                sent?: number;
            },
            key: string,
        ) => {
            const init = { params: { path: { tenant, id } }, headers: { "Idempotency-Key": key } };
            return (
                change
                    ? api.PUT("/tenants/{tenant}/pay/payouts/{id}/payment", {
                          ...init,
                          body: { ...body, sent: body.sent ?? 0 },
                      })
                    : api.POST("/tenants/{tenant}/pay/payouts/{id}/settle", {
                          ...init,
                          body: { ...body, status: body.status ?? "paid" },
                      })
            ).then((r) => {
                if (r.error) throw r.error;
            });
        },
    );
    if (!slip || !staff)
        return (
            <div className="space-y-3">
                {[1, 2, 3].map((i) => (
                    <Skeleton key={i} delay={i * 80} className="h-24 rounded-xl" />
                ))}
            </div>
        );

    const person = staff.staff.find((s) => s.id === slip.userId);
    const settled = slip.status !== "pending";
    if (change ? slip.status !== "paid" : settled && !settlingHere) {
        return (
            <div className="space-y-4">
                <div className="bg-white rounded-xl p-6 space-y-2 text-center">
                    <p className="text-lg font-bold text-gray-900">
                        {t(slip.status === "skipped" ? "pay.alreadyClosed" : "pay.alreadyPaid")}
                    </p>
                    <p className="text-sm text-gray-900">{t("pay.alreadySub")}</p>
                </div>
                <Link
                    to={pathname.replace(/\/settle$/, "")}
                    replace
                    className="block text-center w-full py-3.5 bg-brand text-white font-bold rounded-xl active:opacity-80"
                >
                    {t("pay.viewPayslip")}
                </Link>
            </div>
        );
    }
    // Nothing owed: nothing to transfer, so the period is closed instead (the old app's rule, on the screen).
    const isSkip = slip.total === 0;
    const left = daysLeft(slip.end, localDate());
    const locked = left > 0;
    const name = person?.name ?? slip.name;
    // What really goes out: the total unless changed (often rounded up); changing, what was recorded.
    const amount = sent === undefined ? (change && slip.sent ? slip.sent : slip.total) : sent;
    const note = notes ?? (change ? (slip.notes ?? "") : "");
    const row = (label: string, value: ReactNode) => (
        <div className="flex justify-between items-center">
            <span className="text-gray-900">{label}</span>
            {typeof value === "string" ? (
                <span className="font-medium text-gray-800">{value}</span>
            ) : (
                value
            )}
        </div>
    );
    return (
        <div className="space-y-4">
            <div className="bg-white rounded-xl p-4 space-y-1">
                <SectionLabel inset={false}>
                    {t(isSkip ? "pay.amountOwed" : "pay.amountToPay")}
                </SectionLabel>
                {isSkip ? (
                    <p className="text-3xl font-bold text-gray-900">{formatMoney(0)}</p>
                ) : (
                    <Copyable
                        value={slip.total.toLocaleString("id-ID")}
                        prefix="Rp "
                        className="text-3xl font-bold text-gray-900"
                    />
                )}
                <p className="text-sm text-gray-900">
                    {formatCalendarDay(slip.start, locale)} – {formatCalendarDay(slip.end, locale)}{" "}
                    {slip.end.slice(0, 4)}
                </p>
            </div>

            <div className="bg-white rounded-xl p-4 space-y-2 text-sm">
                {row(t("pay.staff"), name)}
                {isSkip ? (
                    <Callout>{t("pay.skipNote")}</Callout>
                ) : (
                    <>
                        {row(t("pay.bank"), person?.bank.name || "—")}
                        {row(
                            t("pay.accountNo"),
                            person?.bank.accountNumber ? (
                                <Copyable value={person.bank.accountNumber} />
                            ) : (
                                <span className="font-medium text-amber-600">
                                    {t("pay.notSet")}
                                </span>
                            ),
                        )}
                        {row(t("pay.accountName"), person?.bank.accountHolder || "—")}
                    </>
                )}
            </div>

            {!isSkip && (
                <div className="bg-white rounded-xl p-4 space-y-2">
                    <Field label={t("pay.amountSent")} required>
                        <NumberInput value={amount} onChange={setSent} currency />
                    </Field>
                    <p className="text-sm text-gray-900">{t("pay.sentHint")}</p>
                </div>
            )}

            {!isSkip && (
                <div className="bg-white rounded-xl p-4">
                    <Field label={t("pay.transferScreenshot")} required={!change}>
                        {change && !proof && slip.paymentProofUrl && (
                            <p className="pb-2 text-sm text-gray-700">{t("pay.keepScreenshot")}</p>
                        )}
                        <PhotoInput
                            screenshot
                            failedLabel={t("pay.uploadFailed")}
                            onRemove={() => setProof(null)}
                            retakeLabel={t("common.retake")}
                            removeLabel={t("common.remove")}
                            title={t("pay.transferScreenshot")}
                            upload={async (photo, onProgress) => {
                                const done = await uploadPhoto(
                                    { tenant: slug, purpose: "payroll_proof" },
                                    photo,
                                    onProgress,
                                );
                                setProof(done.url);
                            }}
                        >
                            {t("pay.addScreenshot")}
                        </PhotoInput>
                    </Field>
                </div>
            )}

            <div className="bg-white rounded-xl p-4 space-y-2">
                <Field label={t("pay.noteForStaff")}>
                    <Textarea
                        value={note}
                        onChange={setNotes}
                        maxLength={500}
                        rows={3}
                        placeholder={t(isSkip ? "pay.noteSkipHint" : "pay.notePayHint")}
                    />
                </Field>
                <Callout>
                    {t(isSkip ? "pay.noteShownSkip" : "pay.noteShownPay").replace("{name}", name)}
                </Callout>
            </div>

            {locked && (
                <Callout>
                    {t(isSkip ? "pay.lockedSkip" : "pay.lockedPay").replace("{n}", String(left))}
                </Callout>
            )}

            <FormFooter
                label={
                    change
                        ? t("pay.savePayment")
                        : locked
                          ? daysLeftText(t, left)
                          : t(isSkip ? "pay.markSkipped" : "pay.confirmPayment")
                }
                busyLabel={t(change ? "pay.saving" : isSkip ? "pay.closing" : "pay.confirming")}
                disabled={locked || !(isSkip || (amount && (proof || change)))}
                tone={isSkip ? "gray" : "green"}
                emoji={isSkip ? "receipt" : "moneyWithWings"}
                confirmTitle={t(
                    change ? "pay.confirmChange" : isSkip ? "pay.confirmSkip" : "pay.confirmPay",
                )}
                confirmMessage={
                    isSkip
                        ? t("pay.confirmSkipSub").replace("{name}", name)
                        : `${formatMoney(amount ?? 0)} → ${name}`
                }
                note={
                    change
                        ? undefined
                        : {
                              title: t("pay.recordsTitle"),
                              body: t(isSkip ? "pay.recordsSkip" : "pay.recordsPay"),
                          }
                }
                onSubmit={async () => {
                    setSettlingHere(true);
                    try {
                        await settle.mutateAsync({
                            ...(change ? {} : { status: isSkip ? "skipped" : "paid" }),
                            ...(proof ? { paymentProofUrl: proof } : {}),
                            ...(note.trim() ? { notes: note.trim() } : {}),
                            ...(isSkip || !amount ? {} : { sent: amount }),
                        });
                    } catch (err) {
                        setSettlingHere(false);
                        throw err;
                    }
                    // Back to the payslip behind: this screen must leave history either way.
                    router.history.back();
                }}
            />
        </div>
    );
}
