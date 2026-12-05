import QRCode from "qrcode";

/** The ticket token as a square grid of dark (true) and light modules, error correction M. */
export function qrModules(token: string): boolean[][] {
  const { size, data } = QRCode.create(token, { errorCorrectionLevel: "M" }).modules;
  return Array.from({ length: size }, (_, row) =>
    Array.from({ length: size }, (_, col) => data[row * size + col] === 1),
  );
}

/**
 * SVG path data for the dark modules, offset by a `quiet` zone on every side:
 * one rectangle per horizontal run, so the QR is a single `<path>`.
 */
export function qrPathData(modules: boolean[][], quiet: number): string {
  const parts: string[] = [];
  modules.forEach((row, y) => {
    let x = 0;
    while (x < row.length) {
      if (!row[x]) {
        x++;
        continue;
      }
      let run = 1;
      while (row[x + run]) run++;
      parts.push(`M${String(x + quiet)} ${String(y + quiet)}h${String(run)}v1h-${String(run)}z`);
      x += run;
    }
  });
  return parts.join("");
}
