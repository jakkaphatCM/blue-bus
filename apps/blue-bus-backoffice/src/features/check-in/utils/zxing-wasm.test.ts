import { createHash } from "node:crypto";
import { existsSync, readFileSync } from "node:fs";
import { resolve } from "node:path";

import { ZXING_WASM_SHA256 } from "barcode-detector/ponyfill";
import { describe, expect, it } from "vitest";

describe("zxing wasm", () => {
  it("the self-hosted wasm matches the library version", () => {
    const file = resolve(process.cwd(), "public/vendor/zxing/zxing_reader.wasm");
    if (!existsSync(file)) throw new Error("run: node scripts/copy-zxing-wasm.mjs");
    const hash = createHash("sha256").update(readFileSync(file)).digest("hex");
    expect(hash).toBe(ZXING_WASM_SHA256);
  });
});
