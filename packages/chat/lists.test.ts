import { expect, test } from "vitest";

import { amountsIn, sentencesIn, splitLists } from "./lists";

const lines = (text: string) =>
    splitLists(text).flatMap((b) =>
        b.kind !== "list" ? [b.text] : b.items.map((i) => `${i.depth} ${i.marker} ${i.text}`),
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

test("a quote is its lines together", () => {
    expect(splitLists("Like this:\n> Hi all,\n> be on time.\n\nWhich chat?")).toEqual([
        { kind: "text", text: "Like this:", gap: false },
        { kind: "quote", text: "Hi all,\nbe on time.", gap: false },
        { kind: "text", text: "Which chat?", gap: true },
    ]);
    for (const text of ["5 > 3", ">.<"]) expect(splitLists(text)[0]!.kind).toBe("text");
});

const amounts = (text: string) => {
    const list = splitLists(text)[0]!;
    return list.kind === "list"
        ? amountsIn(list.items)?.map((r) => [r.name, r.amount, r.note])
        : undefined;
};

test("a list of names and amounts lines them up", () => {
    expect(
        amounts("- Rent: *Rp 3.500.000*\n- Kedai A: 62 cups, not closed\n- Savings: -Rp 5.000"),
    ).toEqual([
        ["Rent", "Rp 3.500.000", undefined],
        ["Kedai A", "62 cups", "not closed"],
        ["Savings", "-Rp 5.000", undefined],
    ]);
});

test("any other list stays a list", () => {
    for (const text of [
        "- Rent: Rp 5.000",
        "- Rent: Rp 5.000\n- Pay: not sent yet",
        "1. Rent: Rp 5.000\n2. Pay: Rp 6.000",
        "- 3 Dec: 2 days open\n- 4 Dec: 1 day",
    ])
        expect(amounts(text)).toBeUndefined();
});

test("a paragraph in sentences and lines, nothing lost and no bold cut in two", () => {
    for (const [text, pieces] of [
        ["It sold Rp 1.250.000. Best day: Sunday! Why?", 3],
        ["One line\nand another", 2],
        ["*Kedai A. did well*. The rest did not.", 2],
        ["Only this", 1],
    ] as const) {
        const out = sentencesIn(text);
        expect(out.join("")).toBe(text);
        expect(out).toHaveLength(pieces);
    }
});
