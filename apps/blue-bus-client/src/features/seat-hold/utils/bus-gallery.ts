import type { BusImage } from "../types";

/** The images still worth showing: one whose url failed to load drops out. */
export function visibleImages(images: BusImage[], failed: ReadonlySet<string>): BusImage[] {
  return images.filter((image) => !failed.has(image.url));
}

/** The viewer's next index for an arrow key, or null (another key, or already at that end). */
export function stepIndex(index: number, count: number, key: string): number | null {
  if (key === "ArrowRight") return index + 1 < count ? index + 1 : null;
  if (key === "ArrowLeft") return index > 0 ? index - 1 : null;
  return null;
}

/** Keeps the viewer's index inside the list, e.g. after an image failed to load. */
export function clampIndex(index: number, count: number): number {
  return Math.min(Math.max(index, 0), Math.max(count - 1, 0));
}

/**
 * The viewer index once the shown list is known: with no image left (all failed
 * to load, or the bus stopped showing them) the viewer closes for good, so a
 * later snapshot with images never opens it unasked.
 */
export function settleViewer(viewer: number | null, count: number): number | null {
  return count === 0 ? null : viewer;
}

export type ViewerKeyAction = { kind: "move"; index: number } | { kind: "close" };

/** What a key does in the viewer: an arrow moves (null at that end), Escape closes. */
export function viewerKey(index: number, count: number, key: string): ViewerKeyAction | null {
  if (key === "Escape") return { kind: "close" };
  const next = stepIndex(index, count, key);
  return next === null ? null : { kind: "move", index: next };
}
