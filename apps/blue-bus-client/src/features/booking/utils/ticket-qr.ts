import QRCode from "qrcode";

/** The ticket token as a square grid of dark (true) and light modules, error correction M. */
export function qrModules(token: string): boolean[][] {
  const { size, data } = QRCode.create(token, { errorCorrectionLevel: "M" }).modules;
  return Array.from({ length: size }, (_, row) =>
    Array.from({ length: size }, (_, col) => data[row * size + col] === 1),
  );
}
