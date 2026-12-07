export const SCAN_INTERVAL_MS = 200;
export const REPEAT_IGNORE_MS = 3000;

export interface ScanLoopDeps {
  detect: () => Promise<string | null>;
  onCode: (value: string) => void;
  now: () => number;
  setTimer: (fn: () => void, ms: number) => unknown;
  clearTimer: (id: unknown) => void;
}

export function createScanLoop(deps: ScanLoopDeps): { start(): void; stop(): void } {
  let generation = 0;
  let running = false;
  let timer: unknown = null;
  let resumedAt = 0;
  let lastValue: string | null = null;

  function clear() {
    if (timer !== null) deps.clearTimer(timer);
    timer = null;
  }

  function schedule(gen: number, ms: number) {
    timer = deps.setTimer(() => void tick(gen), ms);
  }

  async function tick(gen: number) {
    timer = null;
    let value: string | null = null;
    try {
      value = await deps.detect();
    } catch {
      value = null;
    }
    if (gen !== generation || !running) return;
    if (value === null) {
      schedule(gen, SCAN_INTERVAL_MS);
      return;
    }
    if (value === lastValue && deps.now() - resumedAt < REPEAT_IGNORE_MS) {
      schedule(gen, SCAN_INTERVAL_MS);
      return;
    }
    lastValue = value;
    running = false;
    deps.onCode(value);
  }

  return {
    start() {
      clear();
      generation += 1;
      running = true;
      resumedAt = deps.now();
      schedule(generation, 0);
    },
    stop() {
      clear();
      generation += 1;
      running = false;
    },
  };
}

// One loop that outlives active toggles, so lastValue survives a pause/resume.
export function createScanDriver(deps: ScanLoopDeps): {
  setActive(active: boolean): void;
  dispose(): void;
} {
  const loop = createScanLoop(deps);
  let active = false;
  return {
    setActive(next) {
      if (next === active) return;
      active = next;
      if (next) loop.start();
      else loop.stop();
    },
    dispose() {
      active = false;
      loop.stop();
    },
  };
}
