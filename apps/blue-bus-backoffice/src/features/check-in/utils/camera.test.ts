import { describe, expect, it, vi } from "vitest";

import {
  CAMERA_CONSTRAINTS,
  classifyCameraError,
  openCamera,
  stopStream,
  watchTrackEnd,
} from "./camera";

function fakeStream() {
  const stops = [vi.fn(), vi.fn()];
  const stream = { getTracks: () => stops.map((stop) => ({ stop })) } as unknown as MediaStream;
  return { stream, stops };
}

describe("classifyCameraError", () => {
  it("maps permission errors to denied", () => {
    expect(classifyCameraError(new DOMException("", "NotAllowedError"))).toBe("denied");
    expect(classifyCameraError(new DOMException("", "SecurityError"))).toBe("denied");
  });

  it("maps everything else to unavailable", () => {
    expect(classifyCameraError(new DOMException("", "NotFoundError"))).toBe("unavailable");
    expect(classifyCameraError(new DOMException("", "NotReadableError"))).toBe("unavailable");
    expect(classifyCameraError(new TypeError())).toBe("unavailable");
    expect(classifyCameraError("boom")).toBe("unavailable");
  });
});

describe("openCamera", () => {
  it("rejects as unavailable when mediaDevices is missing", async () => {
    const err = await openCamera(undefined).result.catch((e: unknown) => e);
    expect(err).toBeInstanceOf(TypeError);
    expect(classifyCameraError(err)).toBe("unavailable");
  });

  it("passes the rear-camera constraints", async () => {
    const { stream } = fakeStream();
    const getUserMedia = vi.fn().mockResolvedValue(stream);
    await expect(openCamera({ getUserMedia }).result).resolves.toBe(stream);
    expect(getUserMedia).toHaveBeenCalledWith(CAMERA_CONSTRAINTS);
  });

  it("stops a stream that arrives after cancel", async () => {
    const { stream, stops } = fakeStream();
    let resolve: (s: MediaStream) => void = () => undefined;
    const getUserMedia = vi.fn().mockReturnValue(new Promise<MediaStream>((r) => (resolve = r)));
    const { result, cancel } = openCamera({ getUserMedia });
    cancel();
    resolve(stream);
    const err = await result.catch((e: unknown) => e);
    expect((err as DOMException).name).toBe("AbortError");
    for (const stop of stops) expect(stop).toHaveBeenCalledTimes(1);
  });
});

describe("stopStream", () => {
  it("stops every track", () => {
    const { stream, stops } = fakeStream();
    stopStream(stream);
    for (const stop of stops) expect(stop).toHaveBeenCalledTimes(1);
  });

  it("is a no-op for null", () => {
    expect(() => {
      stopStream(null);
    }).not.toThrow();
  });
});

describe("watchTrackEnd", () => {
  function fakeTracks() {
    const listeners = new Set<() => void>();
    const track = {
      addEventListener: vi.fn((_: string, fn: () => void) => listeners.add(fn)),
      removeEventListener: vi.fn((_: string, fn: () => void) => listeners.delete(fn)),
    };
    const stream = { getVideoTracks: () => [track, track] } as unknown as MediaStream;
    const end = () => {
      for (const fn of [...listeners]) fn();
    };
    return { stream, end, listeners };
  }

  it("fires once when a track ends", () => {
    const { stream, end } = fakeTracks();
    const onEnded = vi.fn();
    watchTrackEnd(stream, onEnded);
    end();
    end();
    expect(onEnded).toHaveBeenCalledTimes(1);
  });

  it("stops listening after unsubscribe", () => {
    const { stream, end, listeners } = fakeTracks();
    const onEnded = vi.fn();
    const unwatch = watchTrackEnd(stream, onEnded);
    unwatch();
    end();
    expect(listeners.size).toBe(0);
    expect(onEnded).not.toHaveBeenCalled();
  });
});
