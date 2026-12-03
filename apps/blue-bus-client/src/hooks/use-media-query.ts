"use client";

import { useSyncExternalStore } from "react";

/** Tailwind's `lg` breakpoint: pickers are popovers from here, sheets below. */
export const DESKTOP_MEDIA = "(min-width: 64rem)";

/**
 * Whether `query` matches. The server and the hydration render answer
 * `false`; React re-renders with the real value right after, so the markup
 * never mismatches.
 */
export function useMediaQuery(query: string): boolean {
  return useSyncExternalStore(
    (onChange) => {
      const list = window.matchMedia(query);
      list.addEventListener("change", onChange);
      return () => {
        list.removeEventListener("change", onChange);
      };
    },
    () => window.matchMedia(query).matches,
    () => false,
  );
}
