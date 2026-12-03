"use client";

import { useSyncExternalStore } from "react";
import {
  clockOffsetMs,
  countdownProgress,
  countdownTone,
  formatMmSs,
  remainingMs,
  type CountdownTone,
  type Deadline,
} from "@/lib/countdown";

// One shared one-second clock for every countdown on the page, so the banner
// and the timer tick together. It runs only while something subscribes and
// forgets its time when the last subscriber leaves, so a later mount never
// starts from a stale second.
let now: number | null = null;
let timer: ReturnType<typeof setInterval> | undefined;
const listeners = new Set<() => void>();

function tick() {
  now = Date.now();
  for (const listener of listeners) listener();
}

function subscribeClock(listener: () => void) {
  listeners.add(listener);
  if (timer === undefined) {
    timer = setInterval(tick, 1000);
    tick();
  }
  return () => {
    listeners.delete(listener);
    if (listeners.size === 0) {
      clearInterval(timer);
      timer = undefined;
      now = null;
    }
  };
}

const subscribeNothing = () => () => undefined;
const readClock = () => now;
// The server never renders a countdown: no clock until the client subscribes.
const readServerClock = () => null;

export interface Countdown {
  ms: number;
  /** "mm:ss". */
  text: string;
  tone: CountdownTone;
  /** Share of the hold left, 0–1. */
  progress: number;
}

/**
 * Live time left until a deadline, from `expiresAt` and the server-clock
 * offset only. Null when there is no deadline, or before the client clock has
 * started (server render, first client frame), so nothing time-dependent
 * hydrates.
 */
export function useCountdown(deadline: Deadline | null | undefined): Countdown | null {
  const nowMs = useSyncExternalStore(
    deadline ? subscribeClock : subscribeNothing,
    readClock,
    readServerClock,
  );
  if (!deadline || nowMs === null) return null;
  const offset = clockOffsetMs(deadline.serverTime, deadline.receivedAt);
  const ms = remainingMs(deadline.expiresAt, offset, nowMs);
  return {
    ms,
    text: formatMmSs(ms),
    tone: countdownTone(ms),
    progress: countdownProgress(ms, deadline.totalMs),
  };
}
