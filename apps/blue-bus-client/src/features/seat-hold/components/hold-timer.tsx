"use client";

import { cva } from "class-variance-authority";
import { useTranslations } from "next-intl";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClock } from "@/lib/bangkok-time";
import { cn } from "@/lib/utils";
import type { Countdown } from "@/hooks/use-countdown";

const card = cva(
  "grid grid-cols-[1fr_auto] items-center gap-x-3 gap-y-2.5 rounded-card border p-4 lg:gap-y-3.5 lg:px-6 lg:py-5",
  {
    variants: {
      tone: {
        active: "border-brand-subtle-border bg-brand-subtle text-brand-subtle-foreground",
        lastMinute: "border-warn-border bg-warn-subtle text-warn-foreground",
        expired: "border-danger-border bg-danger-subtle text-danger-foreground",
      },
    },
  },
);

const bar = cva("h-full", {
  variants: {
    tone: { active: "bg-brand", lastMinute: "bg-warn-strong", expired: "bg-danger-strong" },
  },
});

/**
 * The hold's countdown card. Mobile: label and time on one line, the bar,
 * then the note. From lg the label and note stack left of a larger time.
 * The time face alone carries `hold-timer`, its text exactly "mm:ss" (R3).
 */
export function HoldTimer({ countdown, expiresAt }: { countdown: Countdown; expiresAt: string }) {
  const t = useTranslations("hold");
  const locale = useTimeLocale();
  const { tone } = countdown;
  return (
    <section
      aria-label={t("timerLabel")}
      data-testid="hold-timer-card"
      data-tone={tone}
      className={card({ tone })}
    >
      {/* Changes only when the tone does, so it is safe to announce. */}
      <span
        aria-live="polite"
        className="col-start-1 row-start-1 text-sm font-medium lg:text-lead lg:font-semibold"
      >
        {t(`tone.${tone}`)}
      </span>
      <span
        role="timer"
        data-testid="hold-timer"
        className="col-start-2 row-start-1 text-display leading-[1.2] font-bold tabular-nums lg:row-span-2 lg:text-[2.75rem] lg:leading-[1.1]"
      >
        {countdown.text}
      </span>
      <div
        aria-hidden="true"
        className="col-span-2 row-start-2 h-1.5 overflow-hidden rounded-full bg-ink/8 lg:row-start-3 lg:h-2"
      >
        <div className={bar({ tone })} style={{ width: `${String(countdown.progress * 100)}%` }} />
      </div>
      <span
        className={cn(
          "col-span-2 row-start-3 text-caption leading-normal",
          "lg:col-span-1 lg:col-start-1 lg:row-start-2 lg:text-sm",
        )}
      >
        {t(`note.${tone}`, { time: formatClock(expiresAt, locale) })}
      </span>
    </section>
  );
}
