"use client";

import { useEffect, useState } from "react";

/**
 * A device time that moves only at a reservation's checkpoints, not every
 * second: when its deadline or clock offset changes, at the deadline, and
 * when `graceMs` past the deadline is over (which also calls `onGraceOver`,
 * once). For screens that only need the reservation's phase (the seat page),
 * so they do not re-render every second. Null until checked on the client, and
 * while there is no deadline. Timers are cleared on cleanup.
 */
export function useHoldCheckpoints(
  /** The deadline on the server clock (RFC 3339), or null without a reservation. */
  expiresAt: string | null,
  /** Server clock minus device clock. */
  offsetMs: number,
  graceMs: number,
  onGraceOver: () => void,
): number | null {
  const [checkedAt, setCheckedAt] = useState<number | null>(null);

  useEffect(() => {
    if (expiresAt === null) return;
    const check = () => {
      setCheckedAt(Date.now());
    };
    check();
    const untilDeadline = Date.parse(expiresAt) - (Date.now() + offsetMs);
    const timers: ReturnType<typeof setTimeout>[] = [];
    if (untilDeadline > 0) timers.push(setTimeout(check, untilDeadline + 50));
    // Already past the grace: the mount refetch has the answer; do not loop.
    if (untilDeadline + graceMs > 0) {
      timers.push(
        setTimeout(
          () => {
            check();
            onGraceOver();
          },
          untilDeadline + graceMs + 50,
        ),
      );
    }
    return () => {
      for (const timer of timers) clearTimeout(timer);
    };
  }, [expiresAt, offsetMs, graceMs, onGraceOver]);

  return expiresAt === null ? null : checkedAt;
}
