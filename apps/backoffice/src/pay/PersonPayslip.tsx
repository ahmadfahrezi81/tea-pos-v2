import { ShareAction } from "@tea-pos/chat/ShareAction";
import { useT } from "@tea-pos/i18n/react";
import { useAccess } from "@tea-pos/shell/tenant";
import { useLocation, useNavigate } from "@tanstack/react-router";
import { Pencil } from "lucide-react";

import { PayConfirm } from "./PayConfirm";
import { Payslip } from "./Payslip";
import { usePayPeriodAt } from "./pay";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { EmptyState } from "@tea-pos/ui/EmptyState";

/**
 * A payslip found by its period and person, so its address reads as what it is. The period's
 * own query (usually in the cache from the Pay home) names the payout.
 */
export function PersonPayslip({
    start,
    userId,
    settle,
    change,
}: {
    start: string;
    userId: string;
    settle?: boolean;
    /** Setting a paid payout's payment right (task 108). */
    change?: boolean;
}) {
    const t = useT();
    const { data } = usePayPeriodAt(start);
    if (!data) return <Skeleton className="h-40 rounded-2xl" />;
    const payout = data.people.find((p) => p.userId === userId);
    if (!payout) return <EmptyState title={t("pay.noPayslip")} />;
    if (settle || change) return <PayConfirm id={payout.id} change={change} />;
    return (
        <>
            <PayslipMenu id={payout.id} paid={payout.status === "paid"} />
            <Payslip id={payout.id} />
        </>
    );
}

/** Share, and for a paid payout Change payment, under the header's ⋯. */
function PayslipMenu({ id, paid }: { id: string; paid: boolean }) {
    const t = useT();
    const navigate = useNavigate();
    const pathname = useLocation({ select: (l) => l.pathname });
    const { canWrite } = useAccess();
    const more =
        canWrite && paid
            ? [
                  {
                      icon: Pencil,
                      label: t("pay.changePayment"),
                      onClick: () => void navigate({ to: `${pathname}/payment` }),
                  },
              ]
            : [];
    return <ShareAction link={{ kind: "payout", id }} more={more} />;
}
