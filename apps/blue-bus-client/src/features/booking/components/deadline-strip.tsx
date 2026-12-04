"use client";

import { cva } from "class-variance-authority";
import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import type { Countdown } from "@/hooks/use-countdown";
import { cn } from "@/lib/utils";

/** What the strip draws: a live countdown, or `EXPIRED_FACE` once time is up. */
export type DeadlineFace = Pick<Countdown, "text" | "tone" | "progress">;

export const EXPIRED_FACE: DeadlineFace = { text: "00:00", tone: "expired", progress: 0 };

const strip = cva("flex flex-col gap-2 rounded-xl border px-3.5 py-2.5", {
  variants: {
    tone: {
      active: "border-brand-subtle-border bg-brand-subtle text-brand-subtle-foreground",
      lastMinute: "border-warn-border bg-warn-subtle text-warn-foreground",
      expired: "border-danger-border bg-danger-subtle text-danger-foreground",
    },
  },
});

const bar = cva("h-full", {
  variants: {
    tone: { active: "bg-brand", lastMinute: "bg-warn-strong", expired: "bg-danger-strong" },
  },
});

export interface DeadlineStripProps {
  face: DeadlineFace;
  /** The label while time is left: "เก็บที่นั่งไว้ให้คุณอีก", "ชำระเงินภายใน". */
  activeLabel: string;
  note?: ReactNode;
  /** Extra note classes, e.g. a note shown only from lg (D1, not M1). */
  noteClassName?: string;
  /** `data-testid` of the time face, whose text is exactly "mm:ss". */
  timerTestId?: string;
  /** The larger time face from lg (D3). */
  large?: boolean;
  className?: string;
}

/**
 * The compact countdown strip of the booking mockup: label and time on one
 * line, the bar, then an optional note. Blue, orange in the last minute, red
 * at 00:00.
 */
export function DeadlineStrip({
  face,
  activeLabel,
  note,
  noteClassName,
  timerTestId,
  large = false,
  className,
}: DeadlineStripProps) {
  const t = useTranslations("booking");
  const { tone } = face;
  const label =
    tone === "active" ? activeLabel : tone === "lastMinute" ? t("almostOut") : t("expiredTitle");
  return (
    <section
      aria-label={t("timerLabel")}
      data-tone={tone}
      className={cn(strip({ tone }), className)}
    >
      <div className="flex items-center justify-between gap-3">
        {/* Changes only when the tone does, so it is safe to announce. */}
        <span aria-live="polite" className="text-sm font-medium">
          {label}
        </span>
        <span
          role="timer"
          data-testid={timerTestId}
          className={cn(
            "text-xl leading-tight font-bold tabular-nums",
            large && "lg:text-[1.75rem]",
          )}
        >
          {face.text}
        </span>
      </div>
      <div aria-hidden="true" className="h-1.5 overflow-hidden rounded-[0.1875rem] bg-ink/8">
        <div className={bar({ tone })} style={{ width: `${String(face.progress * 100)}%` }} />
      </div>
      {note ? (
        <span className={cn("text-caption leading-normal", noteClassName)}>{note}</span>
      ) : null}
    </section>
  );
}
