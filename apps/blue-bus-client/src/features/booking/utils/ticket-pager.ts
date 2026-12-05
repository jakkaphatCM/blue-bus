/** `index` kept inside 0..count-1 (0 when there are no tickets). */
export function clampIndex(index: number, count: number): number {
  if (count <= 0) return 0;
  return Math.min(Math.max(Math.round(index), 0), count - 1);
}

/** The move an arrow key asks for: ArrowLeft -1, ArrowRight +1, anything else 0. */
export function keyStep(key: string): -1 | 0 | 1 {
  if (key === "ArrowLeft") return -1;
  if (key === "ArrowRight") return 1;
  return 0;
}

/**
 * The ticket a horizontal scroll position shows. Slides are equally wide and
 * equally spaced, so the step between two snap points is the scroll range
 * divided by the gaps between slides, whatever the padding.
 */
export function indexFromScroll(scrollLeft: number, maxScroll: number, count: number): number {
  if (count <= 1 || maxScroll <= 0) return 0;
  return clampIndex(scrollLeft / (maxScroll / (count - 1)), count);
}

/** The scroll position that snaps ticket `index` into view (inverse of `indexFromScroll`). */
export function scrollForIndex(index: number, maxScroll: number, count: number): number {
  if (count <= 1 || maxScroll <= 0) return 0;
  return (clampIndex(index, count) * maxScroll) / (count - 1);
}
