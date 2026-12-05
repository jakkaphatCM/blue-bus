"use client";

import { useEffect } from "react";

/**
 * Keeps the screen on while `active` (E4: a ticket shown at the gate should
 * not dim). The browser drops the lock whenever the page is hidden, so it is
 * requested again when the page becomes visible. Unsupported or refused
 * requests are ignored.
 */
export function useWakeLock(active: boolean): void {
  useEffect(() => {
    if (!active || !("wakeLock" in navigator)) return;
    let sentinel: WakeLockSentinel | null = null;
    let disposed = false;
    let pending = false;

    const request = async () => {
      // One request at a time: a visibilitychange during the first request
      // would otherwise take a second sentinel that is never released.
      if (pending || (sentinel && !sentinel.released)) return;
      pending = true;
      try {
        const next = await navigator.wakeLock.request("screen");
        if (disposed) {
          await next.release();
          return;
        }
        sentinel = next;
      } catch {
        // Refused (battery saver, permissions policy) or not visible: no lock.
      } finally {
        pending = false;
      }
    };
    const onVisibility = () => {
      if (document.visibilityState === "visible") void request();
    };

    void request();
    document.addEventListener("visibilitychange", onVisibility);
    return () => {
      disposed = true;
      document.removeEventListener("visibilitychange", onVisibility);
      sentinel?.release().catch(() => undefined);
    };
  }, [active]);
}
