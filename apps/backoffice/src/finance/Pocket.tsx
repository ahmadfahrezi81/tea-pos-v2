import { HeaderActions, HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useAccess } from "@tea-pos/shell/tenant";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useState } from "react";

import { useFinance, useFinanceLines, usePlaceName, type FinancePlace } from "./finance";
import { HistorySnippet } from "./History";
import { ActionTiles, PocketCard } from "./Pockets";
import { RenamePlace } from "./RenamePlace";

/** One pocket, as a bank app's: what it holds, the three actions starting from it, its latest lines. */
export function Pocket({ kind }: { kind: FinancePlace["kind"] }) {
    const placeName = usePlaceName();
    const { data, error } = useFinance();
    const lines = useFinanceLines().data?.lines;
    const [renameOpen, setRenameOpen] = useState(false);
    const { canWrite } = useAccess("finance");
    const place = data?.places.find((p) => p.kind === kind);
    if (error && !data) return <LoadFailed error={error} />;
    if (!place) return <Skeleton className="h-44 rounded-3xl" />;
    return (
        <div className="space-y-5">
            <HeaderTitle>{placeName(place)}</HeaderTitle>
            {canWrite && (
                <HeaderActions actions={[{ kind: "edit", onClick: () => setRenameOpen(true) }]} />
            )}
            <PocketCard place={place} big />
            <ActionTiles pocket={kind} />
            <HistorySnippet lines={lines} places={data?.places ?? []} pocket={place} />
            <RenamePlace place={place} open={renameOpen} onClose={() => setRenameOpen(false)} />
        </div>
    );
}
