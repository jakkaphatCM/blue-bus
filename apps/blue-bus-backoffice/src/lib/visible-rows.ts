/**
 * A long list collapsed in place: the first `limit` rows, or every row once
 * expanded. `hidden` is how many rows the collapsed list leaves out (0 when
 * nothing is hidden), so the expander shows only when `hidden > 0` or expanded.
 */
export function visibleRows<T>(
  rows: readonly T[],
  limit: number,
  expanded: boolean,
): { rows: T[]; hidden: number } {
  if (expanded || rows.length <= limit) {
    return { rows: [...rows], hidden: 0 };
  }
  return { rows: rows.slice(0, limit), hidden: rows.length - limit };
}
