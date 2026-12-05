import { describe, expect, it, vi } from "vitest";
import type { ApiError } from "@/lib/api-error";
import { downloadErrorCode, runDownload, type DownloadState } from "./tickets-download";

const NOT_AVAILABLE: ApiError = { status: 409, code: "TICKETS_NOT_AVAILABLE", fields: [] };

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

function setup() {
  const pdf = deferred<Blob>();
  const states: DownloadState[] = [];
  const steps = {
    fetchPdf: vi.fn(() => pdf.promise),
    save: vi.fn(),
    toError: vi.fn(() => Promise.resolve(NOT_AVAILABLE)),
    onChange: (s: DownloadState) => states.push(s),
  };
  return { pdf, states, steps, inFlight: { current: false } };
}

describe("runDownload", () => {
  it("sends one request for a double click and saves the PDF once", async () => {
    const { pdf, states, steps, inFlight } = setup();
    const first = runDownload(inFlight, steps);
    const second = runDownload(inFlight, steps);
    expect(steps.fetchPdf).toHaveBeenCalledTimes(1);
    const blob = new Blob(["%PDF"]);
    pdf.resolve(blob);
    expect(await second).toBe(false);
    expect(await first).toBe(true);
    expect(steps.save).toHaveBeenCalledExactlyOnceWith(blob);
    expect(states).toEqual([
      { busy: true, error: null },
      { busy: false, error: null },
    ]);
  });

  it("maps a failure, keeps it until the next try, and allows a retry", async () => {
    const { pdf, states, steps, inFlight } = setup();
    const run = runDownload(inFlight, steps);
    pdf.reject(new Error("409"));
    await run;
    expect(steps.save).not.toHaveBeenCalled();
    expect(states.at(-1)).toEqual({ busy: false, error: NOT_AVAILABLE });
    expect(inFlight.current).toBe(false);

    steps.fetchPdf.mockResolvedValueOnce(new Blob(["%PDF"]));
    expect(await runDownload(inFlight, steps)).toBe(true);
    expect(steps.fetchPdf).toHaveBeenCalledTimes(2);
    // The retry clears the error as soon as it starts.
    expect(states.slice(-2)).toEqual([
      { busy: true, error: null },
      { busy: false, error: null },
    ]);
  });
});

describe("downloadErrorCode", () => {
  it("keeps a code the UI translates", () => {
    expect(downloadErrorCode(NOT_AVAILABLE)).toBe("TICKETS_NOT_AVAILABLE");
    expect(downloadErrorCode({ status: 404, code: "BOOKING_NOT_FOUND", fields: [] })).toBe(
      "BOOKING_NOT_FOUND",
    );
  });

  it("falls back to the generic hint for a network error, a 5xx or an unknown code", () => {
    expect(downloadErrorCode({ status: 0, code: "INTERNAL_SERVER_ERROR", fields: [] })).toBeNull();
    expect(downloadErrorCode({ status: 502, code: "SOMETHING_NEW", fields: [] })).toBeNull();
  });
});
