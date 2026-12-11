import { describe, expect, it, vi } from "vitest";
import { pdfFilename, runOnce } from "./pdf-download";

describe("pdfFilename", () => {
  it("names the file after the reference", () => {
    expect(pdfFilename("BX7K2M")).toBe("bluebus-BX7K2M.pdf");
  });
});

describe("runOnce", () => {
  it("ignores calls while one is in flight, then accepts the next", async () => {
    const inFlight = { current: false };
    let finish: () => void = () => undefined;
    const task = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          finish = resolve;
        }),
    );
    const first = runOnce(inFlight, task);
    const second = runOnce(inFlight, task);
    expect(task).toHaveBeenCalledTimes(1);
    expect(await second).toBe(false);
    finish();
    expect(await first).toBe(true);
    expect(inFlight.current).toBe(false);
    void runOnce(inFlight, task);
    expect(task).toHaveBeenCalledTimes(2);
  });

  it("frees the guard after a failure", async () => {
    const inFlight = { current: false };
    await expect(runOnce(inFlight, () => Promise.reject(new Error("x")))).rejects.toThrow("x");
    expect(inFlight.current).toBe(false);
  });
});
