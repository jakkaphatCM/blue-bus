import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { BusImageUpload } from "../types";
import { uploadToStorage } from "./upload-to-storage";

class FakeXhr {
  static last: FakeXhr;
  method = "";
  url = "";
  headers: Record<string, string> = {};
  status = 0;
  body: unknown;
  aborted = false;
  upload: { onprogress: ((e: unknown) => void) | null } = { onprogress: null };
  onload: (() => void) | null = null;
  onerror: (() => void) | null = null;
  onabort: (() => void) | null = null;
  constructor() {
    FakeXhr.last = this;
  }
  open(method: string, url: string) {
    this.method = method;
    this.url = url;
  }
  setRequestHeader(k: string, v: string) {
    this.headers[k] = v;
  }
  send(body: unknown) {
    this.body = body;
  }
  abort() {
    this.aborted = true;
    this.onabort?.();
  }
}

const noop = () => undefined;

const upload: BusImageUpload = {
  uploadId: "u1",
  url: "https://s3.example/put?sig=1",
  method: "PUT",
  headers: { "Content-Type": "image/png", "Content-Length": "3" },
  expiresAt: "2026-12-14T00:00:00Z",
};
const file = new File(["abc"], "a.png", { type: "image/png" });

beforeEach(() => vi.stubGlobal("XMLHttpRequest", FakeXhr));
afterEach(() => vi.unstubAllGlobals());

describe("uploadToStorage", () => {
  it("sends the file to the presigned url with the returned headers but Content-Length", async () => {
    const p = uploadToStorage(upload, file, noop, new AbortController().signal);
    const x = FakeXhr.last;
    x.status = 200;
    x.onload?.();
    await expect(p).resolves.toBeUndefined();
    expect(x.method).toBe("PUT");
    expect(x.url).toBe(upload.url);
    expect(x.headers).toEqual({ "Content-Type": "image/png" });
    expect(x.body).toBe(file);
  });

  it("skips Content-Length in any case (browsers refuse it and send the length anyway)", async () => {
    const p = uploadToStorage(
      { ...upload, headers: { "content-length": "3", "x-amz-meta-a": "b" } },
      file,
      noop,
      new AbortController().signal,
    );
    const x = FakeXhr.last;
    x.status = 200;
    x.onload?.();
    await p;
    expect(x.headers).toEqual({ "x-amz-meta-a": "b" });
  });

  it("reports progress as fractions", async () => {
    const seen: number[] = [];
    const p = uploadToStorage(
      upload,
      file,
      (f) => {
        seen.push(f);
      },
      new AbortController().signal,
    );
    const x = FakeXhr.last;
    x.upload.onprogress?.({ lengthComputable: true, loaded: 1, total: 4 });
    x.upload.onprogress?.({ lengthComputable: true, loaded: 4, total: 4 });
    x.status = 200;
    x.onload?.();
    await p;
    expect(seen).toEqual([0.25, 1]);
  });

  it("rejects a non-2xx status", async () => {
    const p = uploadToStorage(upload, file, noop, new AbortController().signal);
    FakeXhr.last.status = 403;
    FakeXhr.last.onload?.();
    await expect(p).rejects.toThrow();
  });

  it("rejects a network error", async () => {
    const p = uploadToStorage(upload, file, noop, new AbortController().signal);
    FakeXhr.last.onerror?.();
    await expect(p).rejects.toThrow();
  });

  it("aborts with an AbortError", async () => {
    const ctrl = new AbortController();
    const p = uploadToStorage(upload, file, noop, ctrl.signal);
    ctrl.abort();
    await expect(p).rejects.toMatchObject({ name: "AbortError" });
    expect(FakeXhr.last.aborted).toBe(true);
  });

  it("rejects at once when already aborted", async () => {
    const ctrl = new AbortController();
    ctrl.abort();
    await expect(uploadToStorage(upload, file, noop, ctrl.signal)).rejects.toMatchObject({
      name: "AbortError",
    });
  });
});
