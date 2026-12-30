import { expect, test } from "vitest";

import { marksIn, plainText } from "./marks";

const marks = (text: string) => marksIn(text).map((m) => `${m.kind}:${m.text}`);

test("bold, code and links between words", () => {
    expect(marks("You are *Rp 3.000 short*, **really**.")).toEqual([
        "text:You are ",
        "bold:Rp 3.000 short",
        "text:, ",
        "bold:really",
        "text:.",
    ]);
    expect(marks("*a* *b*")).toEqual(["bold:a", "text: ", "bold:b"]);
    expect(marks("Send to `123 456`")).toEqual(["text:Send to ", "code:123 456"]);
    expect(marks("See https://a.id/x?y=1, ok")).toEqual([
        "text:See ",
        "link:https://a.id/x?y=1",
        "text:, ok",
    ]);
});

test("what only looks like a mark stays as typed", () => {
    for (const text of ["2*3*4", "5 * 3 * 2", "promo*, harga*", "*", "**", "* a *", "*a\nb*", "`"])
        expect(marks(text)).toEqual([`text:${text}`]);
});

test("the words alone", () => {
    expect(plainText("> *Hi* all\n> pay `123`")).toBe("Hi all\npay 123");
});
