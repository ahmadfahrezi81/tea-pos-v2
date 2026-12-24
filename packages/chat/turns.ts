import type { AssistantMessage } from "./assistant";

/** A question with everything that answers it. */
export interface Turn {
    id: string;
    question?: AssistantMessage;
    answer?: AssistantMessage;
    cards: AssistantMessage[];
}

const paths = (m: AssistantMessage) => (m.photos ?? []).map((p) => p.path).join();
const same = (a: AssistantMessage, b?: AssistantMessage) =>
    !!b && (a.text ?? "") === (b.text ?? "") && paths(a) === paths(b);

/**
 * The chat by question, oldest first. One that failed and was asked again right after, in the
 * same words and photos, is left out: Try again takes its place.
 */
export function groupTurns(items: readonly AssistantMessage[]): Turn[] {
    const turns = new Map<string, Turn>();
    for (const m of items) {
        let turn = turns.get(m.turn);
        if (!turn) turns.set(m.turn, (turn = { id: m.turn, cards: [] }));
        if (m.role === "user") turn.question = m;
        else if (m.role === "assistant") turn.answer = m;
        else turn.cards.push(m);
    }
    const all = [...turns.values()];
    return all.filter(
        ({ question: q }, i) => !(q?.status === "failed" && same(q, all[i + 1]?.question)),
    );
}
