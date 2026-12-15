import { describe, expect, it, vi } from "vitest";
import type { BusImageUpload } from "../types";
import {
  createBusImageUploader,
  type UploaderDeps,
  type UploaderSnapshot,
} from "./use-bus-image-upload";

const presigned: BusImageUpload = {
  uploadId: "u1",
  url: "https://s3.example/put",
  method: "PUT",
  headers: { "Content-Type": "image/png" },
  expiresAt: "2026-12-15T00:05:00Z",
};

const png = (bytes = 3, name = "bus.png") =>
  new File([new Uint8Array(bytes)], name, { type: "image/png" });

/** What axios rejects with for an API error envelope. */
function apiError(status: number, code: string) {
  return Object.assign(new Error(code), {
    isAxiosError: true,
    response: { status, data: { error: { code } } },
  });
}

/** Lets every pending promise callback run. */
const flush = () => new Promise((resolve) => setTimeout(resolve, 0));

function setup(overrides: Partial<UploaderDeps> = {}) {
  const deps: UploaderDeps = {
    presign: vi.fn(() => Promise.resolve(presigned)),
    upload: vi.fn(() => Promise.resolve()),
    attach: vi.fn(() => Promise.resolve()),
    ...overrides,
  };
  const seen: UploaderSnapshot[] = [];
  const uploader = createBusImageUploader(deps, (snap) => seen.push(snap));
  const last = () => seen.at(-1) ?? uploader.snapshot();
  return { deps, uploader, seen, last };
}

describe("createBusImageUploader", () => {
  it("presigns, uploads and attaches a new image, then is done", async () => {
    const { deps, uploader, seen, last } = setup();
    const file = png();
    uploader.start({ kind: "add" }, file);
    await flush();
    expect(deps.presign).toHaveBeenCalledWith({ contentType: "image/png", size: 3 });
    expect(deps.upload).toHaveBeenCalledWith(
      presigned,
      file,
      expect.any(Function),
      expect.any(AbortSignal),
    );
    expect(deps.attach).toHaveBeenCalledWith({ uploadId: "u1" });
    expect(seen.map((s) => s.state.phase)).toEqual(["checking", "uploading", "attaching", "done"]);
    expect(last().state.phase).toBe("done");
  });

  it("refuses a 6 MB file inline and sends no request", async () => {
    const { deps, uploader, last } = setup();
    uploader.start({ kind: "add" }, png(6 * 1024 * 1024, "big.png"));
    await flush();
    expect(last().refused).toEqual({ name: "big.png", code: "TOO_LARGE" });
    expect(last().state.phase).toBe("idle");
    expect(deps.presign).not.toHaveBeenCalled();
  });

  it("refuses a HEIC file by type", () => {
    const { deps, uploader, last } = setup();
    uploader.start({ kind: "add" }, new File(["x"], "IMG.HEIC", { type: "image/heic" }));
    expect(last().refused).toEqual({ name: "IMG.HEIC", code: "UNSUPPORTED_TYPE" });
    expect(deps.presign).not.toHaveBeenCalled();
  });

  it("reports upload progress as a fraction", async () => {
    let report: (f: number) => void = () => undefined;
    let finish: () => void = () => undefined;
    const { uploader, last } = setup({
      upload: vi.fn((_u, _f, onProgress: (f: number) => void) => {
        report = onProgress;
        return new Promise<void>((resolve) => {
          finish = resolve;
        });
      }),
    });
    uploader.start({ kind: "add" }, png());
    await flush();
    report(0.4);
    expect(last().state).toMatchObject({ phase: "uploading", fraction: 0.4 });
    finish();
    await flush();
    expect(last().state.phase).toBe("done");
  });

  it("an XHR failure fails with STORAGE_UNAVAILABLE and retry sends the same file again", async () => {
    const upload = vi
      .fn<UploaderDeps["upload"]>()
      .mockRejectedValueOnce(new Error("Storage upload failed"))
      .mockResolvedValue(undefined);
    const { deps, uploader, last } = setup({ upload });
    const file = png();
    uploader.start({ kind: "add" }, file);
    await flush();
    expect(last().state).toMatchObject({
      phase: "failed",
      file,
      error: { code: "STORAGE_UNAVAILABLE" },
    });
    expect(deps.attach).not.toHaveBeenCalled();

    uploader.retry();
    await flush();
    expect(deps.presign).toHaveBeenCalledTimes(2);
    expect(upload.mock.calls[1]?.[1]).toBe(file);
    expect(last().state.phase).toBe("done");
  });

  it("an attach refused with STORAGE_UNAVAILABLE keeps that code", async () => {
    const { uploader, last } = setup({
      attach: vi.fn(() => Promise.reject(apiError(503, "STORAGE_UNAVAILABLE"))),
    });
    uploader.start({ kind: "add" }, png());
    await flush();
    expect(last().state).toMatchObject({
      phase: "failed",
      error: { status: 503, code: "STORAGE_UNAVAILABLE" },
    });
  });

  it("a replace sends replaceImageId to presign and attach", async () => {
    const { deps, uploader } = setup();
    uploader.start({ kind: "replace", imageId: "img2" }, png());
    await flush();
    expect(deps.presign).toHaveBeenCalledWith({
      contentType: "image/png",
      size: 3,
      replaceImageId: "img2",
    });
    expect(deps.attach).toHaveBeenCalledWith({ uploadId: "u1", replaceImageId: "img2" });
  });

  it("cancel aborts the upload through its signal and goes back to idle", async () => {
    let signal: AbortSignal | undefined;
    const { deps, uploader, last } = setup({
      upload: vi.fn((_u, _f, _p, s: AbortSignal) => {
        signal = s;
        return new Promise<void>((_resolve, reject) => {
          s.addEventListener("abort", () => {
            reject(new DOMException("aborted", "AbortError"));
          });
        });
      }),
    });
    uploader.start({ kind: "add" }, png());
    await flush();
    uploader.cancel();
    await flush();
    expect(signal?.aborted).toBe(true);
    expect(last().state.phase).toBe("idle");
    expect(deps.attach).not.toHaveBeenCalled();
  });

  it("a cancel while presigning stops before the upload", async () => {
    let answer: (u: BusImageUpload) => void = () => undefined;
    const { deps, uploader, last } = setup({
      presign: vi.fn(
        () =>
          new Promise<BusImageUpload>((resolve) => {
            answer = resolve;
          }),
      ),
    });
    uploader.start({ kind: "add" }, png());
    uploader.cancel();
    answer(presigned);
    await flush();
    expect(deps.upload).not.toHaveBeenCalled();
    expect(last().state.phase).toBe("idle");
  });

  it("starts nothing while another write is running (one image write at a time)", async () => {
    const { deps, uploader } = setup({
      upload: vi.fn(() => new Promise<void>(() => undefined)),
    });
    uploader.start({ kind: "add" }, png());
    await flush();
    uploader.start({ kind: "replace", imageId: "img1" }, png());
    await flush();
    expect(deps.presign).toHaveBeenCalledTimes(1);
  });

  it("a new pick clears the refused-file notice; dismiss clears a failure", async () => {
    const { uploader, last } = setup({
      presign: vi.fn(() => Promise.reject(apiError(409, "BUS_IMAGE_LIMIT"))),
    });
    uploader.start({ kind: "add" }, png(6 * 1024 * 1024));
    expect(last().refused).not.toBeNull();
    uploader.start({ kind: "add" }, png());
    expect(last().refused).toBeNull();
    await flush();
    expect(last().state).toMatchObject({ phase: "failed", error: { code: "BUS_IMAGE_LIMIT" } });
    uploader.cancel();
    expect(last().state.phase).toBe("idle");
  });
});
