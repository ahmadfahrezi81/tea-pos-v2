import { api } from "@tea-pos/api-client";
import { useChatChannels } from "@tea-pos/api-client/chat";
import { useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { useSlug } from "@tea-pos/shell/tenant";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { TextInput } from "@tea-pos/ui/form/TextInput";
import { toast } from "@tea-pos/ui/toast";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate, useRouter } from "@tanstack/react-router";
import { Forward } from "lucide-react";
import { useState } from "react";

import { channelName } from "./labels";
import { LINK_ICON, linkLabel } from "./links";
import { plainText } from "./marks";
import type { Thread } from "./queries";
import type { ShareForward, ShareLink } from "./ShareSheet";
import { withEmoji } from "./emoji/Twemoji";

/** What a share sends, from the page's address. */
export type ShareSearch = {
    kind?: ShareLink["kind"];
    id?: string;
    from?: string;
    message?: string;
};

export function shareSearch(s: Record<string, unknown>): ShareSearch {
    const str = (v: unknown) => (typeof v === "string" && v ? v : undefined);
    const kind = str(s.kind);
    return {
        kind: kind === "day" || kind === "pay_period" || kind === "payout" ? kind : undefined,
        id: str(s.id),
        from: str(s.from),
        message: str(s.message),
    };
}

/** Share or forward into one chat, picked in ShareSheet: what goes, a message if wanted, Send. */
export function ShareScreen({ channelId, search }: { channelId: string; search: ShareSearch }) {
    const t = useT();
    const slug = useSlug();
    const router = useRouter();
    const navigate = useNavigate();
    const queryClient = useQueryClient();
    const channel = useChatChannels(slug).data?.channels.find((c) => c.id === channelId);
    const [text, setText] = useState("");
    const link: ShareLink | undefined =
        search.kind && search.id ? { kind: search.kind, id: search.id } : undefined;
    const forward: ShareForward | undefined =
        search.from && search.message
            ? { channel: search.from, message: search.message }
            : undefined;
    // The forwarded message as the phone already holds it.
    const original = forward
        ? queryClient
              .getQueriesData<Thread>({ queryKey: ["chat-messages", slug] })
              .flatMap(([, d]) => d?.items ?? [])
              .find((m) => m.id === forward.message)
        : undefined;
    const share = useApiMutation(async (body: { text: string }, headers) => {
        const { data, error } = await api.POST("/tenants/{tenant}/chat/channels/{id}/messages", {
            params: { path: { tenant: slug, id: channelId } },
            headers,
            body: { body: body.text, link, forward },
        });
        if (error) throw error;
        return data;
    });
    const name = channel ? channelName(channel, t) : "";
    const Icon = link ? LINK_ICON[link.kind] : Forward;
    return (
        <div className="chat space-y-3">
            <HeaderTitle>
                {t(forward ? "chat.forwardToName" : "chat.shareToName").replace("{name}", name)}
            </HeaderTitle>
            <div className="flex items-start gap-3 rounded-2xl bg-white p-4">
                <span className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-brand/10 text-brand">
                    <Icon size={20} />
                </span>
                <span className="min-w-0 flex-1 self-center">
                    <span className="block text-[16px] font-semibold text-gray-900">
                        {link ? t(linkLabel(link.kind)) : (original?.author ?? t("chat.forward"))}
                    </span>
                    {original?.body && (
                        <span className="line-clamp-2 block text-[15px] text-gray-700">
                            {withEmoji(plainText(original.body))}
                        </span>
                    )}
                </span>
            </div>
            <TextInput
                value={text}
                onChange={setText}
                placeholder={t("chat.shareMessage")}
                autoFocus
            />
            <FormFooter
                label={t(forward ? "chat.forward" : "chat.send")}
                disabled={!link && !forward}
                onSubmit={async () => {
                    await share.mutateAsync({ text: text.trim() });
                    void queryClient.invalidateQueries({
                        predicate: (x) =>
                            String(x.queryKey[1] ?? "").includes("/chat/") ||
                            x.queryKey[0] === "chat-messages",
                    });
                    router.history.back();
                    toast(
                        t(forward ? "chat.forwardedTo" : "chat.sharedTo").replace("{name}", name),
                        {
                            kind: "success",
                            action: {
                                label: t("chat.open"),
                                onClick: () => void navigate({ to: `/${slug}/chats/${channelId}` }),
                            },
                        },
                    );
                }}
            />
        </div>
    );
}
