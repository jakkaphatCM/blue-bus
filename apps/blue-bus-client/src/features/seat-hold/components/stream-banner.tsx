"use client";

import { useTranslations } from "next-intl";
import { Button } from "@/components/button";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClockSeconds } from "@/lib/bangkok-time";
import type { StreamState } from "../utils/stream-state";

export interface StreamBannerProps {
  state: StreamState;
  /** When the snapshot was last loaded (ms since epoch). */
  updatedAt: number;
  refreshing: boolean;
  onRefresh: () => void;
}

/**
 * Full-width bar under the header while the live stream is down: orange while
 * reconnecting, slate once degraded to polling (with the last load time and a
 * manual refresh). Nothing while connecting or live.
 */
export function StreamBanner({ state, updatedAt, refreshing, onRefresh }: StreamBannerProps) {
  const t = useTranslations("seats");
  const locale = useTimeLocale();

  if (state === "reconnecting") {
    return (
      <div
        role="status"
        data-testid="stream-reconnecting"
        className="flex items-center gap-2.5 border-b border-warn-border bg-warn-subtle px-5 py-2.5 text-sm leading-snug text-warn-foreground lg:justify-center lg:px-10"
      >
        <svg
          width="18"
          height="18"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
          aria-hidden="true"
          className="flex-none"
        >
          <path d="M21 12a9 9 0 1 1-3-6.7" />
          <path d="M21 4v5h-5" />
        </svg>
        <span>{t("reconnecting")}</span>
      </div>
    );
  }

  if (state === "degraded") {
    return (
      <div
        role="status"
        data-testid="stream-degraded"
        className="flex items-center gap-2.5 border-b border-divider bg-neutral-subtle py-1 pr-3 pl-5 text-caption leading-snug text-neutral-foreground lg:justify-center lg:gap-3.5 lg:px-10 lg:text-sm"
      >
        <span className="flex-1 lg:flex-none">
          {t("degraded", { time: formatClockSeconds(new Date(updatedAt), locale) })}
        </span>
        <Button
          intent="outline"
          size="sm"
          data-testid="stream-refresh"
          disabled={refreshing}
          onClick={onRefresh}
          className="flex-none text-caption font-semibold"
        >
          {t("refresh")}
        </Button>
      </div>
    );
  }

  return null;
}
