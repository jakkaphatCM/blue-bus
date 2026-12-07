/**
 * Calendar arithmetic on `YYYY-MM-DD` day strings. Days are civil dates with
 * no time zone: they are built at UTC midnight and read back with UTC getters,
 * so the device zone never shifts a day.
 */

const DAY = /^(\d{4})-(\d{2})-(\d{2})$/;

/** The day as UTC midnight, or null for a malformed string. */
export function parseDay(day: string): Date | null {
  const m = DAY.exec(day);
  if (!m) return null;
  return new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3])));
}

function format(d: Date): string {
  return d.toISOString().slice(0, 10);
}

/** `day` moved by `n` days. */
export function addDays(day: string, n: number): string {
  const d = parseDay(day);
  if (!d) return day;
  d.setUTCDate(d.getUTCDate() + n);
  return format(d);
}

/** `day` moved by `n` months, its day of month clamped (31 Jan + 1 month = 28/29 Feb). */
export function addMonths(day: string, n: number): string {
  const d = parseDay(day);
  if (!d) return day;
  const first = new Date(Date.UTC(d.getUTCFullYear(), d.getUTCMonth() + n, 1));
  const last = new Date(Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + 1, 0)).getUTCDate();
  first.setUTCDate(Math.min(d.getUTCDate(), last));
  return format(first);
}

/** Monday-first weekday, 0 (Mon) .. 6 (Sun), like the timetable's จ.–อา. */
export function weekdayMonFirst(day: string): number {
  const d = parseDay(day);
  return d ? (d.getUTCDay() + 6) % 7 : 0;
}

/** Whether two days fall in the same month. */
export function sameMonth(a: string, b: string): boolean {
  return a.slice(0, 7) === b.slice(0, 7);
}

/**
 * The 42 days (6 Monday-first weeks) shown for the month of `day`: the first
 * row starts on the Monday on or before the 1st. Always 6 rows, so the
 * calendar keeps its height from month to month.
 */
export function monthGrid(day: string): string[] {
  const first = `${day.slice(0, 7)}-01`;
  const start = addDays(first, -weekdayMonFirst(first));
  return Array.from({ length: 42 }, (_, i) => addDays(start, i));
}
