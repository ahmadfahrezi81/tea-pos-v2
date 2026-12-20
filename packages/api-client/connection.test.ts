import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { createConnection } from "./connection";

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

describe("createConnection", () => {
    it("clears offline on any answer, even if the phone said offline", () => {
        const c = createConnection({ offline: true });
        expect(c.level()).toBe("offline");
        c.noteAnswer(80);
        expect(c.level()).toBe("good");
        c.setOffline(true);
        expect(c.level()).toBe("offline");
    });

    it("shows failing after two failures, or one that lasts 3 s, and hides on an answer", () => {
        const c = createConnection();
        c.noteTrouble();
        expect(c.level()).toBe("good");
        c.noteTrouble();
        expect(c.level()).toBe("failing");
        c.noteAnswer(80);
        expect(c.level()).toBe("good");

        c.noteTrouble();
        vi.advanceTimersByTime(2999);
        expect(c.level()).toBe("good");
        vi.advanceTimersByTime(1);
        expect(c.level()).toBe("failing");
    });

    it("judges slow by the median of recent timings and forgets old ones", () => {
        const c = createConnection();
        [1500, 1500, 1500].forEach((ms) => c.noteAnswer(ms));
        expect(c.level()).toBe("slow");
        c.noteAnswer(100);
        expect(c.level()).toBe("slow");
        vi.advanceTimersByTime(31_000);
        c.noteAnswer(100);
        expect(c.level()).toBe("good");
    });

    it("ignores one slow answer among fast ones", () => {
        const c = createConnection();
        [100, 100, 20_000, 100, 100].forEach((ms) => c.noteAnswer(ms));
        expect(c.level()).toBe("good");
    });

    it("shows slow while a read waits past 8 s, until it settles", () => {
        const c = createConnection();
        const done = c.watchRead();
        vi.advanceTimersByTime(8000);
        expect(c.level()).toBe("slow");
        done();
        expect(c.level()).toBe("good");
        c.watchRead()();
        vi.advanceTimersByTime(10_000);
        expect(c.level()).toBe("good");
    });

    it("checks only while in trouble: at once, then 2, 4, 8, 16 s, then every 30 s", async () => {
        const c = createConnection({ offline: true });
        const check = vi.fn(() => Promise.reject(new Error("no network")));
        c.setCheck(check);
        await vi.advanceTimersByTimeAsync(0);
        expect(check).toHaveBeenCalledTimes(1);
        for (const [wait, calls] of [
            [2000, 2],
            [4000, 3],
            [8000, 4],
            [16_000, 5],
            [30_000, 6],
            [30_000, 7],
        ] as const) {
            await vi.advanceTimersByTimeAsync(wait - 1);
            expect(check).toHaveBeenCalledTimes(calls - 1);
            await vi.advanceTimersByTimeAsync(1);
            expect(check).toHaveBeenCalledTimes(calls);
        }
    });

    it("stops checking once an answer comes", async () => {
        const c = createConnection({ offline: true });
        const check = vi.fn(async () => c.noteAnswer(80));
        c.setCheck(check);
        await vi.advanceTimersByTimeAsync(0);
        expect(c.level()).toBe("good");
        await vi.advanceTimersByTimeAsync(120_000);
        expect(check).toHaveBeenCalledTimes(1);
    });

    it("never checks while healthy, and checks now only when in trouble", async () => {
        const c = createConnection();
        const check = vi.fn(() => Promise.resolve());
        c.setCheck(check);
        c.checkNow();
        await vi.advanceTimersByTimeAsync(120_000);
        expect(check).not.toHaveBeenCalled();
        c.setOffline(true);
        c.checkNow();
        await vi.advanceTimersByTimeAsync(0);
        expect(check).toHaveBeenCalledTimes(1);
    });

    it("does not check while the app is in the background", async () => {
        let hidden = true;
        const c = createConnection({ offline: true, hidden: () => hidden });
        const check = vi.fn(() => Promise.resolve());
        c.setCheck(check);
        await vi.advanceTimersByTimeAsync(120_000);
        expect(check).not.toHaveBeenCalled();
        hidden = false;
        c.checkNow();
        await vi.advanceTimersByTimeAsync(0);
        expect(check).toHaveBeenCalledTimes(1);
    });

    it("holds a preview's level until released", async () => {
        const c = createConnection();
        const check = vi.fn(() => Promise.resolve());
        c.setCheck(check);
        c.hold("offline");
        c.noteAnswer(80);
        await vi.advanceTimersByTimeAsync(60_000);
        expect(c.level()).toBe("offline");
        expect(check).not.toHaveBeenCalled();
        c.hold(undefined);
        expect(c.level()).toBe("good");
    });

    it("tells listeners only when the level changes", () => {
        const c = createConnection();
        const fn = vi.fn();
        c.subscribe(fn);
        c.noteAnswer(80);
        c.noteAnswer(90);
        expect(fn).not.toHaveBeenCalled();
        c.setOffline(true);
        expect(fn).toHaveBeenCalledTimes(1);
    });
});
