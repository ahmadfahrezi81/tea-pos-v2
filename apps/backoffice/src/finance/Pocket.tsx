import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useFinance, usePlaceName, type FinancePlace } from "@tea-pos/shell/pockets";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useNavigate } from "@tanstack/react-router";

import { useFinanceLines } from "./finance";
import { HistorySnippet } from "./History";
import { ActionTiles, PocketCard } from "./Pockets";

/** One pocket, as a bank app's: what it holds, the three actions starting from it, its latest lines. */
export function Pocket({ kind }: { kind: FinancePlace["kind"] }) {
    const placeName = usePlaceName();
    const { data, error } = useFinance();
    const lines = useFinanceLines().data?.lines;
    const navigate = useNavigate();
    const slug = useSlug();
    const { canWrite } = useAccess();
    const place = data?.places.find((p) => p.kind === kind);
    if (error && !data) return <LoadFailed error={error} />;
    if (!place) return <Skeleton className="h-44 rounded-3xl" />;
    return (
        <div className="space-y-5">
            <HeaderTitle>{placeName(place)}</HeaderTitle>
            <PocketCard
                place={place}
                onRename={
                    canWrite
                        ? () => void navigate({ to: `/${slug}/finance/${kind}/name` })
                        : undefined
                }
            />
            <ActionTiles pocket={kind} />
            <HistorySnippet lines={lines} places={data?.places ?? []} pocket={place} />
        </div>
    );
}
