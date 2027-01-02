import type { ReactNode } from "react";

import { ItemIcon } from "./icons";
import { Stepper } from "./Stepper";
import type { SupplyItem } from "./supply";
import { stepOf } from "./words";

/** An item in a list to fill in: its picture, its name over a line, its number between − and +. */
export function CountRow({
    item,
    sub,
    value,
    onChange,
}: {
    item: Pick<SupplyItem, "name" | "icon" | "unit">;
    sub: ReactNode;
    value: number | null;
    onChange: (v: number | null) => void;
}) {
    return (
        <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1.5 py-2.5">
            <ItemIcon item={item} size={36} />
            <span className="min-w-0 flex-1 basis-20">
                <span className="block text-[15px] leading-tight font-semibold wrap-anywhere text-gray-900">
                    {item.name}
                </span>
                {sub}
            </span>
            <Stepper
                small
                step={stepOf(item.unit)}
                label={item.name}
                value={value}
                onChange={onChange}
            />
        </div>
    );
}
