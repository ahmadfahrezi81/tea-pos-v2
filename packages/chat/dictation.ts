import { api } from "@tea-pos/api-client";

import { createHeard, type Answer } from "./heard";

// Talking to the Assistant (task 170). The phone records and sends the sound to Soniox as it goes, with
// a key from Go that works once; the words come back while talking. It keeps the whole recording, and
// when live does not work Go has that written down after Stop.

const SOCKET = "wss://stt-rt.soniox.com/transcribe-websocket";
/** Live takes this; the older iPhones record only the other, for after Stop. */
const LIVE_TYPES = ["audio/webm;codecs=opus", "audio/webm"];
/** Small pieces: the words come sooner and more evenly. */
const PIECE_MS = 100;
/** Less than this and short words go wrong: "per store" became "for store" (task 178). */
const SOUND_BITS = 64_000;
const MAX_MS = 60_000;
/** After Stop, this long without a word from Soniox and the recording goes the other way. */
const QUIET_MS = 4000;
/** The other way gives up after this long: a weak signal never holds the box. */
const WRITE_MS = 20_000;

export interface Outcome {
    /** All that was heard; what was heard live stays even when the rest failed. */
    text: string;
    /** Go's refusal, or a failed connection. */
    error?: unknown;
}

export interface Dictation {
    /** Ends the recording; the last words follow in `onEnd`. */
    stop: () => void;
    /** Ends it at once, with no outcome. */
    cancel: () => void;
    /** How loud it is now, 0 to 1. */
    level: () => number;
}

const base64 = (blob: Blob) =>
    new Promise<string>((done, fail) => {
        const reader = new FileReader();
        reader.onload = () => done((reader.result as string).split(",")[1] ?? "");
        reader.onerror = () => fail(reader.error);
        reader.readAsDataURL(blob);
    });

/** The bars run from nearly silent to a loud voice, in decibels: a normal one fills most of them. */
const QUIET_DB = -55;
const LOUD_DB = -20;

/** How loud the microphone is; a phone that cannot tell shows still bars. */
function createMeter(stream: MediaStream) {
    try {
        const context = new AudioContext();
        void context.resume().catch(() => {});
        const analyser = context.createAnalyser();
        analyser.fftSize = 4096; // the last 85 ms, about one bar
        context.createMediaStreamSource(stream).connect(analyser);
        const wave = new Float32Array(analyser.fftSize);
        return {
            level: () => {
                analyser.getFloatTimeDomainData(wave);
                const loud = Math.sqrt(wave.reduce((sum, v) => sum + v * v, 0) / wave.length);
                // In decibels, as the ear hears it: the plain number left a normal voice nearly flat.
                const db = 20 * Math.log10(loud);
                return Math.min(1, Math.max(0, (db - QUIET_DB) / (LOUD_DB - QUIET_DB)));
            },
            close: () => void context.close().catch(() => {}),
        };
    } catch {
        return { level: () => 0, close: () => {} };
    }
}

/** Starts at once after the phone's own question; throws when it has no microphone for us. */
export async function startDictation(
    tenant: string,
    on: {
        words: (text: string) => void;
        /** A minute is the most at once: it stopped by itself. */
        full: () => void;
        /** Live did not work: the recording is being written down. */
        writing: () => void;
        end: (outcome: Outcome) => void;
    },
): Promise<Dictation> {
    const stream = await navigator.mediaDevices.getUserMedia({
        // The phone's own cleaning takes parts of words with it (task 178); loudness alone is evened out.
        audio: { echoCancellation: false, noiseSuppression: false, autoGainControl: true },
    });
    const liveType = LIVE_TYPES.find((type) => MediaRecorder.isTypeSupported(type));
    const path = { params: { path: { tenant } } };
    const heard = createHeard();
    const pieces: Blob[] = [];
    let recorder: MediaRecorder;
    try {
        recorder = new MediaRecorder(stream, {
            mimeType: liveType,
            audioBitsPerSecond: SOUND_BITS,
        });
    } catch (error) {
        stream.getTracks().forEach((track) => track.stop());
        throw error;
    }
    const meter = createMeter(stream);
    let socket: WebSocket | undefined;
    /** Why it is not live (any more). */
    let why = liveType ? "" : "this phone records " + recorder.mimeType;
    let state: "recording" | "finishing" | "over" = "recording";
    let quiet: ReturnType<typeof setTimeout> | undefined;

    const release = () => {
        clearTimeout(longest);
        document.removeEventListener("visibilitychange", hidden);
        stream.getTracks().forEach((track) => track.stop());
        meter.close();
    };
    const end = (outcome: Outcome) => {
        if (state === "over") return;
        state = "over";
        clearTimeout(quiet);
        socket?.close();
        release();
        on.end(outcome);
    };
    const writeDown = async () => {
        on.writing();
        const late = new AbortController();
        const timer = setTimeout(() => late.abort(), WRITE_MS);
        try {
            const sound = new Blob(pieces, { type: recorder.mimeType });
            const { data, error } = await api.POST(
                "/tenants/{tenant}/assistant/dictation/recording",
                {
                    ...path,
                    signal: late.signal,
                    body: {
                        audio: await base64(sound),
                        format: recorder.mimeType.includes("webm") ? "webm" : "m4a",
                        why: why.slice(0, 100),
                    },
                },
            );
            end(data ? { text: data.text } : { text: heard.text(), error });
        } catch (error) {
            end({ text: heard.text(), error });
        } finally {
            clearTimeout(timer);
        }
    };
    const notLive = (reason: string) => {
        if (why || state === "over") return;
        why = reason;
        clearTimeout(quiet);
        socket?.close();
        if (state === "finishing") void writeDown();
    };
    const waitForWords = () => {
        clearTimeout(quiet);
        quiet = setTimeout(() => notLive("no answer"), QUIET_MS);
    };
    const goLive = async () => {
        const { data, error } = await api.POST("/tenants/{tenant}/assistant/dictation", path);
        if (state === "over") return;
        if (!data) {
            if (error.status === 429) return end({ text: "", error });
            return notLive(error.code);
        }
        const ws = new WebSocket(SOCKET, ["soniox-api-key", data.key]);
        socket = ws;
        ws.onopen = () => {
            ws.send(
                JSON.stringify({
                    model: data.model,
                    audio_format: "auto",
                    language_hints: data.languages,
                    context: { general: data.about, terms: data.words },
                }),
            );
            pieces.forEach((piece) => ws.send(piece));
            if (recorder.state === "inactive") ws.send("");
        };
        ws.onmessage = ({ data: raw }) => {
            if (why || state === "over") return;
            const answer = JSON.parse(raw as string) as Answer;
            if (answer.error_code) {
                return notLive(`${answer.error_code} ${answer.error_type ?? ""}`);
            }
            heard.add(answer);
            on.words(heard.text());
            if (answer.finished) return end({ text: heard.text() });
            if (state === "finishing") waitForWords();
        };
        ws.onclose = ({ code }) => notLive(`closed ${code}`);
    };

    recorder.ondataavailable = ({ data }) => {
        if (!data.size) return;
        pieces.push(data);
        if (!why && socket?.readyState === WebSocket.OPEN) socket.send(data);
    };
    recorder.onstop = () => {
        if (state === "over") return;
        state = "finishing";
        release();
        if (why) return void writeDown();
        if (socket?.readyState === WebSocket.OPEN) socket.send("");
        waitForWords();
    };
    const stop = () => {
        if (recorder.state !== "inactive") recorder.stop();
    };
    // Leaving the app, or a call taking the microphone, ends it with its words kept.
    const hidden = () => document.hidden && stop();
    document.addEventListener("visibilitychange", hidden);
    stream.getAudioTracks().forEach((track) => (track.onended = stop));
    const longest = setTimeout(() => {
        stop();
        on.full();
    }, MAX_MS);

    // Old Safari's recording is whole only in one piece.
    recorder.start(liveType ? PIECE_MS : undefined);
    if (liveType) goLive().catch((error: unknown) => notLive(String(error)));
    return {
        stop,
        cancel: () => {
            state = "over";
            clearTimeout(quiet);
            stop();
            socket?.close();
            release();
        },
        level: meter.level,
    };
}
