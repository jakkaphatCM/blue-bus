import type * as Ponyfill from "barcode-detector/ponyfill";
import type { BarcodeDetector } from "barcode-detector/ponyfill";

export const ZXING_WASM_PATH = "/vendor/zxing/zxing_reader.wasm";

export interface QrDetector {
  detect(source: HTMLVideoElement): Promise<string | null>;
  native: boolean;
}

type BarcodeDetectorCtor = typeof BarcodeDetector;
type PonyfillModule = typeof Ponyfill;

export interface DetectorDeps {
  nativeCtor?: BarcodeDetectorCtor;
  loadPonyfill?: () => Promise<PonyfillModule>;
}

function toQrDetector(detector: BarcodeDetector, native: boolean): QrDetector {
  return {
    native,
    async detect(source) {
      const results = await detector.detect(source);
      return results.find((r) => r.format === "qr_code")?.rawValue ?? null;
    },
  };
}

export async function createQrDetector(deps: DetectorDeps = {}): Promise<QrDetector> {
  const nativeCtor =
    "nativeCtor" in deps
      ? deps.nativeCtor
      : (globalThis as { BarcodeDetector?: BarcodeDetectorCtor }).BarcodeDetector;
  const loadPonyfill = deps.loadPonyfill ?? (() => import("barcode-detector/ponyfill"));

  if (nativeCtor) {
    try {
      const formats = await nativeCtor.getSupportedFormats();
      if (formats.includes("qr_code")) {
        return toQrDetector(new nativeCtor({ formats: ["qr_code"] }), true);
      }
    } catch {
      // The native service failed: fall through to the ponyfill.
    }
  }

  const mod = await loadPonyfill();
  await mod.prepareZXingModule({
    overrides: {
      locateFile: (path: string, prefix: string) =>
        path.endsWith(".wasm") ? `${ZXING_WASM_PATH}?v=${mod.ZXING_WASM_VERSION}` : prefix + path,
    },
    fireImmediately: true,
  });
  return toQrDetector(new mod.BarcodeDetector({ formats: ["qr_code"] }), false);
}
