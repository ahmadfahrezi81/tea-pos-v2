import { useChatChannels } from "@tea-pos/api-client/chat";
import { useT } from "@tea-pos/i18n/react";
import { useSlug } from "@tea-pos/shell/tenant";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { ListCard, ListRowSkeleton } from "@tea-pos/ui/ListRow";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Hash } from "lucide-react";

import { ChannelRow } from "./ChannelRow";
import { NewGroupButton } from "./groups";
import { channelName } from "./labels";

/** A chat admin's page, out of everyone's Chats: a new group, and the channels not theirs, opened to read, followed to be told. */
export default function ManageScreen() {
    const t = useT();
    const { data } = useChatChannels(useSlug(), true);
    // Stores' first, then groups, by name.
    const other = data?.channels
        .filter((c) => !c.mine && c.kind !== "personal")
        .sort(
            (a, b) =>
                b.kind.localeCompare(a.kind) || channelName(a, t).localeCompare(channelName(b, t)),
        );
    return (
        <div className="chat space-y-4">
            <NewGroupButton />
            <section className="space-y-1.5">
                <SectionLabel>{t("chat.otherChannels")}</SectionLabel>
                {other?.length === 0 ? (
                    <EmptyState
                        title={t("chat.noOther")}
                        body={t("chat.noOtherBody")}
                        icon={Hash}
                    />
                ) : (
                    <ListCard>
                        {other
                            ? other.map((c) => <ChannelRow key={c.id} channel={c} />)
                            : [0, 1, 2].map((i) => <ListRowSkeleton key={i} withLeading />)}
                    </ListCard>
                )}
            </section>
        </div>
    );
}
