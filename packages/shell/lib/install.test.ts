import { describe, expect, it } from "vitest";

import { browserOf } from "@tea-pos/ui/permissions";

const CHROME =
    "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36";
const SAMSUNG =
    "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/27.0 Chrome/125.0.0.0 Mobile Safari/537.36";
const WEBVIEW =
    "Mozilla/5.0 (Linux; Android 10; K; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/131.0.0.0 Mobile Safari/537.36";
const IPHONE =
    "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1";
const IPAD =
    "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15";

describe("browserOf", () => {
    it("tells Chrome from Samsung Internet and an app's webview", () => {
        expect(browserOf(CHROME, true)).toBe("chrome");
        expect(browserOf(SAMSUNG, true)).toBe("samsung");
        expect(browserOf(WEBVIEW, true)).toBe("android");
    });

    it("counts an iPad as an iPhone only with a touch screen", () => {
        expect(browserOf(IPHONE, true)).toBe("iphone");
        expect(browserOf(IPAD, true)).toBe("iphone");
        expect(browserOf(IPAD, false)).toBe("android");
    });
});
