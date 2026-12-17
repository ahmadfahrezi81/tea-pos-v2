import { lazySheet } from "@tea-pos/ui/lazySheet";

/** The emoji picker, fetched when the phone is idle: the short list loads with it, never with the first screen. */
export const EmojiPicker = lazySheet(() => import("./PickerView").then((m) => m.PickerView));
