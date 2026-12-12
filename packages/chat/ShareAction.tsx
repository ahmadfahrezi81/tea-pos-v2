import { loadArea } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { HeaderActions } from "@tea-pos/shell/HeaderActions";
import { useTenant } from "@tea-pos/shell/tenant";
import { Sheet, SheetMenu } from "@tea-pos/ui/Sheet";
import { Share2, type LucideIcon } from "lucide-react";
import { lazy, Suspense, useState } from "react";

import type { ShareLink } from "./ShareSheet";

// The sheet and chat's words load only when Share is tapped.
const ShareSheet = lazy(async () => {
    await loadArea("chat");
    return import("./ShareSheet");
});

type MoreRow = { icon: LucideIcon; label: string; onClick: () => void };

/**
 * Share, for anyone with chat (Step 75): in the screen's header, or (`inline`) a small icon in the
 * page, where a tab's root keeps its header for the account photo alone (task 077). With `more`,
 * the header's ⋯ instead: a sheet named `title` with Share and those rows (task 106).
 */
export function ShareAction({
    link,
    inline,
    title,
    more = [],
}: {
    link: ShareLink;
    inline?: boolean;
    title?: string;
    more?: MoreRow[];
}) {
    const t = useT();
    const hasChat = !!useTenant()?.tenant.access.chat;
    const [open, setOpen] = useState(false);
    const [asked, setAsked] = useState(false);
    const [menu, setMenu] = useState(false);
    if (!hasChat && !more.length) return null;
    const show = () => {
        setAsked(true);
        setOpen(true);
    };
    return (
        <>
            {more.length > 0 ? (
                <>
                    <HeaderActions actions={[{ kind: "more", onClick: () => setMenu(true) }]} />
                    <Sheet
                        open={menu}
                        onClose={() => setMenu(false)}
                        title={title ?? t("shell.moreActions")}
                    >
                        <SheetMenu
                            rows={[
                                hasChat && { icon: Share2, label: t("shell.share"), onClick: show },
                                ...more,
                            ].map(
                                (r) =>
                                    r && {
                                        ...r,
                                        onClick: () => {
                                            setMenu(false);
                                            r.onClick();
                                        },
                                    },
                            )}
                        />
                    </Sheet>
                </>
            ) : inline ? (
                <button
                    type="button"
                    onClick={show}
                    aria-label={t("shell.share")}
                    className="-my-1.5 inline-flex size-7 items-center justify-center rounded-lg text-gray-600 active:bg-slate-100"
                >
                    <Share2 size={16} />
                </button>
            ) : (
                <HeaderActions actions={[{ kind: "share", onClick: show }]} />
            )}
            {asked && (
                <Suspense fallback={null}>
                    <ShareSheet link={link} open={open} onClose={() => setOpen(false)} />
                </Suspense>
            )}
        </>
    );
}
