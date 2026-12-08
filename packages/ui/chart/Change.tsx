/** `▲ 12% vs last Tue` under a figure: green up, red down; null (nothing to weigh against) is a dash. */
export function Change({ pct, against }: { pct: number | null; against: string }) {
    return (
        <p className="text-sm text-gray-900">
            {pct === null ? (
                <span className="font-bold">–</span>
            ) : (
                <span
                    className={`font-bold ${pct > 0 ? "text-green-700" : pct < 0 ? "text-red-700" : ""}`}
                >
                    {pct > 0 ? "▲" : pct < 0 ? "▼" : ""} {Math.abs(pct)}%
                </span>
            )}{" "}
            {against}
        </p>
    );
}
