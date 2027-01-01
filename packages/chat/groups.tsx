import { $api, api } from "@tea-pos/api-client";
import { useMe } from "@tea-pos/api-client/me";
import { STALE } from "@tea-pos/api-client/query";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { useSlug, useTenant } from "@tea-pos/shell/tenant";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { Avatar } from "@tea-pos/ui/Avatar";
import { TextInput } from "@tea-pos/ui/form/TextInput";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { TickMark } from "@tea-pos/ui/TickMark";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Plus } from "lucide-react";
import { useState } from "react";

import { ChannelFace } from "./ChannelFace";

// Groups and Follow (task 070): made and run by chat admins.

/** A chat admin: makes groups, opens any channel, follows. */
export function useChatAdmin() {
    return useTenant()?.tenant.access.chat === "admin";
}

/** Everyone with a chat level, and (with a group) who is in it. */
function useChatPeople(group?: string) {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/chat/people",
        { params: { path: { tenant }, query: group ? { group } : {} } },
        { enabled: !!tenant, staleTime: STALE.QUICK, meta: { live: ["chat"] } },
    );
}

/** After a group or follow change: every chat query reads again. */
function useRefetchChat() {
    const queryClient = useQueryClient();
    return () =>
        void queryClient.invalidateQueries({
            predicate: (q) =>
                String(q.queryKey[1] ?? "").includes("/chat/") || q.queryKey[0] === "chat-messages",
        });
}

function useCreateGroup() {
    const tenant = useSlug();
    const refetch = useRefetchChat();
    return useApiMutation(
        async (body: { name: string; members: string[] }, headers) => {
            const { data, error } = await api.POST("/tenants/{tenant}/chat/groups", {
                params: { path: { tenant } },
                body,
                headers,
            });
            if (error) throw error;
            return data;
        },
        { onSuccess: refetch },
    );
}

export function useUpdateGroup(id: string) {
    const tenant = useSlug();
    const refetch = useRefetchChat();
    return useApiMutation(
        async (body: { name?: string; archived?: boolean }, headers) => {
            const { error } = await api.PATCH("/tenants/{tenant}/chat/groups/{id}", {
                params: { path: { tenant, id } },
                body,
                headers,
            });
            if (error) throw error;
        },
        { onSuccess: refetch },
    );
}

export function useSetGroupMembers(id: string) {
    const tenant = useSlug();
    const refetch = useRefetchChat();
    return useApiMutation(
        async (body: { members: string[] }, headers) => {
            const { error } = await api.PUT("/tenants/{tenant}/chat/groups/{id}/members", {
                params: { path: { tenant, id } },
                body,
                headers,
            });
            if (error) throw error;
        },
        { onSuccess: refetch },
    );
}

export function useFollow(id: string) {
    const tenant = useSlug();
    const refetch = useRefetchChat();
    return useApiMutation(
        async ({ on }: { on: boolean }, headers) => {
            const opts = { params: { path: { tenant, id } }, headers };
            const { error } = on
                ? await api.PUT("/tenants/{tenant}/chat/channels/{id}/follow", opts)
                : await api.DELETE("/tenants/{tenant}/chat/channels/{id}/follow", opts);
            if (error) throw error;
        },
        { onSuccess: refetch },
    );
}

/** The tenant's chat people, ticked; searchable once the list is long. */
export function PeoplePicker({
    picked,
    onChange,
    group,
}: {
    picked: string[] | null;
    onChange: (ids: string[]) => void;
    /** Start from who is in this group. */
    group?: string;
}) {
    const t = useT();
    const locale = useLocale();
    const { data } = useChatPeople(group);
    const [search, setSearch] = useState("");
    if (!data) return <Skeleton className="h-40 rounded-2xl" />;
    const ids = picked ?? data.people.filter((p) => p.in).map((p) => p.id);
    const q = search.trim().toLowerCase();
    const people = [...data.people]
        .sort((a, b) => a.name.localeCompare(b.name, locale))
        .filter((p) => !q || p.name.toLowerCase().includes(q));
    return (
        <div className="space-y-2">
            {data.people.length > 8 && (
                <SearchBox
                    value={search}
                    onChange={setSearch}
                    placeholder={t("chat.searchPeople")}
                    clearLabel={t("common.close")}
                />
            )}
            <SectionLabel>{`${t("chat.members")} (${ids.length})`}</SectionLabel>
            <div>
                {people.map((p) => {
                    const on = ids.includes(p.id);
                    return (
                        <button
                            key={p.id}
                            type="button"
                            onClick={() =>
                                onChange(on ? ids.filter((x) => x !== p.id) : [...ids, p.id])
                            }
                            className="flex w-full items-center gap-3 border-b border-slate-100 py-2.5 text-left last:border-b-0 active:opacity-70"
                        >
                            <Avatar url={p.avatar} size={32} />
                            <span className="min-w-0 flex-1 truncate text-[16px] text-gray-900">
                                {p.name}
                            </span>
                            <TickMark on={on} />
                        </button>
                    );
                })}
            </div>
        </div>
    );
}

/** Opens the New group page, in the Office's Settings; `person` starts ticked. */
export function NewGroupButton({ person }: { person?: string }) {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    return (
        <button
            type="button"
            onClick={() =>
                void navigate({
                    to: `/${slug}/settings/channels/new-group`,
                    search: (person ? { person } : {}) as never,
                })
            }
            className="flex w-full items-center gap-3 rounded-2xl bg-white px-4 py-3.5 text-left active:opacity-70"
        >
            <ChannelFace kind="group" size={44} icon={Plus} />
            <span className="text-[16px] font-medium text-gray-900">{t("chat.newGroup")}</span>
        </button>
    );
}

/** A new group on its own page: its name, its people (me ticked to start), then into it. */
export function NewGroupScreen() {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    const me = useMe().data?.user?.id ?? "";
    const create = useCreateGroup();
    const [name, setName] = useState("");
    const [person] = useSearchParam("person");
    const [picked, setPicked] = useState([...new Set([me, person])].filter(Boolean));
    return (
        <div className="chat space-y-4 pb-6">
            <TextInput
                value={name}
                onChange={setName}
                placeholder={t("chat.groupName")}
                maxLength={60}
                autoFocus
            />
            <PeoplePicker picked={picked} onChange={setPicked} />
            <FormFooter
                label={t("chat.createGroup")}
                disabled={!name.trim()}
                onSubmit={async () => {
                    const out = await create.mutateAsync({ name: name.trim(), members: picked });
                    if (out) void navigate({ to: `/${slug}/chats/${out.id}`, replace: true });
                }}
            />
        </div>
    );
}
