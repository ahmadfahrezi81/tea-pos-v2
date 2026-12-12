import { useChatChannels } from "@tea-pos/api-client/chat";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useSlug } from "@tea-pos/shell/tenant";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { Sheet } from "@tea-pos/ui/Sheet";
import { useNavigate } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { useState } from "react";

import { channelName, KIND_ICON } from "./labels";

export type ShareLink = { kind: "day" | "pay_period" | "payout"; id: string };
export type ShareForward = { channel: string; message: string };

/**
 * Share a backoffice screen (Step 75), or forward a message (task 089): the sheet only picks the
 * chat; the message is written on the next page (task 105: typing in a sheet lags).
 */
export default function ShareSheet({
    link,
    forward,
    open,
    onClose,
}: {
    link?: ShareLink;
    forward?: ShareForward;
    open: boolean;
    onClose: () => void;
}) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const navigate = useNavigate();
    const channels = useChatChannels(slug).data?.channels ?? [];
    const [q, setQ] = useState("");

    // Where I can write: my chats, not the app's own inbox, nothing read only.
    const mine = channels.filter((c) => c.mine && !c.readOnly);
    const needle = q.trim().toLocaleLowerCase(locale);
    const shown = needle
        ? mine.filter((c) => channelName(c, t).toLocaleLowerCase(locale).includes(needle))
        : mine;

    return (
        <Sheet open={open} onClose={onClose} title={t(forward ? "chat.forwardTo" : "chat.shareTo")}>
            <div className="chat space-y-3 pb-2">
                <SearchBox
                    value={q}
                    onChange={setQ}
                    placeholder={t("chat.search")}
                    clearLabel={t("common.close")}
                />
                <div className="max-h-[55vh] overflow-y-auto rounded-xl bg-white">
                    {shown.map((c) => {
                        const Icon = KIND_ICON[c.kind];
                        return (
                            <button
                                key={c.id}
                                type="button"
                                onClick={() => {
                                    onClose();
                                    void navigate({
                                        to: `/${slug}/chats/${c.id}/share`,
                                        search: link
                                            ? { kind: link.kind, id: link.id }
                                            : { from: forward?.channel, message: forward?.message },
                                    });
                                }}
                                className="flex min-h-14 w-full items-center gap-3 px-3 py-2.5 text-left active:bg-gray-100"
                            >
                                <span className="flex size-9 items-center justify-center rounded-full bg-gray-100 text-gray-700">
                                    <Icon size={18} />
                                </span>
                                <span className="min-w-0 flex-1 truncate text-[16px] font-medium text-gray-900">
                                    {channelName(c, t)}
                                </span>
                                <ChevronRight size={20} className="text-gray-600" />
                            </button>
                        );
                    })}
                </div>
            </div>
        </Sheet>
    );
}
