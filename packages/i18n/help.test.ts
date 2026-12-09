import { describe, expect, it } from "vitest";

import backofficeEn from "./help/backoffice.en.json";
import backofficeId from "./help/backoffice.id.json";
import centerEn from "./help/center.en.json";
import centerId from "./help/center.id.json";
import sellerEn from "./help/seller.en.json";
import sellerId from "./help/seller.id.json";
import type { HelpGroup } from "./help";

const ids = (groups: HelpGroup[]) => groups.map((g) => [g.id, g.topics.map((x) => x.id)]);

describe.each([
    ["seller", sellerEn, sellerId],
    ["backoffice", backofficeEn, backofficeId],
    ["center", centerEn, centerId],
])("%s help", (_, en: HelpGroup[], id: HelpGroup[]) => {
    it("has the same groups and topics in both languages", () => {
        expect(ids(id)).toEqual(ids(en));
    });

    it("has no empty title or point, and an If line only in both", () => {
        for (const [i, g] of en.entries()) {
            for (const [j, x] of g.topics.entries()) {
                const y = id[i]?.topics[j];
                if (!y) throw new Error(`${g.id}/${x.id} missing in id`);
                for (const s of [g.title, x.title, ...x.points, y.title, ...y.points])
                    expect(s.trim()).not.toBe("");
                expect(!!y.if, `${g.id}/${x.id}`).toBe(!!x.if);
            }
        }
    });
});
