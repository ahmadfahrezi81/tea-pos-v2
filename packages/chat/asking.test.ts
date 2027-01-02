import { describe, expect, it } from "vitest";

import { askedEmoji, askedName, askingAt, storesIn, taggedIn } from "./asking";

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

describe("taggedIn", () => {
    const dewi1 = { id: "1", name: "Dewi" };
    const dewi2 = { id: "2", name: "Dewi" };
    const lestari = { id: "3", name: "Dewi Lestari" };
    const people = [dewi1, dewi2, lestari];
    it("takes a name only one person has as typed", () => {
        expect(taggedIn("cups of @Dewi Lestari?", people, [])).toEqual([lestari]);
        expect(taggedIn("cups of Dewi Lestari?", people, [lestari])).toEqual([]);
    });
    it("needs a pick between two with one name, the last one counts", () => {
        expect(taggedIn("@Dewi", people, [])).toEqual([]);
        expect(taggedIn("@Dewi", people, [dewi1, dewi2])).toEqual([dewi2]);
        expect(taggedIn("@Dewi and @Dewi", people, [dewi1, dewi2])).toEqual([dewi1, dewi2]);
    });
    it("knows a pick before the list is read again", () => {
        expect(taggedIn("@Dewi", [], [dewi2])).toEqual([dewi2]);
    });
});

describe("storesIn", () => {
    const north = { id: "1", name: "North" };
    const mall = { id: "2", name: "North Mall" };
    it("keeps the picked stores the text still names, once", () => {
        expect(storesIn("How is North Mall today", [north, mall, mall])).toEqual([mall]);
        expect(storesIn("North and North Mall", [north, mall])).toEqual([north, mall]);
        expect(storesIn("How is it", [north])).toEqual([]);
        expect(storesIn("North", [])).toEqual([]);
    });
});

describe("askingAt", () => {
    it("is the piece at the caret that could ask for a name or an emoji", () => {
        expect(askedName(askingAt("Hi @Za and more", 6), [])).toBe("Za");
        expect(askedEmoji(askingAt("Hi @Zaki Abd :smi", 17))).toBe("smi");
        expect(askingAt("Hi there", 8)).toBe("");
        expect(askingAt("mail@shop", 9)).toBe("");
    });
});
