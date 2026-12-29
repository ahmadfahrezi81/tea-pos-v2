import { formatMonth, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { MonthStepper } from "@tea-pos/ui/MonthStepper";

import { useSearchParam } from "../session/searchParam";
import { useFirstMonth } from "../session/tenant";

const isMonth = (m: string) => /^\d{4}-(0[1-9]|1[0-2])$/.test(m);

/** The month in the address (`?month=2026-11`), or this one. */
export function useMonth() {
    const [param, setParam] = useSearchParam("month");
    const thisMonth = localDate().slice(0, 7);
    const month = isMonth(param) && param <= thisMonth ? param : thisMonth;
    return [month, (m: string) => setParam(m === thisMonth ? "" : m)] as const;
}

/** ‹ December 2026 ›, from the business's first month to this one; a tap on it picks any. */
export function MonthBar({
    month,
    onChange,
    first,
}: {
    month: string;
    onChange: (m: string) => void;
    /** A later first month than the business's own. */
    first?: string;
}) {
    const t = useT();
    const locale = useLocale();
    const since = useFirstMonth();
    return (
        <MonthStepper
            month={month}
            first={first && first > since ? first : since}
            label={formatMonth(`${month}-01`, locale)}
            onChange={onChange}
            pick={{ title: t("store.pickMonth"), today: localDate(), locale }}
        />
    );
}
