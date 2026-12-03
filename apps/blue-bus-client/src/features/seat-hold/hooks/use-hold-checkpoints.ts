"use client";

import { useEffect, useState } from "react";
import { clockOffsetMs } from "@/lib/countdown";
import type { HoldSnapshot } from "@/types/hold";

/**
 * A device time that moves only at the hold's checkpoints, not every second:
 * when the hold changes, at its deadline, and when `graceMs` past the
 * deadline is over (which also calls `onGraceOver`, once). For screens that
 * only need the hold's phase (the seat page), so they do not re-render every
 * second. Null until checked on the client. Timers are cleared on cleanup.
 */
export function useHoldCheckpoints(
  snapshot: HoldSnapshot | undefined,
  graceMs: number,
  onGraceOver: () => void,
): number | null {
  const [checkedAt, setCheckedAt] = useState<number | null>(null);
  const hold = snapshot?.hold ?? null;
  const receivedAt = snapshot?.receivedAt;

  useEffect(() => {
    if (!hold || receivedAt === undefined) return;
    const offset = clockOffsetMs(hold.serverTime, receivedAt);
    const check = () => {
      setCheckedAt(Date.now());
    };
    check();
    const untilDeadline = Date.parse(hold.expiresAt) - (Date.now() + offset);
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
  }, [hold, receivedAt, graceMs, onGraceOver]);

  return hold ? checkedAt : null;
}
