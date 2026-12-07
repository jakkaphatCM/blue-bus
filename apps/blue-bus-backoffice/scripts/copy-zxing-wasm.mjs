import { copyFileSync, mkdirSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

// pnpm does not hoist zxing-wasm, so resolve it from barcode-detector's own location.
const require = createRequire(import.meta.resolve("barcode-detector/ponyfill"));
const source = require.resolve("zxing-wasm/reader/zxing_reader.wasm");
const target = resolve(
  dirname(fileURLToPath(import.meta.url)),
  "../public/vendor/zxing/zxing_reader.wasm",
);

mkdirSync(dirname(target), { recursive: true });
copyFileSync(source, target);
console.log(`copied zxing_reader.wasm to ${target}`);
