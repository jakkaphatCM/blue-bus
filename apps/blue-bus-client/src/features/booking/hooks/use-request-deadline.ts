"use client";

import { useEffect, useRef, useState } from "react";
import { clockOffsetMs } from "@/lib/countdown";
import type { Booking } from "@/types/booking";
import { deadlineDelayMs, serverNowMs } from "../utils/cancellation";

/**
 * The server's now for a booking's cancellation views, read at render. One
 * timer fires at the booking's `requestDeadline` (server-adjusted, like the
 * countdown) and re-renders, so a page left open switches from "request
 * cancellation" to the past-cutoff view by itself; `onDeadline` then lets the
 * caller refetch. The timer is re-armed only when the deadline or the
 * response changes, or after a timer capped at `MAX_TIMER_MS` woke early.
 */
export function useRequestDeadline(
  booking: Booking,
  receivedAt: number,
  onDeadline: () => void,
): number {
  const [wake, setWake] = useState(0);
  const onDeadlineRef = useRef(onDeadline);
  useEffect(() => {
    onDeadlineRef.current = onDeadline;
  });

  const deadline = booking.cancellation.requestDeadline;
  const { serverTime } = booking;
  useEffect(() => {
    const delay = deadlineDelayMs(deadline, Date.now() + clockOffsetMs(serverTime, receivedAt));
    if (delay === null) return;
    const id = setTimeout(() => {
      setWake((n) => n + 1);
      onDeadlineRef.current();
    }, delay);
    return () => {
      clearTimeout(id);
    };
    // `wake` re-arms after a capped (early) timer.
  }, [deadline, serverTime, receivedAt, wake]);

  return serverNowMs(booking, receivedAt);
}
