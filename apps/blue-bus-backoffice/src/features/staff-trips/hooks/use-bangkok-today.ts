"use client";

import { useEffect, useState } from "react";
import { msUntilBangkokMidnight, todayInBangkok } from "@/features/trips";

/** Fire just past midnight, so the Bangkok date has certainly turned. */
const GRACE_MS = 1_000;

/**
 * Today's Asia/Bangkok date, rolled over at the next Bangkok midnight by one timer that
 * re-arms itself, so a tab left open past midnight moves to the new day.
 */
export function useBangkokToday(): string {
  const [today, setToday] = useState(() => todayInBangkok(new Date()));
  const [rearm, setRearm] = useState(0);
  useEffect(() => {
    const id = setTimeout(
      () => {
        setToday(todayInBangkok(new Date()));
        setRearm((n) => n + 1);
      },
      msUntilBangkokMidnight(new Date()) + GRACE_MS,
    );
    return () => {
      clearTimeout(id);
    };
  }, [today, rearm]);
  return today;
}
