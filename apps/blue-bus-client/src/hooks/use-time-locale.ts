"use client";

import { useLocale } from "next-intl";
import type { TimeLocale } from "@/lib/bangkok-time";

/** The active UI locale, narrowed to the ones the time helpers know. */
export function useTimeLocale(): TimeLocale {
  return useLocale() === "en" ? "en" : "th";
}
