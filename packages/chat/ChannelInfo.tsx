import { $api, api, type components } from "@tea-pos/api-client";
import { STALE } from "@tea-pos/api-client/query";
import { formatCount } from "@tea-pos/format";
import type { MessageKey } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { ConfirmSheet } from "@tea-pos/shell/FormFooter";
import { HeaderActions, HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { NameForm } from "@tea-pos/shell/NameForm";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { ActionButton } from "@tea-pos/ui/ActionButton";
import { Avatar } from "@tea-pos/ui/Avatar";
import { Badge } from "@tea-pos/ui/Badge";
import { ImagePreview } from "@tea-pos/ui/ImagePreview";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Sheet } from "@tea-pos/ui/Sheet";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate, useRouter } from "@tanstack/react-router";
import {
    Archive,
    ArchiveRestore,
    BellOff,
    Eraser,
    Pencil,
    UserPlus,
    type LucideIcon,
} from "lucide-react";
import { useState, type ReactNode } from "react";

import {
    PeoplePicker,
    useChatAdmin,
    useFollow,
    useSetGroupMembers,
    useUpdateGroup,
} from "./groups";
import { channelName, KIND_ICON } from "./labels";
import { LinkCard } from "./links";
import { useChannel } from "./queries";

type Channel = components["schemas"]["ChatChannelOutputBody"];
type Member = Channel["members"][number];

/** Me first, then by name; a chat admin only following it is not one of its people. */
function sorted(members: Member[], me: string, locale: string): Member[] {
    return members
        .filter((m) => !m.follower)
        .sort((a, b) => +(b.id === me) - +(a.id === me) || a.name.localeCompare(b.name, locale));
}

/** "12 members", as the header and the info page say it. */
const memberCount = (n: number, t: ReturnType<typeof useT>) =>
    n === 1 ? t("chat.oneMember") : t("chat.memberCount").replace("{n}", formatCount(n));

/**
 * The channel in the header, as WhatsApp: its icon, its name, how many are in it. Its name and
 * the ⋯ at the top right open its info page (task 078).
 */
export function ChannelHeader({ channel, me }: { channel: Channel; me: string }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const navigate = useNavigate();
    const Icon = KIND_ICON[channel.kind];
    const members = sorted(channel.members, me, locale);
    const personal = channel.kind === "personal";
    const who = personal ? t("chat.onlyYou") : memberCount(members.length, t);
    const info = `/${slug}/chats/${channel.id}/info`;
    return (
        <>
            <HeaderTitle onClick={personal ? undefined : () => void navigate({ to: info })}>
                <span className="flex min-w-0 items-center gap-2.5">
                    <span className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-slate-200">
                        <Icon size={18} className="text-gray-900" />
                    </span>
                    <span className="min-w-0 flex-1">
                        <span className="block truncate text-lg font-bold leading-tight">
                            {channelName(channel, t)}
                        </span>
                        <span className="block truncate text-sm font-normal tracking-normal text-gray-900">
                            {who}
                        </span>
                    </span>
                </span>
            </HeaderTitle>
            {!personal && (
                <HeaderActions
                    actions={[
                        { kind: "search", to: `/${slug}/chats/${channel.id}/search` },
                        { kind: "more", to: info },
                    ]}
                />
            )}
        </>
    );
}

/** A chat's photos and shared screens, read when its info opens. */
function useMedia(id: string) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/chat/channels/{id}/media",
        { params: { path: { tenant, id } } },
        { enabled: !!tenant, staleTime: STALE.QUICK, meta: { live: ["chat"] } },
    );
}

const FEW_MEMBERS = 3;
const FEW_PHOTOS = 4;
const FEW_SHARED = 2;

/**
 * A chat's info, a page of its own (task 078): who is in it and how much was said, then a short
 * look at its people, its photos and what was shared, each with See all opening its own page
 * (as WhatsApp); the actions at the bottom, each only for who may.
 */
export default function ChannelInfoScreen({ channelId }: { channelId: string }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const navigate = useNavigate();
    const { data: channel } = useChannel(slug, channelId);
    const { data: media } = useMedia(channelId);
    const [photo, setPhoto] = useState<string | null>(null);
    if (!channel)
        return (
            <div className="space-y-3">
                <Skeleton className="h-28 rounded-2xl" />
                <Skeleton className="h-48 rounded-2xl" />
            </div>
        );
    const Icon = KIND_ICON[channel.kind];
    const personal = channel.kind === "personal";
    const members = sorted(channel.members, "", locale);
    const photos = media?.photos ?? [];
    const shared = media?.shared ?? [];
    const open = (part: string) => () =>
        void navigate({ to: `/${slug}/chats/${channelId}/info/${part}` });
    return (
        <div className="chat space-y-5 pb-6">
            <div className="flex items-center gap-3 rounded-2xl bg-white p-4">
                <span className="flex size-12 shrink-0 items-center justify-center rounded-xl bg-slate-100">
                    <Icon size={24} className="text-gray-900" />
                </span>
                <span className="min-w-0 flex-1">
                    <span className="block truncate text-lg font-bold text-gray-900">
                        {channelName(channel, t)}
                    </span>
                    <span className="block text-sm text-gray-900">
                        {[
                            personal ? t("chat.onlyYou") : memberCount(members.length, t),
                            t(
                                channel.messages === 1 ? "chat.oneMessage" : "chat.messageCount",
                            ).replace("{n}", formatCount(channel.messages ?? 0)),
                        ].join(" · ")}
                    </span>
                    {channel.archived && (
                        <span className="block text-sm text-gray-600">
                            {t("chat.archivedGroup")}
                        </span>
                    )}
                </span>
            </div>

            {!personal && (
                <Section
                    title={`${t("chat.members")} · ${members.length}`}
                    more={members.length > FEW_MEMBERS}
                    onMore={open("members")}
                >
                    <MemberList members={members.slice(0, FEW_MEMBERS)} />
                </Section>
            )}

            {photos.length > 0 && (
                <Section
                    title={`${t("chat.photos")} · ${formatCount(photos.length)}`}
                    more={photos.length > FEW_PHOTOS}
                    onMore={open("photos")}
                >
                    <PhotoGrid photos={photos.slice(0, FEW_PHOTOS)} onOpen={setPhoto} />
                </Section>
            )}

            {shared.length > 0 && (
                <Section
                    title={`${t("chat.shared")} · ${formatCount(shared.length)}`}
                    more={shared.length > FEW_SHARED}
                    onMore={open("shared")}
                >
                    <SharedList shared={shared.slice(0, FEW_SHARED)} />
                </Section>
            )}

            {photo && <ImagePreview open onClose={() => setPhoto(null)} src={photo} title="" />}
            {/* What changes the chat, at the bottom, each only for who may (owner: no ⋯ here). */}
            <InfoActions channel={channel} />
        </div>
    );
}

type Media = components["schemas"]["ChatMediaOutputBody"];

function PhotoGrid({ photos, onOpen }: { photos: Media["photos"]; onOpen: (url: string) => void }) {
    return (
        <div className="grid grid-cols-4 gap-1.5 rounded-2xl bg-white p-1.5">
            {photos.map((p, i) => (
                <button
                    key={i}
                    type="button"
                    onClick={() => onOpen(p.url)}
                    className="aspect-square overflow-hidden rounded-lg bg-slate-200"
                >
                    {p.previewUrl && (
                        <img
                            src={p.previewUrl}
                            alt=""
                            loading="lazy"
                            className="size-full object-cover"
                        />
                    )}
                </button>
            ))}
        </div>
    );
}

function SharedList({ shared }: { shared: Media["shared"] }) {
    return (
        <div className="divide-y divide-slate-100 rounded-2xl bg-white px-4">
            {shared.map((m) => m.link && <LinkCard key={m.id} link={m.link} flat />)}
        </div>
    );
}

function MemberList({ members }: { members: Member[] }) {
    const t = useT();
    return (
        <div className="rounded-2xl bg-white px-4">
            {members.map((m) => (
                <div
                    key={m.id}
                    className="flex items-center gap-3 border-b border-slate-100 py-2.5 last:border-b-0"
                >
                    <Avatar url={m.avatar} size={32} />
                    <span className="min-w-0 flex-1 truncate text-[16px] text-gray-900">
                        {m.name}
                    </span>
                    {m.vip && (
                        <Badge tone="brand" size="sm">
                            {t("chat.vip")}
                        </Badge>
                    )}
                </div>
            ))}
        </div>
    );
}

/** See all of a chat's photos: their own page. */
export function ChannelPhotos({ channelId }: { channelId: string }) {
    const { data: media } = useMedia(channelId);
    const [photo, setPhoto] = useState<string | null>(null);
    if (!media) return <Skeleton className="h-48 rounded-2xl" />;
    return (
        <div className="chat pb-6">
            <PhotoGrid photos={media.photos} onOpen={setPhoto} />
            {photo && <ImagePreview open onClose={() => setPhoto(null)} src={photo} title="" />}
        </div>
    );
}

/** See all of what a chat shared: its own page. */
export function ChannelShared({ channelId }: { channelId: string }) {
    const { data: media } = useMedia(channelId);
    if (!media) return <Skeleton className="h-48 rounded-2xl" />;
    return (
        <div className="chat pb-6">
            <SharedList shared={media.shared} />
        </div>
    );
}

/** See all of a chat's people, with a search: its own page. */
export function ChannelMembers({ channelId }: { channelId: string }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const { data: channel } = useChannel(slug, channelId);
    const [q, setQ] = useState("");
    if (!channel) return <Skeleton className="h-48 rounded-2xl" />;
    const needle = q.trim().toLocaleLowerCase(locale);
    const members = sorted(channel.members, "", locale).filter(
        (m) => !needle || m.name.toLocaleLowerCase(locale).includes(needle),
    );
    return (
        <div className="chat space-y-3 pb-6">
            <SearchBox
                value={q}
                onChange={setQ}
                placeholder={t("chat.searchPeople")}
                clearLabel={t("common.close")}
            />
            <MemberList members={members} />
        </div>
    );
}

/** A group's name, typed on its own page. */
export function ChannelName({ channelId }: { channelId: string }) {
    const t = useT();
    const slug = useSlug();
    const router = useRouter();
    const { data: channel } = useChannel(slug, channelId);
    const update = useUpdateGroup(channelId);
    if (!channel) return <Skeleton className="h-16 rounded-2xl" />;
    return (
        <div className="chat">
            <NameForm
                initial={channel.name ?? ""}
                placeholder={t("chat.groupName")}
                onSave={async (name) => {
                    await update.mutateAsync({ name });
                    router.history.back();
                }}
            />
        </div>
    );
}

function Section({
    title,
    more,
    onMore,
    children,
}: {
    title: string;
    more: boolean;
    onMore: () => void;
    children: ReactNode;
}) {
    const t = useT();
    return (
        <section className="space-y-1.5">
            <div className="flex items-center justify-between pr-1">
                <SectionLabel>{title}</SectionLabel>
                {more && (
                    <button
                        type="button"
                        onClick={onMore}
                        className="text-sm font-semibold text-brand"
                    >
                        {t("chat.seeAll")}
                    </button>
                )}
            </div>
            {children}
        </section>
    );
}

/** Empties the chat for everyone (the owner only); nothing is deleted, only hidden. */
function useClearChat(id: string) {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useApiMutation(
        async (_: object, headers) => {
            const { error } = await api.POST("/tenants/{tenant}/chat/channels/{id}/clear", {
                params: { path: { tenant, id } },
                headers,
            });
            if (error) throw error;
        },
        {
            onSuccess: () =>
                void queryClient.invalidateQueries({
                    predicate: (q) =>
                        String(q.queryKey[1] ?? "").includes("/chat/") ||
                        q.queryKey[0] === "chat-messages",
                }),
        },
    );
}

/**
 * What changes the chat, at the bottom of its info, each only for who may. Rename, members and archive: a chat
 * admin, on a group. Unfollow: a chat admin following a chat they are not in. Clear: the owner.
 */
function InfoActions({ channel }: { channel: Channel }) {
    const t = useT();
    const admin = useChatAdmin();
    const { owner } = useAccess();
    const [view, setView] = useState<"menu" | "members" | "clear">("menu");
    const navigate = useNavigate();
    const slug = useSlug();
    const update = useUpdateGroup(channel.id);
    const setMembers = useSetGroupMembers(channel.id);
    const follow = useFollow(channel.id);
    const clear = useClearChat(channel.id);
    const [picked, setPicked] = useState<string[] | null>(null);
    const group = admin && channel.kind === "group";
    const close = () => setView("menu");
    const back = close;
    const rows: { icon: LucideIcon; label: MessageKey; onClick: () => void; danger?: boolean }[] = [
        ...(group
            ? [
                  {
                      icon: Pencil,
                      label: "chat.rename" as MessageKey,
                      onClick: () => void navigate({ to: `/${slug}/chats/${channel.id}/name` }),
                  },
                  {
                      icon: UserPlus,
                      label: "chat.editMembers" as MessageKey,
                      onClick: () => setView("members"),
                  },
                  {
                      icon: channel.archived ? ArchiveRestore : Archive,
                      label: (channel.archived ? "chat.unarchive" : "chat.archive") as MessageKey,
                      onClick: () => {
                          update.mutate({ archived: !channel.archived });
                          close();
                      },
                  },
              ]
            : []),
        ...(admin && channel.following
            ? [
                  {
                      icon: BellOff,
                      label: "chat.unfollow" as MessageKey,
                      onClick: () => {
                          follow.mutate({ on: false });
                          close();
                      },
                  },
              ]
            : []),
        ...(owner && channel.kind !== "personal"
            ? [
                  {
                      icon: Eraser,
                      label: "chat.clear" as MessageKey,
                      onClick: () => setView("clear"),
                      danger: true,
                  },
              ]
            : []),
    ];
    if (view === "clear")
        return (
            <ConfirmSheet
                title={t("chat.clearConfirm")}
                message={t("chat.clearSub")}
                label={t("chat.clear")}
                tone="gray"
                emoji="sparkles"
                onConfirm={async () => {
                    await clear.mutateAsync({});
                    close();
                }}
                onError={back}
                onCancel={back}
            />
        );
    if (view === "members")
        return (
            <Sheet open onClose={close} onBack={back} title={t("chat.editMembers")}>
                <div className="chat space-y-4 pb-2">
                    <PeoplePicker group={channel.id} picked={picked} onChange={setPicked} />
                    <SaveButton
                        disabled={picked === null}
                        action={async () => {
                            await setMembers.mutateAsync({ members: picked ?? [] });
                            close();
                        }}
                    >
                        {t("chat.save")}
                    </SaveButton>
                </div>
            </Sheet>
        );
    if (rows.length === 0) return null;
    return (
        <div className="overflow-hidden rounded-2xl bg-white">
            {rows.map(({ icon: Icon, label, onClick, danger }) => (
                <button
                    key={label}
                    type="button"
                    onClick={onClick}
                    className={`flex w-full items-center gap-3 border-b border-slate-100 px-4 py-3.5 text-left text-[16px] font-medium last:border-b-0 active:bg-slate-50 ${danger ? "text-red-600" : "text-gray-900"}`}
                >
                    <Icon size={20} className={danger ? "text-red-600" : "text-gray-700"} />
                    {t(label)}
                </button>
            ))}
        </div>
    );
}

function SaveButton({
    disabled,
    action,
    children,
}: {
    disabled: boolean;
    action: () => Promise<unknown>;
    children: ReactNode;
}) {
    return (
        <ActionButton
            disabled={disabled}
            action={action}
            resetOnSuccess
            className="w-full rounded-xl bg-brand py-3 text-[16px] font-semibold text-white disabled:opacity-40"
        >
            {children}
        </ActionButton>
    );
}
