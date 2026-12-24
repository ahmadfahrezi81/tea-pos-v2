import { expect, test } from "vitest";

import type { AssistantMessage } from "./assistant";
import { groupTurns } from "./turns";

let n = 0;
const message = (turn: string, role: AssistantMessage["role"], more = {}): AssistantMessage => ({
    id: String(++n),
    turn,
    role,
    at: "2026-12-23T08:00:00Z",
    status: "done",
    ...more,
});

test("a question holds its answer and its cards", () => {
    const [a, b] = groupTurns([
        message("a", "user", { text: "What's waiting?" }),
        message("a", "card"),
        message("a", "assistant", { text: "Two." }),
        message("b", "user", { text: "Cups?" }),
    ]);
    expect(a).toMatchObject({ question: { text: "What's waiting?" }, answer: { text: "Two." } });
    expect(a!.cards).toHaveLength(1);
    expect(b!.answer).toBeUndefined();
});

test("a failed question asked again in the same words shows once", () => {
    const failed = { status: "failed", text: "Cups?" };
    const again = groupTurns([
        message("a", "user", failed),
        message("b", "user", failed),
        message("c", "user", { text: "Cups?" }),
    ]);
    expect(again.map((x) => x.id)).toEqual(["c"]);
    const other = groupTurns([
        message("a", "user", failed),
        message("b", "user", { text: "Pay?" }),
    ]);
    expect(other.map((x) => x.id)).toEqual(["a", "b"]);
});

test("a photo alone is the same question only with the same photo", () => {
    const photo = (path: string) => ({ photos: [{ path }] });
    const failed = message("a", "user", { status: "failed", ...photo("1") });
    const turns = (next: string) => groupTurns([failed, message("b", "user", photo(next))]);
    expect(turns("1")).toHaveLength(1);
    expect(turns("2")).toHaveLength(2);
});
