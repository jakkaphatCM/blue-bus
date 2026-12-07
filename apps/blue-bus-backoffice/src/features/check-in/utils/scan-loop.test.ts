import { describe, expect, it, vi } from "vitest";

import { createScanLoop, REPEAT_IGNORE_MS, SCAN_INTERVAL_MS } from "./scan-loop";

function setup(detectImpl: () => Promise<string | null>) {
  let time = 0;
  let timers: { id: number; fn: () => void }[] = [];
  let nextId = 1;
  const detect = vi.fn(detectImpl);
  const onCode = vi.fn();
  const loop = createScanLoop({
    detect,
    onCode,
    now: () => time,
    setTimer: (fn) => {
      const id = nextId++;
      timers.push({ id, fn });
      return id;
    },
    clearTimer: (id) => {
      timers = timers.filter((t) => t.id !== id);
    },
  });
  async function tick(advance = SCAN_INTERVAL_MS) {
    time += advance;
    const due = timers;
    timers = [];
    for (const t of due) t.fn();
    await new Promise((r) => setImmediate(r));
  }
  return { loop, detect, onCode, tick, setTime: (t: number) => (time = t) };
}

describe("createScanLoop", () => {
  it("reports a code once and stops", async () => {
    const s = setup(() => Promise.resolve("A"));
    s.loop.start();
    await s.tick();
    await s.tick();
    expect(s.onCode).toHaveBeenCalledTimes(1);
    expect(s.onCode).toHaveBeenCalledWith("A");
    expect(s.detect).toHaveBeenCalledTimes(1);
  });

  it("never overlaps detect calls", async () => {
    let release: (v: string | null) => void = () => undefined;
    const s = setup(() => new Promise((r) => (release = r)));
    s.loop.start();
    await s.tick();
    await s.tick();
    await s.tick();
    expect(s.detect).toHaveBeenCalledTimes(1);
    release(null);
    await new Promise((r) => setImmediate(r));
    await s.tick();
    expect(s.detect).toHaveBeenCalledTimes(2);
  });

  it("ignores the same code for 3 s after resume, but reports a different one", async () => {
    const values: (string | null)[] = ["A", "A", "B"];
    const s = setup(() => Promise.resolve(values.shift() ?? null));
    s.loop.start();
    await s.tick(0);
    expect(s.onCode).toHaveBeenLastCalledWith("A");
    s.setTime(0);
    s.loop.start();
    await s.tick(1000);
    expect(s.onCode).toHaveBeenCalledTimes(1);
    await s.tick(200);
    expect(s.onCode).toHaveBeenCalledTimes(2);
    expect(s.onCode).toHaveBeenLastCalledWith("B");
  });

  it("reports the same code again once 3 s have passed", async () => {
    const values: (string | null)[] = ["A", "A"];
    const s = setup(() => Promise.resolve(values.shift() ?? null));
    s.loop.start();
    await s.tick(0);
    s.setTime(0);
    s.loop.start();
    await s.tick(REPEAT_IGNORE_MS);
    expect(s.onCode).toHaveBeenCalledTimes(2);
  });

  it("keeps polling after a detect error", async () => {
    const results: (() => Promise<string | null>)[] = [
      () => Promise.reject(new Error("x")),
      () => Promise.resolve("A"),
    ];
    const s = setup(() => (results.shift() ?? (() => Promise.resolve(null)))());
    s.loop.start();
    await s.tick();
    await s.tick();
    expect(s.onCode).toHaveBeenCalledWith("A");
  });

  it("reports nothing after stop", async () => {
    let release: (v: string | null) => void = () => undefined;
    const s = setup(() => new Promise((r) => (release = r)));
    s.loop.start();
    await s.tick();
    s.loop.stop();
    release("A");
    await s.tick();
    expect(s.onCode).not.toHaveBeenCalled();
  });
});
