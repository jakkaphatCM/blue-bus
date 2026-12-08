"use client";

import { useTranslations } from "next-intl";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClock, formatTripDate, formatTripDay } from "@/lib/bangkok-time";
import { cn } from "@/lib/utils";
import type { TripSummary } from "@/types/trip";

export interface RoundTripStepsProps {
  date: string;
  returnDate: string;
  /** The chosen outbound trip; null while step 1 is open. */
  outbound: TripSummary | null;
  /** Step 2 is open and no return is chosen yet: shows "choose 1 trip". */
  returnPending?: boolean;
}

/** The two-step bar: 1 outbound, 2 return. The open step carries `aria-current="step"`. */
export function RoundTripSteps({
  date,
  returnDate,
  outbound,
  returnPending = false,
}: RoundTripStepsProps) {
  const t = useTranslations("trips");
  const locale = useTimeLocale();
  const done = outbound !== null;
  const stepClass = (current: boolean, finished: boolean) =>
    cn(
      "flex min-w-0 flex-1 flex-col rounded-field border px-3 py-2 text-caption",
      current
        ? "border-brand bg-brand-subtle text-brand-subtle-foreground"
        : finished
          ? "border-success-border bg-success-subtle text-success-foreground"
          : "border-line bg-surface text-muted",
    );
  const detailClass = "text-xs font-normal break-words text-muted";
  return (
    <ol
      aria-label={t("stepsLabel")}
      data-testid="round-trip-steps"
      className="flex items-stretch gap-2"
    >
      <li data-step="1" aria-current={done ? undefined : "step"} className={stepClass(!done, done)}>
        <span className="font-semibold">
          {done ? <span aria-hidden="true">✓ </span> : null}
          <span aria-hidden="true">1 </span>
          {t("stepOutbound")}
        </span>
        <span data-testid="step-detail" className={detailClass}>
          {done
            ? `${formatTripDay(outbound.departureAt, locale)} · ${formatClock(outbound.departureAt, locale)}`
            : formatTripDate(date, locale)}
        </span>
      </li>
      <li data-step="2" aria-current={done ? "step" : undefined} className={stepClass(done, false)}>
        <span className="font-semibold">
          <span aria-hidden="true">2 </span>
          {t("stepReturn")}
        </span>
        <span data-testid="step-detail" className={detailClass}>
          {/* The date and "· เลือก 1 เที่ยว" each wrap as one piece on a narrow phone. */}
          <span className="whitespace-nowrap">{formatTripDate(returnDate, locale)}</span>
          {done && returnPending ? (
            <>
              {" "}
              <span className="whitespace-nowrap">{`· ${t("stepChooseOne")}`}</span>
            </>
          ) : null}
        </span>
      </li>
    </ol>
  );
}
