"use client";

import { useSyncExternalStore } from "react";
import { recallResultsUrl } from "@/lib/results-memory";

const noop = () => undefined;
const subscribe = () => noop;

/** `href`, or the remembered results url (with its filters) for that same search. */
export function useResultsHref(href: string): string {
  return useSyncExternalStore(
    subscribe,
    () => recallResultsUrl(href),
    () => href,
  );
}
