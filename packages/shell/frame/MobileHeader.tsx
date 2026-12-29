import { useT } from "@tea-pos/i18n/react";
import { Picture } from "@tea-pos/ui/Picture";
import { ArrowLeft, UserCircle, X } from "lucide-react";

import { useAppUpdate } from "./update/AppUpdate";
import { UpdateHeader } from "./update/UpdateHeader";

interface MobileHeaderProps {
    title: string;
    isSubPage: boolean;
    /** An X in place of the back arrow. */
    close: boolean;
    avatarUrl: string | null;
    showAccountIcon: boolean;
    onBack: () => void;
    onAccount?: () => void;
    /** The right slot, filled by the screen's HeaderActions. */
    actionsRef: (el: HTMLDivElement | null) => void;
    /** Where a screen's HeaderTitle goes; while filled, the route's title hides. */
    titleRef: (el: HTMLSpanElement | null) => void;
    /** White, with a hairline under it (chat, task 079). */
    white?: boolean;
}

/**
 * A tab's home: the big title on the left, the avatar (Account) on the right; actions live in the page.
 * A screen under it: back, then the title on one line, the actions on the right.
 */
export function MobileHeader({
    title,
    isSubPage,
    close,
    avatarUrl,
    showAccountIcon,
    onBack,
    onAccount,
    actionsRef,
    titleRef,
    white,
}: MobileHeaderProps) {
    const t = useT();
    const updating = useAppUpdate().phase !== "idle";
    const titleText = (
        <>
            <span className="group-has-[.is-occupied]:hidden">{title}</span>
            <span ref={titleRef} />
        </>
    );
    return (
        // Sticky and opaque: iOS 27 paints the status bar this colour instead of blurring the page under it.
        <header
            data-inner={isSubPage || undefined}
            className={`sticky top-0 z-10 shrink-0 px-4 pb-[17px] pt-[calc(0.75rem_+_env(safe-area-inset-top))] ${white ? "border-b border-slate-200 bg-white" : "bg-slate-100"}`}
        >
            {isSubPage ? (
                <div className="flex items-center gap-2">
                    <button
                        onClick={onBack}
                        className="shrink-0 text-gray-900 active:scale-95 py-1"
                        aria-label={t(close ? "common.close" : "common.back")}
                    >
                        {close ? (
                            <X size={30} strokeWidth={2.5} />
                        ) : (
                            <ArrowLeft size={30} strokeWidth={2.5} />
                        )}
                    </button>
                    <h1 className="group min-w-0 flex-1 truncate text-2xl font-semibold tracking-tight text-gray-900">
                        {titleText}
                    </h1>
                    <div
                        ref={actionsRef}
                        className="flex shrink-0 items-center justify-end gap-1"
                    />
                </div>
            ) : (
                <>
                    <div className="flex items-center gap-2">
                        {updating ? (
                            <UpdateHeader />
                        ) : (
                            <div className="flex min-w-0 flex-1 items-baseline gap-2">
                                <h1 className="group min-w-0 flex-1 truncate text-3xl font-extrabold tracking-tight text-gray-900">
                                    {titleText}
                                </h1>
                            </div>
                        )}
                        <div
                            ref={actionsRef}
                            className="flex shrink-0 items-center justify-end gap-1"
                        />
                        {showAccountIcon && (
                            <button
                                onClick={onAccount}
                                className="shrink-0 active:scale-95"
                                aria-label={t("shell.account")}
                            >
                                {avatarUrl ? (
                                    <Picture
                                        src={avatarUrl}
                                        className="size-[42px] rounded-xl ring-1 ring-black/10"
                                        fallback={
                                            <UserCircle size={25} className="text-gray-600" />
                                        }
                                    />
                                ) : (
                                    <div className="w-[42px] h-[42px] rounded-xl bg-gray-100 ring-1 ring-black/10 flex items-center justify-center">
                                        <UserCircle size={25} className="text-gray-600" />
                                    </div>
                                )}
                            </button>
                        )}
                    </div>
                </>
            )}
        </header>
    );
}
