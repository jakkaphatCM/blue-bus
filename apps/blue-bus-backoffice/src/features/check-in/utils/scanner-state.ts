import type { CheckInVerdict } from "../types";
import type { CheckInWindow } from "./manifest";

export type ScanState =
  | { step: "scanning" }
  | { step: "verifying" }
  | { step: "verdict"; verdict: CheckInVerdict }
  | { step: "checking"; verdict: CheckInVerdict }
  | { step: "done"; verdict: CheckInVerdict }
  | { step: "error"; code: string | null; during: "verify" | "checkIn" };

export type ScanEvent =
  | { type: "code" }
  | { type: "verified"; verdict: CheckInVerdict }
  | { type: "verifyFailed"; code: string | null }
  | { type: "checkIn" }
  | { type: "checkedIn"; results: CheckInVerdict[] }
  | { type: "checkInFailed"; code: string | null }
  | { type: "resume" };

/** One scan at a time: every event that does not fit the current step leaves the state as it is. */
export function scanReducer(state: ScanState, event: ScanEvent): ScanState {
  switch (event.type) {
    case "code":
      return state.step === "scanning" ? { step: "verifying" } : state;
    case "verified":
      return state.step === "verifying" ? { step: "verdict", verdict: event.verdict } : state;
    case "verifyFailed":
      return state.step === "verifying"
        ? { step: "error", code: event.code, during: "verify" }
        : state;
    case "checkIn":
      return state.step === "verdict" && state.verdict.outcome === "valid"
        ? { step: "checking", verdict: state.verdict }
        : state;
    case "checkedIn": {
      if (state.step !== "checking") return state;
      const first = event.results[0];
      if (!first) return { step: "error", code: null, during: "checkIn" };
      return first.outcome === "checked_in"
        ? { step: "done", verdict: first }
        : { step: "verdict", verdict: first };
    }
    case "checkInFailed":
      return state.step === "checking"
        ? { step: "error", code: event.code, during: "checkIn" }
        : state;
    case "resume":
      return { step: "scanning" };
  }
}

export type ScannerMode =
  | "camera"
  | "denied"
  | "unavailable"
  | "notYet"
  | "closed"
  | "cancelled"
  | "notFound"
  | "loadError"
  | "loading";

/** What the scanner page shows; the first match wins. */
export function scannerMode(input: {
  manifestStatus: "pending" | "error404" | "error" | "ok";
  window: CheckInWindow | null;
  camera: "idle" | "starting" | "live" | "denied" | "unavailable";
  detector: "loading" | "ready" | "unavailable";
}): ScannerMode {
  if (input.manifestStatus === "pending") return "loading";
  if (input.manifestStatus === "error404") return "notFound";
  if (input.manifestStatus === "error") return "loadError";
  if (input.window !== null && input.window !== "open") return input.window;
  if (input.camera === "denied") return "denied";
  if (input.camera === "unavailable" || input.detector === "unavailable") return "unavailable";
  return "camera";
}

/** What the retry button re-runs: only the part that failed, so a working detector is never reloaded. */
export function retryTargets(input: {
  camera: "idle" | "starting" | "live" | "denied" | "unavailable";
  detector: "loading" | "ready" | "unavailable";
  manifestError: boolean;
}): { camera: boolean; detector: boolean; manifest: boolean } {
  return {
    camera: input.camera === "denied" || input.camera === "unavailable",
    detector: input.detector === "unavailable",
    manifest: input.manifestError,
  };
}
