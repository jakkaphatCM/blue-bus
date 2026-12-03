import { describe, expect, it } from "vitest";
import {
  DEGRADE_AFTER_FAILURES,
  INITIAL_STREAM_STATUS,
  retryDelayMs,
  streamReducer,
} from "./stream-state";

describe("streamReducer", () => {
  it("goes live on open and resets failures", () => {
    expect(streamReducer(INITIAL_STREAM_STATUS, "open")).toEqual({ state: "live", failures: 0 });
    expect(streamReducer({ state: "degraded", failures: 5 }, "open")).toEqual({
      state: "live",
      failures: 0,
    });
  });

  it("shows reconnecting after an error while live", () => {
    expect(streamReducer({ state: "live", failures: 0 }, "error")).toEqual({
      state: "reconnecting",
      failures: 1,
    });
  });

  it("degrades after three consecutive failures", () => {
    expect(DEGRADE_AFTER_FAILURES).toBe(3);
    let s = { state: "live" as const, failures: 0 } as ReturnType<typeof streamReducer>;
    s = streamReducer(s, "error");
    s = streamReducer(s, "error");
    expect(s.state).toBe("reconnecting");
    s = streamReducer(s, "error");
    expect(s).toEqual({ state: "degraded", failures: 3 });
    expect(streamReducer(s, "error")).toEqual({ state: "degraded", failures: 4 });
  });
});

describe("retryDelayMs", () => {
  it("backs off 1s, 2s, 5s, 10s and then repeats 10s", () => {
    expect([0, 1, 2, 3, 4, 9].map(retryDelayMs)).toEqual([1000, 2000, 5000, 10000, 10000, 10000]);
  });
});
