/**
 * A small step chart, as a ticker's beside its price: the line and a light fill in the brand
 * colour, a dashed line at the average with its value, the peak's value over it, the first and last labels under
 * it. Stretches to its box.
 */
export function Sparkline({
    points,
    height = 64,
    bare = false,
}: {
    points: { label: string; value: number }[];
    height?: number;
    /** The shape only: no peak, no average. */
    bare?: boolean;
}) {
    if (points.length === 0) return null;
    const max = Math.max(1, ...points.map((p) => p.value));
    const peak = points.reduce((best, p, i) => (p.value > points[best]!.value ? i : best), 0);
    const step = 100 / points.length;
    // Room above the line for the peak's value.
    const y = (v: number) => 4 + (1 - v / max) * 92;
    const average = points.reduce((sum, p) => sum + p.value, 0) / points.length;
    const line = points
        .map((p, i) => `${i ? "L" : "M"}${i * step},${y(p.value)} L${(i + 1) * step},${y(p.value)}`)
        .join(" ");
    return (
        <div className="text-brand">
            <div className="relative pt-4" style={{ height: height + 16 }}>
                {!bare && (
                    <>
                        <span
                            className="absolute top-0 -translate-x-1/2 text-xs font-bold text-gray-900"
                            style={{ left: `${Math.min(92, Math.max(8, (peak + 0.5) * step))}%` }}
                        >
                            {points[peak]!.value}
                        </span>
                        <span
                            className="absolute right-0 -translate-y-full rounded bg-white/80 px-0.5 text-xs font-semibold text-gray-600"
                            style={{ top: 16 + (y(average) / 100) * height }}
                        >
                            {Math.round(average)}
                        </span>
                    </>
                )}
                <svg
                    viewBox="0 0 100 100"
                    preserveAspectRatio="none"
                    className="block size-full"
                    aria-hidden="true"
                >
                    <path d={`${line} L100,100 L0,100 Z`} fill="currentColor" fillOpacity={0.14} />
                    {!bare && (
                        <line
                            x1={0}
                            x2={100}
                            y1={y(average)}
                            y2={y(average)}
                            className="text-gray-400"
                            stroke="currentColor"
                            strokeWidth={2}
                            strokeDasharray="6 4"
                            vectorEffect="non-scaling-stroke"
                        />
                    )}
                    <path
                        d={line}
                        fill="none"
                        stroke="currentColor"
                        strokeWidth={2}
                        strokeLinejoin="round"
                        vectorEffect="non-scaling-stroke"
                    />
                </svg>
            </div>
            <div className="flex justify-between pt-1 text-xs text-gray-700">
                <span>{points[0]!.label}</span>
                {points.length > 1 && <span>{points[points.length - 1]!.label}</span>}
            </div>
        </div>
    );
}
