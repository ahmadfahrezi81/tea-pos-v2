// The test phone's screen in a browser tab (docs/phone-testing.md): pnpm android web.
// Screenshots as fast as the phone takes them; a click taps, a drag swipes, typing types.
import { execFile } from "node:child_process";
import { createServer } from "node:http";
import { homedir } from "node:os";
import { promisify } from "node:util";

const run = promisify(execFile);
const ADB = `${process.env.ANDROID_HOME ?? `${homedir()}/Library/Android/sdk`}/platform-tools/adb`;
const PORT = Number(process.env.PORT ?? 5180);

const adb = (...args) => run(ADB, ["-e", ...args], { encoding: "buffer", maxBuffer: 64 << 20 });
const shell = (...args) => adb("shell", ...args);

const PAGE = `<!doctype html>
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>tea-pos phone</title>
<style>
  html, body { margin: 0; height: 100%; background: #1f2937; font: 15px system-ui; color: #f9fafb; }
  main { height: 100%; display: flex; flex-direction: column; align-items: center; gap: 8px; padding: 8px; box-sizing: border-box; }
  img { flex: 1; min-height: 0; max-width: 100%; object-fit: contain; border-radius: 18px; cursor: pointer; user-select: none; -webkit-user-drag: none; }
  nav { display: flex; gap: 8px; }
  button { font: inherit; padding: 8px 16px; border: 0; border-radius: 10px; background: #374151; color: #f9fafb; cursor: pointer; }
  #status { color: #d1d5db; font-size: 13px; }
</style>
<main>
  <img id="screen" alt="The phone's screen" draggable="false">
  <nav>
    <button data-key="4">Back</button>
    <button data-key="3">Home</button>
    <button data-key="187">Apps open</button>
  </nav>
  <div id="status">Connecting…</div>
</main>
<script>
  const img = document.getElementById("screen");
  const status = document.getElementById("status");
  const post = (path, body) => fetch(path, { method: "POST", body: JSON.stringify(body) });

  // One frame at a time: the next is asked for once this one has drawn.
  async function loop() {
    for (;;) {
      try {
        const res = await fetch("/frame");
        if (!res.ok) throw new Error(await res.text());
        const url = URL.createObjectURL(await res.blob());
        await new Promise((done) => { img.onload = done; img.src = url; });
        URL.revokeObjectURL(img.dataset.last ?? "");
        img.dataset.last = url;
        status.textContent = "Click to tap, drag to swipe, type to type.";
      } catch (e) {
        status.textContent = "No phone: run pnpm android. (" + e.message.slice(0, 80) + ")";
        await new Promise((r) => setTimeout(r, 2000));
      }
    }
  }

  // Where on the phone, in its own pixels.
  const at = (e) => {
    const r = img.getBoundingClientRect();
    const scale = Math.min(r.width / img.naturalWidth, r.height / img.naturalHeight);
    const left = r.left + (r.width - img.naturalWidth * scale) / 2;
    const top = r.top + (r.height - img.naturalHeight * scale) / 2;
    return { x: Math.round((e.clientX - left) / scale), y: Math.round((e.clientY - top) / scale) };
  };
  let down = null;
  img.addEventListener("pointerdown", (e) => { down = { ...at(e), t: Date.now() }; });
  img.addEventListener("pointerup", (e) => {
    if (!down) return;
    const up = at(e);
    const ms = Date.now() - down.t;
    if (Math.hypot(up.x - down.x, up.y - down.y) < 12 && ms < 500) post("/tap", up);
    else post("/swipe", { x1: down.x, y1: down.y, x2: up.x, y2: up.y, ms: Math.max(ms, 100) });
    down = null;
  });
  document.querySelectorAll("[data-key]").forEach((b) =>
    b.addEventListener("click", () => post("/key", { code: Number(b.dataset.key) })));

  const KEYS = { Enter: 66, Backspace: 67, Delete: 112, Escape: 4, Tab: 61,
    ArrowUp: 19, ArrowDown: 20, ArrowLeft: 21, ArrowRight: 22 };
  let typed = "", timer;
  addEventListener("keydown", (e) => {
    if (e.metaKey || e.ctrlKey) return;
    if (e.key.length === 1) {
      typed += e.key;
      clearTimeout(timer);
      timer = setTimeout(() => { post("/text", { text: typed }); typed = ""; }, 150);
    } else if (KEYS[e.key]) post("/key", { code: KEYS[e.key] });
    else return;
    e.preventDefault();
  });
  loop();
</script>`;

const read = (req) =>
    new Promise((done) => {
        let body = "";
        req.on("data", (c) => (body += c));
        req.on("end", () => done(body ? JSON.parse(body) : {}));
    });
const int = (n) => String(Math.round(Number(n)));

createServer(async (req, res) => {
    try {
        if (req.method === "GET" && req.url === "/") {
            res.writeHead(200, { "content-type": "text/html" }).end(PAGE);
        } else if (req.method === "GET" && req.url === "/frame") {
            const { stdout } = await adb("exec-out", "screencap", "-p");
            res.writeHead(200, { "content-type": "image/png", "cache-control": "no-store" }).end(
                stdout,
            );
        } else if (req.method === "POST") {
            const b = await read(req);
            if (req.url === "/tap") await shell("input", "tap", int(b.x), int(b.y));
            else if (req.url === "/swipe")
                await shell(
                    "input",
                    "swipe",
                    int(b.x1),
                    int(b.y1),
                    int(b.x2),
                    int(b.y2),
                    int(b.ms),
                );
            else if (req.url === "/key") await shell("input", "keyevent", int(b.code));
            else if (req.url === "/text")
                // input text: %s is a space; the quotes keep the phone's shell off the rest.
                await shell(
                    "input",
                    "text",
                    `'${String(b.text).replaceAll("'", "").replaceAll(" ", "%s")}'`,
                );
            res.writeHead(204).end();
        } else res.writeHead(404).end();
    } catch (e) {
        res.writeHead(503, { "content-type": "text/plain" }).end(String(e.stderr ?? e.message));
    }
}).listen(PORT, "127.0.0.1", () => console.log(`tea-pos phone at http://localhost:${PORT}`));
