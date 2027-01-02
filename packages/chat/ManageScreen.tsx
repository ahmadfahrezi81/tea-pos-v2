import { useChatChannels } from "@tea-pos/api-client/chat";
import { useT } from "@tea-pos/i18n/react";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { useSlug } from "@tea-pos/shell/tenant";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Segmented, slideFrom, useSwitchFrom } from "@tea-pos/ui/form/Segmented";
import { ListCard, ListRowSkeleton } from "@tea-pos/ui/ListRow";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Hash } from "lucide-react";

import { ChannelRow } from "./ChannelRow";
import { NewGroupButton } from "./groups";
import { channelName } from "./labels";

/**
 * A chat admin's page, out of everyone's Chats: a new group, and the channels not theirs, opened to read,
 * followed to be told. Archived groups, theirs or not, are only here, behind a switch (task 181).
 */
export default function ManageScreen() {
    const t = useT();
    const { data } = useChatChannels(useSlug(), true);
    const [view, setView] = useSearchParam("view");
    const archived = data?.channels
        .filter((c) => c.archived)
        .sort((a, b) => channelName(a, t).localeCompare(channelName(b, t)));
    // Stores' first, then groups, by name.
    const other = data?.channels
        .filter((c) => !c.mine && !c.archived && c.kind !== "personal")
        .sort(
            (a, b) =>
                b.kind.localeCompare(a.kind) || channelName(a, t).localeCompare(channelName(b, t)),
        );
    const any = !!archived?.length;
    const index = any && view === "archived" ? 1 : 0;
    const from = useSwitchFrom(index);
    const shown = index === 1 ? archived : other;
    return (
        <div className="chat space-y-4">
            <NewGroupButton />
            <section className="space-y-1.5">
                {any ? (
                    <div className="pb-1.5">
                        <Segmented
                            size="lg"
                            value={index === 1 ? "archived" : "other"}
                            onChange={(v) => setView(v === "archived" ? v : "")}
                            choices={[
                                { value: "other", label: t("chat.otherChannels") },
                                { value: "archived", label: t("chat.archived") },
                            ]}
                        />
                    </div>
                ) : (
                    <SectionLabel>{t("chat.otherChannels")}</SectionLabel>
                )}
                <div key={index} className={slideFrom(from, index)}>
                    {shown?.length === 0 ? (
                        <EmptyState
                            title={t("chat.noOther")}
                            body={t("chat.noOtherBody")}
                            icon={Hash}
                        />
                    ) : (
                        <ListCard>
                            {shown
                                ? shown.map((c) => <ChannelRow key={c.id} channel={c} />)
                                : [0, 1, 2].map((i) => <ListRowSkeleton key={i} withLeading />)}
                        </ListCard>
                    )}
                </div>
            </section>
        </div>
    );
}
