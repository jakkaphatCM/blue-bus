"use client";

import { useTranslations } from "next-intl";
import { useEffect, useState } from "react";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClockSeconds } from "@/lib/bangkok-time";
import { cn } from "@/lib/utils";

/**
 * The device's current time in Bangkok, to the second (E4: works offline, so
 * a live ticket is not a still screenshot). It keeps ticking under
 * prefers-reduced-motion. Not a live region: announcing every second would
 * drown everything else.
 */
export function LiveClock({ className }: { className?: string }) {
  const t = useTranslations("ticket");
  const locale = useTimeLocale();
  // Null until mounted, so the server and hydration render agree.
  const [now, setNow] = useState<Date | null>(null);

  useEffect(() => {
    let timer: number;
    const tick = () => {
      setNow(new Date());
      // Re-aligned to the next whole second each time, so it never drifts.
      timer = window.setTimeout(tick, 1000 - (Date.now() % 1000));
    };
    tick();
    return () => {
      window.clearTimeout(timer);
    };
  }, []);

  return (
    <span className={cn("tabular-nums", className)} data-testid="ticket-clock">
      <span className="sr-only">{t("clockLabel")} </span>
      {/* The placeholder keeps the width until the first tick. */}
      <time className={cn(now === null && "invisible")}>
        {now === null ? "00:00:00" : formatClockSeconds(now, locale)}
      </time>
    </span>
  );
}
