import { describe, expect, it, vi } from "vitest";

import { createQrDetector, type DetectorDeps } from "./qr-detector";

type NativeCtor = NonNullable<DetectorDeps["nativeCtor"]>;
type Ponyfill = Awaited<ReturnType<NonNullable<DetectorDeps["loadPonyfill"]>>>;

function fakeCtor(formats: string[], results: unknown[] = []) {
  const ctor = vi.fn(function () {
    return { detect: vi.fn().mockResolvedValue(results) };
  });
  return Object.assign(ctor, {
    getSupportedFormats: vi.fn().mockResolvedValue(formats),
  }) as unknown as NativeCtor;
}

function fakePonyfill(prepare: () => Promise<unknown>, results: unknown[] = []) {
  const prepareZXingModule = vi.fn(prepare);
  const mod = {
    BarcodeDetector: fakeCtor(["qr_code"], results),
    prepareZXingModule,
    ZXING_WASM_VERSION: "9.9.9",
  } as unknown as Ponyfill;
  return { mod, prepareZXingModule };
}

const video = {} as HTMLVideoElement;

describe("createQrDetector", () => {
  it("uses the native detector when it reads qr_code", async () => {
    const loadPonyfill = vi.fn();
    const detector = await createQrDetector({ nativeCtor: fakeCtor(["qr_code"]), loadPonyfill });
    expect(loadPonyfill).not.toHaveBeenCalled();
    expect(detector.native).toBe(true);
  });

  it.each([
    ["native lacks qr_code", fakeCtor(["ean_13"])],
    ["native is missing", undefined],
  ])("falls back to the ponyfill when %s", async (_name, nativeCtor) => {
    const { mod, prepareZXingModule } = fakePonyfill(() => Promise.resolve());
    const loadPonyfill = vi.fn().mockResolvedValue(mod);
    const detector = await createQrDetector({ nativeCtor, loadPonyfill });
    expect(loadPonyfill).toHaveBeenCalledTimes(1);
    expect(detector.native).toBe(false);
    const arg = prepareZXingModule.mock.calls.flat()[0] as unknown as {
      overrides: { locateFile: (p: string, prefix: string) => string };
      fireImmediately: boolean;
    };
    expect(arg.fireImmediately).toBe(true);
    expect(arg.overrides.locateFile("zxing_reader.wasm", "https://cdn/")).toBe(
      "/vendor/zxing/zxing_reader.wasm?v=9.9.9",
    );
    expect(arg.overrides.locateFile("x.js", "https://cdn/")).toBe("https://cdn/x.js");
  });

  it("falls back to the ponyfill when native getSupportedFormats rejects", async () => {
    const nativeCtor = Object.assign(vi.fn(), {
      getSupportedFormats: vi.fn().mockRejectedValue(new Error("service down")),
    }) as unknown as NativeCtor;
    const { mod } = fakePonyfill(() => Promise.resolve());
    const loadPonyfill = vi.fn().mockResolvedValue(mod);
    const detector = await createQrDetector({ nativeCtor, loadPonyfill });
    expect(loadPonyfill).toHaveBeenCalledTimes(1);
    expect(detector.native).toBe(false);
  });

  it("rejects when the wasm cannot load", async () => {
    const { mod } = fakePonyfill(() => Promise.reject(new Error("wasm 404")));
    await expect(createQrDetector({ loadPonyfill: () => Promise.resolve(mod) })).rejects.toThrow(
      "wasm 404",
    );
  });

  it("returns the first qr_code rawValue, or null", async () => {
    const hit = [
      { format: "ean_13", rawValue: "x" },
      { format: "qr_code", rawValue: "BBT1.A.B" },
    ];
    const a = await createQrDetector({ nativeCtor: fakeCtor(["qr_code"], hit) });
    expect(await a.detect(video)).toBe("BBT1.A.B");
    const b = await createQrDetector({ nativeCtor: fakeCtor(["qr_code"], []) });
    expect(await b.detect(video)).toBeNull();
  });
});
