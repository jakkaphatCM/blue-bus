import { bangkokDay } from "./format";

/** The older of two server instants, or whichever has arrived; undefined when neither has. */
export function oldestServerTime(a: string | undefined, b: string | undefined): string | undefined {
  if (a === undefined) return b;
  if (b === undefined) return a;
  return Date.parse(a) <= Date.parse(b) ? a : b;
}

/**
 * The Bangkok day a server instant is on when it differs from `today` (the day
 * the route was rendered for), else null. A tab left open past midnight sees
 * this change and refreshes the route so "today" moves on.
 */
export function rolledOverDay(today: string, serverTimes: (string | undefined)[]): string | null {
  const latest = serverTimes.reduce<string | undefined>((acc, t) => {
    if (t === undefined) return acc;
    return acc === undefined || Date.parse(t) > Date.parse(acc) ? t : acc;
  }, undefined);
  if (latest === undefined) return null;
  const day = bangkokDay(latest);
  return day === today ? null : day;
}
