import { expect, test } from "vitest";

import { together, whenWords } from "./steps";

const words = (when: string) => whenWords(when, (key) => key, "en");

test("a step's time as people say it", () => {
    expect(words("last_month")).toBe("chat.steps.lastMonth");
    expect(words("2025-10")).toBe("October 2025");
    expect(words("2025-10-01..2025-10-31")).toBe("October 2025");
    expect(words("2025-10-01..2025-12-31")).toBe("1 Oct 2025 – 31 Dec 2025");
    expect(words("2025-10-05")).toMatch(/Sun,? 5 Oct 2025/);
});

test("anything else is left out", () => {
    for (const when of ["current", "someday", "2025-13-45", "2025-10-01..soon"])
        expect(words(when)).toBe("");
});

test("the same look-up about the same thing is one line", () => {
    const day = (about: string) => ({ tool: "day", about, done: true });
    expect(
        together([day("Laladon"), day("Pagelaran"), day("Laladon")]).map((s) => [s.about, s.times]),
    ).toEqual([
        ["Laladon", 2],
        ["Pagelaran", 1],
    ]);
});
