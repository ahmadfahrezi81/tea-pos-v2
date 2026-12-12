import { Sheet, SheetMenu } from "@tea-pos/ui/Sheet";
import type { EmojiName } from "@tea-pos/ui/Emoji";
import { Trash2 } from "lucide-react";
import { useState, type ReactNode } from "react";

import { ConfirmSheet } from "./FormFooter";
import { HeaderActions } from "./HeaderActions";

/**
 * The header's ⋯ on an edit screen: a sheet named after the thing with one red row, then a
 * confirm sheet. Tasks, a store and a finance line use it (task 104).
 */
export function RemoveMenu({
    title,
    label,
    busyLabel,
    confirmTitle,
    confirmMessage,
    emoji,
    onConfirm,
    disabled,
    children,
}: {
    title: string;
    label: string;
    busyLabel?: string;
    confirmTitle: string;
    confirmMessage: string;
    emoji: EmojiName;
    onConfirm: () => Promise<unknown>;
    /** Passed to the confirm sheet: what it asks for before removing. */
    disabled?: boolean;
    children?: ReactNode;
}) {
    const [menu, setMenu] = useState(false);
    const [confirming, setConfirming] = useState(false);
    return (
        <>
            <HeaderActions actions={[{ kind: "more", onClick: () => setMenu(true) }]} />
            <Sheet open={menu} onClose={() => setMenu(false)} title={title}>
                <SheetMenu
                    rows={[
                        {
                            icon: Trash2,
                            label,
                            danger: true,
                            onClick: () => {
                                setMenu(false);
                                setConfirming(true);
                            },
                        },
                    ]}
                />
                <div className="h-3" />
            </Sheet>
            <ConfirmSheet
                open={confirming}
                title={confirmTitle}
                message={confirmMessage}
                emoji={emoji}
                tone="red"
                label={label}
                busyLabel={busyLabel}
                onConfirm={onConfirm}
                onCancel={() => setConfirming(false)}
                disabled={disabled}
            >
                {children}
            </ConfirmSheet>
        </>
    );
}
