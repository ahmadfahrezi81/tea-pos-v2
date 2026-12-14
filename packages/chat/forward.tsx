import type { components } from "@tea-pos/api-client";
import { formatDateTime } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useSlug } from "@tea-pos/shell/tenant";
import { Avatar } from "@tea-pos/ui/Avatar";
import { ImagePreview } from "@tea-pos/ui/ImagePreview";
import { useNavigate } from "@tanstack/react-router";
import { ChevronRight, Forward, Link2 } from "lucide-react";
import { useState } from "react";

import { eventText } from "./events";
import { channelName, KIND_ICON } from "./labels";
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
    const text = fw.event ? eventText(fw, t, locale) : fw.body;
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
