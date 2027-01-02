import { useT } from "@tea-pos/i18n/react";
import { NumberInput } from "@tea-pos/ui/form/NumberInput";
import { Minus, Plus } from "lucide-react";

const BUTTON =
    "flex shrink-0 items-center justify-center bg-slate-100 text-gray-900 active:bg-slate-200 disabled:opacity-40";

/** How many of something: tap the number to type it, or − and +; under it, or beside it in a row. */
export function Stepper({
    unit,
    label,
    value,
    small = false,
    step = 1,
    onChange,
}: {
    /** Its word, after the number. */
    unit?: string;
    label: string;
    value: number | null;
    /** At the end of a list's row. */
    small?: boolean;
    /** How far − and + go; more than 1 also gives the number more room. */
    step?: number;
    onChange: (v: number | null) => void;
}) {
    const t = useT();
    const move = (n: number) => onChange(Math.max(0, (value ?? 0) + n));
    const button = `${BUTTON} ${small ? "size-11 rounded-xl" : "h-14 rounded-2xl"}`;
    const less = (
        <button
            type="button"
            onClick={() => move(-step)}
            disabled={!value}
            aria-label={`${t("supply.lessButton")}, ${label}`}
            className={button}
        >
            <Minus size={small ? 20 : 26} />
        </button>
    );
    const more = (
        <button
            type="button"
            onClick={() => move(step)}
            aria-label={`${t("supply.moreButton")}, ${label}`}
            className={button}
        >
            <Plus size={small ? 20 : 26} />
        </button>
    );
    const number = (
        <NumberInput
            overwrite
            small={small}
            wide={step > 1}
            unit={unit}
            label={label}
            value={value}
            onChange={onChange}
        />
    );
    return small ? (
        <div className="ml-auto flex shrink-0 items-center gap-1">
            {less}
            {number}
            {more}
        </div>
    ) : (
        <div className="space-y-2">
            {number}
            <div className="grid grid-cols-2 gap-2">
                {less}
                {more}
            </div>
        </div>
    );
}
