// Calendar arithmetic on Bangkok date keys (`YYYY-MM-DD`) and month keys
// (`YYYY-MM`). Keys are plain calendar days, so the maths runs on UTC
// getters, which never depend on the device time zone.

const pad = (n: number) => String(n).padStart(2, "0");

function parts(key: string): [number, number, number] {
  const [y = 0, m = 1, d = 1] = key.split("-").map(Number);
  return [y, m, d];
}

function daysInMonth(year: number, month: number): number {
  return new Date(Date.UTC(year, month, 0)).getUTCDate();
}

function toMonthKey(year: number, month: number): string {
  return `${String(year)}-${pad(month)}`;
}

/** The `YYYY-MM` month of a date key. */
export function monthOf(dateKey: string): string {
  return dateKey.slice(0, 7);
}

/** `monthKey` moved by `n` months (negative goes back). */
export function addMonths(monthKey: string, n: number): string {
  const [y, m] = parts(monthKey);
  const index = y * 12 + (m - 1) + n;
  return toMonthKey(Math.floor(index / 12), (index % 12) + 1);
}

/** The same day `n` months away, clamped to that month's last day. */
export function shiftMonth(dateKey: string, n: number): string {
  const target = addMonths(monthOf(dateKey), n);
  const [y, m] = parts(target);
  const day = Math.min(parts(dateKey)[2], daysInMonth(y, m));
  return `${target}-${pad(day)}`;
}

/** 0 = Sunday … 6 = Saturday. */
export function dayOfWeek(dateKey: string): number {
  const [y, m, d] = parts(dateKey);
  return new Date(Date.UTC(y, m - 1, d)).getUTCDay();
}

/**
 * The month as weeks of 7 cells, Sunday first. Cells outside the month are
 * `null`, so the grid shows them blank.
 */
export function monthGrid(monthKey: string): (string | null)[][] {
  const [y, m] = parts(monthKey);
  const lead = dayOfWeek(`${monthKey}-01`);
  const cells: (string | null)[] = Array.from({ length: lead }, () => null);
  for (let day = 1; day <= daysInMonth(y, m); day += 1) {
    cells.push(`${monthKey}-${pad(day)}`);
  }
  while (cells.length % 7 !== 0) cells.push(null);
  const weeks: (string | null)[][] = [];
  for (let i = 0; i < cells.length; i += 7) weeks.push(cells.slice(i, i + 7));
  return weeks;
}

/** Days before Bangkok today can't be picked. */
export function isBeforeToday(dateKey: string, today: string): boolean {
  return dateKey < today;
}
