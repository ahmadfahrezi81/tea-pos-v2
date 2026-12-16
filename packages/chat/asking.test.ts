import { describe, expect, it } from "vitest";

import { askedEmoji, askedName } from "./asking";

const names = ["Zaki Abd", "everyone"];

describe("askedName", () => {
    it("asks while a name is typed", () => {
        expect(askedName("Hi @", names)).toBe("");
        expect(askedName("Hi @Zak", names)).toBe("Zak");
        expect(askedName("Hi @Zaki Abd", names)).toBe("Zaki Abd");
    });
    it("stops after a picked name and a space", () => {
        expect(askedName("Hi @Zaki Abd ", names)).toBeUndefined();
        expect(askedName("Hi @Zaki Abd :smi", names)).toBeUndefined();
        expect(askedName("@everyone look", names)).toBeUndefined();
    });
    it("keeps asking while a longer name fits", () => {
        expect(askedName("@Budi S", ["Budi", "Budi Santoso"])).toBe("Budi S");
        expect(askedName("@Budi :sm", ["Budi", "Budi Santoso"])).toBeUndefined();
    });
    it("asks again at the next @", () => {
        expect(askedName("Hi @Zaki Abd and @ev", names)).toBe("ev");
    });
});

describe("askedEmoji", () => {
    it("finds : and two letters", () => {
        expect(askedEmoji(":sm")).toBe("sm");
        expect(askedEmoji("Hi @Zaki Abd :smi")).toBe("smi");
        expect(askedEmoji(":s")).toBeUndefined();
        expect(askedEmoji("10:30")).toBeUndefined();
    });
});
