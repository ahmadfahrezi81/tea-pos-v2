import { expect, test } from "vitest";

import { splitLists } from "./lists";

const lines = (text: string) =>
    splitLists(text).flatMap((b) =>
        b.kind === "text" ? [b.text] : b.items.map((i) => `${i.depth} ${i.marker} ${i.text}`),
    );

test("bullets between two paragraphs", () => {
    const blocks = splitLists("Waiting:\n\n- Rina: Rp 0\n- Budi: Rp 5\n\nThat is all.");
    expect(blocks.map((b) => [b.kind, b.gap])).toEqual([
        ["text", false],
        ["list", true],
        ["text", true],
    ]);
    expect(lines("- Rina\n* Budi\n• Sari")).toEqual(["0 • Rina", "0 • Budi", "0 • Sari"]);
});

test("numbers stay as typed, with lists inside them", () => {
    expect(lines("3. Rina\n   - 80 cups\n   - 2 days\n4) Budi\n   1. first")).toEqual([
        "0 3. Rina",
        "1 ◦ 80 cups",
        "1 ◦ 2 days",
        "0 4) Budi",
        "1 1. first",
    ]);
});

test("never deeper than three levels", () => {
    expect(lines("- a\n  - b\n    - c\n      - d\n- e")).toEqual([
        "0 • a",
        "1 ◦ b",
        "2 ▪ c",
        "2 ▪ d",
        "0 • e",
    ]);
});

test("what only looks like a list stays text", () => {
    for (const text of ["-5 cups", "10.30 opening", "Rp 1.000 - ice", "-", "2026. ", "a\n\nb"])
        expect(splitLists(text)).toEqual([{ kind: "text", text, gap: false }]);
});
