"use client";

import { useEffect, useState, useSyncExternalStore } from "react";
import type { HoldSnapshot } from "../types";
import {
  clockOffsetMs,
  countdownProgress,
  countdownTone,
  formatMmSs,
  remainingMs,
  type CountdownTone,
} from "../utils/countdown";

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
 * Live time left on a hold, from `expiresAt` and the server-clock offset
 * only. Null when there is no hold, or before the client clock has started
 * (server render, first client frame), so nothing time-dependent hydrates.
 */
export function useCountdown(snapshot: HoldSnapshot | undefined): Countdown | null {
  const hold = snapshot?.hold ?? null;
  const nowMs = useSyncExternalStore(
    hold ? subscribeClock : subscribeNothing,
    readClock,
    readServerClock,
  );
  if (!snapshot || !hold || nowMs === null) return null;
  const offset = clockOffsetMs(hold.serverTime, snapshot.receivedAt);
  const ms = remainingMs(hold.expiresAt, offset, nowMs);
  return {
    ms,
    text: formatMmSs(ms),
    tone: countdownTone(ms),
    progress: countdownProgress(ms, snapshot.totalMs),
  };
}

/**
 * Whether the hold is still running, without ticking: checked when the hold
 * changes and once more when it runs out. For screens that only need to
 * know that much (the seat page), so they do not re-render every second.
 * False until checked on the client.
 */
export function useHoldLive(snapshot: HoldSnapshot | undefined): boolean {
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
    const left = remainingMs(hold.expiresAt, offset, Date.now());
    if (left <= 0) return;
    const timer = setTimeout(check, left + 50);
    return () => {
      clearTimeout(timer);
    };
  }, [hold, receivedAt]);

  if (!hold || receivedAt === undefined || checkedAt === null) return false;
  return remainingMs(hold.expiresAt, clockOffsetMs(hold.serverTime, receivedAt), checkedAt) > 0;
}
