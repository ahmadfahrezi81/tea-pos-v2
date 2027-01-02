import { describe, expect, it } from "vitest";

import { createHeard } from "./heard";

const sure = (text: string) => ({ text, is_final: true });
const maybe = (text: string) => ({ text, is_final: false });

describe("createHeard", () => {
    it("keeps final words and replaces the rest with every answer", () => {
        const heard = createHeard();
        heard.add({ tokens: [maybe("Ber"), maybe("apa cap")] });
        expect(heard.text()).toBe("Berapa cap");
        heard.add({ tokens: [sure("Berapa"), maybe(" cups")] });
        expect(heard.text()).toBe("Berapa cups");
        heard.add({ tokens: [sure(" cups"), sure(" kemarin?")] });
        expect(heard.text()).toBe("Berapa cups kemarin?");
        heard.add({ finished: true });
        expect(heard.text()).toBe("Berapa cups kemarin?");
    });

    it("leaves out Soniox's own marks", () => {
        const heard = createHeard();
        heard.add({ tokens: [sure("Oke"), sure("<end>"), maybe("<fin>")] });
        expect(heard.text()).toBe("Oke");
    });
});
