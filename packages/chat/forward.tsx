import { $api, type components } from "@tea-pos/api-client";
import { formatDateTime } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useSlug } from "@tea-pos/shell/tenant";
import { Avatar } from "@tea-pos/ui/Avatar";
import { ImagePreview } from "@tea-pos/ui/ImagePreview";
import { useNavigate } from "@tanstack/react-router";
import { ChevronRight, Forward, Link2, X } from "lucide-react";
import { useEffect, useState } from "react";

import { eventText } from "./events";
import { channelName, KIND_ICON } from "./labels";
import { plainText } from "./marks";
import { hasScreen, ScreenCard } from "./screens";
import { SystemFace } from "./SystemFace";
import { withEmoji } from "./emoji/Twemoji";

type ChatForward = components["schemas"]["ChatForward"];

/**
 * A forwarded message's card (task 089), as Slack's: who wrote it and when, a few lines of it,
 * its first photo and its screen, then where it is, which opens it for someone in that chat.
 */
export function ForwardCard({ fw }: { fw: ChatForward }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const navigate = useNavigate();
    const [photo, setPhoto] = useState(false);
    const Icon = KIND_ICON[fw.channelKind];
    const where = channelName({ kind: fw.channelKind, name: fw.channelName }, t);
    const text = fw.event ? eventText(fw, t, locale) : plainText(fw.body);
    const open = () =>
        void navigate({
            to: fw.root
                ? `/${slug}/chats/${fw.channelId}/thread/${fw.root}`
                : `/${slug}/chats/${fw.channelId}`,
            search: { m: fw.messageId } as never,
        });
    return (
        <div className="mt-1.5 overflow-hidden rounded-xl border border-slate-200 bg-white">
            <div className="space-y-1.5 border-l-4 border-slate-300 px-3 py-2.5">
                <p className="flex items-center gap-1 text-[12px] font-semibold text-gray-700">
                    {fw.linked ? (
                        <Link2 size={13} strokeWidth={2.5} />
                    ) : (
                        <Forward size={13} strokeWidth={2.5} />
                    )}
                    {t(fw.linked ? "chat.linkedMessage" : "chat.forwardedFrom")}
                </p>
                <div className="flex items-center gap-2">
                    {fw.event ? <SystemFace size={20} /> : <Avatar url={fw.avatar} size={20} />}
                    <span className="min-w-0 truncate text-[14px] font-bold text-gray-900">
                        {fw.author || t("chat.system")}
                    </span>
                    <span className="shrink-0 text-[12px] text-gray-700">
                        {formatDateTime(fw.at, locale)}
                    </span>
                </div>
                {text && (
                    <p className="line-clamp-3 whitespace-pre-wrap text-[15px] leading-5 text-gray-900">
                        {withEmoji(text)}
                    </p>
                )}
                {fw.photo && (
                    <button
                        type="button"
                        onClick={(e) => {
                            e.stopPropagation();
                            setPhoto(true);
                        }}
                        className="block overflow-hidden rounded-lg"
                    >
                        <img
                            src={fw.photo.previewUrl}
                            alt={t("chat.photo")}
                            loading="lazy"
                            className="max-h-40 object-cover"
                        />
                    </button>
                )}
                {fw.link && hasScreen(fw.link) && <ScreenCard link={fw.link} />}
                {fw.open ? (
                    <button
                        type="button"
                        onClick={(e) => {
                            e.stopPropagation();
                            open();
                        }}
                        className="flex w-full items-center gap-1.5 pt-0.5 text-left text-[13px] font-semibold text-brand active:opacity-70"
                    >
                        <Icon size={14} />
                        <span className="min-w-0 flex-1 truncate">
                            {t("chat.forwardedIn").replace("{name}", where)}
                        </span>
                        <ChevronRight size={16} />
                    </button>
                ) : (
                    <p className="flex items-center gap-1.5 pt-0.5 text-[13px] text-gray-700">
                        <Icon size={14} />
                        <span className="min-w-0 truncate">
                            {t("chat.forwardedIn").replace("{name}", where)}
                        </span>
                    </p>
                )}
            </div>
            {fw.photo && photo && (
                <ImagePreview
                    open
                    onClose={() => setPhoto(false)}
                    src={fw.photo.url}
                    title={t("chat.photo")}
                />
            )}
        </div>
    );
}

// A message's link as Copy link writes it (Go's messageLink, handler/chat_forward.go).
const MESSAGE_LINK =
    /https?:\/\/[^\s/]+\/[a-z0-9-]+\/chats\/[0-9a-f-]{36}(?:\/thread\/[0-9a-f-]{36})?\?m=[0-9a-f-]{36}/;

/** The first message link in a text, or "". */
export function messageLinkIn(text: string): string {
    return text.includes("?m=") ? (MESSAGE_LINK.exec(text)?.[0] ?? "") : "";
}

/**
 * A pasted message link's card above the message box (task 124): the card sending gives, ✕ on
 * its top-right corner. onFound gets "Name in Chat" for the text; nothing for a link the person
 * can't read.
 */
export function LinkPreview({
    link,
    onFound,
    onDrop,
}: {
    link: string;
    onFound: (label: string) => void;
    onDrop: () => void;
}) {
    const t = useT();
    const slug = useSlug();
    const { data } = $api.useQuery(
        "get",
        "/tenants/{tenant}/chat/preview",
        { params: { path: { tenant: slug }, query: { link } } },
        { staleTime: Infinity, retry: false },
    );
    const label = data
        ? t("chat.linkLabel")
              .replace("{name}", data.author || t("chat.system"))
              .replace("{chat}", channelName({ kind: data.channelKind, name: data.channelName }, t))
        : "";
    useEffect(() => {
        if (label) onFound(label);
    }, [label, onFound]);
    if (!data) return null;
    return (
        <div className="relative mb-1.5">
            <div className="-mt-1.5 max-h-40 overflow-hidden">
                <ForwardCard fw={data} />
            </div>
            <button
                onPointerDown={(e) => e.preventDefault()}
                onClick={onDrop}
                aria-label={t("common.close")}
                className="absolute right-1.5 top-1.5 flex size-7 items-center justify-center rounded-full bg-gray-900/80 text-white active:opacity-70"
            >
                <X size={15} strokeWidth={3} />
            </button>
        </div>
    );
}
