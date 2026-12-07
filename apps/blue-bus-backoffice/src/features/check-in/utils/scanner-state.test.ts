import { describe, expect, it } from "vitest";
import { retryTargets, scanReducer, scannerMode, type ScanState } from "./scanner-state";
import { verdict } from "./test-check-in";

const valid = verdict();
const scanning: ScanState = { step: "scanning" };

describe("scanReducer", () => {
  it("accepts a code while scanning", () => {
    expect(scanReducer(scanning, { type: "code" })).toEqual({ step: "verifying" });
  });

  it("ignores a code while a sheet is open", () => {
    for (const state of [
      { step: "verifying" },
      { step: "verdict", verdict: valid },
      { step: "checking", verdict: valid },
      { step: "done", verdict: verdict({ outcome: "checked_in" }) },
      { step: "error", code: null, during: "verify" },
    ] as ScanState[]) {
      expect(scanReducer(state, { type: "code" })).toBe(state);
    }
  });

  it("moves verifying to a verdict or an error", () => {
    const verifying: ScanState = { step: "verifying" };
    expect(scanReducer(verifying, { type: "verified", verdict: valid })).toEqual({
      step: "verdict",
      verdict: valid,
    });
    expect(scanReducer(verifying, { type: "verifyFailed", code: "X" })).toEqual({
      step: "error",
      code: "X",
      during: "verify",
    });
    expect(scanReducer(scanning, { type: "verified", verdict: valid })).toBe(scanning);
  });

  it("accepts checkIn only for a valid verdict", () => {
    expect(scanReducer({ step: "verdict", verdict: valid }, { type: "checkIn" })).toEqual({
      step: "checking",
      verdict: valid,
    });
    const refused: ScanState = { step: "verdict", verdict: verdict({ outcome: "too_early" }) };
    expect(scanReducer(refused, { type: "checkIn" })).toBe(refused);
    expect(scanReducer(scanning, { type: "checkIn" })).toBe(scanning);
  });

  it("ignores a second checkIn while checking", () => {
    const checking: ScanState = { step: "checking", verdict: valid };
    expect(scanReducer(checking, { type: "checkIn" })).toBe(checking);
  });

  it("moves to done when the ticket was checked in", () => {
    const checking: ScanState = { step: "checking", verdict: valid };
    const done = verdict({ outcome: "checked_in" });
    expect(scanReducer(checking, { type: "checkedIn", results: [done] })).toEqual({
      step: "done",
      verdict: done,
    });
  });

  it("shows the server's refusal when check-in loses a race", () => {
    const checking: ScanState = { step: "checking", verdict: valid };
    const lost = verdict({ outcome: "already_checked_in" });
    expect(scanReducer(checking, { type: "checkedIn", results: [lost] })).toEqual({
      step: "verdict",
      verdict: lost,
    });
  });

  it("ignores checkedIn and checkInFailed outside checking", () => {
    expect(scanReducer(scanning, { type: "checkedIn", results: [valid] })).toBe(scanning);
    expect(scanReducer(scanning, { type: "checkInFailed", code: null })).toBe(scanning);
  });

  it("moves checking to error when check-in fails", () => {
    expect(
      scanReducer({ step: "checking", verdict: valid }, { type: "checkInFailed", code: null }),
    ).toEqual({ step: "error", code: null, during: "checkIn" });
  });

  it("resumes scanning from any state", () => {
    for (const state of [
      { step: "verifying" },
      { step: "verdict", verdict: valid },
      { step: "checking", verdict: valid },
      { step: "error", code: "X", during: "verify" },
    ] as ScanState[]) {
      expect(scanReducer(state, { type: "resume" })).toEqual({ step: "scanning" });
    }
  });
});

describe("scannerMode", () => {
  const ok = {
    manifestStatus: "ok",
    window: "open",
    camera: "live",
    detector: "ready",
  } as const;

  it("is loading while the manifest is pending", () => {
    expect(scannerMode({ ...ok, manifestStatus: "pending", window: null })).toBe("loading");
  });
  it("is notFound on a 404 and loadError on another error", () => {
    expect(scannerMode({ ...ok, manifestStatus: "error404", window: null })).toBe("notFound");
    expect(scannerMode({ ...ok, manifestStatus: "error", window: null })).toBe("loadError");
  });
  it("lets the window win over the camera", () => {
    expect(scannerMode({ ...ok, window: "notYet", camera: "denied" })).toBe("notYet");
    expect(scannerMode({ ...ok, window: "closed" })).toBe("closed");
    expect(scannerMode({ ...ok, window: "cancelled" })).toBe("cancelled");
  });
  it("maps a denied camera and an unavailable camera or detector", () => {
    expect(scannerMode({ ...ok, camera: "denied" })).toBe("denied");
    expect(scannerMode({ ...ok, camera: "unavailable" })).toBe("unavailable");
    expect(scannerMode({ ...ok, detector: "unavailable" })).toBe("unavailable");
  });
  it("is camera otherwise, also while the camera or detector is starting", () => {
    expect(scannerMode(ok)).toBe("camera");
    expect(scannerMode({ ...ok, camera: "starting", detector: "loading" })).toBe("camera");
  });
});

describe("retryTargets", () => {
  const base = { camera: "live", detector: "ready", manifestError: false } as const;

  it("retries nothing when nothing failed", () => {
    expect(retryTargets(base)).toEqual({ camera: false, detector: false, manifest: false });
  });
  it("retries only the camera when it is denied or unavailable", () => {
    for (const camera of ["denied", "unavailable"] as const) {
      expect(retryTargets({ ...base, camera })).toEqual({
        camera: true,
        detector: false,
        manifest: false,
      });
    }
  });
  it("retries only the detector when it is unavailable", () => {
    expect(retryTargets({ ...base, detector: "unavailable" })).toEqual({
      camera: false,
      detector: true,
      manifest: false,
    });
  });
  it("retries the manifest on its error", () => {
    expect(retryTargets({ ...base, manifestError: true }).manifest).toBe(true);
  });
});
