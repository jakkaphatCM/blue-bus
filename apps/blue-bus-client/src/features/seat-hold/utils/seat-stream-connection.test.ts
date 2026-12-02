import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  connectSeatStream,
  type SeatStreamHandlers,
  type StreamSource,
} from "./seat-stream-connection";

class FakeSource implements StreamSource {
  readyState = 0;
  closed = false;
  private listeners = new Map<string, ((ev: MessageEvent<string>) => void)[]>();

  addEventListener(type: string, listener: (ev: MessageEvent<string>) => void) {
    this.listeners.set(type, [...(this.listeners.get(type) ?? []), listener]);
  }

  close() {
    this.closed = true;
    this.readyState = 2;
  }

  emit(type: string, data = "{}") {
    if (type === "open") this.readyState = 1;
    for (const l of this.listeners.get(type) ?? []) l({ data } as MessageEvent<string>);
  }

  /** The browser gave up (bad status or content type): CLOSED, then error. */
  fail() {
    this.readyState = 2;
    this.emit("error");
  }
}

let sources: FakeSource[];
let handlers: { [K in keyof SeatStreamHandlers]: ReturnType<typeof vi.fn> };

function open(): FakeSource {
  const s = new FakeSource();
  sources.push(s);
  return s;
}

function connect() {
  return connectSeatStream(open, handlers as unknown as SeatStreamHandlers);
}

beforeEach(() => {
  vi.useFakeTimers();
  sources = [];
  handlers = { onOpen: vi.fn(), onError: vi.fn(), onSnapshotNeeded: vi.fn(), onSeat: vi.fn() };
});

afterEach(() => {
  vi.useRealTimers();
});

describe("connectSeatStream", () => {
  it("routes open, ready, resync, seat and error to the handlers", () => {
    connect();
    const s = sources[0];
    s?.emit("open");
    s?.emit("ready");
    s?.emit("resync");
    s?.emit("seat", '{"seatNo":"1A","status":"held","version":2}');
    s?.emit("seat", "garbage");
    s?.emit("error");
    expect(handlers.onOpen).toHaveBeenCalledTimes(1);
    expect(handlers.onSnapshotNeeded).toHaveBeenCalledTimes(2);
    expect(handlers.onSeat).toHaveBeenCalledTimes(1);
    expect(handlers.onSeat).toHaveBeenCalledWith({ seatNo: "1A", status: "held", version: 2 });
    expect(handlers.onError).toHaveBeenCalledTimes(1);
  });

  it("leaves reconnecting to the browser while the stream is not closed", () => {
    connect();
    sources[0]?.emit("error");
    vi.advanceTimersByTime(60_000);
    expect(sources).toHaveLength(1);
  });

  it("recreates a closed stream after 1s, 2s, 5s, 10s, 10s and resets after an open", () => {
    connect();
    const waits: number[] = [];
    for (let i = 0; i < 5; i++) {
      sources.at(-1)?.fail();
      expect(sources.at(-1)?.closed).toBe(true);
      const before = sources.length;
      let waited = 0;
      while (sources.length === before) {
        vi.advanceTimersByTime(500);
        waited += 500;
      }
      waits.push(waited);
    }
    expect(waits).toEqual([1000, 2000, 5000, 10000, 10000]);

    sources.at(-1)?.emit("open");
    sources.at(-1)?.fail();
    vi.advanceTimersByTime(1000);
    expect(sources).toHaveLength(7);
  });

  it("closes the stream and cancels a pending retry on dispose", () => {
    const dispose = connect();
    sources[0]?.fail();
    dispose();
    vi.advanceTimersByTime(60_000);
    expect(sources).toHaveLength(1);

    const dispose2 = connect();
    dispose2();
    expect(sources[1]?.closed).toBe(true);
  });
});
